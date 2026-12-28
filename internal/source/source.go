// Package source reads the job sites that offer their jobs to programs. Pages
// made for people aren't read, nor sites that ask robots to stay away.
package source

import (
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"html"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/RPCU/jobs/internal/job"
)

// feed is one address to read now and then.
type feed struct {
	source, url string
	every       time.Duration
	parse       func([]byte) ([]job.Job, error)
	// follow, if set, finds in the answer the address that has the jobs.
	follow func([]byte) string
	// pages, if set, finds the addresses that have one job each, for parse.
	pages func([]byte) []string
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
	{"Working Nomads", "https://www.workingnomads.com"},
	{"SwissDevJobs", "https://swissdevjobs.ch"},
	{"TokyoDev", "https://www.tokyodev.com"},
	{"Hacker News", "https://news.ycombinator.com/submitted?id=whoishiring"},
}

var fixed = []feed{
	{source: "EU Remote Jobs", url: "https://euremotejobs.com/sitemap.rss", every: 2 * time.Hour, parse: euRemote},
	{source: "We Work Remotely", url: "https://weworkremotely.com/categories/remote-devops-sysadmin-jobs.rss", every: 3 * time.Hour, parse: wwr},
	{source: "We Work Remotely", url: "https://weworkremotely.com/categories/remote-back-end-programming-jobs.rss", every: 6 * time.Hour, parse: wwr},
	{source: "Remote OK", url: "https://remoteok.com/api", every: 4 * time.Hour, parse: remoteOK},
	{source: "Remote OK", url: "https://remoteok.com/api?tags=devops", every: 4 * time.Hour, parse: remoteOK},
	{source: "Jobicy", url: "https://jobicy.com/api/jobs?count=50&tag=devops", every: 4 * time.Hour, parse: jobicy},
	{source: "Jobicy", url: "https://jobicy.com/api/jobs?count=50&tag=kubernetes", every: 6 * time.Hour, parse: jobicy},
	{source: "Arbeitnow", url: "https://www.arbeitnow.com/api/job-board-api", every: 2 * time.Hour, parse: arbeitnow},
	{source: "Arbeitnow", url: "https://www.arbeitnow.com/api/job-board-api?page=2", every: 6 * time.Hour, parse: arbeitnow},
	// They ask for four times a day at most.
	{source: "Remotive", url: "https://remotive.com/api/remote-jobs", every: 8 * time.Hour, parse: remotive},
	{source: "Working Nomads", url: "https://www.workingnomads.com/api/exposed_jobs/", every: 6 * time.Hour, parse: workingNomads},
	{source: "SwissDevJobs", url: "https://swissdevjobs.ch/job_feed.xml", every: 6 * time.Hour, parse: swissDev},
	hackerNewsFeed,
}

const maxSearches = 120

