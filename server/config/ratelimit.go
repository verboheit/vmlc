package config

import (
	"errors"
	"time"
)

// RateLimit configures waitlist signup limits; a zero limit disables them.
type RateLimit struct {
	Waitlist Waitlist `envPrefix:"WAITLIST_"`
}

// Waitlist configures waitlist signup rate limiting.
type Waitlist struct {
	Cap        int           `env:"CAP" envDefault:"0"`
	Window     time.Duration `env:"WINDOW" envDefault:"1m"`
	MaxClients int           `env:"MAX_CLIENTS" envDefault:"10000"`
}

func (cfg RateLimit) validate() error {
	if cfg.Waitlist.Cap < 0 {
		return errors.New("VMLC__RATE_LIMIT_WAITLIST_CAP must be non-negative")
	}
	if cfg.Waitlist.Cap > 0 && (cfg.Waitlist.Window <= 0 || cfg.Waitlist.MaxClients <= 0) {
		return errors.New(
			"VMLC__RATE_LIMIT_WAITLIST_WINDOW and VMLC__RATE_LIMIT_WAITLIST_MAX_CLIENTS must be positive when rate limiting is enabled",
		)
	}
	return nil
}
