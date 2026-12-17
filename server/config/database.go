package config

import "errors"

// Database configures the PostgreSQL connection.
type Database struct {
	URL string `env:"URL"`
}

func (cfg Database) validate() error {
	if cfg.URL == "" {
		return errors.New("set VMLC__DATABASE_URL to a PostgreSQL connection string")
	}
	return nil
}
