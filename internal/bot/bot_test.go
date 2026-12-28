package bot

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/RPCU/jobs/internal/job"
)

type board struct {
	jobs []job.Job
	busy bool
}

func (b *board) Jobs() []job.Job { return b.jobs }
func (b *board) Settled() bool   { return !b.busy }

type trip func(*http.Request) (*http.Response, error)

func (f trip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func offer(n int, posted time.Time) job.Job {
	j := job.Job{
		Title: fmt.Sprintf("DevOps Engineer %d", n), Company: "Acme @everyone", Remote: true, Places: []string{job.World}, Where: "Anywhere",
		Text: "Kubernetes", Posted: posted, Links: []job.Link{{Source: "Acme careers", URL: "https://acme.test/x"}},
	}
	j.Finish()
	return j
}

const hookURL = "https://discord.com/api/webhooks/123456789012345678/"

type channel struct {
	posts  []payload
	status int
}

func setup(t *testing.T, b *board) (*Poster, *channel) {
	t.Helper()
	d := Start(time.Now())
	d.Bots[0].Webhook = hookURL + strings.Repeat("s3cret", 11)
	c := &channel{status: 200}
	p := NewPoster(Memory(d), b, slog.New(slog.DiscardHandler), "https://jobs.test", time.UTC)
	p.client.Transport = trip(func(r *http.Request) (*http.Response, error) {
		if r.URL.Host != "discord.com" {
			t.Errorf("called %s", r.URL)
		}
		if c.status == 200 {
			var m payload
			if err := json.NewDecoder(r.Body).Decode(&m); err != nil {
				t.Error(err)
			}
			c.posts = append(c.posts, m)
		}
		return &http.Response{StatusCode: c.status, Status: fmt.Sprint(c.status), Body: io.NopCloser(strings.NewReader("{}"))}, nil
	})
	return p, c
}

func TestEachJobOnce(t *testing.T) {
	now := time.Date(2026, 12, 27, 12, 0, 0, 0, time.UTC)
	b := &board{busy: true}
	for n := range 8 {
		b.jobs = append(b.jobs, offer(n, now.Add(-time.Duration(n)*time.Hour)))
	}
	b.jobs = append(b.jobs, offer(100, now.Add(-20*24*time.Hour)))
	p, c := setup(t, b)
	ctx := context.Background()
	p.Round(ctx, now)
	if len(c.posts) != 0 {
		t.Fatal("posted before every site was read")
	}
	b.busy = false
	p.Round(ctx, now)
	if len(c.posts) != 1 || len(c.posts[0].Embeds) != 5 || !strings.Contains(c.posts[0].Content, "3 more on <https://jobs.test/#") {
		t.Fatalf("%+v", c.posts)
	}
	if e := c.posts[0].Embeds[0]; strings.Contains(e.Description, "@everyone") || c.posts[0].Mentions.Parse == nil || e.Footer.Text != "via Acme careers" {
		t.Errorf("%+v", e)
	}
	p.Round(ctx, now.Add(time.Hour))
	if len(c.posts) != 1 {
		t.Fatal("posted again")
	}
	for n := range 12 {
		b.jobs = append(b.jobs, offer(200+n, now))
	}
	p.Round(ctx, now.Add(61*time.Minute))
	if len(c.posts) != 1 {
		t.Fatal("too soon")
	}
	p.Round(ctx, now.Add(2*time.Hour))
	if len(c.posts) != 4 || len(c.posts[1].Embeds) != 5 || len(c.posts[3].Embeds) != 2 || c.posts[3].Content != "" {
		t.Fatalf("%d", len(c.posts))
	}
	if x := p.Store.Read().Bots[0]; x.Posted != 17 || len(x.Told) != 21 {
		t.Errorf("%d posted, %d told", x.Posted, len(x.Told))
	}
}

func TestPostNowWhileReading(t *testing.T) {
	b := &board{busy: true}
	p, c := setup(t, b)
	who, id, ctx := Who{Admin: true}, p.Store.Read().Bots[0].ID, context.Background()
	if _, err := p.Now(ctx, who, id); err == nil || !strings.Contains(err.Error(), "still being read") {
		t.Errorf("doesn't say why nothing came: %v", err)
	}
	for n := range 8 {
		b.jobs = append(b.jobs, offer(n, time.Now().Add(-time.Duration(n)*time.Hour)))
	}
	if n, err := p.Now(ctx, who, id); n != 5 || err != nil {
		t.Fatalf("%d, %v", n, err)
	}
	b.busy = false
	p.Round(ctx, time.Now())
	if len(c.posts) != 2 || len(c.posts[1].Embeds) != 3 || c.posts[1].Content != "" || p.Store.Read().Bots[0].Posted != 8 {
		t.Errorf("%+v", c.posts)
	}
	if n, err := p.Now(ctx, who, id); n != 0 || err != nil {
		t.Errorf("posted again: %d, %v", n, err)
	}
}

func TestPostNowOlder(t *testing.T) {
	now := time.Now()
	b := &board{busy: true}
	for n := range 14 {
		b.jobs = append(b.jobs, offer(n, now.Add(-time.Duration(60+n)*24*time.Hour)))
	}
	p, c := setup(t, b)
	who, id, ctx := Who{Admin: true}, p.Store.Read().Bots[0].ID, context.Background()
	for i, want := range []int{10, 4, 0} {
		if b.busy = false; i == 0 {
			b.busy = true // a click doesn't wait for the sites
		}
		if n, err := p.Now(ctx, who, id); n != want || err != nil {
			t.Fatalf("click %d: %d, %v", i, n, err)
		}
	}
	if !strings.Contains(c.posts[0].Content, "still open") {
		t.Errorf("%q", c.posts[0].Content)
	}
	own := offer(50, now.Add(-20*24*time.Hour))
	own.Direct = true
	b.jobs, b.busy = append(b.jobs, own), true
	if p.Round(ctx, now.Add(time.Hour)); p.Store.Read().Bots[0].Posted != 15 {
		t.Error("a company's job of three weeks ago is missing, or a known bot waits for the sites")
	}
}

func TestDiscordFails(t *testing.T) {
	now := time.Now()
	b := &board{jobs: []job.Job{offer(1, now)}}
	p, c := setup(t, b)
	c.status = 500
	p.Round(context.Background(), now)
	x := p.Store.Read().Bots[0]
	if x.Problem == "" || !x.On || len(x.Told) != 0 || strings.Contains(x.Problem, "s3cret") {
		t.Errorf("%+v", x)
	}
	c.status = 200
	p.Round(context.Background(), now.Add(time.Minute))
	if len(c.posts) != 0 {
		t.Error("tried again at once")
	}
	p.Round(context.Background(), now.Add(20*time.Minute))
	if x = p.Store.Read().Bots[0]; len(c.posts) != 1 || x.Problem != "" {
		t.Errorf("%d, %+v", len(c.posts), x)
	}
	b.jobs = append(b.jobs, offer(2, now))
	c.status = 404
	p.Round(context.Background(), now.Add(2*time.Hour))
	if x = p.Store.Read().Bots[0]; x.On || x.Problem == "" {
		t.Errorf("goes on without a channel: %+v", x)
	}
}

func TestDiscordSizes(t *testing.T) {
	long := strings.Repeat("**long** _words_ @here ", 500)
	var hits []Hit
	for range perPost {
		j := job.Job{Title: long, Company: long, Where: long[:200], Text: long, Links: []job.Link{{Source: "We Work Remotely", URL: "https://x.test"}}}
		j.Finish()
		hits = append(hits, Hit{j, []string{long[:60], long[:60]}})
	}
	size := 0
	for _, e := range (Bot{Name: "x"}).message("", hits).Embeds {
		if len([]rune(e.Title)) > 256 {
			t.Error("title")
		}
		size += len([]rune(e.Title + e.Description + e.Footer.Text))
	}
	if size > 6000 {
		t.Errorf("%d characters, Discord refuses more than 6000", size)
	}
}

func TestDaily(t *testing.T) {
	paris, err := time.LoadLocation("Europe/Paris")
	if err != nil {
		t.Skip(err)
	}
	b := Bot{On: true, Daily: true, Webhook: "x"}
	at := func(day, hour int) time.Time { return time.Date(2026, 12, day, hour, 30, 0, 0, paris) }
	if !b.ready(at(1, 3), paris) {
		t.Error("the first one waits")
	}
	b.Last = at(1, 9)
	for _, c := range []struct {
		now  time.Time
		want bool
	}{{at(1, 20), false}, {at(2, 8), false}, {at(2, 9), true}} {
		if b.ready(c.now, paris) != c.want {
			t.Errorf("%s", c.now)
		}
	}
}

func TestWhoMay(t *testing.T) {
	d := Start(time.Now())
	admin, ann, bob := Who{"a", "Admin", true}, Who{"ann", "Ann", false}, Who{"bob", "Bob", false}
	c := Change{Name: "x", On: true, Filter: job.Default()}
	if err := d.Save(ann, "", c); err != nil {
		t.Fatal(err)
	}
	team, hers := d.Bots[0].ID, d.Bots[1].ID
	for _, x := range []struct {
		who Who
		id  string
		ok  bool
	}{{admin, team, true}, {ann, team, false}, {ann, hers, true}, {bob, hers, false}, {admin, hers, false}} {
		if _, err := d.Get(x.who, x.id); (err == nil) != x.ok {
			t.Errorf("%s on %s: %v", x.who.Name, x.id, err)
		}
		if err := d.Save(x.who, x.id, Change{Name: "x", Team: x.id == team, Filter: job.Default()}); (err == nil) != x.ok {
			t.Errorf("%s changes %s: %v", x.who.Name, x.id, err)
		}
	}
	c.Team = true
	if d.Save(ann, "", c) == nil || d.Save(ann, hers, c) == nil {
		t.Error("anyone makes team bots")
	}
	c.Team = false
	for range 20 {
		d.Save(bob, "", c)
	}
	if len(d.Bots) != 2+maxEach {
		t.Errorf("%d bots", len(d.Bots))
	}
	if d.Delete(bob, hers) == nil || d.Delete(ann, hers) != nil {
		t.Error("delete")
	}
}

func TestFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "jobs.json")
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Update(func(d *Data) error { d.Bots = nil; return nil }); err != nil {
		t.Fatal(err)
	}
	if s, err = Open(path); err != nil || len(s.Read().Bots) != 0 {
		t.Errorf("a deleted bot is back: %v", err)
	}
}

