package job

import (
	"slices"
	"strings"
	"testing"
	"time"
)

func TestHas(t *testing.T) {
	for _, c := range []struct {
		text, words string
		want        bool
	}{
		{"Senior DevOps/SRE (m/f/d)", "sre", true},
		{"Presre", "sre", false},
		{"Site-Reliability Engineer", "site reliability", true},
		{"We use CI/CD, Node.js and C++.", "ci cd", true},
		{"We use CI/CD, Node.js and C++.", "node.js", true},
		{"We use Kubernetes.", "kubernetes", true},
		{"C++", "c", false},
		{"anything", "  ", false},
	} {
		if Has(Norm(c.text), c.words) != c.want {
			t.Errorf("%q in %q", c.words, c.text)
		}
	}
}

func TestPlaces(t *testing.T) {
	for text, want := range map[string]string{
		"Anywhere in the World": "Worldwide", "US Only": "United States", "EMEA": "Europe,Middle East,Africa", "Atlantis": "",
		"Heidelberg, Baden-Württemberg, Deutschland":                              "Germany",
		"USA, Canada, South Africa, Morocco, Europe, APAC, Latin America (LATAM)": "United States,Canada,Morocco,South Africa,Europe,Asia,Oceania,Latin America",
		"🇵🇱 Poland and 🇬🇧 United Kingdom of Great Britain and Northern Ireland":   "Poland,United Kingdom",
	} {
		if got := strings.Join(Places(text), ","); got != want {
			t.Errorf("%s: %s", text, got)
		}
	}
	for _, c := range countries {
		if got := Places(c.name); !slices.Contains(got, c.name) {
			t.Errorf("%s: %v", c.name, got)
		}
	}
}

func TestOpen(t *testing.T) {
	for _, c := range []struct {
		job, want string
		ok        bool
	}{
		{"Germany", Europe, true},
		{"Germany", "France", false},
		{Europe, "France", true},
		{EU, "France", true},
		{EU, "Switzerland", false},
		{Europe, "Switzerland", true},
		{EU, Europe, true},
		{World, Europe, false},
		{World, World, true},
		{"France", World, false},
		{"United States", Europe, false},
		{Asia, "Japan", true},
		{"Japan", Asia, true},
	} {
		if open([]string{c.job}, c.want) != c.ok {
			t.Errorf("a job in %s for %s", c.job, c.want)
		}
	}
}

func TestPay(t *testing.T) {
	for text, want := range map[string]Salary{
		"$75k - $95k": {75000, 95000, "USD"}, "$35,3k- $52k": {35300, 52000, "USD"}, "$50-$75 /hour": {88000, 132000, "USD"},
		"$3.5k–$5k/month": {42000, 60000, "USD"}, "€85.000 - €100.000": {85000, 100000, "EUR"}, "£70,000": {70000, 70000, "GBP"},
		"$80 - 120k": {80000, 120000, "USD"}, "competitive": {}, "": {}, "$1": {},
	} {
		if got := ParsePay(text); got != want {
			t.Errorf("%s: %+v", text, got)
		}
	}
}

func TestText(t *testing.T) {
	got := Text("<p>We&nbsp;run <b>Kubernetes</b></p><script>alert(1)</script><ul><li>Go</li><li>A &lt;b&gt;</li></ul>")
	if got != "We run Kubernetes\n• Go\n• A <b>" {
		t.Errorf("%q", got)
	}
}

func TestSummary(t *testing.T) {
	about := "About us\nAcme makes anvils for everyone, and has done so for more than one hundred years.\n"
	got := Summary(about+"What you'll do\n• Run Kubernetes\n• Be on call\nRequirements\n", 200)
	if got != "• Run Kubernetes\n• Be on call" {
		t.Errorf("%q", got)
	}
	if got = Summary(about, 60); !strings.HasPrefix(got, "Acme makes") || !strings.HasSuffix(got, "…") || len([]rune(got)) > 60 {
		t.Errorf("%q", got)
	}
	if got = Summary("", 200); got != "" {
		t.Errorf("%q", got)
	}
}

func offer(change func(*Job)) Job {
	j := Job{
		Title: "Senior DevOps Engineer (m/f/d)", Company: "Acme", Remote: true, Places: []string{"Germany"}, Text: "Kubernetes and Terraform.",
		Links: []Link{{"A", "https://a.test/1"}},
	}
	change(&j)
	j.Finish()
	return j
}

