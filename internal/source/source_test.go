package source

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/RPCU/jobs/internal/job"
)

func TestParse(t *testing.T) {
	for name, c := range map[string]struct {
		parse    func([]byte) ([]job.Job, error)
		in, want string
	}{
		"himalayas": {
			himalayas,
			`{"jobs":[{"title":"SRE","companyName":"A","employmentType":"Full Time","minSalary":70000,"maxSalary":90000,"salaryPeriod":"annual",
			"currency":"EUR","seniority":["Senior"],"locationRestrictions":["France","Aruba"],"timezoneRestrictions":[1],"description":"<p>Kubernetes</p>",
			"pubDate":1798360414,"expiryDate":1803544414,"applicationLink":"https://himalayas.app/x"},
			{"title":"Bad link","pubDate":1798360414,"applicationLink":"javascript:alert(1)"}]}`,
			"SRE|A|France, Aruba|senior|full-time|90000|https://himalayas.app/x",
		},
		"remotive": {
			remotive,
			`{"jobs":[{"url":"https://remotive.com/x","title":"SRE","company_name":"A","job_type":"full_time","publication_date":"2026-12-18T17:17:18",
			"candidate_required_location":"Worldwide","salary":"$75k - $95k","description":"x"}]}`,
			"SRE|A|Anywhere||full-time|95000|https://remotive.com/x",
		},
		"jobicy": {
			jobicy,
			`{"jobs":[{"url":"https://jobicy.com/x","jobTitle":"SRE","companyName":"A","jobGeo":"Canada,  USA","jobType":["Full-Time"],"jobLevel":"Senior",
			"jobDescription":"x","pubDate":"2026-12-27T14:36:05+00:00","salaryMin":75,"salaryMax":100,"salaryCurrency":"USD","salaryPeriod":"hourly"}]}`,
			"SRE|A|United States, Canada|senior|full-time|176000|https://jobicy.com/x",
		},
		"arbeitnow": {
			arbeitnow,
			`{"data":[{"title":"SRE","company_name":"A","location":"Heidelberg","url":"https://www.arbeitnow.com/x","job_types":[],"created_at":1798390845}]}`,
			"SRE|A|Heidelberg|||0|https://www.arbeitnow.com/x",
		},
		"remote ok": {
			remoteOK,
			`[{"legal":"x"},{"position":"SRE","company":"A","location":"US Only","date":"2026-12-26T01:40:21+00:00","url":"https://remoteOK.com/x"}]`,
			"SRE|A|US Only|||0|https://remoteOK.com/x",
		},
		"we work remotely": {
			wwr,
			`<rss><channel><item><title>A: SRE</title><region>Anywhere in the World</region><country></country><type>Full-Time</type>
			<guid>https://weworkremotely.com/x</guid><pubDate>Sat, 26 Dec 2026 14:20:22 +0000</pubDate><description>&lt;p&gt;x</description></item></channel></rss>`,
			"SRE|A|Anywhere||full-time|0|https://weworkremotely.com/x",
		},
		"eu remote jobs": {
			euRemote,
			`<rss><channel><item><link><![CDATA[https://euremotejobs.com/job/x/]]></link><title>SRE &#8211; UK</title>
			<pubDate><![CDATA[Sun, 27 Dec 2026 11:24:46 +0000]]></pubDate></item>
			<item><link>https://euremotejobs.com/blog/x/</link><title>Blog</title><pubDate>Sun, 27 Dec 2026 11:24:46 +0000</pubDate></item></channel></rss>`,
			"SRE – UK||United Kingdom|||0|https://euremotejobs.com/job/x/",
		},
	} {
		list, err := c.parse([]byte(c.in))
		if err != nil || len(list) != 1 {
			t.Errorf("%s: %v %v", name, list, err)
			continue
		}
		j := list[0]
		got := strings.Join([]string{j.Title, j.Company, j.Where, j.Level, j.Type, strconv.Itoa(j.Salary.Max), j.Links[0].URL}, "|")
		if got != c.want {
			t.Errorf("%s: %s", name, got)
		}
		if _, err := c.parse([]byte("<html>Just a moment")); err == nil {
			t.Errorf("%s: takes a page for jobs", name)
		}
	}
}

