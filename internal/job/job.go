// Package job knows what a job offer is, where it can be done from and which
// ones a filter wants.
package job

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"html"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
)

// Link is where a job was found. The sources ask to be named and linked to.
type Link struct {
	Source string `json:"source"`
	URL    string `json:"url"`
}

// Job is one offer, maybe found in several places.
type Job struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Company string `json:"company"`
	Links   []Link `json:"links"`
	// Places are countries and regions of this package, Where is what people read.
	Places []string `json:"places"`
	Where  string   `json:"where"`
	Remote bool     `json:"remote"`
	// Zones are the UTC offsets asked for, in hours. Empty: not said.
	Zones  []float64 `json:"zones,omitempty"`
	Level  string    `json:"level"` // one of Levels, or empty
	Type   string    `json:"type"`  // one of Types, or empty
	Salary Salary    `json:"salary"`
	Stack  []string  `json:"stack,omitempty"` // tools and languages in the text
	// Japanese is how much of it the job needs, Abroad if it helps people to move.
	Japanese string    `json:"japanese,omitempty"`
	Abroad   string    `json:"abroad,omitempty"`
	Posted   time.Time `json:"posted"`
	Until    time.Time `json:"until,omitzero"`
	// Direct is from the company itself: open as long as it is on its list.
	Direct bool   `json:"direct,omitempty"`
	Text   string `json:"text,omitempty"`
}

// Levels and Types are what a filter can ask for.
var (
	Levels = []string{"junior", "mid", "senior", "lead"}
	Types  = []string{"full-time", "contract", "part-time", "internship"}
)

const maxText = 6000

// Finish fills in what a source doesn't say itself.
func (j *Job) Finish() {
	j.Title, j.Company = Line(j.Title, 160), Line(j.Company, 80)
	j.ID = j.Key()
	if !j.Remote {
		// Kept apart: an office in Paris and remote in the US aren't remote in Paris.
		j.ID += "-office"
	}
	if j.Direct && len(j.Links) > 0 {
		// Each opening of a company's own list: they have their own town and date.
		j.ID += "-" + hash(j.Links[0].URL)[:8]
	}
	// A "Staff Engineer" is often filed under senior.
	j.Level = cmp.Or(level(j.Title), j.Level, asked(j.Text)) // before the text is cut
	j.Type = kind(j.Type)
	if j.Type == "" && (Has(Norm(j.Title), "intern") || Has(Norm(j.Title), "internship")) {
		j.Type = "internship"
	}
	j.far()
	// From the whole text too: what it pays is often at the end.
	j.Stack = Stack(j.Text)
	if j.Salary.Max == 0 {
		j.Salary = PayIn(j.Text)
	}
	if r := []rune(j.Text); len(r) > maxText {
		j.Text = string(r[:maxText]) + "…"
	}
}

var (
	brackets = regexp.MustCompile(`\([^)]*\)|\[[^\]]*\]`)
	genders  = regexp.MustCompile(`(?i)\b[mfwhdx]\s?[/|]\s?[mfwhdx](\s?[/|]\s?[mfwhdx*]+)?\b`)
	parts    = regexp.MustCompile(`\s+[-–—|·]\s+|\s*[|,]\s+`)
	legal    = regexp.MustCompile(` (gmbh|inc|ltd|limited|llc|sas|sa|ag|se|bv|b v|corp|corporation|co|plc|ab|oy|kk|k k)( co kg)? $`)
)

// short is what tells one title from another: "SRE (m/f/d) | Germany | Remote"
// is "sre".
func short(title string) string {
	t := genders.ReplaceAllString(brackets.ReplaceAllString(title, " "), " ")
	keep := []string{}
	for i, p := range parts.Split(t, -1) {
		n := Norm(p)
		place := len(strings.Fields(n)) <= 4 && !IT(p) && (len(Places(p)) > 0 || hasAny(n, "remote", "hybrid", "onsite", "home based"))
		if i == 0 || !place {
			keep = append(keep, strings.TrimSpace(n))
		}
	}
	out := strings.Join(strings.Fields(strings.Join(keep, " ")), " ")
	out = strings.TrimSuffix(strings.TrimPrefix(out, "remote "), " remote")
	if out == "" {
		return strings.TrimSpace(Norm(title))
	}
	return out
}

