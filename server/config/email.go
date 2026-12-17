package config

import (
	"errors"
	"net/mail"
)

// Email configures optional waitlist confirmation emails.
type Email struct {
	ResendAPIKey string `env:"RESEND_API_KEY"`
	WaitlistFrom string `env:"WAITLIST_FROM"`
}

func (cfg Email) validate() error {
	if cfg.ResendAPIKey != "" || cfg.WaitlistFrom != "" {
		if _, err := mail.ParseAddress(cfg.WaitlistFrom); err != nil || cfg.ResendAPIKey == "" {
			return errors.New(
				"set VMLC__EMAIL_RESEND_API_KEY and a valid VMLC__EMAIL_WAITLIST_FROM address together",
			)
		}
	}
	return nil
}
