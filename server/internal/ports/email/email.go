// Package email defines the port for submitting rendered email messages.
package email

import "context"

// Message is a rendered email. SendKey must remain stable for retries of the
// same message; provider deduplication is time-limited.
type Message struct {
	To      string
	Subject string
	Text    string
	SendKey string
}

// Sender submits an email without managing retries.
type Sender interface {
	SendEmail(ctx context.Context, message Message) error
}