// feeds are what has to be read for these filters: the general job sites only if
// one asks for them, with a search on Himalayas for each of its titles.
func feeds(filters []job.Filter) []feed {
	var each [][]string
	longest := 0
	general := false
	for _, f := range filters {
		if !f.General {
			continue
		}
		general = true
		var list []string
		for _, t := range f.Titles {
			for _, w := range where(f.Places) {
				list = append(list, "https://himalayas.app/jobs/api/search?sort=recent&q="+url.QueryEscape(t)+w)
			}
		}
		each = append(each, list)
		longest = max(longest, len(list))
	}
	out := append(companyFeeds(), tokyoDevFeeds()...)
	for _, f := range fixed {
		if general || !slices.Contains(job.General, f.source) {
			out = append(out, f)
		}
	}
	// In turns: one long filter doesn't take the others' place.
	seen := map[string]bool{}
	for i := range longest {
		for _, list := range each {
			if i < len(list) && !seen[list[i]] && len(seen) < maxSearches {
				seen[list[i]] = true
				out = append(out, feed{source: "Himalayas", url: list[i], every: 8 * time.Hour, parse: himalayas})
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
	if address == "" || strings.TrimSpace(j.Title) == "" || j.Posted.IsZero() || j.Consulting() {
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
	for _, layout := range []string{time.RFC3339, "2006-01-02T15:04:05", time.RFC1123Z, time.RFC1123, "2006-01-02 15:04:05", "02.01.2006", time.DateOnly} {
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
			j.Places = []string{"Germany"} // a small town, or "Homeoffice": nearly all of theirs are there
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

func workingNomads(b []byte) ([]job.Job, error) {
	var in []struct {
		URL, Title, Description, Location string
		Company                           string `json:"company_name"`
		Date                              string `json:"pub_date"`
	}
	if err := json.Unmarshal(b, &in); err != nil {
		return nil, err
	}
	var out []job.Job
	for _, x := range in {
		out = add(out, job.Job{
			Title: x.Title, Company: x.Company, Remote: true, Places: job.Places(x.Location), Text: job.Text(x.Description), Posted: day(x.Date),
		}, "Working Nomads", x.URL, "workingnomads.com")
	}
	return out, nil
}

func swissDev(b []byte) ([]job.Job, error) {
	var in struct {
		Jobs []struct {
			Title       string `xml:"title"`
			URL         string `xml:"url"`
			City        string `xml:"city"`
			Company     string `xml:"company"`
			Salary      string `xml:"salary"`
			Description string `xml:"description"`
			Type        string `xml:"jobtype"`
			Date        string `xml:"pubdate"`
		} `xml:"job"`
	}
	if err := xml.Unmarshal(b, &in); err != nil {
		return nil, err
	}
	var out []job.Job
	for _, x := range in.Jobs {
		where := "Switzerland"
		if x.City != "" {
			where = x.City + ", " + where
		}
		out = add(out, job.Job{
			Title: x.Title, Company: x.Company, Remote: remote(x.Title, x.City), Type: x.Type, Places: []string{"Switzerland"}, Where: where,
			Salary: job.ParsePay(strings.ReplaceAll(x.Salary, "'", "")), Text: job.Text(x.Description), Posted: day(x.Date),
		}, "SwissDevJobs", x.URL, "swissdevjobs.ch")
	}
	return out, nil
}

// The month's thread first, then what was written in it.
var hackerNewsFeed = feed{
	source: "Hacker News", url: "https://hn.algolia.com/api/v1/search_by_date?tags=story,author_whoishiring&hitsPerPage=6", every: 6 * time.Hour,
	parse: hackerNews, follow: func(b []byte) string {
		var in struct {
			Hits []struct {
				ID    string `json:"objectID"`
				Title string `json:"title"`
			}
		}
		if json.Unmarshal(b, &in) != nil {
			return ""
		}
		for _, x := range in.Hits {
			if strings.HasPrefix(x.Title, "Ask HN: Who is hiring?") {
				return "https://hn.algolia.com/api/v1/search_by_date?hitsPerPage=1000&tags=comment,story_" + url.PathEscape(x.ID)
			}
		}
		return ""
	},
}

// hackerNews reads the month's "Who is hiring?", where the companies' own people
// write "Company | Job | Place | REMOTE" and then a text.
func hackerNews(b []byte) ([]job.Job, error) {
	var in struct {
		Hits []struct {
			ID      string `json:"objectID"`
			Text    string `json:"comment_text"`
			Thread  string `json:"story_title"`
			Story   int64  `json:"story_id"`
			Parent  int64  `json:"parent_id"`
			Created int64  `json:"created_at_i"`
		}
	}
	if err := json.Unmarshal(b, &in); err != nil {
		return nil, err
	}
	var out []job.Job
	for _, x := range in.Hits {
		if x.Story != x.Parent || !strings.HasPrefix(x.Thread, "Ask HN: Who is hiring?") {
			continue
		}
		text := job.Text(strings.ReplaceAll(x.Text, "<p>", "\n"))
		first, _, _ := strings.Cut(text, "\n")
		parts := strings.Split(first, "|")
		title := slices.IndexFunc(parts, job.IT)
		if len(parts) < 3 || title < 1 {
			continue // written another way: the job can't be told
		}
		var rest []string
		pay := job.Salary{}
		for i, p := range parts[1:] {
			if i+1 == title || strings.Contains(p, "http") {
				continue
			}
			if s := job.ParsePay(p); s.Max > 0 {
				pay = s
			} else {
				rest = append(rest, p)
			}
		}
		about := strings.Join(rest, " | ")
		if strings.Contains(about, "[") {
			continue // a template that nobody filled in
		}
		j := job.Job{
			Title: parts[title], Company: parts[0], Remote: remote(about), Places: job.Places(about), Type: about, Salary: pay,
			Text: text, Posted: time.Unix(x.Created, 0).UTC(),
		}
		if len(j.Places) == 0 && len(rest) > 0 {
			j.Where = job.Line(about, 60)
			if !j.Remote {
				j.Places = []string{j.Where} // a town that isn't known
			}
		}
		out = add(out, j, "Hacker News", "https://news.ycombinator.com/item?id="+x.ID, "ycombinator.com")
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

// errGone is a page that isn't there anymore.
var errGone = fmt.Errorf("%w: 404", errStatus)

func statusError(code int) error {
	if code == http.StatusNotFound {
		return errGone
	}
	return fmt.Errorf("%w: %d", errStatus, code)
}

// tokyoDevCompanies are those on TokyoDev that were looked at as the others in
// companies were, as in its addresses. It has more, some known for long hours.
var tokyoDevCompanies = []string{"moneyforward", "hennge", "mercari", "autify", "octopus-energy", "kraken", "two-sigma"}

var (
	yen          = regexp.MustCompile(`¥([\d.]+)M(?: ~ ¥([\d.]+)M)?`)
	tokyoDevLink = regexp.MustCompile(`<a [^>]*href="(/companies/[a-z0-9-]+/jobs/[\w-]+)"[^>]*>([^<]+)</a>`)
	tokyoDevSays = regexp.MustCompile(`<meta name="description" content="([^"]*)"`)
	canonical    = regexp.MustCompile(`<link rel="canonical" href="([^"]+)"`)
	linkedData   = regexp.MustCompile(`(?s)<script[^>]*application/ld\+json[^>]*>(.*?)</script>`)
)

// tokyoDevFeeds are the companies' pages: its feed only has the newest jobs of
// all companies, and most open ones are older.
func tokyoDevFeeds() []feed {
	var out []feed
	for _, c := range tokyoDevCompanies {
		out = append(out, feed{
			source: "TokyoDev", url: "https://www.tokyodev.com/companies/" + c, every: 12 * time.Hour, pages: tokyoDevPages, parse: tokyoDev,
		})
	}
	return out
}

// tokyoDevPages are the jobs in IT on a company's page.
func tokyoDevPages(b []byte) []string {
	var out []string
	for _, m := range tokyoDevLink.FindAllSubmatch(b, -1) {
		if u := "https://www.tokyodev.com" + string(m[1]); job.IT(html.UnescapeString(string(m[2]))) && !slices.Contains(out, u) {
			out = append(out, u)
		}
	}
	return out
}

// tokyoDev reads the page of a job in Japan for people who come from abroad. It
// says how much Japanese it needs, and if one can apply from another country.
func tokyoDev(b []byte) ([]job.Job, error) {
	var in struct {
		Type        string `json:"@type"`
		Title       string `json:"title"`
		Description string `json:"description"`
		Posted      string `json:"datePosted"`
		Company     struct {
			Name string `json:"name"`
		} `json:"hiringOrganization"`
	}
	for _, m := range linkedData.FindAllSubmatch(b, -1) {
		if json.Unmarshal(m[1], &in) == nil && in.Type == "JobPosting" {
			break
		}
	}
	m, address := tokyoDevSays.FindSubmatch(b), canonical.FindSubmatch(b)
	if in.Type != "JobPosting" || m == nil || address == nil {
		return nil, errors.New("the page doesn't describe a job")
	}
	// What comes after the title, which may have these words too.
	_, says, _ := strings.Cut(html.UnescapeString(string(m[1])), in.Title+". ")
	j := job.Job{
		Title: in.Title, Company: in.Company.Name, Places: []string{job.Japan}, Where: job.Japan, Posted: day(in.Posted), Text: job.Text(in.Description),
		Remote: strings.Contains(says, "Fully remote"),
		// Open as long as it is on the company's page, as on its own.
		Direct: true, Until: time.Now().Add(open),
	}
	switch {
	case strings.Contains(says, "No Japanese required"):
		j.Japanese = job.NoJapanese
	case strings.Contains(says, "Basic required"), strings.Contains(says, "Conversational required"):
		j.Japanese = job.SomeJapanese
	case strings.Contains(says, "Business required"), strings.Contains(says, "Fluent required"):
		j.Japanese = job.GoodJapanese
	}
	switch {
	case strings.Contains(says, "Apply from abroad"):
		j.Abroad = job.Helps
	case strings.Contains(says, "Residency in Japan required"):
		j.Abroad = job.Refuse
	}
	if m := yen.FindStringSubmatch(says); m != nil {
		low, _ := strconv.ParseFloat(m[1], 64)
		high, _ := strconv.ParseFloat(m[2], 64)
		j.Salary = job.Pay(low*1e6, high*1e6, "JPY", "year")
	}
	return add(nil, j, "TokyoDev", html.UnescapeString(string(address[1])), "tokyodev.com"), nil
}
