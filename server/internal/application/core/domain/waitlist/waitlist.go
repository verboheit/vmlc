// Package waitlist defines waitlist signups, their validation rules, and
// confirmation work items.
package waitlist

// WaitlistSignup contains a validated, normalized signup. Phone may be empty.
type WaitlistSignup struct {
	Email    string
	FullName string
	Role     Role
	Phone    string
}

// Confirmation identifies a claimed delivery. ConfirmationID stays the same on retries.
type Confirmation struct {
	ID             int64
	Email          string
	ConfirmationID string
}
