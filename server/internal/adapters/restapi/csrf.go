package restapi

import (
	"encoding/json"
	"mime"
	"net/http"
	"net/url"
	"strings"
)

// CSRF protects unsafe API requests using trusted origins and a non-simple header.
func (a *API) CSRF(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, "/api/") ||
			r.Method == http.MethodGet ||
			r.Method == http.MethodHead ||
			r.Method == http.MethodOptions ||
			r.Method == http.MethodTrace {
			next.ServeHTTP(w, r)
			return
		}

		origin := ""
		origins := r.Header.Values("Origin")
		if len(origins) == 1 {
			origin = origins[0]
		} else if len(origins) == 0 {
			referers := r.Header.Values("Referer")
			if len(referers) == 1 {
				u, err := url.Parse(referers[0])
				if err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Host != "" &&
					u.User == nil &&
					u.Opaque == "" {
					origin = u.Scheme + "://" + u.Host
				}
			}
		}
		trusted := false
		for _, allowed := range a.trustedOrigins {
			if origin != "" && origin != "*" && origin == allowed {
				trusted = true
				break
			}
		}
		csrf := r.Header.Values("X-VMLC-CSRF")
		contentTypes := r.Header.Values("Content-Type")
		jsonContent := false
		if len(contentTypes) == 1 {
			mediaType, _, err := mime.ParseMediaType(contentTypes[0])
			jsonContent = err == nil && mediaType == "application/json"
		}
		if !trusted || len(csrf) != 1 || csrf[0] != "1" || !jsonContent {
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.Header().Set("Cache-Control", "no-store")
			w.WriteHeader(http.StatusForbidden)
			_ = json.NewEncoder(w).
				Encode(map[string]string{"message": "This request is not allowed. Reload the page and try again."})
			return
		}
		next.ServeHTTP(w, r)
	})
}
