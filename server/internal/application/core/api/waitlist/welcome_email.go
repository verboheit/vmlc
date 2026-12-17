package waitlist

import (
	"fmt"

	domain "github.com/verboheit/vmlc/server/internal/application/core/domain/waitlist"
	"github.com/verboheit/vmlc/server/internal/ports/email"
)

// renderWelcomeEmail keeps the message and send key deterministic for a given
// work item. Changing the copy can change the payload of an outstanding retry.
func renderWelcomeEmail(pending domain.PendingWelcomeEmail) email.Message {
	roleMessage := "We're glad you're interested in the competition."
	switch pending.Role {
	case domain.RoleStudent:
		roleMessage = "We're excited that you're interested in taking part."
	case domain.RoleParentGuardian:
		roleMessage = "Thank you for supporting a student's interest in mathematics."
	}
	return email.Message{
		To:      pending.Email,
		Subject: "You're on the Verboheit waitlist",
		Text: fmt.Sprintf("Dear %s,\n\n"+
			"Thanks for joining the waitlist for the Verboheit Mathematics League Competition 4.0.\n\n"+
			"%s\n\n"+
			"Registration opens on 4 January 2027. We'll email you updates about registration, so you know when it's time to sign up.\n\n"+
			"In the meantime, learn more about the competition at https://verboheit.org/.\n\n"+
			"See you soon,\nThe Verboheit Team\n\n"+
			"If you didn't join this waitlist, you can safely ignore this email.",
			pending.FullName, roleMessage),
		SendKey: "vmlc-waitlist-confirmation/" + pending.DeliveryID,
	}
}