func TestMatch(t *testing.T) {
	now := time.Date(2026, 12, 27, 12, 0, 0, 0, time.UTC)
	f := Default()
	if err := f.Clean(); err != nil {
		t.Fatal(err)
	}
	skills, ok := f.Match(offer(func(*Job) {}), now)
	if !ok || strings.Join(skills, ",") != "kubernetes,terraform" {
		t.Fatalf("%v %v", skills, ok)
	}
	for name, c := range map[string]struct {
		job    func(*Job)
		filter func(*Filter)
		want   bool
	}{
		"another trade":         {func(j *Job) { j.Title = "Accountant" }, nil, false},
		"left out":              {func(j *Job) { j.Title = "DevOps Sales" }, nil, false},
		"office":                {func(j *Job) { j.Remote = false }, nil, false},
		"office is fine":        {func(j *Job) { j.Remote = false }, func(f *Filter) { f.Remote = false }, true},
		"America":               {func(j *Job) { j.Places = []string{"United States"} }, nil, false},
		"America is fine":       {func(j *Job) { j.Places = []string{"United States"} }, func(f *Filter) { f.Places = nil }, true},
		"place not said":        {func(j *Job) { j.Places = nil }, nil, true},
		"no skill":              {func(j *Job) { j.Text = "Excel" }, nil, false},
		"no text":               {func(j *Job) { j.Text = "" }, nil, true},
		"other level":           {nil, func(f *Filter) { f.Levels = []string{"junior"} }, false},
		"level not said":        {func(j *Job) { j.Title = "DevOps Engineer" }, func(f *Filter) { f.Levels = []string{"senior"} }, true},
		"not said to be junior": {func(j *Job) { j.Title = "DevOps Engineer" }, func(f *Filter) { f.Levels = []string{"junior"} }, false},
		"pays too little":       {func(j *Job) { j.Salary = Salary{40000, 50000, "USD"} }, func(f *Filter) { f.Salary = 50000 }, false},
		"pays enough":           {func(j *Job) { j.Salary = Salary{40000, 60000, "USD"} }, func(f *Filter) { f.Salary = 50000 }, true},
		"pay not said":          {nil, func(f *Filter) { f.Salary = 50000 }, true},
		"pay has to be said":    {nil, func(f *Filter) { f.Paid = true }, false},
		"far away hours":        {func(j *Job) { j.Zones = []float64{0, 1, 2} }, func(f *Filter) { f.Zone = "Asia/Tokyo" }, false},
		"same hours":            {func(j *Job) { j.Zones = []float64{0, 1, 2} }, func(f *Filter) { f.Zone = "Europe/Paris" }, true},
	} {
		f := Default()
		if c.filter != nil {
			c.filter(&f)
		}
		if c.job == nil {
			c.job = func(*Job) {}
		}
		if _, ok := f.Match(offer(c.job), now); ok != c.want {
			t.Errorf("%s: %v", name, ok)
		}
	}
}

func TestSameJobOnTwoSites(t *testing.T) {
	a := offer(func(*Job) {})
	b := offer(func(j *Job) {
		j.Title, j.Links, j.Places = "Senior DevOps Engineer", []Link{{"B", "https://b.test/1"}}, []string{"France"}
		j.Salary = Salary{1, 2, "EUR"}
	})
	if a.ID != b.ID {
		t.Fatal("two jobs")
	}
	m := Merge(a, b)
	if len(m.Links) != 2 || strings.Join(m.Places, ",") != "Germany,France" || m.Salary.Max != 2 {
		t.Errorf("%+v", m)
	}
	if again := Merge(m, b); len(again.Links) != 2 || len(again.Places) != 2 {
		t.Errorf("%+v", again)
	}
}

func TestAsked(t *testing.T) {
	for text, want := range map[string]string{
		"5+ years of experience in software": "senior", "0–2 years of experience in support": "junior", "Tu as entre 0 et 2 ans d'expérience": "junior",
		"mind. 5 Jahre Erfahrung mit Python": "senior", "4–7 years of experience": "mid", "3 ans d'expérience minimum": "mid",
		"5 years of experience, with 2 years of experience in Go": "senior", "We were founded 10 years ago": "", "25 years of experience in banking": "", "": "",
	} {
		if got := asked(text); got != want {
			t.Errorf("%q: %q", text, got)
		}
	}
	j := Job{Title: "SRE", Company: "A", Text: strings.Repeat("a ", maxText) + "7 years of experience"}
	if j.Finish(); j.Level != "senior" {
		t.Error("the years are after the cut")
	}
}

