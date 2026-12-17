package restapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCORS(t *testing.T) {
	origins := []string{"https://frontend.example"}
	called := false
	handler := CORS(
		origins,
	)(
		http.HandlerFunc(
			func(w http.ResponseWriter, r *http.Request) { called = true; w.WriteHeader(http.StatusAccepted) },
		),
	)
	origins[0] = "https://changed.example"
	tests := []struct {
		name, method, origin, requestMethod, headers string
		status                                       int
		allow                                        string
		call                                         bool
	}{
		{
			"trusted",
			"GET",
			"https://frontend.example",
			"",
			"",
			202,
			"https://frontend.example",
			true,
		},
		{"untrusted", "GET", "https://evil.example", "", "", 202, "", true},
		{"no origin", "GET", "", "", "", 202, "", true},
		{"prefix mismatch", "GET", "https://frontend.example.evil", "", "", 202, "", true},
		{
			"preflight post",
			"OPTIONS",
			"https://frontend.example",
			"POST",
			"content-type, x-vmlc-csrf",
			204,
			"https://frontend.example",
			false,
		},
		{
			"preflight csrf case insensitive",
			"OPTIONS",
			"https://frontend.example",
			"POST",
			"X-VmLc-CsRf",
			204,
			"https://frontend.example",
			false,
		},
		{
			"preflight csrf and forbidden header",
			"OPTIONS",
			"https://frontend.example",
			"POST",
			"x-vmlc-csrf, authorization",
			403,
			"",
			false,
		},
		{
			"preflight request id",
			"OPTIONS",
			"https://frontend.example",
			"POST",
			"X-ReQuEsT-Id",
			204,
			"https://frontend.example",
			false,
		},
		{
			"preflight get",
			"OPTIONS",
			"https://frontend.example",
			"GET",
			"",
			204,
			"https://frontend.example",
			false,
		},
		{
			"untrusted preflight",
			"OPTIONS",
			"https://evil.example",
			"POST",
			"content-type",
			403,
			"",
			false,
		},
		{"bad method", "OPTIONS", "https://frontend.example", "DELETE", "", 403, "", false},
		{
			"bad header",
			"OPTIONS",
			"https://frontend.example",
			"POST",
			"content-type, authorization",
			403,
			"",
			false,
		},
		{
			"ordinary options",
			"OPTIONS",
			"https://frontend.example",
			"",
			"",
			202,
			"https://frontend.example",
			true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			called = false
			req := httptest.NewRequest(tt.method, "/", nil)
			if tt.origin != "" {
				req.Header.Set("Origin", tt.origin)
			}
			if tt.requestMethod != "" {
				req.Header.Set("Access-Control-Request-Method", tt.requestMethod)
			}
			if tt.headers != "" {
				req.Header.Set("Access-Control-Request-Headers", tt.headers)
			}
			w := httptest.NewRecorder()
			handler.ServeHTTP(w, req)
			if w.Code != tt.status || w.Header().Get("Access-Control-Allow-Origin") != tt.allow ||
				called != tt.call {
				t.Fatalf("status %d, headers %v, called %v", w.Code, w.Header(), called)
			}
			vary := strings.Join(w.Header().Values("Vary"), ",")
			if !strings.Contains(vary, "Origin") {
				t.Fatal("missing Vary Origin")
			}
			if tt.requestMethod != "" &&
				(!strings.Contains(vary, "Access-Control-Request-Method") || !strings.Contains(vary, "Access-Control-Request-Headers")) {
				t.Fatal("missing preflight Vary")
			}
			if tt.call && tt.allow != "" &&
				w.Header().Get("Access-Control-Expose-Headers") != "X-Request-ID" {
				t.Fatal("missing exposed request ID")
			}
			if tt.allow == "" && w.Header().Get("Access-Control-Expose-Headers") != "" {
				t.Fatal("exposed header to untrusted origin")
			}
			if w.Header().Get("Access-Control-Allow-Credentials") != "" {
				t.Fatal("credentials allowed")
			}
			if tt.status == 204 &&
				(w.Header().Get("Access-Control-Allow-Methods") != "GET, POST" || w.Header().Get("Access-Control-Allow-Headers") != "Content-Type, X-VMLC-CSRF, X-Request-ID") {
				t.Fatal("missing preflight policy")
			}
		})
	}
}

func TestCORSEmptyOrigins(t *testing.T) {
	h := CORS(nil)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	r := httptest.NewRequest("GET", "/", nil)
	r.Header.Set("Origin", "https://example.com")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Fatal("unexpected allowed origin")
	}
}
