// Package source reads the job sites that offer their jobs to programs. Pages
// made for people aren't read, nor sites that ask robots to stay away.
package source

import (
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/RPCU/jobs/internal/job"
)

// feed is one address to read now and then.
type feed struct {
	source, url string
	every       time.Duration
	parse       func([]byte) ([]job.Job, error)
}

// Sites are the sources, to credit them on the page.
var Sites = []struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}{
	{"Himalayas", "https://himalayas.app"},
	{"EU Remote Jobs", "https://euremotejobs.com"},
	{"We Work Remotely", "https://weworkremotely.com"},
	{"Remote OK", "https://remoteok.com"},
	{"Jobicy", "https://jobicy.com"},
	{"Arbeitnow", "https://www.arbeitnow.com"},
	{"Remotive", "https://remotive.com"},
}

var fixed = []feed{
	{"EU Remote Jobs", "https://euremotejobs.com/sitemap.rss", 2 * time.Hour, euRemote},
	{"We Work Remotely", "https://weworkremotely.com/categories/remote-devops-sysadmin-jobs.rss", 3 * time.Hour, wwr},
	{"We Work Remotely", "https://weworkremotely.com/categories/remote-back-end-programming-jobs.rss", 6 * time.Hour, wwr},
	{"Remote OK", "https://remoteok.com/api", 4 * time.Hour, remoteOK},
	{"Remote OK", "https://remoteok.com/api?tags=devops", 4 * time.Hour, remoteOK},
	{"Jobicy", "https://jobicy.com/api/jobs?count=50&tag=devops", 4 * time.Hour, jobicy},
	{"Jobicy", "https://jobicy.com/api/jobs?count=50&tag=kubernetes", 6 * time.Hour, jobicy},
	{"Arbeitnow", "https://www.arbeitnow.com/api/job-board-api", 2 * time.Hour, arbeitnow},
	{"Arbeitnow", "https://www.arbeitnow.com/api/job-board-api?page=2", 6 * time.Hour, arbeitnow},
	// They ask for four times a day at most.
	{"Remotive", "https://remotive.com/api/remote-jobs", 8 * time.Hour, remotive},
}

const maxSearches = 120

// feeds are the fixed ones and Himalayas' search, which the bots' filters feed.
func feeds(filters []job.Filter) []feed {
	var each [][]string
	longest := 0
	for _, f := range filters {
		var list []string
		for _, t := range f.Titles {
			for _, w := range where(f.Places) {
				list = append(list, "https://himalayas.app/jobs/api/search?sort=recent&q="+url.QueryEscape(t)+w)
			}
		}
		each = append(each, list)
		longest = max(longest, len(list))
	}
	out := slices.Clone(fixed)
	// In turns: one long filter doesn't take the others' place.
	seen := map[string]bool{}
	for i := range longest {
		for _, list := range each {
			if i < len(list) && !seen[list[i]] && len(seen) < maxSearches {
				seen[list[i]] = true
				out = append(out, feed{"Himalayas", list[i], 8 * time.Hour, himalayas})
			}
		}
	}
	return out
}

func where(places []string) []string {
	var out []string
	add := func(s string) {
		if !slices.Contains(out, s) {
			out = append(out, s)
		}
	}
	for _, p := range places {
		switch code := job.Code(p); {
		case code != "":
			add("&country=" + code)
		case p == job.World:
			add("&worldwide=true")
		case p == job.Europe || p == job.EU:
			// A country's jobs include those open to all of Europe.
			for _, c := range []string{"DE", "FR", "GB", "NL"} {
				add("&country=" + c)
			}
		default:
			return []string{""}
		}
	}
	if len(out) == 0 {
		return []string{""}
	}
	return out
}

// link takes only web addresses of the site itself.
func link(address, host string) string {
	u, err := url.Parse(strings.TrimSpace(address))
	if err != nil || u.Scheme != "https" || u.User != nil {
		return ""
	}
	if h := strings.ToLower(u.Hostname()); h != host && !strings.HasSuffix(h, "."+host) {
		return ""
	}
	return u.String()
}

