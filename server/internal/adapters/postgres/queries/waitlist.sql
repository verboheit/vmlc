-- name: JoinWaitlist :exec
WITH signup AS (
    INSERT INTO waitlist (email, full_name, role, phone)
    VALUES ($1, $2, $3, $4)
    ON CONFLICT (email) DO NOTHING
    RETURNING id
)
INSERT INTO waitlist_welcome_email_delivery (waitlist_id, delivery_id)
SELECT id, sqlc.arg(delivery_id)::uuid FROM signup;

-- name: ClaimWelcomeEmail :one
UPDATE waitlist_welcome_email_delivery AS delivery
SET next_attempt_at = CURRENT_TIMESTAMP + INTERVAL '15 minutes'
FROM waitlist AS signup
WHERE delivery.waitlist_id = signup.id AND delivery.waitlist_id = (
    SELECT waitlist_id FROM waitlist_welcome_email_delivery
    WHERE sent_at IS NULL AND next_attempt_at <= CURRENT_TIMESTAMP
    ORDER BY next_attempt_at, waitlist_id FOR UPDATE SKIP LOCKED LIMIT 1
)
RETURNING delivery.waitlist_id AS id, signup.email, signup.full_name, signup.role, delivery.delivery_id;

-- name: MarkWelcomeEmailSent :exec
UPDATE waitlist_welcome_email_delivery SET sent_at = CURRENT_TIMESTAMP WHERE waitlist_id = $1;
