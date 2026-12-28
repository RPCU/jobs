package job

import (
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// stack are the tools and languages to name, with how offers write them. Upper
// and lower case count: "React" is a library, to "react" is not.
var stack = [][]string{
	{"Kubernetes", "K8s", "k8s", "kubernetes"},
	{"Docker", "docker"},
	{"Terraform", "terraform"},
	{"OpenTofu"},
	{"Pulumi"},
	{"Ansible", "ansible"},
	{"Helm"},
	{"Argo CD", "ArgoCD", "Argo"},
	{"Flux", "FluxCD"},
	{"GitOps"},
	{"Crossplane"},
	{"Cilium"},
	{"Istio"},
	{"Envoy"},
	{"eBPF"},
	{"Nomad"},
	{"Consul"},
	{"Vault"},
	{"AWS", "Amazon Web Services"},
	{"GCP", "Google Cloud"},
	{"Azure"},
	{"OpenStack"},
	{"VMware"},
	{"Proxmox"},
	{"Ceph"},
	{"Linux", "linux"},
	{"NixOS", "Nix"},
	{"Prometheus"},
	{"Grafana"},
	{"OpenTelemetry", "OTel"},
	{"Datadog", "DataDog"},
	{"Elasticsearch", "ElasticSearch", "ELK"},
	{"Splunk"},
	{"GitHub Actions"},
	{"GitLab CI", "Gitlab CI", "GitLab"},
	{"Jenkins"},
	{"CI/CD", "CI / CD"},
	{"Go", "Golang", "golang", "GoLang"},
	{"Rust"},
	{"Python", "python"},
	{"Java"},
	{"Kotlin"},
	{"Scala"},
	{"TypeScript", "Typescript"},
	{"JavaScript", "Javascript"},
	{"Node.js", "NodeJS", "Node.JS", "Nodejs"},
	{"React", "React.js", "ReactJS"},
	{"React Native"},
	{"Vue", "Vue.js", "VueJS"},
	{"Angular"},
	{"Next.js", "NextJS"},
	{"Svelte"},
	{"C++"},
	{"C#"},
	{".NET", "dotnet"},
	{"Ruby on Rails", "Rails"},
	{"Ruby"},
	{"PHP"},
	{"Symfony"},
	{"Laravel"},
	{"Django"},
	{"FastAPI"},
	{"Spring Boot", "Spring"},
	{"Elixir"},
	{"Swift"},
	{"Bash", "bash"},
	{"PowerShell", "Powershell"},
	{"PostgreSQL", "Postgres", "PostgresSQL", "Postgresql"},
	{"MySQL"},
	{"MongoDB"},
	{"Redis"},
	{"ClickHouse", "Clickhouse"},
	{"Cassandra"},
	{"Kafka"},
	{"RabbitMQ"},
	{"GraphQL"},
	{"gRPC"},
	{"Temporal"},
	{"Spark"},
	{"Flink"},
	{"Airflow"},
	{"dbt"},
	{"Snowflake"},
	{"BigQuery"},
	{"Databricks"},
	{"SQL"},
	{"PyTorch"},
	{"TensorFlow", "Tensorflow"},
	{"CUDA"},
	{"Slurm", "SLURM"},
	{"Okta"},
	{"SIEM"},
	{"Active Directory"},
	{"Cisco"},
}

// Go is a word too: it counts in a list, or next to what one does with it.
var golang = regexp.MustCompile(`(?:[,/(•]\s?|\b(?:in|and|or|with|et|ou|en|und|oder)\s)Go(?:\s?[,/).;]|\s(?:and|or|et|ou|und|oder)\s|\s?\n|$)` +
	`|\bGo,\s[A-Z]|\bGo\s(?:programming|developer|engineer|service|code)`)

// Stack lists the tools and languages that a text names.
func Stack(text string) []string {
	out := []string{}
	for _, names := range stack {
		found := slices.ContainsFunc(names, func(n string) bool { return n != "Go" && word(text, n) })
		if found || (names[0] == "Go" && saysGo(text)) {
			out = append(out, names[0])
		}
	}
	return out
}

func saysGo(text string) bool {
	for from := 0; ; {
		i := strings.Index(text[from:], "Go")
		if i < 0 {
			return false
		}
		i += from
		if golang.MatchString(text[max(0, i-6):min(len(text), i+16)]) {
			return true
		}
		from = i + 2
	}
}

func word(text, w string) bool {
	in := func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }
	for from := 0; ; {
		i := strings.Index(text[from:], w)
		if i < 0 {
			return false
		}
		start, end := from+i, from+i+len(w)
		before, _ := utf8.DecodeLastRuneInString(text[:start])
		after, _ := utf8.DecodeRuneInString(text[end:])
		if (start == 0 || !in(before)) && (end == len(text) || !in(after)) {
			return true
		}
		from = end
	}
}

