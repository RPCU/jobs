// Package config reads the JOBS_* environment variables.
package config

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"
	_ "time/tzdata" // the image has no time zone files
)

// Config is the validated configuration.
type Config struct {
	// Port is LISTEN_PORT: Kubernetes sets JOBS_PORT=tcp://… itself for a
	// Service named jobs.
	Port string
	// Demo serves made-up jobs from memory, without login.
	Demo bool
	// DataFile holds the bots. The jobs that were found are next to it.
	DataFile string
	// Location is the time zone of the bots that post once a day.
	Location *time.Location

	// PublicURL is the address users open, e.g. https://jobs.example.
	PublicURL    string
	Issuer       string
	ClientID     string
	ClientSecret string
	// AdminGroup shares the bots of the team. Everyone else has their own.
	AdminGroup string
}

// Load reads the configuration and reports every problem at once.
func Load(getenv func(string) string) (Config, error) {
	get := func(name, fallback string) string {
		if v := strings.TrimSpace(getenv("JOBS_" + name)); v != "" {
			return v
		}
		return fallback
	}
	c := Config{
		Port:         get("LISTEN_PORT", "8080"),
		Demo:         get("DEMO", "false") == "true",
		DataFile:     get("DATA_FILE", "/data/jobs.json"),
		PublicURL:    strings.TrimRight(get("PUBLIC_URL", ""), "/"),
		Issuer:       strings.TrimRight(get("OIDC_ISSUER", ""), "/"),
		ClientID:     get("OIDC_CLIENT_ID", ""),
		ClientSecret: get("OIDC_CLIENT_SECRET", ""),
		AdminGroup:   get("ADMIN_GROUP", ""),
	}
	var errs []error
	var err error
	if c.Location, err = time.LoadLocation(get("TIMEZONE", "Europe/Paris")); err != nil {
		errs = append(errs, fmt.Errorf("JOBS_TIMEZONE: %w", err))
	}
	if c.Demo {
		return c, errors.Join(errs...)
	}
	for _, r := range []struct{ name, value string }{
		{"PUBLIC_URL", c.PublicURL},
		{"OIDC_ISSUER", c.Issuer},
		{"OIDC_CLIENT_ID", c.ClientID},
		{"OIDC_CLIENT_SECRET", c.ClientSecret},
		{"ADMIN_GROUP", c.AdminGroup},
	} {
		if r.value == "" {
			errs = append(errs, fmt.Errorf("JOBS_%s is required", r.name))
		}
	}
	for _, r := range []struct{ name, value string }{{"PUBLIC_URL", c.PublicURL}, {"OIDC_ISSUER", c.Issuer}} {
		if u, err := url.Parse(r.value); r.value != "" && (err != nil || u.Scheme != "https" || u.Host == "") {
			errs = append(errs, fmt.Errorf("JOBS_%s must be an https:// address", r.name))
		}
	}
	return c, errors.Join(errs...)
}