// add finishes a job, or drops one that can't be used.
func add(out []job.Job, j job.Job, source, address, host string) []job.Job {
	address = link(address, host)
	if address == "" || strings.TrimSpace(j.Title) == "" || j.Posted.IsZero() {
		return out
	}
	j.Links = []job.Link{{Source: source, URL: address}}
	if j.Where == "" {
		j.Where = job.Where(j.Places)
	}
	j.Finish()
	return append(out, j)
}

func himalayas(b []byte) ([]job.Job, error) {
	var in struct {
		Jobs []struct {
			Title, CompanyName, EmploymentType, SalaryPeriod, Description, ApplicationLink string
			Currency                                                                       string
			MinSalary, MaxSalary                                                           float64
			Seniority, LocationRestrictions                                                []string
			TimezoneRestrictions                                                           []float64
			PubDate, ExpiryDate                                                            int64
		}
	}
	if err := json.Unmarshal(b, &in); err != nil {
		return nil, err
	}
	var out []job.Job
	for _, x := range in.Jobs {
		j := job.Job{
			Title: x.Title, Company: x.CompanyName, Remote: true, Type: x.EmploymentType, Level: job.Level(x.Seniority),
			Salary: job.Pay(x.MinSalary, x.MaxSalary, x.Currency, x.SalaryPeriod), Text: job.Text(x.Description), Posted: time.Unix(x.PubDate, 0).UTC(),
		}
		if x.ExpiryDate > 0 {
			j.Until = time.Unix(x.ExpiryDate, 0).UTC()
		}
		// All of them is the same as none.
		if len(x.TimezoneRestrictions) < 24 {
			j.Zones = x.TimezoneRestrictions
		}
		for _, l := range x.LocationRestrictions {
			p := job.Places(l)
			if len(p) == 0 {
				p = []string{job.Line(l, 40)} // a small country: kept by its name
			}
			for _, p := range p {
				if !slices.Contains(j.Places, p) {
					j.Places = append(j.Places, p)
				}
			}
		}
		if n := len(x.LocationRestrictions); n == 0 || n > 180 {
			j.Places = []string{job.World}
		}
		out = add(out, j, "Himalayas", x.ApplicationLink, "himalayas.app")
	}
	return out, nil
}

func day(s string) time.Time {
	for _, layout := range []string{time.RFC3339, "2006-01-02T15:04:05", time.RFC1123Z, time.RFC1123, "2006-01-02 15:04:05"} {
		if t, err := time.Parse(layout, strings.TrimSpace(s)); err == nil {
			return t.UTC()
		}
	}
	return time.Time{}
}

func remotive(b []byte) ([]job.Job, error) {
	var in struct {
		Jobs []struct {
			URL, Title, Salary, Description string
			Company                         string `json:"company_name"`
			Type                            string `json:"job_type"`
			Date                            string `json:"publication_date"`
			Where                           string `json:"candidate_required_location"`
		}
	}
	if err := json.Unmarshal(b, &in); err != nil {
		return nil, err
	}
	var out []job.Job
	for _, x := range in.Jobs {
		out = add(out, job.Job{
			Title: x.Title, Company: x.Company, Remote: true, Type: strings.ReplaceAll(x.Type, "_", " "), Places: job.Places(x.Where),
			Salary: job.ParsePay(x.Salary), Text: job.Text(x.Description), Posted: day(x.Date),
		}, "Remotive", x.URL, "remotive.com")
	}
	return out, nil
}

func jobicy(b []byte) ([]job.Job, error) {
	var in struct {
		Jobs []struct {
			URL, JobTitle, CompanyName, JobGeo, JobLevel, JobDescription, PubDate, ExpiryDate string
			SalaryCurrency, SalaryPeriod                                                      string
			SalaryMin, SalaryMax                                                              float64
			JobType                                                                           []string
		}
	}
	if err := json.Unmarshal(b, &in); err != nil {
		return nil, err
	}
	var out []job.Job
	for _, x := range in.Jobs {
		out = add(out, job.Job{
			Title: x.JobTitle, Company: x.CompanyName, Remote: true, Type: strings.Join(x.JobType, " "), Level: job.Level([]string{x.JobLevel}),
			Places: job.Places(x.JobGeo), Salary: job.Pay(x.SalaryMin, x.SalaryMax, x.SalaryCurrency, x.SalaryPeriod),
			Text: job.Text(x.JobDescription), Posted: day(x.PubDate), Until: day(x.ExpiryDate),
		}, "Jobicy", x.URL, "jobicy.com")
	}
	return out, nil
}

