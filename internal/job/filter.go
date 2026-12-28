package job

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"
)

func itoa(n int) string { return strconv.Itoa(n) }

// Filter is what someone looks for. Empty lists don't limit anything.
type Filter struct {
	// Titles: one of them has to be in the job's title.
	Titles []string `json:"titles"`
	// Skills are looked for in the whole text. At least MinSkills must be there.
	Skills    []string `json:"skills"`
	MinSkills int      `json:"minSkills"`
	// Without: none of them may be in the title.
	Without []string `json:"without"`
	Places  []string `json:"places"`
	Remote  bool     `json:"remote"` // only remote jobs
	// General also takes jobs that are only on a general job site.
	General bool `json:"general"`
	// Towns, for the jobs that aren't remote.
	Towns  []string `json:"towns"`
	Levels []string `json:"levels"`
	Types  []string `json:"types"`
	// Salary is the least a year, in euros. Paid also leaves out the jobs that
	// don't say what they pay.
	Salary int  `json:"salary"`
	Paid   bool `json:"paid"`
	// Zone, such as Asia/Tokyo, leaves out jobs that ask for other hours.
	Zone string `json:"zone"`
	// Japanese is the most someone knows: none, some, or empty for any. Move only
	// takes jobs that help with a visa or the move.
	Japanese string `json:"japanese"`
	Move     bool   `json:"move"`
}

// Default is for SRE, platform and DevOps engineers.
func Default() Filter {
	return Filter{
		Titles: []string{
			"devops", "devsecops", "sre", "site reliability", "platform engineer", "platform engineering", "platform architect", "platform reliability",
			"infrastructure engineer", "infrastructure architect", "cloud engineer", "cloud architect", "cloud infrastructure", "cloud native",
			"kubernetes", "production engineer", "reliability engineer", "systems engineer",
		},
		Skills: []string{
			"kubernetes", "terraform", "opentofu", "gitops", "argocd", "argo cd", "fluxcd", "helm", "crossplane", "cilium", "prometheus", "grafana",
			"opentelemetry", "ansible", "linux", "nixos", "golang", "openstack", "ceph", "vault", "postgresql", "aws", "azure", "gcp", "ci cd",
		},
		MinSkills: 1,
		Without:   []string{"sales", "account executive", "recruiter", "marketing", "intern", "internship"},
		Places:    []string{Europe, World},
		Towns:     []string{},
		Remote:    true, Levels: []string{}, Types: []string{},
	}
}

// ToJapan is for those who want to go there without speaking Japanese yet.
func ToJapan() Filter {
	f := Default()
	f.Titles = append(f.Titles, "cloud platform", "infrastructure", "インフラエンジニア", "クラウドエンジニア", "プラットフォームエンジニア")
	f.Places, f.Remote, f.Japanese, f.Move = []string{Japan}, false, NoJapanese, true
	return f
}

// General are the job sites where anyone posts anything.
var General = []string{"Himalayas", "EU Remote Jobs", "We Work Remotely", "Remote OK", "Jobicy", "Arbeitnow", "Remotive", "Working Nomads"}

func (j Job) general() bool {
	return !slices.ContainsFunc(j.Links, func(l Link) bool { return !slices.Contains(General, l.Source) })
}

// Preset is a filter to start from.
type Preset struct {
	Name   string `json:"name"`
	Filter Filter `json:"filter"`
}

// Presets are for other trades in IT.
func Presets() []Preset {
	out := []Preset{{"Platform, SRE and DevOps", Default()}, {"Moving to Japan", ToJapan()}}
	for _, p := range []struct {
		name           string
		titles, skills []string
	}{
		{
			"Software development",
			[]string{
				"software engineer", "software developer", "backend", "back end", "frontend", "front end", "full stack", "fullstack", "web developer",
				"golang", "python developer", "java developer", "mobile engineer", "android", "ios", "développeur", "softwareentwickler",
			},
			[]string{
				"golang", "rust", "python", "java", "kotlin", "typescript", "javascript", "react", "vue", "node.js", "php", "symfony", "c++", "c#", ".net", "ruby",
				"swift", "postgresql", "graphql", "docker", "kubernetes",
			},
		},
		{
			"Security",
			[]string{
				"security engineer", "security analyst", "security architect", "security operations", "cybersecurity", "cyber security", "soc analyst", "pentester",
				"penetration tester", "application security", "cloud security", "infrastructure security", "detection engineer", "incident response", "red team",
			},
			[]string{"siem", "soc", "iso 27001", "pentest", "vulnerability", "threat", "iam", "zero trust", "owasp", "cloud", "kubernetes", "python", "linux"},
		},
		{
			"Data and AI",
			[]string{
				"data engineer", "data scientist", "data analyst", "analytics engineer", "machine learning", "ml engineer", "mlops", "ai engineer", "data platform",
				"research engineer", "database engineer", "database administrator",
			},
			[]string{"python", "sql", "spark", "airflow", "dbt", "snowflake", "bigquery", "databricks", "kafka", "pytorch", "llm", "postgresql", "kubernetes", "tableau"},
		},
		{
			"Systems, network and support",
			[]string{
				"system administrator", "systems administrator", "sysadmin", "system engineer", "systems engineer", "network engineer", "network administrator",
				"linux engineer", "linux administrator", "it support", "it administrator", "support engineer", "technical support", "it engineer", "it specialist",
				"administrateur système", "ingénieur système", "systemadministrator",
			},
			[]string{"linux", "windows", "active directory", "vmware", "proxmox", "cisco", "dns", "vpn", "ansible", "bash", "powershell", "azure", "microsoft 365"},
		},
	} {
		f := Default()
		f.Titles, f.Skills = p.titles, p.skills
		out = append(out, Preset{p.name, f})
	}
	return out
}

