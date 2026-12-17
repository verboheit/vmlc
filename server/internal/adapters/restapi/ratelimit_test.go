package restapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestWaitlistRateLimiter(t *testing.T) {
	middleware, err := NewWaitlistRateLimiter(
		RateLimitPolicy{Limit: 1, Window: time.Hour, MaxClients: 2},
	)
	if err != nil {
		t.Fatal(err)
	}
	h := middleware(
		http.HandlerFunc(
			func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) },
		),
	)
	request := func(method, path, addr, forwarded string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, path, nil)
		r.RemoteAddr = addr
		r.Header.Set("X-Forwarded-For", forwarded)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	if w := request("POST", "/api/waitlist", "192.0.2.1:10", "1.1.1.1"); w.Code != 204 {
		t.Fatal(w.Code)
	}
	w := request("POST", "/api/waitlist", "192.0.2.1:11", "2.2.2.2")
	var body map[string]string
	if w.Code != 429 || w.Header().Get("Retry-After") != "3600" ||
		json.Unmarshal(w.Body.Bytes(), &body) != nil ||
		body["message"] == "" {
		t.Fatalf("response: %d %v %s", w.Code, w.Header(), w.Body)
	}
	if w := request("GET", "/api/waitlist", "192.0.2.1:10", ""); w.Code != 204 {
		t.Fatal(w.Code)
	}
	if w := request("POST", "/other", "192.0.2.1:10", ""); w.Code != 204 {
		t.Fatal(w.Code)
	}
	if w := request("POST", "/api/waitlist", "[::ffff:192.0.2.1]:10", ""); w.Code != 429 {
		t.Fatal(w.Code)
	}
	if w := request("POST", "/api/waitlist", "[2001:db8::1]:10", ""); w.Code != 204 {
		t.Fatal(w.Code)
	}
	if w := request("POST", "/api/waitlist", "192.0.2.3:10", ""); w.Code != 429 {
		t.Fatal(w.Code)
	}
}

func TestWaitlistRateLimiterExpiryAndInvalidPeer(t *testing.T) {
	middleware, err := NewWaitlistRateLimiter(
		RateLimitPolicy{Limit: 1, Window: 20 * time.Millisecond, MaxClients: 1},
	)
	if err != nil {
		t.Fatal(err)
	}
	h := middleware(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {}))
	request := func(addr string) int {
		r := httptest.NewRequest("POST", "/api/waitlist", nil)
		r.RemoteAddr = addr
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w.Code
	}
	if request("invalid") != 200 || request("also invalid") != 429 {
		t.Fatal("invalid peers must share a bucket")
	}
	time.Sleep(40 * time.Millisecond)
	if request("192.0.2.1:1") != 200 {
		t.Fatal("expired slot was not reclaimed")
	}
}

func TestWaitlistRateLimiterConcurrent(t *testing.T) {
	middleware, err := NewWaitlistRateLimiter(
		RateLimitPolicy{Limit: 10, Window: time.Minute, MaxClients: 1},
	)
	if err != nil {
		t.Fatal(err)
	}
	var allowed atomic.Int32
	h := middleware(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { allowed.Add(1) }))
	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("POST", "/api/waitlist", nil))
		}()
	}
	wg.Wait()
	if allowed.Load() != 10 {
		t.Fatalf("allowed %d", allowed.Load())
	}
}

func TestWaitlistRateLimiterConfig(t *testing.T) {
	for _, cfg := range []RateLimitPolicy{{Limit: -1}, {Limit: 1}, {Limit: 1, Window: time.Second}} {
		if _, err := NewWaitlistRateLimiter(cfg); err == nil {
			t.Fatalf("accepted %+v", cfg)
		}
	}
	m, err := NewWaitlistRateLimiter(RateLimitPolicy{})
	if err != nil {
		t.Fatal(err)
	}
	w := httptest.NewRecorder()
	m(
		http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(204) }),
	).ServeHTTP(w, httptest.NewRequest("POST", "/api/waitlist", nil))
	if w.Code != 204 {
		t.Fatal(w.Code)
	}
}

func TestRateLimiterIndependentRoutes(t *testing.T) {
	policy := RateLimitPolicy{Limit: 1, Window: time.Minute, MaxClients: 10}
	first, err := NewRateLimiter(policy, http.MethodPost, "/api/first")
	if err != nil {
		t.Fatal(err)
	}
	second, err := NewRateLimiter(policy, http.MethodPost, "/api/second")
	if err != nil {
		t.Fatal(err)
	}
	handler := first(
		second(
			http.HandlerFunc(
				func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) },
			),
		),
	)
	for _, tc := range []struct {
		method, path string
		status       int
	}{
		{http.MethodPost, "/api/first", 204}, {http.MethodPost, "/api/first", 429},
		{http.MethodPost, "/api/second", 204}, {http.MethodPost, "/api/second", 429},
		{http.MethodGet, "/api/first", 204}, {http.MethodPost, "/api/other", 204},
	} {
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest(tc.method, tc.path, nil))
		if w.Code != tc.status {
			t.Errorf("%s %s: got %d want %d", tc.method, tc.path, w.Code, tc.status)
		}
	}
	for _, tc := range []struct{ method, path string }{{"", "/x"}, {"POST", "x"}} {
		if _, err := NewRateLimiter(policy, tc.method, tc.path); err == nil {
			t.Errorf("accepted invalid route %+v", tc)
		}
	}
}
