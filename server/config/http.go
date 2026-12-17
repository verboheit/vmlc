package config

import (
	"fmt"
	"net"
	"net/url"
	"strconv"
	"strings"
)

// Origins is a comma-separated list of exact trusted origins.
type Origins []string

// UnmarshalText preserves empty entries for validation while trimming whitespace.
func (origins *Origins) UnmarshalText(text []byte) error {
	value := strings.TrimSpace(string(text))
	if value == "" {
		*origins = nil
		return nil
	}
	entries := strings.Split(value, ",")
	for i := range entries {
		entries[i] = strings.TrimSpace(entries[i])
	}
	*origins = entries
	return nil
}

// HTTP configures the listener and trusted CORS origins.
type HTTP struct {
	Addr string `env:"ADDR" envDefault:"127.0.0.1:8080"`
	CORS CORS   `envPrefix:"CORS_"`
}

// CORS configures trusted cross-origin request origins.
type CORS struct {
	TrustedOrigins Origins `env:"TRUSTED_ORIGINS"`
}

func (cfg HTTP) validate() error {
	for _, origin := range cfg.CORS.TrustedOrigins {
		if !validOrigin(origin) {
			return fmt.Errorf(
				"invalid VMLC__HTTP_CORS_TRUSTED_ORIGINS entry %q: use an exact HTTPS origin or HTTP localhost origin",
				origin,
			)
		}
	}
	return nil
}

func validOrigin(origin string) bool {
	u, err := url.Parse(origin)
	if err != nil || u.Host == "" || u.Opaque != "" || u.User != nil || u.Path != "" ||
		u.RawQuery != "" ||
		u.ForceQuery ||
		u.Fragment != "" ||
		strings.ContainsAny(origin, "*#") {
		return false
	}
	if u.Scheme != "https" && (u.Scheme != "http" || u.Hostname() != "localhost") {
		return false
	}
	host := u.Hostname()
	if host == "" || strings.ContainsAny(host, " %\\") || strings.HasSuffix(u.Host, ":") {
		return false
	}
	if strings.Contains(host, ":") && net.ParseIP(host) == nil {
		return false
	}
	if port := u.Port(); port != "" {
		n, err := strconv.Atoi(port)
		if err != nil || n < 1 || n > 65535 {
			return false
		}
	}
	return true
}
