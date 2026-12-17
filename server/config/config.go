// Package config loads and validates the server's runtime configuration.
package config

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/caarlos0/env/v11"
)

// Config contains the server's runtime settings grouped by component.
type Config struct {
	Database  Database  `envPrefix:"DATABASE_"`
	HTTP      HTTP      `envPrefix:"HTTP_"`
	Email     Email     `envPrefix:"EMAIL_"`
	RateLimit RateLimit `envPrefix:"RATE_LIMIT_"`
}

// Load reads the environment and validates the resulting configuration.
func Load() (Config, error) {
	var cfg Config
	err := env.ParseWithOptions(&cfg, env.Options{Prefix: "VMLC__"})
	if err != nil {
		if agg, ok := errors.AsType[env.AggregateError](err); ok {
			for i, parseErr := range agg.Errors {
				if fieldErr, ok := errors.AsType[env.ParseError](parseErr); ok {
					key := map[string]string{
						"Cap":        "VMLC__RATE_LIMIT_WAITLIST_CAP",
						"Window":     "VMLC__RATE_LIMIT_WAITLIST_WINDOW",
						"MaxClients": "VMLC__RATE_LIMIT_WAITLIST_MAX_CLIENTS",
					}[fieldErr.Name]
					if key != "" {
						agg.Errors[i] = fmt.Errorf("%s: %w", key, parseErr)
					}
				}
			}
			return cfg, agg
		}
		return cfg, err
	}
	for _, secret := range []struct {
		name  string
		value *string
	}{
		{"VMLC__DATABASE_URL", &cfg.Database.URL},
		{"VMLC__EMAIL_RESEND_API_KEY", &cfg.Email.ResendAPIKey},
	} {
		if path := strings.TrimSpace(os.Getenv(secret.name + "__FILE")); path != "" {
			data, readErr := os.ReadFile(path)
			if readErr != nil {
				return Config{}, fmt.Errorf("cannot read %s__FILE", secret.name)
			}
			*secret.value = strings.TrimSpace(string(data))
		}
	}
	return cfg, cfg.Validate()
}

// Validate checks the same startup requirements used by the server.
func (cfg Config) Validate() error {
	return errors.Join(
		cfg.Database.validate(),
		cfg.HTTP.validate(),
		cfg.Email.validate(),
		cfg.RateLimit.validate(),
	)
}
