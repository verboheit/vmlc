package restapi

import (
	"errors"
	"net"
	"net/http"
	"net/netip"
	"strconv"
	"sync"
	"time"
)

// RateLimitPolicy limits each peer per fixed window; zero disables the policy.
type RateLimitPolicy struct {
	Limit      int
	Window     time.Duration
	MaxClients int
}

type rateEntry struct {
	count int
	until time.Time
}

// NewWaitlistRateLimiter limits signup requests using the shared rate limiter.
func NewWaitlistRateLimiter(cfg RateLimitPolicy) (HTTPMiddleware, error) {
	return NewRateLimiter(cfg, http.MethodPost, "/api/waitlist")
}

// NewRateLimiter limits one exact method and path. Each limiter has its own
// bounded peer table. Proxy headers are ignored; invalid peers share a bucket.
// When the table is full, unknown peers are rejected until a slot expires.
func NewRateLimiter(cfg RateLimitPolicy, method, path string) (HTTPMiddleware, error) {
	if method == "" || path == "" || path[0] != '/' {
		return nil, errors.New("invalid rate limit route")
	}
	if cfg.Limit < 0 || (cfg.Limit > 0 && (cfg.Window <= 0 || cfg.MaxClients <= 0)) {
		return nil, errors.New("invalid rate limit configuration")
	}
	if cfg.Limit == 0 {
		return func(next http.Handler) http.HandlerFunc { return next.ServeHTTP }, nil
	}
	var mu sync.Mutex
	clients := make(map[netip.Addr]rateEntry)
	return func(next http.Handler) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if r.Method != method || r.URL.Path != path {
				next.ServeHTTP(w, r)
				return
			}
			host, _, err := net.SplitHostPort(r.RemoteAddr)
			var peer netip.Addr
			if err == nil {
				peer, _ = netip.ParseAddr(host)
				peer = peer.Unmap()
			}
			mu.Lock()
			now := time.Now()
			entry, exists := clients[peer]
			if exists && !now.Before(entry.until) {
				delete(clients, peer)
				exists = false
			}
			var retry time.Duration
			if !exists {
				if len(clients) >= cfg.MaxClients {
					var earliest time.Time
					for key, candidate := range clients {
						if !now.Before(candidate.until) {
							delete(clients, key)
						} else if earliest.IsZero() || candidate.until.Before(earliest) {
							earliest = candidate.until
						}
					}
					if len(clients) >= cfg.MaxClients {
						retry = earliest.Sub(now)
					}
				}
				if retry == 0 {
					entry = rateEntry{until: now.Add(cfg.Window)}
				}
			} else if entry.count >= cfg.Limit {
				retry = entry.until.Sub(now)
			}
			if retry == 0 {
				entry.count++
				clients[peer] = entry
			}
			mu.Unlock()
			if retry > 0 {
				seconds := retry / time.Second
				if retry%time.Second != 0 {
					seconds++
				}
				w.Header().Set("Retry-After", strconv.FormatInt(int64(seconds), 10))
				w.Header().Set("Content-Type", "application/json; charset=utf-8")
				w.Header().Set("Cache-Control", "no-store")
				w.WriteHeader(http.StatusTooManyRequests)
				_, _ = w.Write(
					[]byte("{\"message\":\"Too many requests. Please try again later.\"}\n"),
				)
				return
			}
			next.ServeHTTP(w, r)
		}
	}, nil
}