func TestKey(t *testing.T) {
	key := func(company, title string) string { return Job{Company: company, Title: title}.Key() }
	same := key("Acme", "Senior DevOps Engineer")
	for _, title := range []string{
		"Senior DevOps Engineer (m/w/d)", "Senior DevOps Engineer m/f/d", "Senior DevOps Engineer | Germany | Remote", "Senior DevOps Engineer - Remote",
		"Senior DevOps Engineer, London, UK", "Senior DevOps Engineer – EMEA (Remote)", "Remote Senior DevOps Engineer",
	} {
		if key("ACME GmbH", title) != same {
			t.Errorf("%s: another job", title)
		}
	}
	for _, title := range []string{"DevOps Engineer", "Senior DevOps Engineer, Cloud", "Senior DevOps Engineer - Payments", "Senior DevOps Engineer II"} {
		if key("Acme", title) == same {
			t.Errorf("%s: the same job", title)
		}
	}
	if key("Other", "Senior DevOps Engineer") == same {
		t.Error("another company's")
	}
}

func TestGeneral(t *testing.T) {
	f, now := Default(), time.Now()
	j := offer(func(j *Job) { j.Links = []Link{{"Remotive", "https://remotive.com/x"}} })
	if _, ok := f.Match(j, now); ok {
		t.Error("a general site's job, not asked for")
	}
	if _, ok := f.Match(Merge(j, offer(func(*Job) {})), now); !ok {
		t.Error("the company has it too")
	}
	f.General = true
	if _, ok := f.Match(j, now); !ok {
		t.Error("asked for, but missing")
	}
}

func TestOffices(t *testing.T) {
	now := time.Now()
	office := offer(func(j *Job) { j.Remote, j.Places, j.Where = false, []string{"France"}, "Paris" })
	home := offer(func(j *Job) { j.Places = []string{"United States"} })
	if office.ID == home.ID || office.Key() != home.Key() {
		t.Fatal("an office in Paris and a remote job in the US are one")
	}
	f := Default()
	if _, ok := f.Match(office, now); ok {
		t.Error("an office job among the remote ones")
	}
	f.Remote, f.Towns = false, []string{"paris"}
	if _, ok := f.Match(office, now); !ok {
		t.Error("the office in Paris is missing")
	}
	f.Towns = []string{"lyon"}
	if _, ok := f.Match(office, now); ok {
		t.Error("another town")
	}
	more := Merge(office, offer(func(j *Job) { j.Remote, j.Places, j.Where = false, []string{"France"}, "Lyon" }))
	if _, ok := f.Match(more, now); !ok || more.Where != "Paris · Lyon" {
		t.Errorf("the second town is lost: %s", more.Where)
	}
}

func TestClean(t *testing.T) {
	for name, change := range map[string]func(*Filter){
		"no title": func(f *Filter) { f.Titles = []string{" "} }, "a made-up place": func(f *Filter) { f.Places = []string{"Mars"} },
		"too many skills asked": func(f *Filter) { f.MinSkills = 99 }, "time zone": func(f *Filter) { f.Zone = "../etc" },
	} {
		f := Default()
		change(&f)
		if f.Clean() == nil {
			t.Error(name)
		}
	}
}

func TestStack(t *testing.T) {
	for text, want := range map[string][]string{
		"Kubernetes, terraform and ArgoCD on AWS.":              {"Kubernetes", "Terraform", "Argo CD", "AWS"},
		"You write Go, Python or JavaScript":                    {"Go", "Python", "JavaScript"},
		"Services in Go and Rust. Go to market with our team":   {"Go", "Rust"},
		"Go to market. React quickly, go further, Javanese art": {"React"}, // a word at the start of a sentence can't be told apart
		"react to incidents, own the go-to-market strategy":     {},
		"C++, C#, .NET and Node.js":                             {"Node.js", "C++", "C#", ".NET"},
	} {
		if got := Stack(text); !slices.Equal(got, want) {
			t.Errorf("%q: %q, not %q", text, got, want)
		}
	}
}

