-- name: JoinWaitlist :exec
INSERT INTO waitlist (email, full_name, role, phone, confirmation_id)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (email) DO NOTHING;

-- name: ClaimConfirmation :one
UPDATE waitlist SET next_confirmation_at = CURRENT_TIMESTAMP + INTERVAL '15 minutes'
WHERE id = (SELECT id FROM waitlist
    WHERE confirmation_sent_at IS NULL AND next_confirmation_at <= CURRENT_TIMESTAMP
    ORDER BY next_confirmation_at, id FOR UPDATE SKIP LOCKED LIMIT 1)
RETURNING id, email, confirmation_id;

-- name: MarkConfirmationSent :exec
UPDATE waitlist SET confirmation_sent_at = CURRENT_TIMESTAMP WHERE id = $1;