func hash(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:8])
}

// Key is the same for one job on two sites, in two towns, or in an office and
// at home.
func (j Job) Key() string {
	return hash(strings.TrimSpace(legal.ReplaceAllString(Norm(j.Company), "")) + "|" + short(j.Title))
}

// Name is the key without the company, for sites that don't tell it.
func (j Job) Name() string { return short(j.Title) }

// Merge puts the same job of another source, or another city, into one.
func Merge(a, b Job) Job {
	if b.Direct && !a.Direct { // the company's own page first
		a.Links = append(slices.Clone(b.Links), a.Links...)
	}
	a.Direct = a.Direct || b.Direct
	for _, l := range b.Links {
		// One link per source: a job in ten cities has ten pages.
		if !slices.ContainsFunc(a.Links, func(x Link) bool { return x.Source == l.Source }) {
			a.Links = append(slices.Clip(a.Links), l)
		}
	}
	if !slices.Contains(a.Places, World) {
		if slices.Contains(b.Places, World) {
			a.Places, a.Where = b.Places, b.Where
		} else {
			places := slices.Clone(a.Places)
			for _, p := range b.Places {
				if !slices.Contains(places, p) {
					places = append(places, p)
				}
			}
			switch {
			case !a.Remote: // the towns matter
				if !strings.Contains(a.Where, b.Where) && len(a.Where) < 200 {
					a.Where += " · " + b.Where
				}
				a.Places = places
			case len(places) > len(a.Places):
				a.Places, a.Where = places, Where(places)
			}
		}
	}
	if len(a.Zones) == 0 || len(b.Zones) == 0 {
		a.Zones = nil
	} else {
		a.Zones = slices.Compact(slices.Sorted(slices.Values(slices.Concat(a.Zones, b.Zones))))
	}
	a.Level, a.Type = cmp.Or(a.Level, b.Level), cmp.Or(a.Type, b.Type)
	a.Japanese, a.Abroad = cmp.Or(a.Japanese, b.Japanese), cmp.Or(a.Abroad, b.Abroad)
	if a.Salary.Max == 0 {
		a.Salary = b.Salary
	}
	if len(b.Text) > len(a.Text) {
		a.Text, a.Stack = b.Text, b.Stack
	}
	if b.Posted.Before(a.Posted) {
		a.Posted = b.Posted
	}
	if a.Until.IsZero() || (!b.Until.IsZero() && b.Until.After(a.Until)) {
		a.Until = b.Until
	}
	return a
}

// Join puts two offers with the same Key into one that someone looks at. Two
// openings at a company are as new as the last one; a job site may show an old
// opening as new, so the company's own date counts.
func Join(a, b Job) Job {
	posted := a.Posted
	switch {
	case a.Direct && b.Direct && b.Posted.After(posted), b.Direct && !a.Direct:
		posted = b.Posted
	case !a.Direct && !b.Direct && b.Posted.Before(posted):
		posted = b.Posted
	}
	if a.Remote == b.Remote {
		a = Merge(a, b)
	} else if b.Remote { // kept apart, see Finish
		a = b
	}
	a.Posted = posted
	return a
}

