// Package server is the HTTP side: the page, the sign-in and the JSON API.
package server

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"html/template"
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/RPCU/jobs/internal/auth"
	"github.com/RPCU/jobs/internal/bot"
	"github.com/RPCU/jobs/internal/config"
	"github.com/RPCU/jobs/internal/job"
	"github.com/RPCU/jobs/internal/source"
	"github.com/RPCU/jobs/web"
)

// Server serves the app.
type Server struct {
	cfg    config.Config
	log    *slog.Logger
	store  *bot.Store
	board  *source.Board
	poster *bot.Poster
	auth   *auth.Auth // nil in demo mode
	assets map[string]asset
	notice *template.Template
	// previewPage is the card.
	previewPage *template.Template
}

type asset struct {
	body []byte
	etag string
}

type userKey struct{}

// New prepares the server. a may be nil only in demo mode.
func New(cfg config.Config, log *slog.Logger, store *bot.Store, board *source.Board, poster *bot.Poster, a *auth.Auth) (*Server, error) {
	if a == nil && !cfg.Demo {
		return nil, errors.New("sign-in is required outside demo mode")
	}
	s := &Server{cfg: cfg, log: log, store: store, board: board, poster: poster, auth: a, assets: map[string]asset{}}
	err := fs.WalkDir(web.FS, "static", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := web.FS.ReadFile(p)
		sum := sha256.Sum256(b)
		s.assets[strings.TrimPrefix(p, "static/")] = asset{b, `"` + hex.EncodeToString(sum[:8]) + `"`}
		return err
	})
	if err != nil {
		return nil, err
	}
	if s.previewPage, err = template.ParseFS(web.FS, "card.html"); err != nil {
		return nil, err
	}
	s.notice, err = template.ParseFS(web.FS, "notice.html")
	return s, err
}

// Handler returns the routes.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { io.WriteString(w, "ok\n") })
	mux.HandleFunc("GET /static/{file}", func(w http.ResponseWriter, r *http.Request) { s.asset(w, r, r.PathValue("file")) })
	mux.HandleFunc("GET /auth/login", s.login)
	mux.HandleFunc("GET /auth/callback", s.callback)
	mux.HandleFunc("GET /auth/signed-out", s.signedOut)
	mux.HandleFunc("POST /auth/logout", s.logout)

	mux.HandleFunc("GET /{$}", s.private(func(w http.ResponseWriter, r *http.Request) { s.asset(w, r, "index.html") }))
	mux.HandleFunc("GET /api/state", s.private(s.state))
	mux.HandleFunc("POST /api/preview", s.private(s.preview))
	mux.HandleFunc("POST /api/bots", s.private(s.save))
	mux.HandleFunc("PUT /api/bots/{id}", s.private(s.save))
	mux.HandleFunc("DELETE /api/bots/{id}", s.private(s.delete))
	mux.HandleFunc("GET /api/bots/{id}/jobs", s.private(s.jobs))
	mux.HandleFunc("GET /api/jobs/{id}", s.private(s.job))
	mux.HandleFunc("POST /api/bots/{id}/post", s.private(s.post))

	// Refuses writes coming from another site, on top of the SameSite cookie.
	return headers(http.NewCrossOriginProtection().Handler(mux))
}

func headers(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", "default-src 'none'; script-src 'self'; style-src 'self'; connect-src 'self'; "+
			"img-src 'self'; form-action 'self'; base-uri 'none'; frame-ancestors 'none'")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Cross-Origin-Opener-Policy", "same-origin")
		h.Set("Cross-Origin-Resource-Policy", "same-origin")
		h.Set("Cache-Control", "no-store")
		if r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https" {
			h.Set("Strict-Transport-Security", "max-age=31536000")
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) asset(w http.ResponseWriter, r *http.Request, name string) {
	a, ok := s.assets[name]
	if !ok || (name == "index.html" && r.URL.Path != "/") {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("ETag", a.etag)
	http.ServeContent(w, r, name, time.Time{}, bytes.NewReader(a.body))
}

// private lets only signed-in people through.
func (s *Server) private(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if s.auth == nil {
			next(w, r.WithContext(context.WithValue(r.Context(), userKey{}, auth.User{Subject: "demo", Name: "Demo", Admin: true})))
			return
		}
		u, ok := s.auth.User(r)
		switch {
		case ok:
			next(w, r.WithContext(context.WithValue(r.Context(), userKey{}, u)))
		case r.URL.Path == "/" && fromChat(r):
			s.card(w, r)
		case r.URL.Path == "/":
			http.Redirect(w, r, "/auth/login", http.StatusFound)
		default:
			fail(w, http.StatusUnauthorized, "Your session ended. Sign in again.")
		}
	}
}

