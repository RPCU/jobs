package bot

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"maps"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/RPCU/jobs/internal/job"
)

// Only Discord's own addresses: the app calls what is typed here.
var hook = regexp.MustCompile(`^https://(?:(?:ptb|canary)\.)?discord(?:app)?\.com/api/(?:v\d+/)?webhooks/(\d{15,22}/[A-Za-z0-9_-]{50,100})/?$`)

// Hook checks a webhook's address and returns it in its shortest form.
func Hook(address string) (string, error) {
	m := hook.FindStringSubmatch(strings.TrimSpace(address))
	if m == nil {
		return "", errors.New("That is not a Discord webhook address.")
	}
	return "https://discord.com/api/webhooks/" + m[1], nil
}

type embed struct {
	Title       string  `json:"title"`
	URL         string  `json:"url,omitempty"`
	Description string  `json:"description,omitempty"`
	Color       int     `json:"color"`
	Footer      *footer `json:"footer,omitempty"`
	Time        string  `json:"timestamp,omitempty"`
}

type footer struct {
	Text string `json:"text"`
}

type payload struct {
	Username string  `json:"username"`
	Avatar   string  `json:"avatar_url,omitempty"`
	Content  string  `json:"content,omitempty"`
	Embeds   []embed `json:"embeds"`
	Mentions struct {
		Parse []string `json:"parse"` // tags nobody, whatever a job says
	} `json:"allowed_mentions"`
}

const (
	blue    = 0x42B0E5
	perPost = 5 // so that all of it stays under Discord's 6000 characters
)

