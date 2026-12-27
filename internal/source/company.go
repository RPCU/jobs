package source

import (
	"encoding/json"
	"encoding/xml"
	"html"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/RPCU/jobs/internal/job"
)

// companies publish their openings through their recruiting tool, which offers
// them to anyone: greenhouse, lever,
// ashby or teamtailor. These jobs are real, are there as
// long as they are open, and lead straight to the application.
var companies = []struct{ tool, id, name string }{
	// France
	{"ashby", "mistral.ai", "Mistral AI"},
	{"ashby", "hcompany", "H Company"},
	{"ashby", "dust", "Dust"},
	{"ashby", "photoroom", "Photoroom"},
	{"ashby", "nabla", "Nabla"},
	{"ashby", "owkin", "Owkin"},
	{"ashby", "filigran", "Filigran"},
	{"ashby", "escape", "Escape"},
	{"ashby", "doctolib", "Doctolib"},
	{"ashby", "qonto", "Qonto"},
	{"ashby", "alan", "Alan"},
	{"ashby", "pennylane", "Pennylane"},
	{"ashby", "backmarket", "Back Market"},
	{"ashby", "ledger", "Ledger"},
	{"ashby", "alma", "Alma"},
	{"ashby", "akur8", "Akur8"},
	{"ashby", "seyna", "Seyna"},
	{"ashby", "lifen", "Lifen"},
	{"ashby", "voodoo", "Voodoo"},
	{"ashby", "morpho", "Morpho"},
	{"lever", "scaleway", "Scaleway"},
	{"lever", "alice-bob", "Alice & Bob"},
	{"lever", "sonarsource", "Sonar"},
	{"lever", "theodo", "Theodo"},
	{"lever", "sfeir", "SFEIR"},
	{"lever", "ekimetrics", "Ekimetrics"},
	{"lever", "verkor", "Verkor"},
	{"lever", "agicap", "Agicap"},
	{"lever", "brevo", "Brevo"},
	{"lever", "pigment", "Pigment"},
	{"lever", "contentsquare", "Contentsquare"},
	{"lever", "blablacar", "BlaBlaCar"},
	{"lever", "malt", "Malt"},
	{"lever", "swile", "Swile"},
	{"lever", "veepee", "Veepee"},
	{"lever", "vestiairecollective", "Vestiaire Collective"},
	{"lever", "kpler", "Kpler"},
	{"lever", "winamax", "Winamax"},
	{"lever", "younited", "Younited"},
	{"greenhouse", "dataiku", "Dataiku"},
	{"greenhouse", "algolia", "Algolia"},
	{"greenhouse", "mirakl", "Mirakl"},
	{"greenhouse", "platformsh", "Upsun"},
	{"greenhouse", "shifttechnology", "Shift Technology"},
	{"greenhouse", "artefact", "Artefact"},
	{"greenhouse", "ivalua", "Ivalua"},
	{"teamtailor", "gitguardian", "GitGuardian"},
	{"teamtailor", "stormshield", "Stormshield"},
	{"teamtailor", "harfanglab", "HarfangLab"},
	{"teamtailor", "pasqal", "Pasqal"},
	{"teamtailor", "exotrail", "Exotrail"},
	{"teamtailor", "aqemia", "Aqemia"},
	{"teamtailor", "deezer", "Deezer"},
	{"teamtailor", "shine", "Shine"},
	{"teamtailor", "payfit", "PayFit"},
	{"teamtailor", "yousign", "Yousign"},
	{"teamtailor", "ornikar", "Ornikar"},
	{"teamtailor", "indy", "Indy"},
	{"teamtailor", "wakam", "Wakam"},
	{"teamtailor", "gameloft", "Gameloft"},
	{"teamtailor", "ankama", "Ankama"},
	// Infrastructure, cloud and observability
	{"greenhouse", "grafanalabs", "Grafana Labs"},
	{"greenhouse", "canonical", "Canonical"},
	{"greenhouse", "gitlab", "GitLab"},
	{"greenhouse", "cloudflare", "Cloudflare"},
	{"greenhouse", "datadog", "Datadog"},
	{"greenhouse", "elastic", "Elastic"},
	{"greenhouse", "mongodb", "MongoDB"},
	{"greenhouse", "chainguard", "Chainguard"},
	{"greenhouse", "tailscale", "Tailscale"},
	{"greenhouse", "fastly", "Fastly"},
	{"greenhouse", "digitalocean98", "DigitalOcean"},
	{"greenhouse", "nebius", "Nebius"},
	{"greenhouse", "coreweave", "CoreWeave"},
	{"greenhouse", "pagerduty", "PagerDuty"},
	{"greenhouse", "newrelic", "New Relic"},
	{"greenhouse", "sumologic", "Sumo Logic"},
	{"greenhouse", "circleci", "CircleCI"},
	{"greenhouse", "tigera", "Tigera"},
	{"greenhouse", "cockroachlabs", "Cockroach Labs"},
	{"greenhouse", "planetscale", "PlanetScale"},
	{"greenhouse", "upbound", "Upbound"},
	{"greenhouse", "pulumicorporation", "Pulumi"},
	{"greenhouse", "vercel", "Vercel"},
	{"greenhouse", "databricks", "Databricks"},
	{"lever", "sysdig", "Sysdig"},
	{"ashby", "docker", "Docker"},
	{"ashby", "temporal", "Temporal"},
	{"ashby", "supabase", "Supabase"},
	{"ashby", "render", "Render"},
	{"ashby", "railway", "Railway"},
	{"ashby", "clickhouse", "ClickHouse"},
	{"ashby", "snowflake", "Snowflake"},
	{"ashby", "sentry", "Sentry"},
	{"ashby", "posthog", "PostHog"},
	{"ashby", "signoz", "SigNoz"},
	{"ashby", "incident", "incident.io"},
	{"ashby", "infisical", "Infisical"},
	{"ashby", "neon", "Neon"},
	{"ashby", "zilliz", "Zilliz"},
	{"ashby", "fluidstack", "Fluidstack"},
	{"ashby", "crusoe", "Crusoe"},
	{"ashby", "lambda", "Lambda"},
	{"ashby", "blacksmith", "Blacksmith"},
	{"ashby", "namespace", "Namespace"},
	{"ashby", "inngest", "Inngest"},
	{"ashby", "restate", "Restate"},
	{"ashby", "workos", "WorkOS"},
	{"ashby", "resend", "Resend"},
	// Open source, privacy and security
	{"greenhouse", "yubico", "Yubico"},
	{"greenhouse", "huntress", "Huntress"},
	{"greenhouse", "okta", "Okta"},
	{"greenhouse", "brave", "Brave"},
	{"ashby", "semgrep", "Semgrep"},
	{"ashby", "socket", "Socket"},
	{"ashby", "vanta", "Vanta"},
	{"greenhouse", "mozilla", "Mozilla"},
	{"greenhouse", "wikimedia", "Wikimedia"},
	{"greenhouse", "proton", "Proton"},
	{"greenhouse", "bitwarden", "Bitwarden"},
	{"ashby", "1password", "1Password"},
	// Software and AI
	{"greenhouse", "stripe", "Stripe"},
	{"greenhouse", "anthropic", "Anthropic"},
	{"greenhouse", "figma", "Figma"},
	{"greenhouse", "airbnb", "Airbnb"},
	{"greenhouse", "reddit", "Reddit"},
	{"greenhouse", "discord", "Discord"},
	{"greenhouse", "twitch", "Twitch"},
	{"greenhouse", "dropbox", "Dropbox"},
	{"greenhouse", "intercom", "Intercom"},
	{"greenhouse", "graphcore", "Graphcore"},
	{"ashby", "openai", "OpenAI"},
	{"ashby", "cohere", "Cohere"},
	{"ashby", "perplexity", "Perplexity"},
	{"ashby", "elevenlabs", "ElevenLabs"},
	{"ashby", "deepl", "DeepL"},
	{"ashby", "black-forest-labs", "Black Forest Labs"},
	{"ashby", "parloa", "Parloa"},
	{"ashby", "synthesia", "Synthesia"},
	{"ashby", "n8n", "n8n"},
	{"ashby", "lovable", "Lovable"},
	{"ashby", "modal", "Modal"},
	{"ashby", "linear", "Linear"},
	{"ashby", "notion", "Notion"},
	{"ashby", "airbyte", "Airbyte"},
	{"ashby", "sanity", "Sanity"},
	{"ashby", "oyster", "Oyster"},
	{"ashby", "replit", "Replit"},
	{"ashby", "warp", "Warp"},
	// Science, space, games and sport
	{"greenhouse", "isomorphiclabs", "Isomorphic Labs"},
	{"greenhouse", "isaraerospace", "Isar Aerospace"},
	{"greenhouse", "planetlabs", "Planet Labs"},
	{"greenhouse", "riotgames", "Riot Games"},
	{"greenhouse", "epicgames", "Epic Games"},
	{"greenhouse", "roblox", "Roblox"},
	{"greenhouse", "duolingo", "Duolingo"},
	{"greenhouse", "khanacademy", "Khan Academy"},
	{"greenhouse", "oura", "Oura"},
	{"ashby", "1x", "1X Technologies"},
	{"ashby", "strava", "Strava"},
	// Europe
	{"greenhouse", "wolt", "Wolt"},
	{"greenhouse", "commercetools", "commercetools"},
	{"greenhouse", "trivago", "trivago"},
	{"lever", "octoenergy", "Octopus Energy"},
	{"lever", "metabase", "Metabase"},
	{"greenhouse", "adyen", "Adyen"},
	{"greenhouse", "celonis", "Celonis"},
	{"greenhouse", "sumup", "SumUp"},
	{"greenhouse", "n26", "N26"},
	{"greenhouse", "traderepublicbank", "Trade Republic"},
	{"greenhouse", "monzo", "Monzo"},
	{"greenhouse", "wise", "Wise"},
	{"greenhouse", "gocardless", "GoCardless"},
	{"greenhouse", "hellofresh", "HelloFresh"},
	{"greenhouse", "deliveroo", "Deliveroo"},
	{"greenhouse", "contentful", "Contentful"},
	{"greenhouse", "typeform", "Typeform"},
	{"greenhouse", "cabify", "Cabify"},
	{"greenhouse", "wallapop", "Wallapop"},
	{"ashby", "mollie", "Mollie"},
	// Japan
	{"greenhouse", "paypay", "PayPay"},
	{"lever", "woven-by-toyota", "Woven by Toyota"},
}