type notice struct {
	Title, Text, Button string
}

func (s *Server) showNotice(w http.ResponseWriter, code int, n notice) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(code)
	if err := s.notice.Execute(w, n); err != nil {
		s.log.Warn("render page", "error", err)
	}
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	if s.auth == nil {
		http.Redirect(w, r, "/", http.StatusFound)
		return
	}
	if err := s.auth.Login(w, r); err != nil {
		s.log.Warn("start sign-in", "error", err)
		s.showNotice(w, http.StatusBadGateway, notice{"Sign-in is unavailable", "The RPCU login server did not answer. Try again in a minute.", "Try again"})
	}
}

func (s *Server) callback(w http.ResponseWriter, r *http.Request) {
	if s.auth == nil {
		http.Redirect(w, r, "/", http.StatusFound)
		return
	}
	u, err := s.auth.Callback(w, r)
	if err != nil {
		s.log.Warn("sign-in failed", "reason", err)
		s.showNotice(w, http.StatusBadRequest, notice{"Sign-in didn't finish", "It took too long or was started in another tab.", "Sign in again"})
		return
	}
	s.log.Info("signed in", "user", u.Subject, "admin", u.Admin)
	http.Redirect(w, r, "/", http.StatusFound)
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request) {
	if s.auth != nil {
		s.auth.Logout(w, r)
	}
	http.Redirect(w, r, "/auth/signed-out", http.StatusSeeOther)
}

func (s *Server) signedOut(w http.ResponseWriter, _ *http.Request) {
	s.showNotice(w, http.StatusOK, notice{"You're signed out", "See you next time.", "Sign in"})
}

func reply(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

func fail(w http.ResponseWriter, code int, msg string) {
	reply(w, code, map[string]string{"error": msg})
}

func user(r *http.Request) auth.User {
	u, _ := r.Context().Value(userKey{}).(auth.User)
	return u
}

func read(w http.ResponseWriter, r *http.Request, v any) bool {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		fail(w, http.StatusBadRequest, "The page sent something unexpected. Reload it.")
		return false
	}
	return true
}

func who(r *http.Request) bot.Who {
	u := user(r)
	return bot.Who{Subject: u.Subject, Name: u.Name, Admin: u.Admin}
}

// change applies f, records who did it and answers with the new state.
func (s *Server) change(w http.ResponseWriter, r *http.Request, action string, f func(*bot.Data) error) {
	err := s.store.Update(f)
	var save *bot.SaveError
	switch {
	case err == nil:
		s.log.Info("audit", "action", action, "user", user(r).Subject, "path", r.URL.Path)
		s.board.Wake()
		s.state(w, r)
	case errors.Is(err, bot.ErrNotFound):
		fail(w, http.StatusNotFound, err.Error())
	case errors.As(err, &save):
		s.log.Warn(action, "error", err)
		fail(w, http.StatusInternalServerError, "Could not save. The app's logs have the details.")
	default:
		fail(w, http.StatusBadRequest, err.Error())
	}
}

// view is a bot without its secrets: the webhook, and whose it is.
type view struct {
	ID      string     `json:"id"`
	Name    string     `json:"name"`
	By      string     `json:"by"`
	Team    bool       `json:"team"`
	On      bool       `json:"on"`
	Daily   bool       `json:"daily"`
	Filter  job.Filter `json:"filter"`
	Linked  bool       `json:"linked"`
	Channel string     `json:"channel"`
	Found   int        `json:"found"`
	Posted  int        `json:"posted"`
	Last    time.Time  `json:"last,omitzero"`
	Problem string     `json:"problem"`
}

