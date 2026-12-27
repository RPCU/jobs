package server

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/RPCU/jobs/internal/auth"
	"github.com/RPCU/jobs/internal/bot"
	"github.com/RPCU/jobs/internal/config"
	"github.com/RPCU/jobs/internal/job"
	"github.com/RPCU/jobs/internal/source"
)

func start(t *testing.T, demo bool) (*Server, *httptest.Server) {
	t.Helper()
	log := slog.New(slog.DiscardHandler)
	cfg := config.Config{Demo: demo, Location: time.UTC, ClientSecret: "s", AdminGroup: "admins"}
	var a *auth.Auth
	if !demo {
		var err error
		if a, err = auth.New(cfg, log); err != nil {
			t.Fatal(err)
		}
	}
	board := source.Open("", log)
	board.Put(source.Demo(time.Now()))
	store := bot.Memory(bot.Start(time.Now()))
	s, err := New(cfg, log, store, board, bot.NewPoster(store, board, log, "", time.UTC), a)
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(s.Handler())
	t.Cleanup(srv.Close)
	return s, srv
}

func call(t *testing.T, srv *httptest.Server, method, path, body string, header ...string) (int, string) {
	t.Helper()
	req, _ := http.NewRequestWithContext(context.Background(), method, srv.URL+path, strings.NewReader(body))
	for i := 0; i+1 < len(header); i += 2 {
		req.Header.Set(header[i], header[i+1])
	}
	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(res.Body)
	return res.StatusCode, string(b)
}

func TestSignInRequired(t *testing.T) {
	_, srv := start(t, false)
	for _, r := range [][2]string{
		{"GET", "/api/state"},
		{"POST", "/api/preview"},
		{"POST", "/api/bots"},
		{"PUT", "/api/bots/x"},
		{"DELETE", "/api/bots/x"},
		{"GET", "/api/jobs/x"},
		{"GET", "/api/bots/x/jobs"},
		{"POST", "/api/bots/x/post"},
	} {
		if code, _ := call(t, srv, r[0], r[1], "{}"); code != 401 {
			t.Errorf("%v: %d", r, code)
		}
	}
	if code, _ := call(t, srv, "GET", "/", ""); code != 302 {
		t.Errorf("page: %d", code)
	}
	code, body := call(t, srv, "GET", "/", "", "User-Agent", "Mozilla/5.0 (compatible; Discordbot/2.0; +https://discordapp.com)")
	if code != 200 || !strings.Contains(body, `property="og:title" content="RPCU Jobs"`) {
		t.Errorf("card in a chat: %d %s", code, body)
	}
	if code, _ = call(t, srv, "GET", "/api/state", "", "User-Agent", "Discordbot/2.0"); code != 401 {
		t.Errorf("a chat app reads the bots: %d", code)
	}
	if _, err := New(config.Config{}, slog.New(slog.DiscardHandler), nil, nil, nil, nil); err == nil {
		t.Error("starts without sign-in")
	}
}

func TestBots(t *testing.T) {
	s, srv := start(t, true)
	if code, _ := call(t, srv, "POST", "/api/bots", `{}`, "Sec-Fetch-Site", "cross-site"); code != 403 {
		t.Errorf("another site can write: %d", code)
	}
	token := strings.Repeat("s3cret", 11)
	f, _ := json.Marshal(job.Default())
	body := `{"name":"Mine","on":true,"filter":` + string(f) + `,"webhook":"https://HOST/api/webhooks/123456789012345678/` + token + `"}`
	if code, _ := call(t, srv, "POST", "/api/bots", strings.Replace(body, "HOST", "evil.test", 1)); code != 400 {
		t.Errorf("another site's webhook: %d", code)
	}
	code, out := call(t, srv, "POST", "/api/bots", strings.Replace(body, "HOST", "discord.com", 1))
	if code != 200 || strings.Contains(out, "s3cret") || !strings.Contains(out, `"linked":true`) {
		t.Fatalf("%d %s", code, out)
	}
	mine := s.store.Read().Bots[1]
	if !strings.Contains(mine.Webhook, token) || mine.Owner != "demo" {
		t.Errorf("%+v", mine)
	}
	_, out = call(t, srv, "GET", "/api/bots/"+mine.ID+"/jobs", "")
	// Not the one for America, the one in an office, the developer, or the one of a
	// general site.
	if !strings.Contains(out, `"total":3`) || strings.Contains(out, "Prometheus.") {
		t.Error(out)
	}
	id := s.board.Jobs()[0].ID
	if code, out = call(t, srv, "GET", "/api/jobs/"+id, ""); code != 200 || !strings.Contains(out, "Prometheus.") {
		t.Errorf("the whole text: %d %s", code, out)
	}
	if code, _ = call(t, srv, "GET", "/api/jobs/x", ""); code != 404 {
		t.Errorf("no such job: %d", code)
	}
	if code, out = call(t, srv, "POST", "/api/preview", `{"titles":["developer"],"general":true}`); code != 200 || !strings.Contains(out, "Backend Developer") {
		t.Errorf("%d %s", code, out)
	}
	if code, _ = call(t, srv, "POST", "/api/preview", `{"titles":[]}`); code != 400 {
		t.Errorf("no title: %d", code)
	}
	// Keeping the channel needs no webhook.
	if code, out = call(
		t,
		srv,
		"PUT",
		"/api/bots/"+mine.ID,
		`{"name":"Mine","filter":{"titles":["sre"]}}`,
	); code != 200 ||
		s.store.Read().Bots[1].Webhook == "" {
		t.Errorf("%d %s", code, out)
	}
	if code, _ = call(t, srv, "DELETE", "/api/bots/"+mine.ID, ""); code != 200 || len(s.store.Read().Bots) != 1 {
		t.Errorf("delete: %d", code)
	}
}
