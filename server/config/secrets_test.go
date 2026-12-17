package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSecretFiles(t *testing.T) {
	t.Setenv("VMLC__DATABASE_URL", "direct-db")
	t.Setenv("VMLC__EMAIL_RESEND_API_KEY", "direct-key")
	t.Setenv("VMLC__EMAIL_WAITLIST_FROM", "test@example.com")
	for _, tc := range []struct{ name, contents string }{
		{"VMLC__DATABASE_URL", "  file-db\n"},
		{"VMLC__EMAIL_RESEND_API_KEY", " file-key\n"},
	} {
		path := filepath.Join(t.TempDir(), "secret")
		if err := os.WriteFile(path, []byte(tc.contents), 0o600); err != nil {
			t.Fatal(err)
		}
		t.Setenv(tc.name+"__FILE", path)
	}
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Database.URL != "file-db" || cfg.Email.ResendAPIKey != "file-key" {
		t.Fatal("secret files did not override direct values")
	}
	t.Setenv("VMLC__EMAIL_RESEND_API_KEY__FILE", "/missing/private-path")
	_, err = Load()
	if err == nil || !strings.Contains(err.Error(), "VMLC__EMAIL_RESEND_API_KEY__FILE") ||
		strings.Contains(err.Error(), "private-path") {
		t.Fatalf("expected redacted secret file error, got %v", err)
	}
}