func TestPayInText(t *testing.T) {
	for text, want := range map[string]Salary{
		"The base salary range is $180,000 - $250,000 USD.":                       {180000, 250000, "USD"},
		"Rémunération : 55-65k€ brut annuel":                                      {55000, 65000, "EUR"},
		"Salaire entre 45 000 € et 60 000 € selon profil":                         {45000, 60000, "EUR"},
		"Compensation: €60k–€80k plus shares":                                     {60000, 80000, "EUR"},
		"Pay range for this role: CA$164,000—CA$225,500 CAD":                      {164000, 225500, "CAD"},
		"Gross salary 4 000 - 5 000 EUR per month":                                {48000, 60000, "EUR"},
		"We raised $50 - $80 million, and pay well":                               {},
		"Our package: customers save $10,000 - $90,000":                           {},
		"Teams of 50-100 people, 2020 - 2024":                                     {},
		"A budget. We grew from $100,000 to $250,000 in ARR. Great compensation.": {},
	} {
		if got := PayIn(text); got != want {
			t.Errorf("%q: %v, not %v", text, got, want)
		}
	}
	// At the very end of a long text, which is cut.
	j := Job{Title: "SRE", Company: "Acme", Text: strings.Repeat("words ", 2000) + "Kubernetes. Salary: €60,000 - €80,000"}
	if j.Finish(); j.Salary.Max != 80000 || !slices.Contains(j.Stack, "Kubernetes") {
		t.Errorf("%v %v", j.Salary, j.Stack)
	}
}

// Lines of real offers.
func TestJapanese(t *testing.T) {
	for text, want := range map[string]string{
		"No Japanese required.": NoJapanese,
		"Minimum Requirements\n- Native Level Japanese and Business Level English":                 GoodJapanese,
		"• 日本語：Independent (CEFR - B2)":                                                            GoodJapanese,
		"• 日本語： Proficient (CEFR - C2) 必須":                                                         GoodJapanese,
		"Japanese: Independent (CEFR - B2) (optional)":                                             NoJapanese,
		"• Fluency in Japanese is good-to-have.":                                                   NoJapanese,
		"• Business-level English skills or Japanese skills":                                       NoJapanese,
		"English or Japanese: Independent (CEFR-B2)":                                               NoJapanese,
		"• Effective communication skills in both Japanese and English.":                           SomeJapanese,
		"Conversational Japanese is needed":                                                        SomeJapanese,
		"Preferred Qualifications\n• Business-level Japanese communication skills.":                NoJapanese,
		"Japanese skills are a plus":                                                               NoJapanese,
		"JD in Japanese follows. We work with the Japanese government and offer Japanese lessons.": "",
		"A globally diverse group with a wide range of Japanese and English proficiency levels":    "",
		"We run Kubernetes.": "",
		strings.Repeat("私たちはプラットフォームを作っています。", 20): GoodJapanese,
	} {
		if got := Japanese(text); got != want {
			t.Errorf("%q: %q, not %q", text, got, want)
		}
	}
	for text, want := range map[string]string{
		"VISA sponsor + Relocation support":                                                  Helps,
		"Visa sponsorship and overseas relocation support available for eligible candidates": Helps,
		"For those who live overseas, we will provide Visa support":                          Helps,
		"we offer relocation assistance to new employees":                                    Helps,
		"we are unable to offer visa sponsorship for this position":                          Refuse,
		"Applicants must have the right to work in Japan":                                    Refuse,
		"Residency in Japan required":                                                        Refuse,
		"We can not sponsor visas at this time":                                              Refuse,
		"Pay with Visa or Mastercard":                                                        "",
	} {
		if got := Abroad(text); got != want {
			t.Errorf("%q: %q, not %q", text, got, want)
		}
	}
}

func TestToJapan(t *testing.T) {
	f := ToJapan()
	if err := f.Clean(); err != nil {
		t.Fatal(err)
	}
	j := Job{Title: "Senior Platform Engineer", Links: []Link{{Source: "Mercari careers"}}, Places: []string{Japan}, Abroad: Helps, Japanese: NoJapanese}
	fits := func(j Job) bool { _, ok := f.Match(j, time.Now()); return ok }
	if !fits(j) {
		t.Fatal("this is the one")
	}
	for name, change := range map[string]func(*Job){
		"Japanese":     func(j *Job) { j.Japanese = SomeJapanese },
		"no visa":      func(j *Job) { j.Abroad = Refuse },
		"visa unknown": func(j *Job) { j.Abroad = "" },
		"in France":    func(j *Job) { j.Places = []string{"France"} },
	} {
		x := j
		change(&x)
		if fits(x) {
			t.Error(name)
		}
	}
	j.Japanese = ""
	if !fits(j) {
		t.Error("what isn't said doesn't leave it out")
	}
	f.Japanese = "fluent"
	if f.Clean() == nil {
		t.Error("not one of the choices")
	}
}
