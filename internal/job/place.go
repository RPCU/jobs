package job

import (
	"slices"
	"strings"
)

// Regions, next to the countries' names.
const (
	World  = "Worldwide"
	Europe = "Europe"
	EU     = "European Union"
	Asia   = "Asia"
	NorthA = "North America"
	LatinA = "Latin America"
	Africa = "Africa"
	MidE   = "Middle East"
	Ocean  = "Oceania"
)

type country struct {
	name, code string
	in         []string
	also       []string // other names, and big cities for sites that only say those
}

var countries = []country{
	{"Austria", "AT", []string{EU}, []string{"wien", "vienna", "österreich"}},
	{"Belgium", "BE", []string{EU}, []string{"brussels", "bruxelles"}},
	{"Bulgaria", "BG", []string{EU}, []string{"sofia"}},
	{"Croatia", "HR", []string{EU}, []string{"zagreb"}},
	{"Cyprus", "CY", []string{EU}, nil},
	{"Czech Republic", "CZ", []string{EU}, []string{"czechia", "prague"}},
	{"Denmark", "DK", []string{EU}, []string{"copenhagen"}},
	{"Estonia", "EE", []string{EU}, []string{"tallinn"}},
	{"Finland", "FI", []string{EU}, []string{"helsinki"}},
	{"France", "FR", []string{EU}, []string{"paris", "lyon", "nantes", "toulouse", "bordeaux", "lille"}},
	{"Germany", "DE", []string{EU}, []string{
		"deutschland", "berlin", "münchen", "munich", "hamburg", "frankfurt", "köln", "cologne", "stuttgart", "düsseldorf", "leipzig", "dach",
	}},
	{"Greece", "GR", []string{EU}, []string{"athens"}},
	{"Hungary", "HU", []string{EU}, []string{"budapest"}},
	{"Ireland", "IE", []string{EU}, []string{"dublin", "cork"}},
	{"Italy", "IT", []string{EU}, []string{"milan", "rome"}},
	{"Latvia", "LV", []string{EU}, []string{"riga"}},
	{"Lithuania", "LT", []string{EU}, []string{"vilnius"}},
	{"Luxembourg", "LU", []string{EU}, nil},
	{"Malta", "MT", []string{EU}, nil},
	{"Netherlands", "NL", []string{EU}, []string{"amsterdam", "rotterdam", "utrecht"}},
	{"Poland", "PL", []string{EU}, []string{"warsaw", "krakow", "kraków", "wroclaw"}},
	{"Portugal", "PT", []string{EU}, []string{"lisbon", "lisboa", "porto"}},
	{"Romania", "RO", []string{EU}, []string{"bucharest", "cluj"}},
	{"Slovakia", "SK", []string{EU}, []string{"bratislava"}},
	{"Slovenia", "SI", []string{EU}, []string{"ljubljana"}},
	{"Spain", "ES", []string{EU}, []string{"madrid", "barcelona", "valencia"}},
	{"Sweden", "SE", []string{EU}, []string{"stockholm"}},
	{"Albania", "AL", []string{Europe}, nil},
	{"Andorra", "AD", []string{Europe}, nil},
	{"Bosnia and Herzegovina", "BA", []string{Europe}, []string{"bosnia"}},
	{"Iceland", "IS", []string{Europe}, nil},
	{"Kosovo", "XK", []string{Europe}, nil},
	{"Liechtenstein", "LI", []string{Europe}, nil},
	{"Moldova", "MD", []string{Europe}, nil},
	{"Monaco", "MC", []string{Europe}, nil},
	{"Montenegro", "ME", []string{Europe}, nil},
	{"North Macedonia", "MK", []string{Europe}, nil},
	{"Norway", "NO", []string{Europe}, []string{"oslo"}},
	{"Serbia", "RS", []string{Europe}, []string{"belgrade"}},
	{"Switzerland", "CH", []string{Europe}, []string{"zurich", "zürich", "geneva", "lausanne", "schweiz", "dach"}},
	{"Ukraine", "UA", []string{Europe}, []string{"kyiv"}},
	{
		"United Kingdom",
		"GB",
		[]string{Europe},
		[]string{"uk", "great britain", "england", "scotland", "wales", "northern ireland", "london", "manchester", "edinburgh"},
	},
	{"Turkey", "TR", []string{Europe, MidE}, []string{"türkiye", "istanbul"}},
	{"Georgia", "GE", []string{Europe}, []string{"tbilisi"}},
	{"Armenia", "AM", []string{Europe}, nil},
	{
		"United States",
		"US",
		[]string{NorthA},
		[]string{
			"usa",
			"us",
			"u.s",
			"united states of america",
			"new york",
			"nyc",
			"san francisco",
			"sf",
			"california",
			"texas",
			"washington",
			"colorado",
			"illinois",
			"massachusetts",
			"virginia",
			"florida",
			"seattle",
			"austin",
			"boston",
			"chicago",
			"denver",
			"atlanta",
			"los angeles",
			"san jose",
			"palo alto",
			"mountain view",
		},
	},
	{"Canada", "CA", []string{NorthA}, []string{"toronto", "montreal", "vancouver"}},
	{"Mexico", "MX", []string{NorthA, LatinA}, nil},
	{"Argentina", "AR", []string{LatinA}, nil},
	{"Brazil", "BR", []string{LatinA}, []string{"brasil"}},
	{"Chile", "CL", []string{LatinA}, nil},
	{"Colombia", "CO", []string{LatinA}, nil},
	{"Costa Rica", "CR", []string{LatinA}, nil},
	{"Peru", "PE", []string{LatinA}, nil},
	{"Uruguay", "UY", []string{LatinA}, nil},
	{"Japan", "JP", []string{Asia}, []string{"tokyo", "osaka", "kyoto", "fukuoka"}},
	{"South Korea", "KR", []string{Asia}, []string{"seoul", "korea"}},
	{"China", "CN", []string{Asia}, nil},
	{"Taiwan", "TW", []string{Asia}, []string{"taipei"}},
	{"Hong Kong", "HK", []string{Asia}, nil},
	{"Singapore", "SG", []string{Asia}, nil},
	{"India", "IN", []string{Asia}, []string{"bangalore", "bengaluru", "hyderabad", "pune"}},
	{"Indonesia", "ID", []string{Asia}, nil},
	{"Malaysia", "MY", []string{Asia}, []string{"kuala lumpur"}},
	{"Pakistan", "PK", []string{Asia}, nil},
	{"Philippines", "PH", []string{Asia}, nil},
	{"Thailand", "TH", []string{Asia}, []string{"bangkok"}},
	{"Vietnam", "VN", []string{Asia}, []string{"viet nam"}},
	{"Israel", "IL", []string{MidE}, []string{"tel aviv"}},
	{"United Arab Emirates", "AE", []string{MidE}, []string{"uae", "dubai"}},
	{"Saudi Arabia", "SA", []string{MidE}, nil},
	{"Egypt", "EG", []string{Africa, MidE}, nil},
	{"Kenya", "KE", []string{Africa}, nil},
	{"Morocco", "MA", []string{Africa}, nil},
	{"Nigeria", "NG", []string{Africa}, nil},
	{"South Africa", "ZA", []string{Africa}, nil},
	{"Tunisia", "TN", []string{Africa}, nil},
	{"Australia", "AU", []string{Ocean}, []string{"sydney", "melbourne"}},
	{"New Zealand", "NZ", []string{Ocean}, nil},
}