// Companies is how many there are, for the page.
func Companies() int { return len(companies) }

const (
	everyCompany = 6 * time.Hour
	// A job stays this long after it was last on its company's list.
	open = 60 * time.Hour
)

func companyFeeds() []feed {
	var out []feed
	for _, c := range companies {
		f := feed{source: c.name + " careers", every: everyCompany}
		switch c.tool {
		case "greenhouse":
			f.url = "https://boards-api.greenhouse.io/v1/boards/" + c.id + "/jobs?content=true&pay_transparency=true"
			f.parse = func(b []byte) ([]job.Job, error) { return greenhouse(b, c.name) }
		case "lever":
			f.url = "https://api.lever.co/v0/postings/" + c.id + "?mode=json"
			f.parse = func(b []byte) ([]job.Job, error) { return lever(b, c.name) }
		case "ashby":
			f.url = "https://api.ashbyhq.com/posting-api/job-board/" + c.id + "?includeCompensation=true"
			f.parse = func(b []byte) ([]job.Job, error) { return ashby(b, c.name) }
		case "teamtailor":
			f.url = "https://" + c.id + ".teamtailor.com/jobs.rss"
			f.parse = func(b []byte) ([]job.Job, error) { return teamtailor(b, c.name) }
		}
		out = append(out, f)
	}
	return out
}