const (
	sign  = `(?:(?:US|CA|AU|A|C)?\$|€|£|\b(?:USD|EUR|GBP|CHF|CAD|AUD)\b)`
	value = `\d{1,3}(?:[., ]\d{3})+(?:\.\d\d)?|\d{2,6}(?:[.,]\d{1,2})?`
	until = `\s?(?:-|–|—|to|and|à|et|bis|und)\s?`
)

var (
	ranges = regexp.MustCompile(
		`(?:` + sign + `\s?(?:` + value + `)\s?[kK]?\s?(?:` + sign + `)?` + until + `(?:` + sign + `)?\s?(?:` + value + `)\s?[kK]?(?:\s?` + sign + `)?)` +
			`|(?:\b(?:` + value + `)\s?[kK]?\s?` + sign + `?` + until + `(?:` + value + `)\s?[kK]?\s?` + sign + `)`)
	paid = regexp.MustCompile(`(?i)salar|salair|compensation|\bpay\b|\bbase\b|\bote\b|earning|` +
		`rémunération|remuneration|package|gehalt|vergütung|brut|gross`)
	notPaid  = regexp.MustCompile(`(?i)million|billion|\bARR\b|raised|funding|revenue|budget|stipend|bonus of|equity of|per month for`)
	thousand = regexp.MustCompile(`(\d) (\d{3})\b`)
	hourly   = regexp.MustCompile(`(?i)^[^.\n]{0,30}(?:per|/|an|a|par|pro)\s?(hour|hr|month|day|week|mois|heure|jour|monat)\b`)
)

// amounts finds the ranges, looking only at the lines with a currency: this is
// done for every offer, and most of their text has none.
func amounts(text string) [][]int {
	var out [][]int
	for at := 0; at < len(text); {
		end := len(text)
		if i := strings.IndexByte(text[at:], '\n'); i >= 0 {
			end = at + i + 1
		}
		line := text[at:end]
		if slices.ContainsFunc([]string{"$", "€", "£", "USD", "EUR", "GBP", "CHF", "CAD", "AUD"}, func(c string) bool { return strings.Contains(line, c) }) {
			for _, m := range ranges.FindAllStringIndex(line, -1) {
				out = append(out, []int{at + m[0], at + m[1]})
			}
		}
		at = end
	}
	return out
}

// PayIn finds the salary in a text: a range with a currency, next to a word that
// says it is about pay. The first one counts.
func PayIn(text string) Salary {
	text = strings.NewReplacer("\u202f", " ", "\u00a0", " ", "\u2009", " ").Replace(text)
	for _, m := range amounts(text) {
		before, after := text[max(0, m[0]-220):m[0]], text[m[1]:min(len(text), m[1]+90)]
		if !paid.MatchString(before+" "+after) || notPaid.MatchString(text[max(0, m[0]-25):m[0]]+" "+after[:min(len(after), 25)]) {
			continue
		}
		s := thousand.ReplaceAllString(thousand.ReplaceAllString(text[m[0]:m[1]], "$1$2"), "$1$2")
		if p := hourly.FindStringSubmatch(after); p != nil {
			s += " /" + map[string]string{"hr": "hour", "heure": "hour", "mois": "month", "monat": "month", "jour": "day"}[strings.ToLower(p[1])]
			s += strings.ToLower(p[1])
		}
		// More than three times as much isn't one job's range.
		if out := ParsePay(s); out.Max > 0 && out.Min > 0 && out.Max <= 3*out.Min {
			return out
		}
	}
	return Salary{}
}

// Mission is what the work is, and whether the offer has a part about it: else it
// is only how the offer starts.
func Mission(text string, limit int) (string, bool) {
	lines := strings.Split(text, "\n")
	from := workFrom(lines)
	return start(lines[from:], limit), from > 0
}
