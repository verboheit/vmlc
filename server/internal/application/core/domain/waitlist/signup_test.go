package waitlist

import (
	"errors"
	"strings"
	"testing"
)

func TestNormalizeWaitlistSignup(t *testing.T) {
	valid := WaitlistInput{
		Email:    "  STUDENT@Example.COM ",
		FullName: "  Ada Lovelace  ",
		Role:     RoleStudent,
		Phone:    " 0803 123 4567 ",
		Country:  "NG",
	}
	tests := []struct {
		name    string
		input   WaitlistInput
		want    WaitlistSignup
		code    ValidationCode
		message string
	}{
		{
			"normalized",
			valid,
			WaitlistSignup{
				Email:    "student@example.com",
				FullName: "Ada Lovelace",
				Role:     RoleStudent,
				Phone:    "+2348031234567",
			},
			"",
			"",
		},
		{
			"optional phone",
			WaitlistInput{
				Email:    "a@example.com",
				FullName: "Ada",
				Role:     RoleParentGuardian,
				Phone:    "  ",
			},
			WaitlistSignup{Email: "a@example.com", FullName: "Ada", Role: RoleParentGuardian},
			"",
			"",
		},
		{
			"international phone",
			WaitlistInput{
				Email:    "a@example.com",
				FullName: "Ada",
				Role:     RoleStudent,
				Phone:    "+44 20 7946 0958",
				Country:  "NG",
			},
			WaitlistSignup{
				Email:    "a@example.com",
				FullName: "Ada",
				Role:     RoleStudent,
				Phone:    "+442079460958",
			},
			"",
			"",
		},
		{
			"email first",
			WaitlistInput{Email: "bad", Role: "bad"},
			WaitlistSignup{},
			InvalidEmail,
			"Enter a valid email address.",
		},
		{
			"display email",
			WaitlistInput{Email: "Name <a@example.com>", Role: RoleStudent},
			WaitlistSignup{},
			InvalidEmail,
			"Enter a valid email address.",
		},
		{
			"missing name",
			WaitlistInput{Email: "a@example.com", Role: RoleStudent},
			WaitlistSignup{},
			InvalidFullName,
			"Enter your full name (up to 200 characters).",
		},
		{
			"blank name",
			WaitlistInput{Email: "a@example.com", FullName: " \t ", Role: RoleStudent},
			WaitlistSignup{},
			InvalidFullName,
			"Enter your full name (up to 200 characters).",
		},
		{
			"name at rune limit",
			WaitlistInput{
				Email:    "a@example.com",
				FullName: strings.Repeat("é", 200),
				Role:     RoleStudent,
			},
			WaitlistSignup{
				Email:    "a@example.com",
				FullName: strings.Repeat("é", 200),
				Role:     RoleStudent,
			},
			"",
			"",
		},
		{
			"name over rune limit",
			WaitlistInput{
				Email:    "a@example.com",
				FullName: strings.Repeat("é", 201),
				Role:     RoleStudent,
			},
			WaitlistSignup{},
			InvalidFullName,
			"Enter your full name (up to 200 characters).",
		},
		{
			"invalid UTF-8 name",
			WaitlistInput{Email: "a@example.com", FullName: "\xff", Role: RoleStudent},
			WaitlistSignup{},
			InvalidFullName,
			"Enter your full name (up to 200 characters).",
		},
		{
			"NUL in name",
			WaitlistInput{Email: "a@example.com", FullName: "Ada\x00Lovelace", Role: RoleStudent},
			WaitlistSignup{},
			InvalidFullName,
			"Enter your full name (up to 200 characters).",
		},
		{
			"name before role",
			WaitlistInput{Email: "a@example.com", Role: "bad"},
			WaitlistSignup{},
			InvalidFullName,
			"Enter your full name (up to 200 characters).",
		},
		{
			"role",
			WaitlistInput{Email: "a@example.com", FullName: "Ada", Role: "Student"},
			WaitlistSignup{},
			InvalidRole,
			"Choose whether you’re a student or a parent or guardian.",
		},
		{
			"phone characters",
			WaitlistInput{Email: "a@example.com", FullName: "Ada", Role: RoleStudent, Phone: "abc"},
			WaitlistSignup{},
			InvalidPhone,
			"Enter a valid phone number.",
		},
		{
			"phone length",
			WaitlistInput{
				Email:    "a@example.com",
				FullName: "Ada",
				Role:     RoleStudent,
				Phone:    strings.Repeat("1", 41),
			},
			WaitlistSignup{},
			InvalidPhone,
			"Enter a valid phone number.",
		},
		{
			"phone region",
			WaitlistInput{
				Email:    "a@example.com",
				FullName: "Ada",
				Role:     RoleStudent,
				Phone:    "020 7946 0958",
				Country:  "ZZ",
			},
			WaitlistSignup{},
			InvalidPhoneRegion,
			"Enter a valid phone number for the country you selected.",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NormalizeWaitlistSignup(tt.input)
			if tt.code == "" {
				if err != nil || got != tt.want {
					t.Fatalf("got %+v, %v; want %+v", got, err, tt.want)
				}
				return
			}
			var validation *ValidationError
			if !errors.As(err, &validation) || validation.Code != tt.code ||
				err.Error() != tt.message {
				t.Fatalf("got %v; want %s: %s", err, tt.code, tt.message)
			}
			if got != (WaitlistSignup{}) {
				t.Fatalf("invalid input returned signup: %+v", got)
			}
		})
	}
}