func TestOpeningsWithOneTitle(t *testing.T) {
	now := time.Now()
	day := 24 * time.Hour
	opening := func(where, place, url string, age time.Duration) job.Job {
		j := job.Job{
			Title: "SRE", Company: "Acme", Direct: true, Where: where, Places: []string{place}, Posted: now.Add(-age),
			Links: []job.Link{{Source: "Acme careers", URL: "https://acme.test/" + url}},
		}
		j.Finish()
		return j
	}
	old, paris, lyon, pune := opening(
		"Paris",
		"France",
		"1",
		300*day,
	), opening(
		"Paris",
		"France",
		"2",
		3*day,
	), opening(
		"Lyon",
		"France",
		"3",
		5*day,
	), opening(
		"Pune",
		"India",
		"4",
		day,
	)
	if old.ID == paris.ID || old.Key() != paris.Key() {
		t.Fatal("openings must be kept apart, as one job")
	}
	f := job.Filter{Titles: []string{"sre"}, Places: []string{"France"}}
	hits := Hits(f, []job.Job{pune, paris, lyon, old}, now)
	if len(hits) != 1 || !hits[0].Posted.Equal(paris.Posted) || strings.Contains(hits[0].Where, "Pune") || !strings.Contains(hits[0].Where, "Lyon") {
		t.Fatalf("%+v", hits)
	}
	// A job site shows it as new: the company knows better.
	site := job.Job{
		Title:   "SRE",
		Company: "Acme",
		Where:   "France",
		Places:  []string{"France"},
		Posted:  now,
		Links:   []job.Link{{Source: "Site", URL: "https://site.test/1"}},
	}
	site.Finish()
	if hits = Hits(f, []job.Job{site, old}, now); len(hits) != 1 || !hits[0].Posted.Equal(old.Posted) || hits[0].Links[0].Source != "Acme careers" {
		t.Fatalf("%+v", hits)
	}

	b := Bot{Filter: f, Told: map[string]time.Time{old.Key(): now.Add(-10 * day)}}
	if post, _, _ := b.news([]job.Job{old}, now); len(post) != 0 {
		t.Error("told already")
	}
	if post, _, _ := b.news([]job.Job{paris, old}, now); len(post) != 1 {
		t.Error("a new opening is news when the old one never was in a message")
	}
	b.Sent = map[string]time.Time{old.Key(): now.Add(-10 * day)}
	if post, _, _ := b.news([]job.Job{paris, old}, now); len(post) != 0 {
		t.Error("the same job twice in ten days")
	}
	b.Sent[old.Key()] = now.Add(-60 * day)
	if post, _, _ := b.news([]job.Job{paris, old}, now); len(post) != 1 {
		t.Error("open again after two months")
	}
}

func TestWhatAMessageSays(t *testing.T) {
	j := job.Job{
		Title: "SRE", Company: "Acme", Where: "Paris", Links: []job.Link{{Source: "Acme careers", URL: "https://acme.test/1"}},
		Text: "Acme makes rockets for everyone in the world, since 1950.\nYour mission\n• Keep the rockets flying, day and night, with a team of five.\n" +
			"Our stack\nGrafana, Kubernetes, Terraform, Proxmox Backup and Go.\nSalary: €60,000 - €80,000",
	}
	j.Finish()
	d := Hit{j, []string{"kubernetes", "golang", "backup"}}.embed().Description
	for _, want := range []string{"**Salary:** 60k–80k EUR a year", "**Stack:** `Kubernetes` `Go` `backup` `Terraform`", "**Mission**\n• Keep the rockets"} {
		if !strings.Contains(d, want) {
			t.Errorf("no %q in\n%s", want, d)
		}
	}
	d = Hit{Job: job.Job{Title: "SRE", Where: "Paris", Links: j.Links}}.embed().Description
	if !strings.Contains(d, "not given") || strings.Contains(d, "Stack") || strings.Contains(d, "Mission") {
		t.Error(d)
	}
}
