package config

import (
	"reflect"
	"strings"
	"testing"
)

func TestLoad(t *testing.T) {
	for _, key := range []string{"VMLC__DATABASE_URL", "VMLC__HTTP_ADDR", "VMLC__EMAIL_RESEND_API_KEY", "VMLC__EMAIL_WAITLIST_FROM", "VMLC__HTTP_CORS_TRUSTED_ORIGINS", "VMLC__RATE_LIMIT_WAITLIST_CAP", "VMLC__RATE_LIMIT_WAITLIST_WINDOW", "VMLC__RATE_LIMIT_WAITLIST_MAX_CLIENTS"} {
		t.Setenv(key, "")
	}
	t.Setenv("VMLC__DATABASE_URL", "postgres://localhost/db")
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.HTTP.Addr != "127.0.0.1:8080" || len(cfg.HTTP.CORS.TrustedOrigins) != 0 ||
		cfg.RateLimit.Waitlist.Cap != 0 ||
		cfg.RateLimit.Waitlist.Window.String() != "1m0s" ||
		cfg.RateLimit.Waitlist.MaxClients != 10000 {
		t.Fatalf("unexpected config: %+v", cfg)
	}
	t.Setenv("VMLC__HTTP_ADDR", ":9090")
	t.Setenv("VMLC__EMAIL_RESEND_API_KEY", "test-key")
	t.Setenv("VMLC__EMAIL_WAITLIST_FROM", "Example <test@example.com>")
	t.Setenv("VMLC__HTTP_CORS_TRUSTED_ORIGINS", " https://example.com, http://localhost:3000 ")
	cfg, err = Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.HTTP.Addr != ":9090" || cfg.Email.ResendAPIKey != "test-key" ||
		cfg.Email.WaitlistFrom != "Example <test@example.com>" ||
		!reflect.DeepEqual(
			cfg.HTTP.CORS.TrustedOrigins,
			Origins{"https://example.com", "http://localhost:3000"},
		) {
		t.Fatalf("unexpected config: %+v", cfg)
	}
	t.Setenv("VMLC__HTTP_CORS_TRUSTED_ORIGINS", "   ")
	if cfg, err = Load(); err != nil || len(cfg.HTTP.CORS.TrustedOrigins) != 0 {
		t.Fatalf("whitespace origins: %+v %v", cfg, err)
	}
	t.Setenv("VMLC__HTTP_CORS_TRUSTED_ORIGINS", "https://example.com,")
	if _, err := Load(); err == nil {
		t.Fatal("expected empty list entry to fail")
	}
}

func TestLegacyVariablesIgnored(t *testing.T) {
	for _, key := range []string{"VMLC__DATABASE_URL", "VMLC__HTTP_ADDR", "VMLC__HTTP_CORS_TRUSTED_ORIGINS", "VMLC__EMAIL_RESEND_API_KEY", "VMLC__EMAIL_WAITLIST_FROM", "VMLC__RATE_LIMIT_WAITLIST_CAP", "VMLC__RATE_LIMIT_WAITLIST_WINDOW", "VMLC__RATE_LIMIT_WAITLIST_MAX_CLIENTS"} {
		t.Setenv(key, "")
	}
	for _, key := range []string{"DATABASE_URL", "HTTP_ADDR", "CORS_TRUSTED_ORIGINS", "RESEND_API_KEY", "WAITLIST_FROM", "WAITLIST_RATE_CAP", "WAITLIST_RATE_WINDOW", "WAITLIST_RATE_MAX_CLIENTS"} {
		t.Setenv(key, "invalid")
	}
	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "VMLC__DATABASE_URL") {
		t.Fatalf("legacy database URL should be ignored: %v", err)
	}
	t.Setenv("VMLC__DATABASE_URL", "db")
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.HTTP.Addr != "127.0.0.1:8080" || len(cfg.HTTP.CORS.TrustedOrigins) != 0 ||
		cfg.Email != (Email{}) ||
		cfg.RateLimit.Waitlist.Cap != 0 ||
		cfg.RateLimit.Waitlist.Window.String() != "1m0s" ||
		cfg.RateLimit.Waitlist.MaxClients != 10000 {
		t.Fatalf("legacy variables affected config: %+v", cfg)
	}
}