func TestCompanies(t *testing.T) {
	now := time.Now().Format(time.RFC3339)
	for name, c := range map[string]struct {
		parse    func([]byte, string) ([]job.Job, error)
		in, want string
	}{
		"greenhouse": {
			greenhouse,
			`{"jobs":[{"title":"SRE","absolute_url":"https://acme.test/1","first_published":"` + now + `","location":{"name":"Germany (Remote)"},
			"content":"&lt;p&gt;Run &lt;b&gt;Kubernetes&lt;/b&gt;&lt;/p&gt;","pay_input_ranges":[{"min_cents":7000000,"max_cents":9000000,"currency_type":"EUR"}]},
			{"title":"Cook","absolute_url":"https://acme.test/2","first_published":"` + now + `","location":{"name":"Paris"}}]}`,
			"SRE|Germany (Remote)|Germany|true|90000|Run Kubernetes",
		},
		"lever": {
			lever,
			`[{"text":"SRE","hostedUrl":"https://jobs.lever.co/x","createdAt":1795593865351,"country":"JP","workplaceType":"hybrid",
			"categories":{"location":"Tokyo"},"descriptionPlain":"Hello","lists":[{"text":"You","content":"<li>Go</li>"}]}]`,
			"SRE|Tokyo|Japan|false|0|Hello\nYou\n• Go",
		},
		"ashby": {
			ashby,
			`{"jobs":[{"title":"SRE","jobUrl":"https://jobs.ashbyhq.com/x","publishedAt":"` + now + `","isListed":true,"isRemote":true,"workplaceType":"Hybrid",
			"location":"Paris","secondaryLocations":[{"location":"Berlin"}],"descriptionPlain":"a < b"},{"title":"SRE 2","isListed":false}]}`,
			"SRE|Paris, Berlin|France,Germany|false|0|a < b",
		},
		"teamtailor": {
			teamtailor,
			`<rss xmlns:tt="https://teamtailor.com/locations"><channel><item><title>SRE</title><link>https://acme.test/x</link>
			<pubDate>Wed, 07 Oct 2026 16:50:40 +0200</pubDate><remoteStatus>fully</remoteStatus><description>&lt;p&gt;Hi</description>
			<tt:locations><tt:location><tt:city>Paris</tt:city><tt:country>France</tt:country></tt:location></tt:locations></item>
			<item><title>DEMO – Developer</title><link>https://acme.test/y</link><pubDate>Wed, 07 Oct 2026 16:50:40 +0200</pubDate></item></channel></rss>`,
			"SRE|Paris, France|France|true|0|Hi",
		},
	} {
		list, err := c.parse([]byte(c.in), "Acme")
		if err != nil || len(list) != 1 {
			t.Errorf("%s: %v %v", name, list, err)
			continue
		}
		j := list[0]
		got := strings.Join([]string{j.Title, j.Where, strings.Join(j.Places, ","), strconv.FormatBool(j.Remote), strconv.Itoa(j.Salary.Max), j.Text}, "|")
		if got != c.want || !j.Direct || j.Company != "Acme" {
			t.Errorf("%s: %q", name, got)
		}
	}
	seen := map[string]bool{}
	for _, f := range companyFeeds() {
		if f.parse == nil || seen[f.source] || seen[f.url] {
			t.Errorf("%s is there twice, or can't be read", f.source)
		}
		seen[f.source], seen[f.url] = true, true
	}
}

func TestRemote(t *testing.T) {
	for text, want := range map[string]bool{
		"Remote, EMEA": true, "Home based - Worldwide": true, "Anywhere in France": true, "HYBRID (Berlin) or REMOTE": true,
		"Paris": false, "Hybrid": false, "NO REMOTE": false, "Remote-friendly, Paris": false, "": false,
	} {
		if remote(text) != want {
			t.Errorf("%q", text)
		}
	}
}

func TestHackerNews(t *testing.T) {
	list, err := hackerNews([]byte(`{"hits":[
		{"objectID":"1","story_id":9,"parent_id":9,"story_title":"Ask HN: Who is hiring? (December 2026)","created_at_i":1796140900,
		"comment_text":"Ojin | Staff Platform Engineer | HYBRID (Berlin) or REMOTE (CET) | Full-time | €90k-€110k<p>Hi HN! <a href=\"https:&#x2F;&#x2F;x.test\">x</a>"},
		{"objectID":"2","story_id":9,"parent_id":1,"story_title":"Ask HN: Who is hiring? (December 2026)","comment_text":"A | Engineer | REMOTE"},
		{"objectID":"3","story_id":9,"parent_id":9,"story_title":"Ask HN: Who wants to be hired?","comment_text":"A | Engineer | REMOTE"}]}`))
	if err != nil || len(list) != 1 {
		t.Fatal(list, err)
	}
	if j := list[0]; j.Title != "Staff Platform Engineer" || j.Company != "Ojin" || !j.Remote || j.Salary.Max != 110000 || !strings.Contains(j.Text, "Hi HN!") {
		t.Errorf("%+v", j)
	}
}