// Norm prepares a text for Has: lower case, and words between single spaces.
func Norm(s string) string {
	var b strings.Builder
	b.WriteByte(' ')
	r := []rune(strings.ToLower(s))
	space := true
	for i, c := range r {
		word := unicode.IsLetter(c) || unicode.IsDigit(c) || c == '+' || c == '#' ||
			// The dot of node.js and .net, not the one that ends a sentence.
			(c == '.' && i+1 < len(r) && unicode.IsLetter(r[i+1]))
		if word {
			b.WriteRune(c)
			space = false
		} else if !space {
			b.WriteByte(' ')
			space = true
		}
	}
	if !space {
		b.WriteByte(' ')
	}
	return b.String()
}

// Has tells whether a prepared text has these words, in this order.
func Has(norm, words string) bool {
	w := Norm(words)
	return len(w) > 1 && strings.Contains(norm, w)
}

func hasAny(norm string, words ...string) bool {
	return slices.ContainsFunc(words, func(w string) bool { return Has(norm, w) })
}

// IT tells whether a title is of a job in IT.
func IT(title string) bool {
	t := Norm(title)
	return hasAny(t, "engineer", "engineers", "engineering", "developer", "developers", "devops", "devsecops", "sre", "architect", "administrator", "sysadmin",
		"programmer", "software", "security", "cybersecurity", "infrastructure", "platform", "cloud", "kubernetes", "network", "linux", "data", "database",
		"machine learning", "ml", "ai", "scientist", "researcher", "qa", "it support", "it", "technical", "tech lead", "cto", "backend", "frontend",
		"full stack", "fullstack", "développeur", "ingénieur", "entwickler", "administrateur", "エンジニア") &&
		!hasAny(t, "sales", "account executive", "account manager", "recruiter", "marketing", "counsel", "legal", "accountant", "accounting")
}

// Consulting tells whether the work is for a consultancy's clients.
func (j Job) Consulting() bool {
	return hasAny(Norm(j.Title), "consulting", "consultant", "consultante", "consultancy", "conseil", "berater", "beratung") ||
		hasAny(
			Norm(j.Company),
			"consulting",
			"consultancy",
			"consultants",
			"conseil",
			"esn",
			"accenture",
			"capgemini",
			"sopra steria",
			"epam",
			"sfeir",
			"theodo",
			"ekimetrics",
			"artefact",
		)
}

func level(title string) string {
	t := Norm(title)
	switch {
	case hasAny(t, "junior", "jr", "graduate", "entry level", "intern", "internship", "trainee", "werkstudent", "working student", "apprentice",
		"stage", "stagiaire", "alternance", "alternant", "alternante", "apprenti", "débutant", "new grad"):
		return "junior"
	case hasAny(t, "lead", "staff", "principal", "head", "director", "manager", "chief", "vp"):
		return "lead"
	case hasAny(t, "senior", "sr", "expert"):
		return "senior"
	case hasAny(t, "mid", "middle", "intermediate"):
		return "mid"
	}
	return ""
}

var (
	years = regexp.MustCompile(`(?i)\b(\d{1,2})\s*(?:\+|plus)?\s*(?:(?:-|–|—|to|à|ou|or|bis)\s*\d{1,2}\s*\+?)?\s*(?:years?|yrs?|ans|années?|jahren?)\b`)
	past  = regexp.MustCompile(`(?i)experien|expérien|erfahrung|hands.on|track record`)
)

// asked is the level that goes with the years of experience a text asks for. Of
// several, the most counts: "5 years, 2 of them with Kubernetes".
func asked(text string) string {
	most := -1
	for _, m := range years.FindAllStringSubmatchIndex(text, -1) {
		n, err := strconv.Atoi(text[m[2]:m[3]])
		near := text[max(0, m[0]-60):min(len(text), m[1]+70)]
		if err == nil && n <= 15 && past.MatchString(near) { // more is the company's age
			most = max(most, n)
		}
	}
	switch {
	case most < 0:
		return ""
	case most <= 2:
		return "junior"
	case most <= 4:
		return "mid"
	}
	return "senior"
}

