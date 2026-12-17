package waitlist

import "context"

// EmailSender sends a waitlist confirmation. The confirmation ID must remain
// stable across retries so the provider can deduplicate them.
type EmailSender interface {
	SendConfirmation(ctx context.Context, confirmationID, recipient string) error
}
