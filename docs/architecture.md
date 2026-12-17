# Architecture

VMLC has a public website and a Go API for waitlist signups. A future portal has a placeholder
directory but no application yet.

## Components

| Path | Responsibility |
| --- | --- |
| `apps/website` | React website and waitlist form |
| `apps/portal` | Future candidate, staff, and volunteer portal |
| `packages/contracts` | OpenAPI source and generated API types |
| `server` | HTTP API, PostgreSQL storage, and optional welcome email worker |
| `compose.yaml` | Local database, migration, API, and website services |

In development, Vite forwards `/api` requests to the Go server. In deployment, the website can
use a separate API origin or a same-origin proxy.

## Server layers

Paths below are relative to `server/`:

- `internal/application/core/domain`: signup data, validation, and normalization.
- `internal/ports`: the database port exposes feature-specific persistence interfaces.
- `internal/ports/waitlist`: interfaces for waitlist signups and welcome email work.
- `internal/ports/email`: provider-independent rendered email and sender interface.
- `internal/application/core/api/waitlist`: signup and welcome email use cases.
- `internal/adapters/restapi`: HTTP routing, request checks, and response mapping.
- `internal/adapters/postgres`: PostgreSQL access through generated sqlc queries.
- `internal/adapters/resend`: email submission through Resend.
- `internal/application/server`: configuration, dependency wiring, and server lifecycle.

Use cases depend on domain types and ports rather than concrete adapters. The server wires them
together. OpenAPI and sqlc output is generated; see
[CONTRIBUTING.md](../CONTRIBUTING.md#generated-files-and-migrations) for how to update it.
The top-level `ports.Database` exposes the `waitlist.DB` persistence interface. The concrete
`postgres/waitlist.Adapter` implements it using sqlc queries backed by the shared PostgreSQL
connection pool owned by `postgres.Adapter`. Domain types describe data, not database adapters.

## A waitlist request

The HTTP handler applies these layers in order:

1. Assign a request ID and recover from handler panics.
2. Apply CORS and configured rate limits.
3. Check CSRF requirements for unsafe `/api/` requests.
4. Validate the waitlist JSON body, then decode it using the generated API contract.
5. Pass the signup to the use case for validation and normalization, then save it in PostgreSQL.

Unsafe requests need a trusted `Origin`, or a trusted `Referer` when `Origin` is absent,
`Content-Type: application/json`, and `X-VMLC-CSRF: 1`. Waitlist bodies are limited to 4096
bytes; unknown fields and trailing JSON values are rejected.

The database keeps one signup per normalized email. A repeat signup leaves the original data
unchanged and receives the same accepted response. Application errors use a JSON message;
internal failures do not expose database or provider details.

## Welcome emails

Each new signup and its linked welcome email delivery row are created atomically. The delivery
table holds queue state separately from signup details. When both Resend settings are present, a
worker claims due welcome emails, renders waitlist-specific messages, sends them through the
generic email port, and marks successful submissions as sent.
Without those settings, signups are saved and welcome emails remain queued. These emails
acknowledge signup; they do not ask recipients to verify their email addresses.

Claims last 15 minutes. Failed or interrupted deliveries can be retried after the claim expires.
Each welcome email retains the same provider idempotency key across retries, but provider
deduplication is time-limited, not an exactly-once guarantee. The worker processes up to 25
items at a time and waits on a 10-second ticker between batches.
The rendered message is not stored or version-pinned: deploying changed copy or sender
configuration between attempts can produce a different provider request with the same key.
The send-key prefix retains its historical `confirmation` name for compatibility.

On shutdown, the server drains HTTP requests before stopping the worker and closing the database
pool. See `server/internal/application/server/server.go` for the lifecycle.

## Operations

Migrations are run separately; the server does not apply them on startup. Browser `VITE_*`
settings are public and baked into the website build, while server secrets are supplied at
runtime. The in-process rate limiter uses the socket peer and works per instance; use an edge
limiter for deployments behind proxies or across multiple instances.

See the [README](../README.md) for configuration, local Docker setup, and deployment guidance.