// direct finishes a job of a company's own list. Its page may be on any site:
// the company says where. Only jobs in IT are kept.
func direct(out []job.Job, j job.Job, name, address, location string) []job.Job {
	u, err := url.Parse(address)
	if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil || j.Posted.IsZero() || !job.IT(j.Title) || strings.HasPrefix(j.Title, "DEMO") {
		return out
	}
	location = job.Line(location, 80)
	for _, p := range job.Places(location) {
		if !slices.Contains(j.Places, p) {
			j.Places = append(j.Places, p)
		}
	}
	// A town that isn't known is still a place, unlike just "Remote".
	if t := job.Norm(location); len(j.Places) == 0 && t != " " && t != " remote " && t != " n a " {
		j.Places = []string{location}
	}
	j.Where = location
	if len(j.Places) == 0 {
		j.Where = job.Where(nil)
	}
	j.Company, j.Direct, j.Until = name, true, time.Now().Add(open)
	j.Links = []job.Link{{Source: name + " careers", URL: u.String()}}
	j.Finish()
	return append(out, j)
}

// remote is only true for what says so: anything else is an office job.
func remote(texts ...string) bool {
	t := job.Norm(strings.Join(texts, " "))
	for _, no := range []string{"no remote", "not remote", "non remote", "remote friendly", "partly remote", "partially remote", "remote sensing"} {
		t = strings.ReplaceAll(t, job.Norm(no), " ")
	}
	return job.Has(t, "remote") || job.Has(t, "home based") || job.Has(t, "distributed") || job.Has(t, "anywhere")
}

func greenhouse(b []byte, name string) ([]job.Job, error) {
	var in struct {
		Jobs []struct {
			Title, Content string
			URL            string `json:"absolute_url"`
			Posted         string `json:"first_published"`
			Updated        string `json:"updated_at"`
			Location       struct{ Name string }
			Pay            []struct {
				Min      float64 `json:"min_cents"`
				Max      float64 `json:"max_cents"`
				Currency string  `json:"currency_type"`
			} `json:"pay_input_ranges"`
		}
	}
	if err := json.Unmarshal(b, &in); err != nil {
		return nil, err
	}
	var out []job.Job
	for _, x := range in.Jobs {
		j := job.Job{Title: x.Title, Posted: day(x.Posted), Remote: remote(x.Location.Name, x.Title)}
		if j.Posted.IsZero() {
			j.Posted = day(x.Updated)
		}
		if len(x.Pay) > 0 {
			j.Salary = job.Pay(x.Pay[0].Min/100, x.Pay[0].Max/100, x.Pay[0].Currency, "year")
		}
		if job.IT(x.Title) {
			j.Text = job.Text(html.UnescapeString(x.Content))
		}
		out = direct(out, j, name, x.URL, x.Location.Name)
	}
	return out, nil
}