func arbeitnow(b []byte) ([]job.Job, error) {
	var in struct {
		Data []struct {
			Title, Description, URL, Location string
			Company                           string   `json:"company_name"`
			Types                             []string `json:"job_types"`
			Created                           int64    `json:"created_at"`
			Remote                            bool
		}
	}
	if err := json.Unmarshal(b, &in); err != nil {
		return nil, err
	}
	var out []job.Job
	for _, x := range in.Data {
		j := job.Job{
			Title: x.Title, Company: x.Company, Remote: x.Remote, Type: strings.Join(x.Types, " "), Places: job.Places(x.Location),
			Where: job.Line(x.Location, 60), Text: job.Text(x.Description), Posted: time.Unix(x.Created, 0).UTC(),
		}
		if len(j.Places) == 0 {
			j.Places = []string{job.Europe} // a town, on a European site
		}
		out = add(out, j, "Arbeitnow", x.URL, "arbeitnow.com")
	}
	return out, nil
}

func remoteOK(b []byte) ([]job.Job, error) {
	var in []struct {
		Position, Company, Description, Location, URL, Date string
		Min                                                 float64 `json:"salary_min"`
		Max                                                 float64 `json:"salary_max"`
	}
	if err := json.Unmarshal(b, &in); err != nil {
		return nil, err
	}
	var out []job.Job
	for _, x := range in {
		if x.Position == "" {
			continue // the first one is their terms
		}
		out = add(out, job.Job{
			Title: x.Position, Company: x.Company, Remote: true, Places: job.Places(x.Location), Where: job.Line(x.Location, 60),
			Salary: job.Pay(x.Min, x.Max, "USD", "year"), Text: job.Text(x.Description), Posted: day(x.Date),
		}, "Remote OK", x.URL, "remoteok.com")
	}
	return out, nil
}

type rss struct {
	Items []struct {
		Title       string `xml:"title"`
		Link        string `xml:"link"`
		GUID        string `xml:"guid"`
		Date        string `xml:"pubDate"`
		Until       string `xml:"expires_at"`
		Region      string `xml:"region"`
		Country     string `xml:"country"`
		Type        string `xml:"type"`
		Description string `xml:"description"`
	} `xml:"channel>item"`
}

func wwr(b []byte) ([]job.Job, error) {
	var in rss
	if err := xml.Unmarshal(b, &in); err != nil {
		return nil, err
	}
	var out []job.Job
	for _, x := range in.Items {
		company, title, ok := strings.Cut(x.Title, ": ")
		if !ok {
			company, title = "", x.Title
		}
		places := job.Places(x.Country)
		if len(places) == 0 {
			places = job.Places(x.Region)
		}
		out = add(out, job.Job{
			Title: title, Company: company, Remote: true, Type: x.Type, Places: places,
			Text: job.Text(x.Description), Posted: day(x.Date), Until: day(x.Until),
		}, "We Work Remotely", x.GUID, "weworkremotely.com")
	}
	return out, nil
}

// euRemote is the site's list of recent pages: titles and links, no more.
func euRemote(b []byte) ([]job.Job, error) {
	var in rss
	if err := xml.Unmarshal(b, &in); err != nil {
		return nil, err
	}
	var out []job.Job
	for _, x := range in.Items {
		if !strings.Contains(x.Link, "://euremotejobs.com/job/") {
			continue
		}
		places := job.Places(x.Title)
		if len(places) == 0 {
			places = []string{job.Europe}
		}
		out = add(out, job.Job{Title: x.Title, Remote: true, Places: places, Posted: day(x.Date)}, "EU Remote Jobs", x.Link, "euremotejobs.com")
	}
	return out, nil
}

var errStatus = errors.New("the site refused")

func statusError(code int) error { return fmt.Errorf("%w: %d", errStatus, code) }
