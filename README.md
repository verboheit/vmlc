# Verboheit Mathematics Competition

The first release collects waitlist signups for registration opening on **4 January 2027**. The campaign link is `https://verboheit.org/waitlist` once deployed.

| Directory | Responsibility |
| --- | --- |
| `apps/website` | Vite and React landing page based on the legacy site, including the public waitlist |
| `apps/portal` | Reserved for the candidate, staff, and volunteer portal |
| `server` | One Go application using `net/http`, PostgreSQL persistence and a confirmation worker |

Start with [CONTRIBUTING.md](CONTRIBUTING.md) to set up the project and find where to make changes. See [architecture](docs/architecture.md) for the system design, or [AGENTS.md](AGENTS.md) for agent conventions.

## Run locally

Requires Node.js 26, pnpm 12.21.0, Go 1.27.5, PostgreSQL, and the `golang-migrate` CLI with PostgreSQL support. Set `VMLC__DATABASE_URL` in the environment, create the database, and run `mise run server:migrate:up` before starting the server. Migrations do not run automatically at startup.

```sh
pnpm install --frozen-lockfile
mise run server:dev
```

Start the landing site separately with `pnpm --filter vmlc-website dev` from the repository root. Vite proxies `/api` to the Go API at port 8080 in development. The Go server no longer serves static pages or landing-page redirects; configure those in the landing site's host.

The website uses React Router static prerendering for its main pages. The build writes
`apps/website/build/client`, including page-specific Open Graph metadata and a SPA fallback.
Route definitions and social metadata live under `apps/website/src/framework/`; update the
prerender configuration and hosting rewrites when adding a shareable route. Run
`node --test apps/website/scripts/test-prerender.mjs` after building to check metadata.
The homepage, `/waitlist`, `/volunteers` and `/faqs` use individual 1200 × 630 social cards
from `apps/website/public/assets/`. Other pages use the awards photo. Share `/faqs` for the
FAQ card; `/#faqs` still scrolls to the homepage section and previews the homepage.

## Configuration

See `server/.env.example` for local settings. Export server variables in your environment; the server does not load `.env` files. Database URL and Resend API key also support `__FILE` secret paths, which override direct values. Server settings use the `VMLC__` prefix; legacy unprefixed settings are not read.

| Setting | Purpose |
| --- | --- |
| `VMLC__HTTP_ADDR` | Listen address. Defaults to `127.0.0.1:8080`. |
| `VMLC__RATE_LIMIT_WAITLIST_CAP` | Maximum signup requests per peer per window; defaults to `0` (disabled). |
| `VMLC__RATE_LIMIT_WAITLIST_WINDOW` | Fixed window duration, such as `1m`; defaults to `1m`. |
| `VMLC__RATE_LIMIT_WAITLIST_MAX_CLIENTS` | Maximum tracked peers; defaults to `10000`. |
| `VMLC__HTTP_CORS_TRUSTED_ORIGINS` | Comma-separated exact browser origins allowed to call the API, e.g. `https://verboheit.org`. HTTPS is required except for HTTP localhost development origins. Also required for same-origin proxy deployments; include the browser-visible origin, such as `http://localhost:5173` for Vite. |
| `VITE_API_URL` | Build-time API origin for the separately deployed landing site, e.g. `https://api.verboheit.org`. Leave unset for relative `/api` URLs (including the Vite development proxy). |
| `VMLC__DATABASE_URL` | Required PostgreSQL connection string. Apply the migration before starting the server. |
| `VMLC__EMAIL_RESEND_API_KEY` and `VMLC__EMAIL_WAITLIST_FROM` | Set both to send confirmation emails through Resend. Use a verified sender. With both omitted, local signups are saved and confirmations remain queued. |
| `VMLC__DATABASE_URL__FILE`, `VMLC__EMAIL_RESEND_API_KEY__FILE` | Optional mounted secret paths; a nonempty path overrides the corresponding direct value. |
| `VITE_EMAIL` and `VITE_PHONE` | Optional public contact details for the landing page. |

## Docker

For the Docker Swarm deployment scaffold and operational prerequisites, see [ops/README.md](ops/README.md).

For local development with Docker Compose:

```sh
docker compose up --build
```

Open `http://localhost:3000/waitlist`. Compose starts PostgreSQL with a persistent volume, applies migrations in a separate one-shot container, and starts the API and website as separate services. The API is available at `http://localhost:8080`; the website is built with that public API URL and the API trusts the `http://localhost:3000` origin. Use that hostname rather than `127.0.0.1` in the browser so the origin matches. Confirmation email is disabled by default. The Compose database credentials and plaintext connections are **local development only**. `docker compose down` retains database data; `docker compose down -v` deletes it.

The images can also be built and deployed independently:

```sh
docker build -t vmlc-server ./server
docker build -f apps/website/Dockerfile --build-arg VITE_API_URL=https://api.verboheit.org -t vmlc-website .
```