var escaper = strings.NewReplacer(`\`, `\\`, "*", `\*`, "_", `\_`, "~", `\~`, "`", "'", "|", `\|`, "<", `\<`, "[", `\[`, "]", `\]`, "#", `\#`, "@", "@\u200b")

func money(n int) string {
	if n < 10_000 {
		return strconv.Itoa(n)
	}
	return strconv.Itoa((n+500)/1000) + "k"
}

// Pay says a salary in a few characters.
func Pay(s job.Salary) string {
	if s.Max == 0 {
		return ""
	}
	if s.Min == s.Max {
		return money(s.Max) + " " + s.Currency + " a year"
	}
	return money(s.Min) + "–" + money(s.Max) + " " + s.Currency + " a year"
}

func cut(s string, limit int) string {
	if r := []rune(s); len(r) > limit {
		return string(r[:limit-1]) + "…"
	}
	return s
}

// tools are the job's own, those the bot looks for first.
func (h Hit) tools() []string {
	wanted := func(t string) bool {
		return slices.ContainsFunc(h.Skills, func(s string) bool {
			return slices.Contains(job.Stack(s), t) || strings.TrimSpace(job.Norm(s)) == strings.TrimSpace(job.Norm(t))
		})
	}
	first, then := []string{}, []string{}
	for _, t := range h.Stack {
		if wanted(t) {
			first = append(first, t)
		} else {
			then = append(then, t)
		}
	}
	for _, s := range h.Skills { // known to the bot only, or written in another way
		s = strings.TrimSpace(s)
		if known := job.Stack(s); len(known) == 0 && !slices.ContainsFunc(h.Stack, func(t string) bool {
			return job.Has(job.Norm(t), job.Norm(s)) || strings.EqualFold(squeeze(t), squeeze(s))
		}) {
			first = append(first, s)
		}
	}
	return append(first, then...)
}

func squeeze(s string) string {
	return strings.NewReplacer(" ", "", "/", "", "-", "", ".", "").Replace(s)
}

const (
	mostTools = 12
	longest   = 900 // characters of a job, see perPost
)

// far is what counts for someone who moves: the visa, and the language.
func far(j job.Job) string {
	var out []string
	switch j.Abroad {
	case job.Helps:
		out = append(out, "✈️ Helps with a visa or the move")
	case job.Refuse:
		out = append(out, "✈️ No visa: only for people who may already work there")
	}
	if s := map[string]string{job.NoJapanese: "not required", job.SomeJapanese: "conversational", job.GoodJapanese: "business or fluent"}[j.Japanese]; s != "" {
		out = append(out, "🗣️ **Japanese:** "+s)
	} else if slices.Contains(j.Places, job.Japan) && !j.Remote {
		out = append(out, "🗣️ **Japanese:** not said")
	}
	return strings.Join(out, " · ")
}

func (h Hit) embed() embed {
	first := []string{}
	if h.Company != "" {
		first = append(first, "**"+escaper.Replace(h.Company)+"**")
	}
	first = append(first, "📍 "+escaper.Replace(h.Where))
	if !h.Remote {
		first[len(first)-1] += " (office or hybrid)"
	}
	lines := []string{strings.Join(first, " · ")}
	about := []string{"💰 **Salary:** " + cmp.Or(Pay(h.Salary), "not given")}
	for _, v := range []string{h.Level, h.Type} {
		if v != "" {
			about = append(about, strings.ToUpper(v[:1])+v[1:])
		}
	}
	lines = append(lines, strings.Join(about, " · "))
	if s := far(h.Job); s != "" {
		lines = append(lines, s)
	}
	if t := h.tools(); len(t) > 0 {
		more := ""
		if len(t) > mostTools {
			more = fmt.Sprintf(" +%d", len(t)-mostTools)
		}
		lines = append(lines, "🛠️ **Stack:** `"+strings.Join(t[:min(len(t), mostTools)], "` `")+"`"+more)
	}
	room := longest - len([]rune(strings.Join(lines, "\n"))) - 60 // for the title, and what escaper adds
	if s, found := job.Mission(h.Text, min(room, 600)); s != "" {
		title := "🎯 **Mission**"
		if !found {
			title = "📄 **About**"
		}
		lines = append(lines, "\n"+title+"\n"+escaper.Replace(s))
	}
	var names []string
	for _, l := range h.Links {
		names = append(names, l.Source)
	}
	return embed{
		Title: cut(escaper.Replace(h.Title), 150), URL: h.Links[0].URL, Description: cut(strings.Join(lines, "\n"), longest), Color: blue,
		Footer: &footer{"via " + strings.Join(names, ", ")}, Time: h.Posted.Format(time.RFC3339),
	}
}

// Discord refuses these in a name.
var refused = regexp.MustCompile(`(?i)discord|clyde|^(everyone|here)$`)

func (b Bot) message(content string, hits []Hit) payload {
	p := payload{Username: b.Name, Content: content, Embeds: []embed{}}
	if refused.MatchString(p.Username) {
		p.Username = "RPCU Jobs"
	}
	p.Avatar = "https://raw.githubusercontent.com/RPCU/jobs/main/web/static/app-icon.png"
	p.Mentions.Parse = []string{}
	for _, h := range hits {
		p.Embeds = append(p.Embeds, h.embed())
	}
	return p
}

// Board is where the jobs are.
type Board interface {
	Jobs() []job.Job
	Settled() bool
}

// Poster runs the bots.
type Poster struct {
	Store  *Store
	Board  Board
	Log    *slog.Logger
	Public string         // the page's address
	Zone   *time.Location // of the daily ones

	mu     sync.Mutex // one round at a time: no job is posted twice
	client *http.Client
}

// NewPoster prepares it.
func NewPoster(s *Store, b Board, log *slog.Logger, public string, zone *time.Location) *Poster {
	return &Poster{Store: s, Board: b, Log: log, Public: public, Zone: zone, client: &http.Client{
		Timeout:       15 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}
}

// Run posts what the bots find until ctx ends.
func (p *Poster) Run(ctx context.Context) {
	t := time.NewTicker(30 * time.Second)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			p.Round(ctx, time.Now())
		}
	}
}

// Round lets every bot whose time it is post.
func (p *Poster) Round(ctx context.Context, now time.Time) {
	settled := p.Board.Settled()
	for _, b := range p.Store.Read().Bots {
		if ctx.Err() != nil {
			return
		}
		// The first time it waits for all sites, to pick the best.
		if (settled || !b.Last.IsZero()) && b.ready(now, p.Zone) {
			if _, err := p.post(ctx, b.ID, now, false); err != nil {
				p.Log.Warn("post to Discord", "bot", b.ID, "error", err)
			}
		}
	}
}

// Now makes one bot post without waiting for its time.
func (p *Poster) Now(ctx context.Context, w Who, id string) (int, error) {
	b, err := p.Store.Read().Get(w, id)
	switch {
	case err != nil:
		return 0, err
	case b.Webhook == "":
		return 0, errors.New("Give the bot a Discord channel first.")
	}
	n, err := p.post(ctx, id, time.Now(), true)
	if err == nil && n == 0 && !p.Board.Settled() {
		err = errors.New("No job fits yet, and the job sites are still being read. Try again in a few minutes.")
	}
	return n, err
}