func TestWaitlistRateConfig(t *testing.T) {
	t.Setenv("VMLC__DATABASE_URL", "db")
	t.Setenv("VMLC__EMAIL_RESEND_API_KEY", "")
	t.Setenv("VMLC__EMAIL_WAITLIST_FROM", "")
	t.Setenv("VMLC__HTTP_CORS_TRUSTED_ORIGINS", "")
	t.Setenv("VMLC__RATE_LIMIT_WAITLIST_CAP", "0")
	t.Setenv("VMLC__RATE_LIMIT_WAITLIST_WINDOW", "1m")
	t.Setenv("VMLC__RATE_LIMIT_WAITLIST_MAX_CLIENTS", "10000")
	cfg, err := Load()
	if err != nil || cfg.RateLimit.Waitlist.Cap != 0 {
		t.Fatalf("default: %+v %v", cfg, err)
	}
	t.Setenv("VMLC__RATE_LIMIT_WAITLIST_CAP", "5")
	t.Setenv("VMLC__RATE_LIMIT_WAITLIST_WINDOW", "2m")
	t.Setenv("VMLC__RATE_LIMIT_WAITLIST_MAX_CLIENTS", "42")
	cfg, err = Load()
	if err != nil || cfg.RateLimit.Waitlist.Cap != 5 ||
		cfg.RateLimit.Waitlist.Window.String() != "2m0s" ||
		cfg.RateLimit.Waitlist.MaxClients != 42 {
		t.Fatalf("configured: %+v %v", cfg, err)
	}
	for _, tt := range []struct{ key, value string }{{"VMLC__RATE_LIMIT_WAITLIST_CAP", "bad"}, {"VMLC__RATE_LIMIT_WAITLIST_CAP", "-1"}, {"VMLC__RATE_LIMIT_WAITLIST_WINDOW", "bad"}, {"VMLC__RATE_LIMIT_WAITLIST_WINDOW", "0s"}, {"VMLC__RATE_LIMIT_WAITLIST_MAX_CLIENTS", "bad"}, {"VMLC__RATE_LIMIT_WAITLIST_MAX_CLIENTS", "0"}} {
		t.Run(tt.key+tt.value, func(t *testing.T) {
			t.Setenv(tt.key, tt.value)
			if _, err := Load(); err == nil || !strings.Contains(err.Error(), tt.key) {
				t.Fatalf("got %v, want error naming %s", err, tt.key)
			}
		})
	}
}

func TestValidate(t *testing.T) {
	tests := []struct {
		name string
		cfg  Config
		want string
	}{
		{"valid", Config{Database: Database{URL: "postgres://localhost/db"}}, ""},
		{"missing database", Config{}, "VMLC__DATABASE_URL"},
		{
			"missing sender",
			Config{Database: Database{URL: "db"}, Email: Email{ResendAPIKey: "key"}},
			"VMLC__EMAIL_WAITLIST_FROM",
		},
		{
			"missing key",
			Config{Database: Database{URL: "db"}, Email: Email{WaitlistFrom: "test@example.com"}},
			"VMLC__EMAIL_RESEND_API_KEY",
		},
		{
			"invalid sender",
			Config{
				Database: Database{URL: "db"},
				Email:    Email{ResendAPIKey: "key", WaitlistFrom: "invalid"},
			},
			"VMLC__EMAIL_WAITLIST_FROM",
		},
		{
			"valid mail",
			Config{
				Database: Database{URL: "db"},
				Email:    Email{ResendAPIKey: "key", WaitlistFrom: "test@example.com"},
			},
			"",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.cfg.Validate()
			if tt.want == "" && err != nil {
				t.Fatal(err)
			}
			if tt.want != "" && (err == nil || !strings.Contains(err.Error(), tt.want)) {
				t.Fatalf("got %v, want %q", err, tt.want)
			}
		})
	}
}

func TestValidateJoinsComponentErrors(t *testing.T) {
	cfg := Config{
		HTTP:      HTTP{CORS: CORS{TrustedOrigins: Origins{"*"}}},
		Email:     Email{ResendAPIKey: "key"},
		RateLimit: RateLimit{Waitlist: Waitlist{Cap: -1}},
	}
	err := cfg.Validate()
	for _, want := range []string{"VMLC__DATABASE_URL", "VMLC__HTTP_CORS_TRUSTED_ORIGINS", "VMLC__EMAIL_WAITLIST_FROM", "VMLC__RATE_LIMIT_WAITLIST_CAP"} {
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("Validate() = %v, want %s", err, want)
		}
	}
}

func TestOrigins(t *testing.T) {
	for _, tt := range []struct {
		origin string
		valid  bool
	}{
		{"https://example.com", true}, {"https://example.com:8443", true}, {"http://localhost:3000", true}, {"https://[::1]:443", true},
		{"*", false}, {"https://*.example.com", false}, {"http://example.com", false}, {"http://localhost.evil.com", false}, {"null", false}, {"", false}, {"https://example.com/", false}, {"https://example.com?q=x", false}, {"https://example.com#", false}, {"https://user@example.com", false}, {"https://example.com:99999", false}, {"https://example.com:", false},
	} {
		t.Run(tt.origin, func(t *testing.T) {
			err := (Config{Database: Database{URL: "db"}, HTTP: HTTP{CORS: CORS{TrustedOrigins: Origins{tt.origin}}}}).Validate()
			if (err == nil) != tt.valid {
				t.Fatalf("Validate() = %v", err)
			}
		})
	}
}
