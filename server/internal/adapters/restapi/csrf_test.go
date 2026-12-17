package restapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCSRF(t *testing.T) {
	api := New(
		Dependencies{
			TrustedOrigins: []string{"https://frontend.example", "http://localhost:3000", "*"},
		},
	)
	tests := []struct {
		name, method, path                      string
		origins, referers, tokens, contentTypes []string
		allowed                                 bool
	}{
		{
			name:         "valid origin",
			method:       "POST",
			path:         "/api/waitlist",
			origins:      []string{"https://frontend.example"},
			tokens:       []string{"1"},
			contentTypes: []string{"application/json"},
			allowed:      true,
		},
		{
			name:         "valid referer",
			method:       "PUT",
			path:         "/api/item",
			referers:     []string{"http://localhost:3000/path?q=1"},
			tokens:       []string{"1"},
			contentTypes: []string{"application/json; charset=utf-8"},
			allowed:      true,
		},
		{
			name:         "delete valid",
			method:       "DELETE",
			path:         "/api/item",
			origins:      []string{"https://frontend.example"},
			tokens:       []string{"1"},
			contentTypes: []string{"Application/JSON"},
			allowed:      true,
		},
		{
			name:         "missing origin",
			method:       "POST",
			path:         "/api/item",
			tokens:       []string{"1"},
			contentTypes: []string{"application/json"},
		},
		{
			name:         "untrusted origin",
			method:       "POST",
			path:         "/api/item",
			origins:      []string{"https://evil.example"},
			referers:     []string{"https://frontend.example/path"},
			tokens:       []string{"1"},
			contentTypes: []string{"application/json"},
		},
		{
			name:         "empty origin does not fall back",
			method:       "POST",
			path:         "/api/item",
			origins:      []string{""},
			referers:     []string{"https://frontend.example"},
			tokens:       []string{"1"},
			contentTypes: []string{"application/json"},
		},
		{
			name:         "multiple origins",
			method:       "POST",
			path:         "/api/item",
			origins:      []string{"https://frontend.example", "https://frontend.example"},
			tokens:       []string{"1"},
			contentTypes: []string{"application/json"},
		},
		{
			name:         "origin list",
			method:       "POST",
			path:         "/api/item",
			origins:      []string{"https://frontend.example https://evil.example"},
			tokens:       []string{"1"},
			contentTypes: []string{"application/json"},
		},
		{
			name:         "origin prefix attack",
			method:       "POST",
			path:         "/api/item",
			origins:      []string{"https://frontend.example.evil"},
			tokens:       []string{"1"},
			contentTypes: []string{"application/json"},
		},
		{
			name:         "wildcard not trusted",
			method:       "POST",
			path:         "/api/item",
			origins:      []string{"*"},
			tokens:       []string{"1"},
			contentTypes: []string{"application/json"},
		},
		{
			name:         "referer userinfo",
			method:       "POST",
			path:         "/api/item",
			referers:     []string{"https://frontend.example@evil.example/"},
			tokens:       []string{"1"},
			contentTypes: []string{"application/json"},
		},
		{
			name:         "multiple referers",
			method:       "POST",
			path:         "/api/item",
			referers:     []string{"https://frontend.example/", "https://frontend.example/"},
			tokens:       []string{"1"},
			contentTypes: []string{"application/json"},
		},
		{
			name:         "malformed referer",
			method:       "POST",
			path:         "/api/item",
			referers:     []string{"://bad"},
			tokens:       []string{"1"},
			contentTypes: []string{"application/json"},
		},
		{
			name:         "missing token",
			method:       "POST",
			path:         "/api/item",
			origins:      []string{"https://frontend.example"},
			contentTypes: []string{"application/json"},
		},
		{
			name:         "wrong token",
			method:       "POST",
			path:         "/api/item",
			origins:      []string{"https://frontend.example"},
			tokens:       []string{"true"},
			contentTypes: []string{"application/json"},
		},
		{
			name:         "multiple tokens",
			method:       "POST",
			path:         "/api/item",
			origins:      []string{"https://frontend.example"},
			tokens:       []string{"1", "1"},
			contentTypes: []string{"application/json"},
		},
		{
			name:    "missing content type",
			method:  "POST",
			path:    "/api/item",
			origins: []string{"https://frontend.example"},
			tokens:  []string{"1"},
		},
		{
			name:         "wrong content type",
			method:       "POST",
			path:         "/api/item",
			origins:      []string{"https://frontend.example"},
			tokens:       []string{"1"},
			contentTypes: []string{"text/plain"},
		},
		{
			name:         "invalid content type",
			method:       "POST",
			path:         "/api/item",
			origins:      []string{"https://frontend.example"},
			tokens:       []string{"1"},
			contentTypes: []string{"application/json; broken"},
		},
		{
			name:         "multiple content types",
			method:       "POST",
			path:         "/api/item",
			origins:      []string{"https://frontend.example"},
			tokens:       []string{"1"},
			contentTypes: []string{"application/json", "application/json"},
		},
		{name: "safe get", method: "GET", path: "/api/item", allowed: true},
		{name: "safe head", method: "HEAD", path: "/api/item", allowed: true},
		{name: "safe options", method: "OPTIONS", path: "/api/item", allowed: true},
		{name: "safe trace", method: "TRACE", path: "/api/item", allowed: true},
		{name: "other path", method: "POST", path: "/other", allowed: true},
		{name: "api prefix boundary", method: "POST", path: "/apix/item", allowed: true},
		{name: "unknown method unsafe", method: "CUSTOM", path: "/api/item"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			called := false
			h := api.CSRF(
				http.HandlerFunc(
					func(w http.ResponseWriter, r *http.Request) { called = true; w.WriteHeader(http.StatusNoContent) },
				),
			)
			r := httptest.NewRequest(tt.method, tt.path, nil)
			for _, v := range tt.origins {
				r.Header.Add("Origin", v)
			}
			for _, v := range tt.referers {
				r.Header.Add("Referer", v)
			}
			for _, v := range tt.tokens {
				r.Header.Add("X-VMLC-CSRF", v)
			}
			for _, v := range tt.contentTypes {
				r.Header.Add("Content-Type", v)
			}
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if tt.allowed {
				if !called || w.Code != http.StatusNoContent {
					t.Fatalf("called=%v status=%d", called, w.Code)
				}
				return
			}
			if called || w.Code != http.StatusForbidden ||
				w.Header().Get("Content-Type") != "application/json; charset=utf-8" {
				t.Fatalf("called=%v status=%d headers=%v", called, w.Code, w.Header())
			}
			var body map[string]string
			if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil || body["message"] == "" {
				t.Fatalf("invalid error response %q: %v", w.Body.String(), err)
			}
		})
	}
}