func TestLink(t *testing.T) {
	for in, ok := range map[string]bool{
		"https://a.test/x": true, "https://www.a.test/x": true, "http://a.test/x": false, "https://a.test.evil.test/": false, "https://nota.test/": false,
		"javascript:alert(1)": false, "https://a.test@evil.test/": false,
	} {
		if (link(in, "a.test") != "") != ok {
			t.Error(in)
		}
	}
}

func TestSearches(t *testing.T) {
	long, short := job.Default(), job.Filter{Titles: []string{"nurse"}, Places: []string{"Japan"}}
	long.General, short.General = true, true
	long.Places = []string{"France", "Germany", "Spain", "Italy", "Poland", "Sweden", "Norway", "Japan"}
	list := feeds([]job.Filter{long, short, short})
	last := list[len(list)-1].url
	if len(list) != len(fixed)+len(companies)+len(tokyoDevCompanies)+maxSearches || !strings.Contains(last, "&country=") {
		t.Errorf("%d %s", len(list), last)
	}
	found := 0
	for _, f := range list {
		if strings.HasSuffix(f.url, "&q=nurse&country=JP") {
			found++
		}
	}
	if found != 1 {
		t.Errorf("the short filter has %d searches", found)
	}
}

type trip func(*http.Request) (*http.Response, error)

func (f trip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestGeneralSites(t *testing.T) {
	for _, name := range job.General {
		if !slices.ContainsFunc(Sites, func(s struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		},
		) bool {
			return s.Name == name
		}) {
			t.Errorf("%s isn't a site", name)
		}
	}
	for _, f := range feeds([]job.Filter{job.Default()}) {
		if slices.Contains(job.General, f.source) {
			t.Errorf("%s is read though nobody wants it", f.source)
		}
	}
}

func TestReading(t *testing.T) {
	now := time.Now()
	b := Open(t.TempDir()+"/found.json", slog.New(slog.DiscardHandler))
	b.now = func() time.Time { return now }
	b.Filters = func() []job.Filter { return []job.Filter{{General: true}} }
	calls, status := map[string]int{}, 200
	b.client.Transport = trip(func(r *http.Request) (*http.Response, error) {
		calls[r.URL.Host]++
		body := `{"jobs":[]}`
		if r.URL.Host == "remotive.com" {
			body = `{"jobs":[{"url":"https://remotive.com/x","title":"SRE","publication_date":"` + now.Format(time.RFC3339) + `"}]}`
		}
		if r.URL.Host != "remoteok.com" {
			return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}, nil
		}
		return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader("[]"))}, nil
	})
	b.pause = 0
	for _, f := range companyFeeds() {
		b.next[f.url] = now.Add(1000 * time.Hour)
	}
	status = 429
	round := func() {
		for i := 0; i < 50 && !b.Settled(); i++ {
			b.read(context.Background(), b.due()[0])
		}
	}
	round()
	if !b.Settled() || len(b.Jobs()) != 1 || calls["remoteok.com"] != 1 || b.Sources()["Remote OK"].Problem == "" {
		t.Fatalf("%v %v %+v", b.Settled(), calls, b.Sources())
	}
	now, status = now.Add(retry+time.Second), 200
	round()
	if calls["remoteok.com"] != 3 || calls["remotive.com"] != 1 || b.Sources()["Remote OK"].Problem != "" {
		t.Errorf("%v %+v", calls, b.Sources())
	}
	b.save()
	if again := Open(b.path, b.Log); len(again.Jobs()) != 1 || !again.Settled() {
		t.Error("starts over after a restart")
	}
	now = now.Add(keep)
	if len(b.Jobs()) != 0 {
		t.Error("old jobs stay")
	}
}