func words(name string, in []string, limit int) ([]string, error) {
	out := []string{}
	for _, w := range in {
		w = strings.ToLower(Line(w, 60))
		if len(Norm(w)) > 1 && !slices.Contains(out, w) {
			out = append(out, w)
		}
	}
	if len(out) > limit {
		return nil, fmt.Errorf("Use %d %s at most.", limit, name)
	}
	return out, nil
}

// Clean checks what someone typed.
func (f *Filter) Clean() error {
	var err error
	for _, l := range []struct {
		name  string
		list  *[]string
		limit int
	}{{"job titles", &f.Titles, 30}, {"skills", &f.Skills, 60}, {"words to leave out", &f.Without, 40}, {"towns", &f.Towns, 20}} {
		if *l.list, err = words(l.name, *l.list, l.limit); err != nil {
			return err
		}
	}
	if len(f.Titles) == 0 {
		return errors.New("Give at least one job title.")
	}
	for _, l := range []struct {
		list  *[]string
		known []string
	}{{&f.Places, Choices()}, {&f.Levels, Levels}, {&f.Types, Types}} {
		out := []string{}
		for _, v := range *l.list {
			if !slices.Contains(l.known, v) {
				return fmt.Errorf("%q isn't in the list.", Line(v, 40))
			}
			if !slices.Contains(out, v) {
				out = append(out, v)
			}
		}
		*l.list = out
	}
	if f.MinSkills < 0 || f.MinSkills > len(f.Skills) {
		return errors.New("You ask for more skills than you list.")
	}
	if f.Salary < 0 || f.Salary > 1_000_000 {
		return errors.New("Check the salary.")
	}
	if !slices.Contains([]string{"", NoJapanese, SomeJapanese}, f.Japanese) {
		return errors.New("Choose how much Japanese the job may need.")
	}
	if f.Zone != "" {
		if _, err := time.LoadLocation(f.Zone); err != nil || f.Zone == "Local" {
			return errors.New("That time zone isn't known. Use one like Europe/Paris.")
		}
	}
	return nil
}

// Titled tells whether the title alone fits.
func (f Filter) Titled(title string) bool {
	t := Norm(title)
	return hasAny(t, f.Titles...) && !hasAny(t, f.Without...)
}

// Match tells whether a job fits, and the skills it asks for. What a job
// doesn't say never leaves it out, except its salary when Paid is set.
func (f Filter) Match(j Job, now time.Time) ([]string, bool) {
	if !f.Titled(j.Title) || (f.Remote && !j.Remote) || (!f.General && j.general()) {
		return nil, false
	}
	if !j.Remote && len(f.Towns) > 0 && !hasAny(Norm(j.Where), f.Towns...) {
		return nil, false
	}
	if len(f.Places) > 0 && len(j.Places) > 0 && !slices.ContainsFunc(f.Places, func(p string) bool { return open(j.Places, p) }) {
		return nil, false
	}
	// Jobs that don't say their level are rarely for beginners.
	if len(f.Levels) == 1 && f.Levels[0] == "junior" && j.Level == "" {
		return nil, false
	}
	if (len(f.Levels) > 0 && j.Level != "" && !slices.Contains(f.Levels, j.Level)) ||
		(len(f.Types) > 0 && j.Type != "" && !slices.Contains(f.Types, j.Type)) {
		return nil, false
	}
	if !j.speaks(f.Japanese) || (f.Move && j.Abroad != Helps) {
		return nil, false
	}
	pay := j.Salary.Euros()
	if (f.Paid && pay == 0) || (pay > 0 && pay < f.Salary) {
		return nil, false
	}
	if f.Zone != "" && len(j.Zones) > 0 {
		if l, err := time.LoadLocation(f.Zone); err == nil {
			_, offset := now.In(l).Zone()
			if !slices.Contains(j.Zones, float64(offset)/3600) {
				return nil, false
			}
		}
	}
	text := Norm(j.Title + " \n " + j.Text)
	skills := []string{}
	for _, s := range f.Skills {
		if Has(text, s) {
			skills = append(skills, s)
		}
	}
	// A source without descriptions can't show its skills.
	return skills, len(skills) >= f.MinSkills || j.Text == ""
}