var regions = []struct {
	name string
	also []string
	is   []string
}{
	{World, []string{"worldwide", "world wide", "anywhere", "anywhere in the world", "global", "globally", "everywhere"}, []string{World}},
	{EU, []string{"eu", "european union", "eea"}, []string{EU}},
	{Europe, []string{"europe", "european", "cet", "european timezones"}, []string{Europe}},
	{"", []string{"emea"}, []string{Europe, MidE, Africa}},
	{"", []string{"apac", "asia pacific"}, []string{Asia, Ocean}},
	{"", []string{"americas", "amer"}, []string{NorthA, LatinA}},
	{Asia, []string{"asia"}, []string{Asia}},
	{NorthA, []string{"north america"}, []string{NorthA}},
	{LatinA, []string{"latin america", "latam", "south america"}, []string{LatinA}},
	{Africa, []string{"africa"}, []string{Africa}},
	{MidE, []string{"middle east"}, []string{MidE}},
	{Ocean, []string{"oceania", "anz"}, []string{Ocean}},
}

// Choices are the places a filter can have: regions, then countries.
func Choices() []string {
	var out []string
	for _, r := range regions {
		if r.name != "" {
			out = append(out, r.name)
		}
	}
	var names []string
	for _, c := range countries {
		names = append(names, c.name)
	}
	slices.Sort(names)
	return append(out, names...)
}