func lever(b []byte, name string) ([]job.Job, error) {
	var in []struct {
		Text, DescriptionPlain, WorkplaceType, HostedURL, Country string
		CreatedAt                                                 int64
		Categories                                                struct {
			Commitment, Location string
			AllLocations         []string
		}
		Lists  []struct{ Text, Content string }
		Salary struct {
			Min, Max           float64
			Currency, Interval string
		} `json:"salaryRange"`
	}
	if err := json.Unmarshal(b, &in); err != nil {
		return nil, err
	}
	var out []job.Job
	for _, x := range in {
		where := x.Categories.Location
		if len(x.Categories.AllLocations) > 1 {
			where = strings.Join(x.Categories.AllLocations, ", ")
		}
		j := job.Job{
			Title:  x.Text,
			Type:   x.Categories.Commitment,
			Posted: time.UnixMilli(x.CreatedAt).UTC(),
			Remote: x.WorkplaceType == "remote" || remote(where, x.Text),
			Salary: job.Pay(x.Salary.Min, x.Salary.Max, x.Salary.Currency, strings.TrimPrefix(x.Salary.Interval, "per-")),
		}
		if c := job.Named(x.Country); c != "" {
			j.Places = []string{c}
		}
		parts := []string{x.DescriptionPlain}
		for _, l := range x.Lists {
			parts = append(parts, l.Text, job.Text(l.Content))
		}
		j.Text = job.Text(html.EscapeString(strings.Join(parts, "\n")))
		out = direct(out, j, name, x.HostedURL, where)
	}
	return out, nil
}

func ashby(b []byte, name string) ([]job.Job, error) {
	var in struct {
		Jobs []struct {
			Title, Location, EmploymentType, PublishedAt, JobURL, DescriptionPlain, WorkplaceType string
			IsRemote                                                                              bool
			IsListed                                                                              *bool
			SecondaryLocations                                                                    []struct{ Location string }
			Address                                                                               struct {
				PostalAddress struct{ AddressCountry string }
			}
			Compensation struct {
				Summary string `json:"scrapeableCompensationSalarySummary"`
			}
		}
	}
	if err := json.Unmarshal(b, &in); err != nil {
		return nil, err
	}
	var out []job.Job
	for _, x := range in.Jobs {
		if x.IsListed != nil && !*x.IsListed {
			continue
		}
		where := []string{x.Location}
		for _, l := range x.SecondaryLocations {
			where = append(where, l.Location)
		}
		all := strings.Join(where, ", ")
		j := job.Job{
			Title: x.Title, Posted: day(x.PublishedAt), Places: job.Places(x.Address.PostalAddress.AddressCountry),
			Type: strings.NewReplacer("FullTime", "full time", "PartTime", "part time").Replace(x.EmploymentType),
			// Some are marked remote and hybrid at once.
			Remote: x.WorkplaceType == "Remote" || (x.IsRemote && x.WorkplaceType == "") || remote(all, x.Title),
			Salary: job.ParsePay(x.Compensation.Summary), Text: job.Text(html.EscapeString(x.DescriptionPlain)),
		}
		out = direct(out, j, name, x.JobURL, all)
	}
	return out, nil
}

func teamtailor(b []byte, name string) ([]job.Job, error) {
	var in struct {
		Items []struct {
			Title       string `xml:"title"`
			Link        string `xml:"link"`
			Date        string `xml:"pubDate"`
			Description string `xml:"description"`
			Remote      string `xml:"remoteStatus"`
			Places      []struct {
				Name    string `xml:"name"`
				City    string `xml:"city"`
				Country string `xml:"country"`
			} `xml:"locations>location"`
		} `xml:"channel>item"`
	}
	if err := xml.Unmarshal(b, &in); err != nil {
		return nil, err
	}
	var out []job.Job
	for _, x := range in.Items {
		var where []string
		for _, p := range x.Places {
			town := p.City
			if town == "" {
				town = p.Name
			}
			if p.Country != "" && p.Country != town {
				town = strings.Trim(town+", "+p.Country, ", ")
			}
			where = append(where, town)
		}
		out = direct(out, job.Job{
			Title: x.Title, Posted: day(x.Date), Remote: x.Remote == "fully", Text: job.Text(x.Description),
		}, name, x.Link, strings.Join(where, " · "))
	}
	return out, nil
}
