// Package ports defines the application's top-level persistence port.
package ports

import "github.com/verboheit/vmlc/server/internal/ports/waitlist"

// Database exposes the configured persistence interfaces.
type Database interface {
	Waitlist() waitlist.DB
}