// Level reads what a source calls the levels. Several or none: not known.
func Level(names []string) string {
	out := ""
	for _, n := range names {
		l := ""
		switch t := Norm(n); {
		case hasAny(t, "entry", "entry level", "junior", "internship"):
			l = "junior"
		case hasAny(t, "mid", "mid level", "midweight"):
			l = "mid"
		case hasAny(t, "senior"):
			l = "senior"
		case hasAny(t, "manager", "director", "executive", "lead", "staff", "principal"):
			l = "lead"
		}
		if l == "" || (out != "" && out != l) {
			return ""
		}
		out = l
	}
	return out
}

func kind(s string) string {
	switch t := Norm(s); {
	case hasAny(t, "intern", "internship"):
		return "internship"
	case hasAny(t, "part time"):
		return "part-time"
	case hasAny(t, "contract", "contractor", "freelance", "temporary"):
		return "contract"
	case hasAny(t, "full time", "fulltime", "permanent", "permanent employment", "fulltime permanent"):
		return "full-time"
	}
	return ""
}

var (
	unseen  = regexp.MustCompile(`(?is)<(script|style)\b.*?</(script|style)>|<!--.*?-->`)
	item    = regexp.MustCompile(`(?i)<li\b[^>]*>`)
	breaks  = regexp.MustCompile(`(?i)<br\s*/?>|</(p|div|h[1-6]|li|ul|ol|tr)>`)
	tags    = regexp.MustCompile(`<[^>]*>`)
	spaces  = regexp.MustCompile(`[\t\r\f\v \x{00a0}\x{200b}]+`)
	newline = regexp.MustCompile(`\s*\n\s*`)
)

// Text turns HTML into plain text. The page never shows it as HTML.
func Text(s string) string {
	s = unseen.ReplaceAllString(s, " ")
	s = item.ReplaceAllString(s, "\n• ")
	s = breaks.ReplaceAllString(s, "\n")
	s = html.UnescapeString(tags.ReplaceAllString(s, ""))
	s = spaces.ReplaceAllString(s, " ")
	return strings.TrimSpace(newline.ReplaceAllString(s, "\n"))
}

// Where offers say what the work is. They often start with the company instead.
var work = regexp.MustCompile(`(?i)responsib|what you('|’)?(ll| will)|you will do|the role|your role|the job|the position|job (description|summary)|` +
	`your (mission|tasks|impact)|day.to.day|aufgaben|missions?\b|le poste|dein(e)? rolle|why we need you|daily routine`)

// These look like it, but come before what is asked for, or offered.
var notWork = regexp.MustCompile(`(?i)\b(find at|bring|need to|get|benefits?|we offer|enjoy|love)\b`)

// Summary is the start of what the work is, in a few hundred characters.
func Summary(text string, limit int) string {
	s, _ := Mission(text, limit)
	return s
}

// workFrom is the line after the title of the part about the work, or 0.
func workFrom(lines []string) int {
	for i, l := range lines[:len(lines)-1] {
		if len([]rune(l)) < 70 && !strings.HasPrefix(l, "•") && work.MatchString(l) && !notWork.MatchString(l) {
			return i + 1
		}
	}
	return 0
}

func start(lines []string, limit int) string {
	out, size := []string{}, 0
	for _, l := range lines {
		l = strings.TrimSpace(l)
		// A title says nothing without what is under it.
		if l == "" || l == "•" || (!strings.HasPrefix(l, "•") && len([]rune(l)) < 45) {
			continue
		}
		n := len([]rune(l))
		if size+n > limit {
			if room := limit - size; room >= 40 {
				short := string([]rune(l)[:room-1])
				if i := strings.LastIndex(short, " "); i > 0 {
					short = short[:i]
				}
				out = append(out, strings.TrimRight(short, " ,.;:")+"…")
			}
			break
		}
		out, size = append(out, l), size+n+1
	}
	return strings.Join(out, "\n")
}