The API image runs as a non-root user and listens on `0.0.0.0:8080`. Apply migrations separately before starting an API deployment. Website `VITE_*` settings are public build-time values baked into the bundle; rebuild the image to change them and never put secrets in them. For production, supply server settings and secrets at runtime, use TLS and managed database credentials, configure trusted browser origins and ingress rate limits, and back up PostgreSQL. Configure the website host for SPA routes.

## Server development

Run `mise run server:build` from the repository root to build the Linux AMD64 server executable at `bin/linux_amd64/server`. Build artifacts in `bin/` are ignored by Git.

The repository's `.golangci.yaml` carries Retreev's golangci-lint v2 settings. Run `golangci-lint run ./...` from `server/` to lint the Go module, and `golangci-lint fmt` there to apply the configured formatters.

The shared OpenAPI contract in `packages/contracts/` generates the Go strict HTTP server contract and TypeScript types for the website. Run `mise run contracts:generate` after changing it; see `packages/contracts/README.md`. The REST adapter adds request validation and delegates generated operations to feature handlers.

The PostgreSQL adapter's typed queries are generated by sqlc from the migrations and annotated SQL in `server/internal/adapters/postgres/queries/`. Run `mise run server:generate:sqlc` after changing the schema or queries. Generated code stays under `server/internal/adapters/postgres/internal/sqlc/`, is committed, and must not be edited by hand; UUID columns map to the standard library's `uuid.UUID` and the adapter converts them to the domain's string representation.

Run `mise tasks` to discover workflows. `mise run check` runs the fast checks without Docker. `mise run server:test:e2e` starts disposable PostgreSQL containers, applies the migrations, and tests the PostgreSQL adapter and assembled HTTP-to-database waitlist flow, including confirmation retries against a fake email provider. It requires a running Docker daemon and may pull a PostgreSQL image. CI runs these checks separately and verifies generated OpenAPI and sqlc files. See `server/migrations/README` for migration and existing-database guidance.

## Waitlist behavior

- A signup requires a full name, email and the relationship to the candidate. The student and parent or guardian options use the same form.
- Phone is optional. The selector starts with Nigeria, accepts other countries, and the API normalizes valid input to international format. Nigerian numbers can be entered with their usual leading zero.
- Each normalized email has one entry. Repeat submissions return the same confirmation screen and preserve the original details.
- The public API supports joining and loading country calling codes. Keep access to the database with the designated campaign operator until staff permissions and a dashboard are defined.
- Confirmation email is queued in the same write as the signup. A worker retries delivery and uses the provider’s idempotency key. [Resend idempotency documentation](https://resend.com/docs/dashboard/emails/idempotency-keys)
- Monitor the count and age of unsent confirmations and delivery-failure logs; the server currently exposes no queue metrics or alerting. Resend idempotency keys reduce duplicate delivery on retries, but are not a permanent deduplication guarantee.
- The registration-opening email is a separate campaign send. Its copy, recipient handling, scheduling, and sender still need to be agreed. WhatsApp delivery and permission to use that channel are also open.

For the initial deployment, run the Go server behind HTTPS and maintain PostgreSQL backups. Existing SQLite data is not migrated automatically; export and migrate it before switching an existing deployment. Enable ingress rate limits before live email; the optional in-process limiter uses the socket peer, ignores forwarded IP headers, is per instance, and may treat all clients behind a reverse proxy as one. Its bounded table rejects new peers while full. Use an edge limiter that understands the trusted proxy topology for shared, multi-instance enforcement. Deploy the landing page separately and configure `VITE_API_URL` and `VMLC__HTTP_CORS_TRUSTED_ORIGINS`, or route `/api` to Go through a same-origin reverse proxy. Unsafe API requests require a trusted `Origin` (or trusted `Referer` when `Origin` is absent), `Content-Type: application/json`, and `X-VMLC-CSRF: 1`. Non-browser clients must provide these headers too. CORS and CSRF are not authentication or rate limiting. Keep credentials on the server.

## Portal URLs

| Option | Advantages | Tradeoffs |
| --- | --- | --- |
| Keep `portal.verboheit.org` and link to it from the main site | Preserves existing links and sessions. Landing and portal can deploy independently. Host-scoped sessions keep portal cookies off the public landing origin. | Users see a domain change. If a sign-in page starts on the main site, authentication and session creation need a deliberate redirect flow. |
| Serve the portal under paths on `verboheit.org` | One hostname for every user journey. Same-origin requests make it easier for landing, sign-in and portal links to work together. | Requires routing app pages, static assets and API calls to the correct deployment. Existing portal links, authentication callbacks and cookies need a migration. The landing page and signed-in pages share an origin. |

Keep the portal hostname for this campaign. When portal work starts, make `/sign-in` on the main site the familiar entry point. If the portal stays on its subdomain, that path can redirect to the portal login and let the portal own credentials and sessions. Revisit path-based routing once the candidate, staff, and volunteer routes and auth flow are ready.