func (s *Server) state(w http.ResponseWriter, r *http.Request) {
	left := 0
	if !s.cfg.Demo {
		left = s.board.Left()
	}
	now, jobs, me, list := time.Now(), s.board.Jobs(), who(r), []view{}
	for _, b := range s.store.Read().Bots {
		if b.May(me) {
			list = append(list, view{
				b.ID, b.Name, b.By, b.Team, b.On, b.Daily, b.Filter, b.Webhook != "", b.Channel,
				len(bot.Hits(b.Filter, jobs, now)), b.Posted, b.Last, b.Problem,
			})
		}
	}
	reply(w, http.StatusOK, map[string]any{
		"name":      me.Name,
		"admin":     me.Admin,
		"demo":      s.cfg.Demo,
		"bots":      list,
		"jobs":      len(jobs),
		"reading":   left,
		"sites":     source.Sites,
		"general":   job.General,
		"sources":   s.board.Sources(),
		"places":    job.Choices(),
		"levels":    job.Levels,
		"types":     job.Types,
		"presets":   job.Presets(),
		"companies": source.Companies(),
	})
}

// job is one with its whole text.
func (s *Server) job(w http.ResponseWriter, r *http.Request) {
	j, ok := s.board.Job(r.PathValue("id"))
	if !ok {
		fail(w, http.StatusNotFound, "That job is no longer offered.")
		return
	}
	reply(w, http.StatusOK, j)
}

// short leaves out the long text: the page asks for it when a job is opened.
func short(hits []bot.Hit, limit int) []bot.Hit {
	out := hits[:min(len(hits), limit)]
	for i := range out {
		out[i].Text, out[i].Zones = "", nil
	}
	return out
}

const pageJobs = 200

func (s *Server) jobs(w http.ResponseWriter, r *http.Request) {
	b, err := s.store.Read().Get(who(r), r.PathValue("id"))
	if err != nil {
		fail(w, http.StatusNotFound, err.Error())
		return
	}
	hits := bot.Hits(b.Filter, s.board.Jobs(), time.Now())
	reply(w, http.StatusOK, map[string]any{"total": len(hits), "jobs": short(hits, pageJobs)})
}

// preview shows what a filter would find, before it is saved.
func (s *Server) preview(w http.ResponseWriter, r *http.Request) {
	var f job.Filter
	if !read(w, r, &f) {
		return
	}
	if err := f.Clean(); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	hits := bot.Hits(f, s.board.Jobs(), time.Now())
	reply(w, http.StatusOK, map[string]any{"total": len(hits), "jobs": short(hits, 4)})
}

func (s *Server) save(w http.ResponseWriter, r *http.Request) {
	var in bot.Change
	if !read(w, r, &in) {
		return
	}
	id, me := r.PathValue("id"), who(r)
	if id != "" {
		if _, err := s.store.Read().Get(me, id); err != nil {
			fail(w, http.StatusNotFound, err.Error())
			return
		}
	}
	if in.Webhook != "" {
		address, err := bot.Hook(in.Webhook)
		if err == nil && s.cfg.Demo {
			in.Channel = "Demo channel"
		} else if err == nil {
			in.Channel, err = s.poster.Name(r.Context(), address)
		}
		if err != nil {
			fail(w, http.StatusBadRequest, err.Error())
			return
		}
		in.Webhook = address
	}
	s.change(w, r, "save bot", func(d *bot.Data) error { return d.Save(me, id, in) })
}

func (s *Server) delete(w http.ResponseWriter, r *http.Request) {
	s.change(w, r, "delete bot", func(d *bot.Data) error { return d.Delete(who(r), r.PathValue("id")) })
}

func (s *Server) post(w http.ResponseWriter, r *http.Request) {
	if s.cfg.Demo {
		fail(w, http.StatusConflict, "The demo posts nothing.")
		return
	}
	n, err := s.poster.Now(r.Context(), who(r), r.PathValue("id"))
	if err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	reply(w, http.StatusOK, map[string]int{"posted": n})
}
