# Server configuration

This package loads and validates server settings from environment variables. `Load` reads
variables prefixed with `VMLC__` and checks them before the server starts.

## Environment variables

| Variable | Default | Description |
| --- | --- | --- |
| `VMLC__DATABASE_URL` | Required | PostgreSQL connection string. Apply migrations before starting the server. |
| `VMLC__HTTP_ADDR` | `127.0.0.1:8080` | Address on which the HTTP server listens. |
| `VMLC__HTTP_CORS_TRUSTED_ORIGINS` | Empty | Comma-separated list of exact browser origins allowed for CORS and checked for unsafe API requests. Use HTTPS, except that HTTP is allowed for `localhost`. |
| `VMLC__EMAIL_RESEND_API_KEY` | Empty | Resend API key for confirmation emails. Set together with `VMLC__EMAIL_WAITLIST_FROM`. |
| `VMLC__EMAIL_WAITLIST_FROM` | Empty | Valid sender email address for confirmation emails. Set together with the Resend API key. |
| `VMLC__DATABASE_URL__FILE`, `VMLC__EMAIL_RESEND_API_KEY__FILE` | Empty | Paths to mounted secrets. A nonempty path overrides the corresponding direct value; unreadable files prevent startup. |
| `VMLC__RATE_LIMIT_WAITLIST_CAP` | `0` | Maximum signup requests per peer per window. `0` disables the in-process limiter; negative values are invalid. |
| `VMLC__RATE_LIMIT_WAITLIST_WINDOW` | `1m` | Rate-limit window as a Go duration, such as `30s` or `1m`. Must be positive when the limiter is enabled. |
| `VMLC__RATE_LIMIT_WAITLIST_MAX_CLIENTS` | `10000` | Maximum number of tracked peers. Must be positive when the limiter is enabled. |

Origins must not include paths, query strings, fragments, or wildcards. For local Vite
development, use `http://localhost:5173`; for the Compose website, use
`http://localhost:3000`. Include the browser-visible origin even when a proxy serves the API
on the same origin.

When both email settings are empty, signups are saved but confirmations remain queued. The
in-process rate limiter uses the socket peer, ignores forwarded IP headers, and applies per
server instance; use an edge limiter where appropriate.

## Local setup

The server does not load `.env` files. For local development, `compose.yaml` supplies the
server's settings. If running the server directly, export them yourself; see
[`server/.env.example`](../.env.example). The [platform guide](../../docs/platform.md#configuration)
also covers website settings.

When adding a setting, add it to the appropriate configuration type, validate it as needed,
and update the example and configuration reference. Keep secrets out of committed files.
