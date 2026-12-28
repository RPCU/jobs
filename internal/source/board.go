package source

import (
	"bufio"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"maps"
	"net/http"
	"net/url"
	"os"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/RPCU/jobs/internal/job"
)

const (
	keep     = 45 * 24 * time.Hour // after it was posted
	maxJobs  = 12000
	maxBytes = 32 << 20
	retry    = 30 * time.Minute
)

// Board has every job that was found, whatever the bots want.
type Board struct {
	// Filters are the bots', to know what to search for.
	Filters func() []job.Filter
	Log     *slog.Logger

	path   string // empty: memory only
	client *http.Client
	pause  time.Duration // between two calls
	now    func() time.Time

	mu    sync.Mutex
	jobs  map[string]job.Job
	next  map[string]time.Time // when to read an address again
	sites map[string]*Status
	dirty bool
	wake  chan struct{}
}

// kept is the file: Next, so that a restart doesn't read it all again, then one
// job after the other. As a single value it would need several times its size in
// memory.
type kept struct {
	Jobs map[string]job.Job
	Next map[string]time.Time
}

// rules is how jobs are understood. After a change everything is read again, with
// the jobs from before still there meanwhile.
const rules = 6

type header struct {
	Rules int                  `json:"rules"`
	Next  map[string]time.Time `json:"next"`
}

func store(path string, k kept) error {
	f, err := os.OpenFile(path+".tmp", os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	w := bufio.NewWriter(f)
	e := json.NewEncoder(w)
	err = e.Encode(header{rules, k.Next})
	for _, j := range k.Jobs {
		if err == nil {
			err = e.Encode(j)
		}
	}
	if err = errors.Join(err, w.Flush(), f.Close()); err != nil {
		return err
	}
	return os.Rename(path+".tmp", path)
}

func load(path string) (kept, error) {
	k := kept{Jobs: map[string]job.Job{}}
	f, err := os.Open(path)
	if err != nil {
		return k, err
	}
	defer f.Close()
	d := json.NewDecoder(bufio.NewReader(f))
	var h header
	if err := d.Decode(&h); err != nil {
		return k, err
	}
	if k.Next = h.Next; h.Rules != rules || h.Next == nil {
		k.Next = map[string]time.Time{}
	}
	for {
		var j job.Job
		if err := d.Decode(&j); err == io.EOF {
			return k, nil
		} else if err != nil {
			return k, err
		}
		if h.Rules != rules && j.Direct {
			j.Finish() // its ID was made in another way
		}
		k.Jobs[j.ID] = j
	}
}

// Status is how a source is doing.
type Status struct {
	Read    time.Time `json:"read"`
	Problem string    `json:"problem"`
}

// Open reads the jobs kept from before. They can be found again, so a file that
// can't be read is no reason to stop.
func Open(path string, log *slog.Logger) *Board {
	b := &Board{
		Filters: func() []job.Filter { return nil }, Log: log, path: path, pause: 2500 * time.Millisecond, now: time.Now,
		jobs: map[string]job.Job{}, next: map[string]time.Time{}, sites: map[string]*Status{}, wake: make(chan struct{}, 1),
		client: &http.Client{Timeout: 40 * time.Second, CheckRedirect: func(r *http.Request, via []*http.Request) error {
			// A site may move a page, not send us somewhere else.
			if len(via) > 3 || r.URL.Scheme != "https" || r.URL.Hostname() != via[0].URL.Hostname() {
				return http.ErrUseLastResponse
			}
			return nil
		}},
	}
	if path == "" {
		return b
	}
	k, err := load(path)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		log.Warn("read the jobs kept from before", "error", err)
	}
	if err == nil && k.Jobs != nil && k.Next != nil {
		b.jobs, b.next = k.Jobs, k.Next
		wanted(b.jobs)
	}
	return b
}

// Put adds jobs.
func (b *Board) Put(list []job.Job) {
	b.mu.Lock()
	defer b.mu.Unlock()
	for _, j := range list {
		if old, ok := b.jobs[j.ID]; ok && !j.Direct { // a company's own page is right as it is now
			j = job.Merge(old, j)
		}
		b.jobs[j.ID] = j
	}
	b.dirty = true
	b.prune()
}

func (b *Board) prune() {
	now := b.now()
	maps.DeleteFunc(b.jobs, func(_ string, j job.Job) bool {
		return (!j.Direct && now.Sub(j.Posted) > keep) || (!j.Until.IsZero() && now.After(j.Until))
	})
	if len(b.jobs) > maxJobs {
		for _, j := range b.sorted()[maxJobs:] {
			delete(b.jobs, j.ID)
		}
	}
}

func (b *Board) sorted() []job.Job {
	return slices.SortedFunc(maps.Values(b.jobs), func(x, y job.Job) int {
		return cmp.Or(y.Posted.Compare(x.Posted), cmp.Compare(x.ID, y.ID))
	})
}

// Jobs are all of them, newest first. They must not be changed.
func (b *Board) Jobs() []job.Job {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.prune()
	return b.sorted()
}

// Job is one of them.
func (b *Board) Job(id string) (job.Job, bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	j, ok := b.jobs[id]
	return j, ok
}

