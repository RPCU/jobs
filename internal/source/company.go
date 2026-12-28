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

// Chosen in December 2026 for modern technology, interesting work and how people
// are treated. Left out: consultancies, weapons, gambling, companies reported for
// extreme hours or a bad hiring process, and those rated under 3.7 of 5 by their
// employees, or under 3.5 for the balance with life (jobsbyculture.com), unless
// they have 4.5 overall. Look a company up before adding it.
//
// companies publish their openings through their recruiting tool, which offers
// them to anyone: greenhouse, lever,
// ashby, teamtailor or workable. These jobs are real, are there as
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
	{"lever", "scaleway", "Scaleway"},
	{"lever", "alice-bob", "Alice & Bob"},
	{"lever", "sonarsource", "Sonar"},
	{"lever", "agicap", "Agicap"},
	{"lever", "brevo", "Brevo"},
	{"lever", "pigment", "Pigment"},
	{"lever", "contentsquare", "Contentsquare"},
	{"lever", "blablacar", "BlaBlaCar"},
	{"lever", "malt", "Malt"},
	{"lever", "swile", "Swile"},
	{"lever", "kpler", "Kpler"},
	{"greenhouse", "dataiku", "Dataiku"},
	{"greenhouse", "algolia", "Algolia"},
	{"greenhouse", "mirakl", "Mirakl"},
	{"greenhouse", "platformsh", "Upsun"},
	{"greenhouse", "shifttechnology", "Shift Technology"},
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
	// French startups
	{"ashby", "ami", "AMI Labs"},
	{"ashby", "whitecircle", "White Circle"},
	{"ashby", "poolside", "Poolside"},
	{"lever", "doctrine", "Doctrine"},
	{"ashby", "genesis", "Genesis AI"},
	{"ashby", "linkup", "Linkup"},
	{"ashby", "vsora", "VSORA"},
	{"ashby", "pelico", "Pelico"},
	{"ashby", "dotfile", "Dotfile"},
	{"ashby", "finary", "Finary"},
	{"ashby", "formance", "Formance"},
	{"ashby", "inato", "Inato"},
	{"ashby", "the-exploration-company", "The Exploration Company"},
	{"lever", "loftorbital", "Loft Orbital"},
	{"lever", "raidium", "Raidium"},
	{"teamtailor", "prophesee", "Prophesee"},
	{"teamtailor", "sipearl", "SiPearl"},
	{"teamtailor", "renaissancefusion", "Renaissance Fusion"},
	{"teamtailor", "sweep", "Sweep"},
	{"teamtailor", "stoik", "Stoïk"},
	{"teamtailor", "hublo", "Hublo"},
	{"teamtailor", "akeneo", "Akeneo"},
	// Infrastructure, cloud and observability
	{"greenhouse", "grafanalabs", "Grafana Labs"},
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
	{"greenhouse", "pagerduty", "PagerDuty"},
	{"greenhouse", "newrelic", "New Relic"},
	{"greenhouse", "circleci", "CircleCI"},
	{"greenhouse", "tigera", "Tigera"},
	{"greenhouse", "cockroachlabs", "Cockroach Labs"},
	{"greenhouse", "planetscale", "PlanetScale"},
	{"greenhouse", "upbound", "Upbound"},
	{"greenhouse", "pulumicorporation", "Pulumi"},
	{"greenhouse", "databricks", "Databricks"},
	{"lever", "sysdig", "Sysdig"},
	{"ashby", "docker", "Docker"},
	{"ashby", "temporal", "Temporal"},
	{"ashby", "supabase", "Supabase"},
	{"ashby", "render", "Render"},
	{"ashby", "railway", "Railway"},
	{"ashby", "sentry", "Sentry"},
	{"ashby", "posthog", "PostHog"},
	{"ashby", "signoz", "SigNoz"},
	{"ashby", "incident", "incident.io"},
	{"ashby", "infisical", "Infisical"},
	{"ashby", "neon", "Neon"},
	{"ashby", "zilliz", "Zilliz"},
	{"ashby", "fluidstack", "Fluidstack"},
	{"ashby", "crusoe", "Crusoe"},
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
	{"greenhouse", "mozilla", "Mozilla"},
	{"greenhouse", "wikimedia", "Wikimedia"},
	{"greenhouse", "proton", "Proton"},
	{"greenhouse", "bitwarden", "Bitwarden"},
	{"ashby", "1password", "1Password"},
	// Software and AI
	{"ashby", "plaid", "Plaid"},
	{"ashby", "buffer", "Buffer"},
	{"ashby", "zapier", "Zapier"},
	{"greenhouse", "mercury", "Mercury"},
	{"greenhouse", "asana", "Asana"},
	{"greenhouse", "airtable", "Airtable"},
	{"greenhouse", "twilio", "Twilio"},
	{"greenhouse", "hubspotjobs", "HubSpot"},
	{"greenhouse", "stripe", "Stripe"},
	{"greenhouse", "anthropic", "Anthropic"},
	{"greenhouse", "airbnb", "Airbnb"},
	{"greenhouse", "reddit", "Reddit"},
	{"greenhouse", "discord", "Discord"},
	{"greenhouse", "twitch", "Twitch"},
	{"greenhouse", "dropbox", "Dropbox"},
	{"greenhouse", "intercom", "Intercom"},
	{"greenhouse", "graphcore", "Graphcore"},
	{"ashby", "openai", "OpenAI"},
	{"ashby", "elevenlabs", "ElevenLabs"},
	{"ashby", "black-forest-labs", "Black Forest Labs"},
	{"ashby", "parloa", "Parloa"},
	{"ashby", "synthesia", "Synthesia"},
	{"ashby", "n8n", "n8n"},
	{"ashby", "linear", "Linear"},
	{"ashby", "notion", "Notion"},
	{"ashby", "airbyte", "Airbyte"},
	{"ashby", "sanity", "Sanity"},
	{"ashby", "replit", "Replit"},
	// Science, space, games and sport
	{"greenhouse", "isomorphiclabs", "Isomorphic Labs"},
	{"greenhouse", "isaraerospace", "Isar Aerospace"},
	{"greenhouse", "planetlabs", "Planet Labs"},
	{"greenhouse", "riotgames", "Riot Games"},
	{"greenhouse", "duolingo", "Duolingo"},
	{"greenhouse", "khanacademy", "Khan Academy"},
	{"greenhouse", "oura", "Oura"},
	{"ashby", "1x", "1X Technologies"},
	{"ashby", "strava", "Strava"},
	// Europe
	{"greenhouse", "wolt", "Wolt"},
	{"greenhouse", "commercetools", "commercetools"},
	{"lever", "octoenergy", "Octopus Energy"},
	{"lever", "metabase", "Metabase"},
	{"greenhouse", "adyen", "Adyen"},
	{"greenhouse", "monzo", "Monzo"},
	{"greenhouse", "wise", "Wise"},
	{"greenhouse", "gocardless", "GoCardless"},
	{"ashby", "mollie", "Mollie"},
	// Startups elsewhere: tools for developers and data
	{"ashby", "netbird", "NetBird"},
	{"ashby", "pinecone", "Pinecone"},
	{"ashby", "clerk", "Clerk"},
	{"greenhouse", "buildkite", "Buildkite"},
	{"greenhouse", "tines", "Tines"},
	{"greenhouse", "sourcegraph91", "Sourcegraph"},
	{"greenhouse", "datacamp", "DataCamp"},
	{"ashby", "goteleport", "Teleport"},
	{"ashby", "coder", "Coder"},
	{"ashby", "dash0", "Dash0"},
	{"ashby", "kong", "Kong"},
	{"ashby", "plane", "Plane"},
	{"ashby", "convex-dev", "Convex"},
	{"ashby", "turbopuffer", "turbopuffer"},
	{"ashby", "lancedb", "LanceDB"},
	{"ashby", "motherduck", "MotherDuck"},
	{"ashby", "materialize", "Materialize"},
	{"ashby", "tigerdata", "Tiger Data"},
	{"ashby", "astronomer", "Astronomer"},
	{"ashby", "prefect", "Prefect"},
	{"ashby", "ghost", "Ghost"},
	{"ashby", "attio", "Attio"},
	{"greenhouse", "honeycomb", "Honeycomb"},
	{"greenhouse", "launchdarkly", "LaunchDarkly"},
	{"greenhouse", "mattermost", "Mattermost"},
	{"greenhouse", "pingcap", "PingCAP"},
	{"greenhouse", "yugabyte", "Yugabyte"},
	{"greenhouse", "singlestore", "SingleStore"},
	{"greenhouse", "starburst", "Starburst"},
	{"greenhouse", "dremio", "Dremio"},
	{"greenhouse", "fivetran", "Fivetran"},
	{"teamtailor", "spacelift", "Spacelift"},
	// AI
	{"ashby", "weaviate", "Weaviate"},
	{"ashby", "deepgram", "Deepgram"},
	{"ashby", "wayve", "Wayve"},
	{"ashby", "anyscale", "Anyscale"},
	{"ashby", "sierra", "Sierra"},
	{"ashby", "legora", "Legora"},
	{"ashby", "langchain", "LangChain"},
	{"ashby", "llamaindex", "LlamaIndex"},
	{"ashby", "braintrust", "Braintrust"},
	{"ashby", "baseten", "Baseten"},
	{"ashby", "thinkingmachines", "Thinking Machines"},
	{"ashby", "reflectionai", "Reflection AI"},
	{"ashby", "langdock", "Langdock"},
	{"ashby", "peec", "Peec AI"},
	{"ashby", "gorgias", "Gorgias"},
	{"greenhouse", "togetherai", "Together AI"},
	// Chips, robots, energy, space and biology
	{"ashby", "cerebras", "Cerebras"},
	{"ashby", "axelera", "Axelera AI"},
	{"ashby", "physicalintelligence", "Physical Intelligence"},
	{"ashby", "sereact", "Sereact"},
	{"ashby", "watershed", "Watershed"},
	{"ashby", "iceye", "ICEYE"},
	{"ashby", "cradlebio", "Cradle"},
	{"greenhouse", "tenstorrent", "Tenstorrent"},
	{"greenhouse", "riverlane", "Riverlane"},
	{"greenhouse", "marvelfusion", "Marvel Fusion"},
	{"greenhouse", "arcinstitute", "Arc Institute"},
	{"lever", "anybotics", "ANYbotics"},
	{"teamtailor", "multiversecomputing", "Multiverse Computing"},
	{"teamtailor", "tibber", "Tibber"},
	// Finance
	{"ashby", "pleo", "Pleo"},
	// Japan, see also tokyoDev. Looked at and left out for what their employees say:
	// PayPay (3.4), Woven by Toyota (2.8), SmartNews (3.2), Mujin, Rapyuta Robotics,
	// Telexistence (2.5) and Treasure Data (3.3).
	{"workable", "mercari", "Mercari"},
	{"ashby", "krakentech", "Kraken Technologies"},
	{"lever", "Autify", "Autify"},
}