func (p *Poster) post(ctx context.Context, id string, now time.Time, click bool) (int, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	var b Bot
	for _, x := range p.Store.Read().Bots { // as it is now
		if x.ID == id {
			b = x
		}
	}
	if b.Webhook == "" {
		return 0, ErrNotFound
	}
	// While the sites are being read, a click posts what is there. The rest isn't
	// told then, and the bot's first round is still to come.
	early := b.Last.IsZero() && !p.Board.Settled()
	news, more, told := b.news(p.Board.Jobs(), now)
	if early {
		more, told = 0, nil
		for _, h := range news {
			told = append(told, h.Key())
		}
	}
	old := click && len(news) == 0
	if old {
		news = b.older(p.Board.Jobs(), now)
	}
	// What was started is finished even if the app stops: a post that is out has
	// to be remembered.
	ctx = context.WithoutCancel(ctx)
	var failed error
	posted, sent := 0, []string{}
	parts := slices.Collect(slices.Chunk(news, perPost))
	for i, part := range parts {
		content := ""
		if i == 0 && old {
			content = "Nothing new right now, so here are older ones that are still open."
		} else if i == 0 && b.Posted == 0 {
			content = "👋 I look for new jobs from now on. Here are a few recent ones."
		}
		if i == len(parts)-1 && more > 0 {
			content = strings.TrimSpace(content + fmt.Sprintf("\n%d more on <%s/#%s>", more, p.Public, b.ID))
		}
		if failed = p.call(ctx, http.MethodPost, b.Webhook+"?wait=true", b.message(content, part), nil); failed != nil {
			// The rest comes next time.
			told = nil
			for _, h := range slices.Concat(parts[:i]...) {
				told = append(told, h.Key())
			}
			break
		}
		posted += len(part)
		for _, h := range part {
			sent = append(sent, h.Key())
		}
	}
	err := p.Store.Update(func(d *Data) error {
		for i := range d.Bots {
			x := &d.Bots[i]
			if x.ID != id || x.Webhook != b.Webhook {
				continue
			}
			last := x.Last
			x.tell(told, posted, now)
			if x.Sent == nil {
				x.Sent = map[string]time.Time{}
			}
			for _, k := range sent {
				x.Sent[k] = now
			}
			maps.DeleteFunc(x.Sent, func(_ string, t time.Time) bool { return now.Sub(t) > 365*24*time.Hour })
			if early {
				x.Last = last
			}
			if failed != nil {
				x.Last, x.Problem, x.Retry = last, failed.Error(), now.Add(15*time.Minute)
				if errors.Is(failed, errGone) {
					x.On = false
				}
			}
		}
		return nil
	})
	if posted > 0 {
		p.Log.Info("posted jobs", "bot", id, "jobs", posted)
	}
	return posted, errors.Join(failed, err)
}

// Name asks Discord what a webhook is called, which also shows that it works.
func (p *Poster) Name(ctx context.Context, webhook string) (string, error) {
	var out struct {
		Name string `json:"name"`
	}
	err := p.call(ctx, http.MethodGet, webhook, nil, &out)
	return job.Line(out.Name, 60), err
}

// errGone means Discord no longer has the webhook.
var errGone = errors.New("Discord no longer has that webhook. Give the bot a new one.")

// call never puts the address in an error: it is a secret.
func (p *Poster) call(ctx context.Context, method, address string, in, out any) error {
	var body io.Reader
	if in != nil {
		b, err := json.Marshal(in)
		if err != nil {
			return err
		}
		body = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, address, body)
	if err != nil {
		return errors.New("could not prepare the call to Discord")
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := p.client.Do(req)
	if err != nil {
		var u *url.Error
		if errors.As(err, &u) {
			err = u.Err
		}
		return fmt.Errorf("Discord did not answer: %w", err)
	}
	defer res.Body.Close()
	b, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	switch {
	case res.StatusCode == http.StatusNotFound || res.StatusCode == http.StatusUnauthorized:
		return errGone
	case res.StatusCode >= 300:
		return errors.New("Discord answered " + res.Status + ".")
	case err != nil || out == nil:
		return err
	}
	return json.Unmarshal(b, out)
}
