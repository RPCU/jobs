// Package bot has the searching bots: each looks for the jobs of its filter and
// posts them in its Discord channel.
package bot

import (
	"cmp"
	"crypto/rand"
	"errors"
	"maps"
	"slices"
	"time"

	"github.com/RPCU/jobs/internal/job"
)

// Bot is one search and its channel.
type Bot struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// Owner is an account. Team bots belong to all the admins instead.
	Owner  string     `json:"owner"`
	By     string     `json:"by"`
	Team   bool       `json:"team"`
	On     bool       `json:"on"`
	Daily  bool       `json:"daily"` // once a day instead of as they come
	Filter job.Filter `json:"filter"`

	// Webhook is a secret: whoever has it can post in the channel.
	Webhook string `json:"webhook"`
	Channel string `json:"channel"` // the webhook's name on Discord

	// Told are the jobs, by their Key, that were posted, or were there before the bot.
	Told map[string]time.Time `json:"told"`
	// Sent are those of them that really were in a message.
	Sent    map[string]time.Time `json:"sent,omitempty"`
	Posted  int                  `json:"posted"`
	Last    time.Time            `json:"last,omitzero"`  // round
	Problem string               `json:"problem"`        // of the last round
	Retry   time.Time            `json:"retry,omitzero"` // not before
}

// Data is what the file has.
type Data struct {
	Bots []Bot `json:"bots"`
}

// Limits, as anyone with an account can make bots.
const (
	maxEach = 10
	maxAll  = 300
)

// ErrNotFound also covers bots of others.
var ErrNotFound = errors.New("That bot is gone. Reload the page.")

// Start is what a new installation has.
func Start(time.Time) Data {
	return Data{
		Bots: []Bot{{ID: rand.Text(), Name: "Platform, SRE and DevOps", By: "RPCU", Team: true, On: true, Filter: job.Default(), Told: map[string]time.Time{}}},
	}
}

// Who is asking.
type Who struct {
	Subject, Name string
	Admin         bool
}

// May tells whether someone sees and changes a bot.
func (b Bot) May(w Who) bool { return (b.Team && w.Admin) || (!b.Team && b.Owner == w.Subject) }

// Get returns someone's bot.
func (d *Data) Get(w Who, id string) (*Bot, error) {
	for i := range d.Bots {
		if d.Bots[i].ID == id && d.Bots[i].May(w) {
			return &d.Bots[i], nil
		}
	}
	return nil, ErrNotFound
}

// Change is what people set.
type Change struct {
	Name   string     `json:"name"`
	Team   bool       `json:"team"`
	On     bool       `json:"on"`
	Daily  bool       `json:"daily"`
	Filter job.Filter `json:"filter"`
	// Webhook, if given, replaces the channel. Off takes it away.
	Webhook string `json:"webhook"`
	Off     bool   `json:"off"`
	Channel string `json:"-"`
}

// Save makes or changes a bot.
func (d *Data) Save(w Who, id string, c Change) error {
	if err := c.Filter.Clean(); err != nil {
		return err
	}
	c.Name = job.Line(c.Name, 60)
	if c.Name == "" {
		return errors.New("Give the bot a name.")
	}
	if c.Team && !w.Admin {
		return errors.New("Only admins can make a bot for the team.")
	}
	var b *Bot
	if id == "" {
		mine := 0
		for _, x := range d.Bots {
			if !x.Team && x.Owner == w.Subject {
				mine++
			}
		}
		if (!c.Team && mine >= maxEach) || len(d.Bots) >= maxAll {
			return errors.New("That is a lot of bots. Delete one first.")
		}
		d.Bots = append(d.Bots, Bot{ID: rand.Text(), Owner: w.Subject, By: w.Name, Told: map[string]time.Time{}})
		b = &d.Bots[len(d.Bots)-1]
	} else {
		var err error
		if b, err = d.Get(w, id); err != nil {
			return err
		}
		if b.Team && !c.Team { // it becomes the one's who changed it
			b.Owner, b.By = w.Subject, w.Name
		}
	}
	b.Name, b.Team, b.On, b.Daily, b.Filter = c.Name, c.Team, c.On, c.Daily, c.Filter
	switch {
	case c.Off:
		b.Webhook, b.Channel = "", ""
	case c.Webhook != "" && c.Webhook != b.Webhook:
		// Another channel hasn't seen anything yet.
		b.Webhook, b.Channel, b.Told, b.Last = c.Webhook, c.Channel, map[string]time.Time{}, time.Time{}
	}
	b.Problem, b.Retry = "", time.Time{}
	return nil
}

// Delete removes a bot.
func (d *Data) Delete(w Who, id string) error {
	if _, err := d.Get(w, id); err != nil {
		return err
	}
	d.Bots = slices.DeleteFunc(d.Bots, func(b Bot) bool { return b.ID == id })
	return nil
}