func TestKept(t *testing.T) {
	path := t.TempDir() + "/found.json"
	j := job.Job{Title: "SRE", Company: "Acme", Posted: time.Now().UTC().Truncate(time.Second)}
	j.Finish()
	k := kept{map[string]job.Job{j.ID: j}, map[string]time.Time{"https://a.test": time.Now()}}
	if err := store(path, k); err != nil {
		t.Fatal(err)
	}
	if got, err := load(path); err != nil || got.Jobs[j.ID].Title != "SRE" || len(got.Next) != 1 {
		t.Fatal(got, err)
	}
	// As the version before wrote it: the jobs stay, all is read again.
	raw, _ := json.Marshal(j)
	if err := os.WriteFile(path, []byte(`{"https://a.test":"2026-12-27T20:00:00Z"}`+"\n"+string(raw)+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got, err := load(path); err != nil || len(got.Jobs) != 1 || got.Next == nil || len(got.Next) != 0 {
		t.Fatal(got, err)
	}
}

func TestWanted(t *testing.T) {
	jobs := map[string]job.Job{}
	for id, j := range map[string]job.Job{
		"stays":      {Title: "SRE", Company: "Proton", Links: []job.Link{{Source: "Proton careers"}}},
		"gone":       {Title: "SRE", Company: "Old", Links: []job.Link{{Source: "Old careers"}}},
		"elsewhere":  {Title: "SRE", Company: "Old", Links: []job.Link{{Source: "Old careers"}, {Source: "Hacker News"}}},
		"consulting": {Title: "Engineer im IT-Consulting", Company: "X", Links: []job.Link{{Source: "SwissDevJobs"}}},
	} {
		jobs[id] = j
	}
	wanted(jobs)
	if len(jobs) != 2 || jobs["stays"].Title == "" || len(jobs["elsewhere"].Links) != 1 {
		t.Errorf("%+v", jobs)
	}
}

func TestTokyoDev(t *testing.T) {
	page := func(title, by, says string) []byte {
		return []byte(`<title>x</title><meta name="description" content="` + by + ` is hiring a ` + title + `. ` + says + `">
<link rel="canonical" href="https://www.tokyodev.com/companies/x/jobs/y"><script type="application/ld+json">{"@type":"BreadcrumbList"}</script>
<script type="application/ld+json">{"@type":"JobPosting","title":"` + strings.ReplaceAll(title, "&amp;", "&") + `","datePosted":"2026-10-01T18:21:58.375+09:00",
"description":"<p>Kubernetes</p><p>Conversational Japanese</p>","hiringOrganization":{"@type":"Organization","name":"` + by + `"}}</script>`)
	}
	got, err := tokyoDev(page("Platform Engineer (Kubernetes &amp; AWS)", "HENNGE", "Apply from abroad. No Japanese required. Partially remote ¥8M ~ ¥10.5M"))
	if err != nil || len(got) != 1 {
		t.Fatal(len(got), err)
	}
	if j := got[0]; j.Abroad != job.Helps || j.Japanese != job.NoJapanese || j.Remote || j.Salary.Max != 10_500_000 || !j.Direct || j.Company != "HENNGE" ||
		j.Title != "Platform Engineer (Kubernetes & AWS)" || !strings.Contains(j.Text, "Kubernetes") || j.Posted.Month() != time.October {
		t.Errorf("%+v", j)
	}
	got, err = tokyoDev(page("Security Engineer", "Money Forward", "Residency in Japan required. Fluent required. Fully remote"))
	if err != nil || len(got) != 1 || got[0].Abroad != job.Refuse || got[0].Japanese != job.GoodJapanese || !got[0].Remote {
		t.Errorf("%+v %v", got, err)
	}
	if _, err := tokyoDev([]byte("<html></html>")); err == nil {
		t.Error("a page without a job was read")
	}
	pages := tokyoDevPages([]byte(`<a class="b" href="/companies/hennge/jobs/platform-engineer">Platform Engineer &amp; SRE</a>
<a class="b" href="/companies/hennge/jobs/platform-engineer">Platform Engineer</a><a href="/companies/hennge/jobs/cook">Cook</a><a href="/jobs/aws">AWS</a>`))
	if !slices.Equal(pages, []string{"https://www.tokyodev.com/companies/hennge/jobs/platform-engineer"}) {
		t.Error(pages)
	}
}

func TestWorkable(t *testing.T) {
	got, err := workable([]byte(`{"jobs":[{"title":"Platform Engineer","url":"https://apply.workable.com/j/1","country":"Japan","city":"Minato","state":"Tokyo",
		"published_on":"2026-12-01","employment_type":"Full-time","description":"<p>English: Independent (CEFR-B2)</p>"}]}`), "Mercari")
	if err != nil || len(got) != 1 || got[0].Abroad != job.Helps || got[0].Where != "Minato, Tokyo, Japan" || !slices.Contains(got[0].Places, job.Japan) {
		t.Fatalf("%+v %v", got, err)
	}
}