// Code is a country's two letters, or empty.
func Code(name string) string {
	for _, c := range countries {
		if c.name == name {
			return c.code
		}
	}
	return ""
}

// Named is the country of two letters, or empty.
func Named(code string) string {
	for _, c := range countries {
		if c.code == strings.ToUpper(code) {
			return c.name
		}
	}
	return ""
}

// Places finds the countries and regions in a text. "South Africa" isn't also
// Africa: what was found is taken out before the regions are looked for.
func Places(text string) []string {
	t := strings.ReplaceAll(Norm(text), " northern ireland ", " uk ")
	for _, n := range []string{"日本", "東京", "静岡"} { // written without spaces
		if strings.Contains(t, n) {
			t += "japan "
			break
		}
	}
	var out []string
	add := func(p string) {
		if !slices.Contains(out, p) {
			out = append(out, p)
		}
	}
	rest := t
	for _, c := range countries {
		for _, n := range append([]string{c.name}, c.also...) {
			if w := Norm(n); strings.Contains(t, w) {
				add(c.name)
				rest = strings.ReplaceAll(rest, w, " ")
			}
		}
	}
	for _, r := range regions {
		for _, n := range r.also {
			if strings.Contains(rest, Norm(n)) {
				for _, p := range r.is {
					add(p)
				}
				rest = strings.ReplaceAll(rest, Norm(n), " ")
			}
		}
	}
	return out
}

// Where says the places in a few words.
func Where(places []string) string {
	if len(places) == 0 {
		return "Not said"
	}
	if slices.Contains(places, World) {
		return "Anywhere"
	}
	if len(places) <= 4 {
		return strings.Join(places, ", ")
	}
	europe := 0
	for _, p := range places {
		if within(p, Europe) {
			europe++
		}
	}
	switch rest := len(places) - europe; {
	case europe > 15 && rest > 60:
		return "Most of the world"
	case europe > 15 && rest < 15: // Gibraltar, Jersey and other small ones
		return "Most of Europe"
	case europe > 15:
		return "Most of Europe and " + count(rest, "other place")
	}
	return strings.Join(places[:3], ", ") + " and " + count(len(places)-3, "more place")
}

func count(n int, what string) string {
	if n == 1 {
		return "1 " + what
	}
	return itoa(n) + " " + what + "s"
}

// within tells whether p is, or lies in, the region.
func within(p, region string) bool {
	if p == region || (region == Europe && p == EU) {
		return true
	}
	for _, c := range countries {
		if c.name == p {
			return slices.Contains(c.in, region) || (region == Europe && slices.Contains(c.in, EU))
		}
	}
	return false
}

// open tells whether a job for these places takes someone who asks for want.
// A region takes any job inside it. A country takes the jobs open to it, or to
// all of a region it is in. Worldwide is its own choice.
func open(places []string, want string) bool {
	return slices.ContainsFunc(places, func(p string) bool {
		if want == World || p == World {
			return want == p
		}
		return within(p, want) || (Code(want) != "" && within(want, p))
	})
}