// Hit is a job that fits, with the skills it asks for.
type Hit struct {
	job.Job
	Skills []string `json:"skills"`
}

// Hits are the jobs a filter wants, newest first.
func Hits(f job.Filter, jobs []job.Job, now time.Time) []Hit {
	out := []Hit{}
	at, named := map[string]int{}, map[string]bool{}
	for _, j := range jobs {
		skills, ok := f.Match(j, now)
		if !ok {
			continue
		}
		// One job may be there twice: in two towns, an office and remote, or on two
		// sites. Only the offers that fit count, for its towns and its date.
		key := j.Key()
		if i, ok := at[key]; ok {
			if j.Remote && !out[i].Remote {
				out[i].Skills = skills
			}
			out[i].Job = job.Join(out[i].Job, j)
			continue
		}
		at[key] = len(out)
		if j.Company != "" {
			named[j.Name()] = true
		}
		out = append(out, Hit{j, skills})
	}
	// A site that doesn't tell the company: most likely the same as another's.
	out = slices.DeleteFunc(out, func(h Hit) bool { return h.Company == "" && named[h.Name()] })
	slices.SortStableFunc(out, func(x, y Hit) int { return y.Posted.Compare(x.Posted) })
	return out
}

const (
	fresh     = 7 * 24 * time.Hour  // older ones are only on the page, until asked for
	again     = 30 * 24 * time.Hour // before the same job at the same company is news
	freshOwn  = 30 * 24 * time.Hour // of a company's own list: they stay open for longer
	clickPost = 10                  // older ones, on a click
	firstPost = 5
	mostPost  = 20
	pace      = 30 * time.Minute
	dailyHour = 9
)

// ready tells whether it is time for a round.
func (b Bot) ready(now time.Time, zone *time.Location) bool {
	if !b.On || b.Webhook == "" || now.Before(b.Retry) {
		return false
	}
	if b.Daily && !b.Last.IsZero() {
		n := now.In(zone)
		at := time.Date(n.Year(), n.Month(), n.Day(), dailyHour, 0, 0, 0, zone)
		return !n.Before(at) && b.Last.Before(at)
	}
	return now.Sub(b.Last) >= pace
}

// knows tells whether a job was told already. A company that opens the same one
// again is news, but not soon after it was in a message: that is one more town.
func (b Bot) knows(h Hit) bool {
	told, ok := b.Told[h.Key()]
	if !ok {
		return false
	}
	if sent, ok := b.Sent[h.Key()]; ok {
		told = sent.Add(again)
	}
	return !h.Direct || !h.Posted.After(told)
}

// news are the jobs to post now. All of them count as told then: more says how
// many are only on the page.
func (b Bot) news(jobs []job.Job, now time.Time) (post []Hit, more int, told []string) {
	for _, h := range Hits(b.Filter, jobs, now) {
		if b.knows(h) {
			continue
		}
		told = append(told, h.Key())
		limit := fresh
		if h.Direct {
			limit = freshOwn
		}
		if now.Sub(h.Posted) < limit {
			post = append(post, h)
		}
	}
	limit := mostPost
	if b.Last.IsZero() {
		limit = firstPost
	}
	if len(post) > limit {
		// The best ones, then in order again.
		slices.SortStableFunc(post, func(x, y Hit) int { return cmp.Compare(len(y.Skills), len(x.Skills)) })
		more = len(post) - limit
		post = post[:limit]
	}
	slices.SortStableFunc(post, func(x, y Hit) int { return x.Posted.Compare(y.Posted) })
	return post, more, told
}

// older are open jobs that never went out, those of the last month and then the
// best ones first: for a click when there is nothing new.
func (b Bot) older(jobs []job.Job, now time.Time) []Hit {
	out := slices.DeleteFunc(Hits(b.Filter, jobs, now), func(h Hit) bool {
		_, ok := b.Sent[h.Key()]
		return ok
	})
	old := func(h Hit) int {
		if now.Sub(h.Posted) < freshOwn {
			return 0
		}
		return 1
	}
	slices.SortStableFunc(out, func(x, y Hit) int {
		return cmp.Or(cmp.Compare(old(x), old(y)), cmp.Compare(len(y.Skills), len(x.Skills)))
	})
	return out[:min(len(out), clickPost)]
}

// tell remembers a round.
func (b *Bot) tell(ids []string, posted int, now time.Time) {
	if b.Told == nil {
		b.Told = map[string]time.Time{}
	}
	for _, id := range ids {
		b.Told[id] = now
	}
	// Longer than any job is kept.
	maps.DeleteFunc(b.Told, func(_ string, t time.Time) bool { return now.Sub(t) > 90*24*time.Hour })
	b.Posted += posted
	b.Last, b.Problem, b.Retry = now, "", time.Time{}
}