// Line is a short text on one line.
func Line(s string, limit int) string {
	s = strings.Join(strings.Fields(html.UnescapeString(s)), " ")
	if r := []rune(s); len(r) > limit {
		return strings.TrimSpace(string(r[:limit-1])) + "…"
	}
	return s
}

// Salary is per year. Max 0 means not said.
type Salary struct {
	Min      int    `json:"min"`
	Max      int    `json:"max"`
	Currency string `json:"currency"`
}

// What one unit is worth in euros, roughly: only to compare with a minimum.
var euros = map[string]float64{
	"EUR": 1, "USD": .87, "GBP": 1.15, "CHF": 1.07, "CAD": .62, "AUD": .57, "NZD": .5, "SGD": .67,
	"SEK": .091, "NOK": .086, "DKK": .134, "PLN": .235, "CZK": .041, "HUF": .0026, "RON": .197, "JPY": .0056, "INR": .0098, "BRL": .16,
}

// Euros is the most it pays, in euros, or 0 when that isn't known.
func (s Salary) Euros() int { return int(float64(s.Max) * euros[s.Currency]) }

// Pay makes a yearly salary. period is year, month, week, day or hour.
func Pay(low, high float64, currency, period string) Salary {
	times := map[string]float64{"year": 1, "month": 12, "week": 48, "day": 220, "hour": 1760}
	p := "year"
	for k := range times {
		if strings.HasPrefix(strings.ToLower(period), k) || (k == "day" && strings.EqualFold(period, "daily")) {
			p = k
		}
	}
	if high < low {
		high = low
	}
	if low <= 0 {
		low = high
	}
	currency = strings.ToUpper(currency)
	low, high = low*times[p], high*times[p]
	// Not a yearly salary, whatever it says.
	if euros[currency] == 0 || high*euros[currency] < 5000 || high*euros[currency] > 2_000_000 {
		return Salary{}
	}
	return Salary{int(low), int(high), currency}
}

var amount = regexp.MustCompile(`(\d+(?:[.,]\d+)*)\s*([kK])?`)

// ParsePay reads salaries such as "$35,3k- $52k" and "$50-$75 /hour".
func ParsePay(s string) Salary {
	currency := ""
	for _, c := range []struct{ sign, name string }{{"€", "EUR"}, {"£", "GBP"}, {"CHF", "CHF"}, {"CAD", "CAD"}, {"AUD", "AUD"}, {"CA$", "CAD"}, {"C$", "CAD"}, {"AU$", "AUD"}, {"A$", "AUD"}, {"$", "USD"}, {"EUR", "EUR"}, {"GBP", "GBP"}, {"USD", "USD"}} {
		if strings.Contains(s, c.sign) {
			currency = c.name
			break
		}
	}
	found := amount.FindAllStringSubmatch(s, 2)
	if currency == "" || len(found) == 0 {
		return Salary{}
	}
	var n []float64
	kilo := false
	for _, f := range found {
		digits := f[1]
		// "85,000" and "85.000" are thousands, "35,3" isn't.
		if i := strings.LastIndexAny(digits, ".,"); i >= 0 {
			whole := strings.NewReplacer(",", "", ".", "").Replace(digits[:i])
			if len(digits)-i-1 == 3 {
				digits = whole + digits[i+1:]
			} else {
				digits = whole + "." + digits[i+1:]
			}
		}
		v, err := strconv.ParseFloat(digits, 64)
		if err != nil {
			return Salary{}
		}
		kilo = kilo || f[2] != ""
		n = append(n, v)
	}
	for i := range n {
		if kilo && n[i] < 1000 { // "$80 - 120k"
			n[i] *= 1000
		}
	}
	low := strings.ToLower(s)
	period := "year"
	for _, p := range []string{"month", "week", "day", "hour"} {
		if strings.Contains(low, p) || (p == "hour" && strings.Contains(low, "/hr")) {
			period = p
		}
	}
	return Pay(n[0], n[len(n)-1], currency, period)
}