// Sources tells how each one is doing.
func (b *Board) Sources() map[string]Status {
	b.mu.Lock()
	defer b.mu.Unlock()
	out := map[string]Status{}
	for k, v := range b.sites {
		out[k] = *v
	}
	return out
}

// Wake looks for new addresses to read now.
func (b *Board) Wake() {
	select {
	case b.wake <- struct{}{}:
	default:
	}
}

func (b *Board) due() []feed {
	list := feeds(b.Filters())
	b.mu.Lock()
	defer b.mu.Unlock()
	now := b.now()
	return slices.DeleteFunc(list, func(f feed) bool { return now.Before(b.next[f.url]) })
}

// Left is how many addresses are still to be read.
func (b *Board) Left() int { return len(b.due()) }

// Settled tells whether everything that should be read was: until then more of
// the same jobs may come.
func (b *Board) Settled() bool { return len(b.due()) == 0 }

// Run reads the sources until ctx ends: the job sites one at a time, and next to
// them the companies' lists, which are on other servers.
func (b *Board) Run(ctx context.Context) {
	defer b.save()
	t := time.NewTicker(time.Minute)
	defer t.Stop()
	for {
		var pages atomic.Int64
		var wg sync.WaitGroup
		wg.Go(func() { b.lane(ctx, false, b.pause, &pages) })
		wg.Go(func() { b.lane(ctx, true, b.pause/4, &pages) })
		wg.Wait()
		b.save()
		if n := pages.Load(); n > 0 {
			b.Log.Info("read the job sites", "pages", n, "jobs", len(b.Jobs()))
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		case <-b.wake:
		}
	}
}

func (b *Board) lane(ctx context.Context, companies bool, pause time.Duration, pages *atomic.Int64) {
	for {
		// Asked again after each: a bot may be gone, or new.
		list := slices.DeleteFunc(b.due(), func(f feed) bool { return strings.HasSuffix(f.source, " careers") != companies })
		if len(list) == 0 || ctx.Err() != nil {
			return
		}
		if pages.Add(1)%10 == 0 {
			b.save() // the first time takes minutes
		}
		b.read(ctx, list[0])
		select {
		case <-ctx.Done():
		case <-time.After(pause):
		}
	}
}

func (b *Board) read(ctx context.Context, f feed) {
	list, err := b.fetch(ctx, f)
	if ctx.Err() != nil {
		return
	}
	if err == nil {
		b.Put(list)
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	s := b.sites[f.source]
	if s == nil {
		s = &Status{}
		b.sites[f.source] = s
	}
	now := b.now()
	if err != nil {
		b.next[f.url] = now.Add(retry)
		s.Problem = "It didn't answer as expected. It is tried again in half an hour."
		b.Log.Warn("read a source", "source", f.source, "error", err)
		if errors.Is(err, errStatus) {
			// Refused, maybe for asking too much: leave the whole site alone.
			for _, o := range feeds(b.Filters()) {
				if o.source == f.source && b.next[o.url].Before(now.Add(retry)) {
					b.next[o.url] = now.Add(retry)
				}
			}
		}
		return
	}
	b.next[f.url] = now.Add(f.every)
	maps.DeleteFunc(b.next, func(_ string, t time.Time) bool { return now.Sub(t) > keep }) // of bots that are gone
	s.Read, s.Problem = now, ""
}

func (b *Board) fetch(ctx context.Context, f feed) ([]job.Job, error) {
	body, err := b.get(ctx, f.url)
	if err == nil && f.follow != nil {
		next := f.follow(body)
		if next == "" {
			return nil, errors.New("the page with the jobs isn't there")
		}
		body, err = b.get(ctx, next)
	}
	if err != nil {
		return nil, err
	}
	if f.pages != nil {
		return b.each(ctx, f, f.pages(body))
	}
	list, err := f.parse(body)
	if err != nil {
		return nil, fmt.Errorf("understand the answer: %w", err)
	}
	return list, nil
}

// each reads the pages that have one job each. One that can't be understood
// doesn't take the others with it.
func (b *Board) each(ctx context.Context, f feed, pages []string) ([]job.Job, error) {
	var out []job.Job
	var last error
	good := 0
	for _, p := range pages {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(b.pause):
		}
		body, err := b.get(ctx, p)
		if errors.Is(err, errGone) {
			continue // closed since
		}
		if err != nil {
			return nil, err
		}
		list, err := f.parse(body)
		if err != nil {
			last = err
			b.Log.Warn("read a job's page", "source", f.source, "error", err)
			continue
		}
		good++
		out = append(out, list...)
	}
	if good == 0 && last != nil {
		return nil, fmt.Errorf("understand the answer: %w", last)
	}
	return out, nil
}

func (b *Board) get(ctx context.Context, address string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "job-board-reader/1.0")
	res, err := b.client.Do(req)
	if err != nil {
		var u *url.Error
		if errors.As(err, &u) {
			err = u.Err
		}
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, statusError(res.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(res.Body, maxBytes+1))
	if err == nil && len(body) > maxBytes {
		err = errors.New("the answer is too big")
	}
	return body, err
}

func (b *Board) save() {
	b.mu.Lock()
	defer b.mu.Unlock()
	if !b.dirty || b.path == "" {
		return
	}
	if err := store(b.path, kept{b.jobs, b.next}); err != nil {
		b.Log.Warn("keep the jobs", "error", err)
		return
	}
	b.dirty = false
}
