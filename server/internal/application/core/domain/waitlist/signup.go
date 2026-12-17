package waitlist

import (
	"net/mail"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/nyaruka/phonenumbers"
)

// Role identifies the relationship of a waitlist signup.
type Role string

const (
	RoleParentGuardian Role = "parent_guardian"
	RoleStudent        Role = "student"
)

// WaitlistInput contains the untrusted signup details supplied by a caller.
type WaitlistInput struct {
	Email    string
	FullName string
	Role     Role
	Phone    string
	Country  string
}

// ValidationCode identifies the failed signup rule independently of its message.
type ValidationCode string

const (
	InvalidEmail       ValidationCode = "invalid_email"
	InvalidFullName    ValidationCode = "invalid_full_name"
	InvalidRole        ValidationCode = "invalid_role"
	InvalidPhone       ValidationCode = "invalid_phone"
	InvalidPhoneRegion ValidationCode = "invalid_phone_region"
)

// ValidationError describes a signup validation failure. Error returns the
// existing user-facing message; callers can use Code to classify the failure.
type ValidationError struct {
	Code ValidationCode
}

// Error returns the user-facing message for the validation code.
func (e *ValidationError) Error() string {
	switch e.Code {
	case InvalidEmail:
		return "Enter a valid email address."
	case InvalidFullName:
		return "Enter your full name (up to 200 characters)."
	case InvalidRole:
		return "Choose whether you’re a student or a parent or guardian."
	case InvalidPhone:
		return "Enter a valid phone number."
	case InvalidPhoneRegion:
		return "Enter a valid phone number for the country you selected."
	default:
		return "Check your details and try again."
	}
}

// Allows common phone-number characters; parsing and validation are handled below.
var phoneRegex = regexp.MustCompile(`^\+?[0-9(). -]+$`)

// NormalizeWaitlistSignup validates input and returns the representation to persist.
func NormalizeWaitlistSignup(input WaitlistInput) (WaitlistSignup, error) {
	email := strings.ToLower(strings.TrimSpace(input.Email))
	address, err := mail.ParseAddress(email)
	_, emailDomain, _ := strings.Cut(email, "@")
	if len(email) > 254 ||
		err != nil ||
		address.Address != email ||
		strings.ContainsAny(email, "\" \t\r\n") ||
		!strings.Contains(emailDomain, ".") {
		return WaitlistSignup{}, &ValidationError{Code: InvalidEmail}
	}

	fullName := strings.TrimSpace(input.FullName)
	if fullName == "" ||
		!utf8.ValidString(fullName) ||
		strings.ContainsRune(fullName, 0) ||
		utf8.RuneCountInString(fullName) > 200 {
		return WaitlistSignup{}, &ValidationError{Code: InvalidFullName}
	}

	if input.Role != RoleStudent && input.Role != RoleParentGuardian {
		return WaitlistSignup{}, &ValidationError{Code: InvalidRole}
	}

	phone := strings.TrimSpace(input.Phone)
	if phone != "" {
		if !phoneRegex.MatchString(phone) || len(phone) > 40 {
			return WaitlistSignup{}, &ValidationError{Code: InvalidPhone}
		}
		number, parseErr := phonenumbers.Parse(phone, input.Country)
		if parseErr != nil || !phonenumbers.IsValidNumber(number) ||
			(!strings.HasPrefix(phone, "+") && !phonenumbers.IsValidNumberForRegion(number, input.Country)) {
			return WaitlistSignup{}, &ValidationError{Code: InvalidPhoneRegion}
		}
		phone = phonenumbers.Format(number, phonenumbers.E164)
	}
	return WaitlistSignup{
		Email:    email,
		FullName: fullName,
		Role:     input.Role,
		Phone:    phone,
	}, nil
}
