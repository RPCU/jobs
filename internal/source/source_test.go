package source

import (
	"context"
	"io"
	"log/slog"
	"net/http"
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
	long.Places = []string{"France", "Germany", "Spain", "Italy", "Poland", "Sweden", "Norway", "Japan"}
	list := feeds([]job.Filter{long, short, short})
	last := list[len(list)-1].url
	if len(list) != len(fixed)+maxSearches || !strings.Contains(last, "&country=") {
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

func TestReading(t *testing.T) {
	now := time.Now()
	b := Open(t.TempDir()+"/found.json", slog.New(slog.DiscardHandler))
	b.now = func() time.Time { return now }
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
