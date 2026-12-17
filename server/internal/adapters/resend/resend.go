// Package resend sends waitlist confirmations using the Resend API.
package resend

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/mail"
	"time"

	ports "github.com/verboheit/vmlc/server/internal/ports/waitlist"
)

const endpoint = "https://api.resend.com/emails"

// Config supplies the Resend API key and the sender's email address.
type Config struct {
	APIKey string
	From   string
}

// Client sends waitlist confirmations through Resend.
type Client struct {
	apiKey string
	from   string
	http   http.Client
}

var _ ports.EmailSender = (*Client)(nil)

// NewClient validates the configuration. If client is nil, a ten-second
// timeout is used. An injected client is copied and redirects are disabled.
func NewClient(cfg Config, client *http.Client) (*Client, error) {
	if _, err := mail.ParseAddress(cfg.From); err != nil || cfg.APIKey == "" {
		return nil, errors.New("set RESEND_API_KEY and a valid WAITLIST_FROM address together")
	}
	hc := http.Client{Timeout: 10 * time.Second}
	if client != nil {
		hc = *client
		if hc.Timeout == 0 || hc.Timeout > 10*time.Second {
			hc.Timeout = 10 * time.Second
		}
	}
	hc.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	return &Client{apiKey: cfg.APIKey, from: cfg.From, http: hc}, nil
}

// SendConfirmation sends the same message and idempotency key as the existing
// waitlist mailer. Provider deduplication is time-limited, not exactly-once.
func (c *Client) SendConfirmation(ctx context.Context, confirmationID, recipient string) error {
	payload, err := json.Marshal(map[string]string{
		"from":    c.from,
		"to":      recipient,
		"subject": "You're on the Verboheit waitlist",
		"text":    "You're on the waitlist for the Verboheit Mathematics Competition 4.0.\n\nRegistration opens on 4 January 2027. Visit https://github.com/verboheit/ for updates.\n\nIf you didn't request this, you can ignore this email.",
	})
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(payload))
	if err != nil {
		return err
	}
	// Avoid implicit transport retries; the caller controls retry timing.
	req.GetBody = nil
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Idempotency-Key", "vmlc-waitlist-confirmation/"+confirmationID)
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("email provider returned HTTP %d", resp.StatusCode)
	}
	return nil
}
