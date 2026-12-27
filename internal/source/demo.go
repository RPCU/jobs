package source

import (
	"time"

	"github.com/RPCU/jobs/internal/job"
)

// Demo is a list of made-up jobs.
func Demo(now time.Time) []job.Job {
	var out []job.Job
	for i, x := range []struct {
		title, company, where, text, pay, site, url string
		remote                                      bool
	}{
		{"Senior Platform Engineer", "Northwind", "Europe", "Kubernetes, Terraform, GitOps with Argo CD, Prometheus.", "€75,000 - €95,000", "Northwind careers", "https://northwind.example/1", true},
		{"Site Reliability Engineer (m/f/d)", "Contoso", "Worldwide", "Linux, Golang, Kubernetes and Grafana.", "$90k - $120k", "Contoso careers", "https://contoso.example/1", true},
		{"DevOps Engineer", "Initech", "France, Spain, UK", "AWS, Ansible, CI/CD.", "", "Initech careers", "https://initech.example/1", true},
		{"Lead Cloud Architect", "Umbrella", "USA", "Azure and Terraform.", "$160k - $190k", "Hacker News", "https://news.ycombinator.com/1", true},
		{"Kubernetes Administrator", "Globex", "Berlin", "Kubernetes, Ceph, OpenStack.", "", "Globex careers", "https://globex.example/1", false},
		{"Infrastructure Engineer, Storage", "", "Europe", "", "", "EU Remote Jobs", "https://euremotejobs.com/job/1", true},
		{"Backend Developer", "Hooli", "Japan", "Golang and PostgreSQL.", "", "We Work Remotely", "https://weworkremotely.com/1", true},
	} {
		j := job.Job{
			Title: x.title, Company: x.company, Places: job.Places(x.where), Remote: x.remote, Text: x.text, Salary: job.ParsePay(x.pay),
			Type: "full time", Posted: now.Add(-time.Duration(i*i+1) * 5 * time.Hour), Links: []job.Link{{Source: x.site, URL: x.url}},
		}
		j.Where = job.Where(j.Places)
		j.Finish()
		out = append(out, j)
	}
	return out
}
