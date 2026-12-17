package restapi

import (
	"net/http"
	"strings"
)

// CORS wraps an entire API handler with an exact-origin, non-credentialed CORS policy.
// Origins should be validated using config.Config.Validate before calling CORS.
func CORS(origins []string) func(http.Handler) http.Handler {
	trusted := make(map[string]struct{}, len(origins))
	for _, origin := range origins {
		if origin != "" && origin != "*" {
			trusted[origin] = struct{}{}
		}
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Add("Vary", "Origin")
			preflight := r.Method == http.MethodOptions &&
				r.Header.Get("Access-Control-Request-Method") != ""
			if preflight {
				w.Header().Add("Vary", "Access-Control-Request-Method")
				w.Header().Add("Vary", "Access-Control-Request-Headers")
			}
			origin := r.Header.Get("Origin")
			_, allowed := trusted[origin]
			if preflight {
				method := r.Header.Get("Access-Control-Request-Method")
				if !allowed || (method != http.MethodGet && method != http.MethodPost) ||
					!allowedCORSHeaders(r.Header.Values("Access-Control-Request-Headers")) {
					http.Error(w, "CORS preflight denied", http.StatusForbidden)
					return
				}
				w.Header().Set("Access-Control-Allow-Origin", origin)
				w.Header().Set("Access-Control-Allow-Methods", "GET, POST")
				w.Header().
					Set("Access-Control-Allow-Headers", "Content-Type, X-VMLC-CSRF, X-Request-ID")
				w.WriteHeader(http.StatusNoContent)
				return
			}
			if allowed {
				w.Header().Set("Access-Control-Allow-Origin", origin)
				w.Header().Set("Access-Control-Expose-Headers", "X-Request-ID")
			}
			next.ServeHTTP(w, r)
		})
	}
}

func allowedCORSHeaders(values []string) bool {
	for _, value := range values {
		for h := range strings.SplitSeq(value, ",") {
			if !strings.EqualFold(strings.TrimSpace(h), "content-type") &&
				!strings.EqualFold(strings.TrimSpace(h), "x-vmlc-csrf") &&
				!strings.EqualFold(strings.TrimSpace(h), "x-request-id") {
				return false
			}
		}
	}
	return true
}
