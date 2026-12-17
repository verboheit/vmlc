// Package waitlist defines waitlist signups, their validation rules, and
// welcome email work items.
package waitlist

// WaitlistSignup contains a validated, normalized signup. Phone may be empty.
type WaitlistSignup struct {
	Email    string
	FullName string
	Role     Role
	Phone    string
}

// PendingWelcomeEmail identifies a claimed email. DeliveryID stays the same on retries.
type PendingWelcomeEmail struct {
	ID         int64
	Email      string
	FullName   string
	Role       Role
	DeliveryID string
}