// Companies is how many there are, for the page.
func Companies() int { return len(companies) }

const (
	everyCompany = 6 * time.Hour
	// A job stays this long after it was last on its company's list.
	open = 60 * time.Hour
)

// wanted takes out of the jobs from before what comes from a company that is no
// longer on the list, and consulting.
func wanted(jobs map[string]job.Job) {
	known := map[string]bool{}
	for _, c := range companies {
		known[c.name+" careers"] = true
	}
	for id, j := range jobs {
		j.Links = slices.DeleteFunc(j.Links, func(l job.Link) bool { return strings.HasSuffix(l.Source, " careers") && !known[l.Source] })
		if len(j.Links) == 0 || j.Consulting() {
			delete(jobs, id)
			continue
		}
		jobs[id] = j
	}
}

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
		case "workable":
			f.url = "https://apply.workable.com/api/v1/widget/accounts/" + c.id + "?details=true"
			f.parse = func(b []byte) ([]job.Job, error) { return workable(b, c.name) }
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
	if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil || j.Posted.IsZero() || !job.IT(j.Title) || strings.HasPrefix(j.Title, "DEMO") ||
		j.Consulting() {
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

// movers say on their career site, not in each offer, that they help people who
// come to Japan with the visa and the move.
var movers = []string{"Mercari"}

func workable(b []byte, name string) ([]job.Job, error) {
	var in struct {
		Jobs []struct {
			Title, URL, Country, City, State, Description string
			Type                                          string `json:"employment_type"`
			Posted                                        string `json:"published_on"`
			Remote                                        bool   `json:"telecommuting"`
		}
	}
	if err := json.Unmarshal(b, &in); err != nil {
		return nil, err
	}
	var out []job.Job
	for _, x := range in.Jobs {
		var where []string
		for _, w := range []string{x.City, x.State, x.Country} {
			if w != "" && !slices.Contains(where, w) {
				where = append(where, w)
			}
		}
		j := job.Job{Title: x.Title, Type: x.Type, Posted: day(x.Posted), Remote: x.Remote || remote(x.Title)}
		if job.IT(x.Title) {
			j.Text = job.Text(x.Description)
		}
		if slices.Contains(movers, name) && x.Country == job.Japan && job.Abroad(j.Text) == "" {
			j.Abroad = job.Helps
		}
		out = direct(out, j, name, x.URL, strings.Join(where, ", "))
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
