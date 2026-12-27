# Platform guide

For local setup and checks, start with [CONTRIBUTING.md](../CONTRIBUTING.md). For deployment
and operational prerequisites, see [ops/README.md](../ops/README.md).

## Website and social previews

The website uses React Router static prerendering for its main pages. The build writes
`apps/website/build/client`, including page-specific Open Graph metadata and a SPA fallback.
Route definitions and social metadata live under `apps/website/src/framework/`; update the
prerender configuration and hosting rewrites when adding a shareable route. After building,
run `node --test apps/website/scripts/test-prerender.mjs` from the repository root.

The homepage, `/waitlist`, `/volunteers` and `/faqs` use individual 1200 × 630 social cards
from `apps/website/public/assets/`. Other pages use the awards photo. Share `/faqs` for the
FAQ card; `/#faqs` still scrolls to the homepage section and previews the homepage.

## Configuration

See `server/.env.example` for server settings and `apps/website/.env.example` for website
settings. Export server variables in the environment; the server does not load `.env` files.
Server settings use the `VMLC__` prefix; legacy unprefixed settings are not read.

| Setting | Purpose |
| --- | --- |
| `VMLC__HTTP_ADDR` | Listen address. Defaults to `127.0.0.1:8080`. |
| `VMLC__RATE_LIMIT_WAITLIST_CAP` | Maximum signup requests per peer per window; defaults to `0` (disabled). |
| `VMLC__RATE_LIMIT_WAITLIST_WINDOW` | Fixed window duration, such as `1m`; defaults to `1m`. |
| `VMLC__RATE_LIMIT_WAITLIST_MAX_CLIENTS` | Maximum tracked peers; defaults to `10000`. |
| `VMLC__HTTP_CORS_TRUSTED_ORIGINS` | Comma-separated exact browser origins allowed to call the API. HTTPS is required except for HTTP localhost development origins. Include the browser-visible origin even for same-origin proxy deployments. |
| `VMLC__DATABASE_URL` | Required PostgreSQL connection string. Apply migrations before starting the server. |
| `VMLC__EMAIL_RESEND_API_KEY` and `VMLC__EMAIL_WAITLIST_FROM` | Set both to send confirmation emails through Resend using a verified sender. With both omitted, local signups are saved and confirmations remain queued. |
| `VMLC__DATABASE_URL__FILE`, `VMLC__EMAIL_RESEND_API_KEY__FILE` | Optional mounted secret paths; a nonempty path overrides the corresponding direct value. |
| `VITE_API_URL` | Public build-time API origin. Leave unset for relative `/api` URLs, including the Vite development proxy. |
| `VITE_EMAIL` and `VITE_PHONE` | Optional public website contact details. |

Website `VITE_*` settings are public build-time values baked into the bundle. Rebuild the
website to change them and never put secrets in them.

## Docker images

For local Compose usage, see [CONTRIBUTING.md](../CONTRIBUTING.md#get-started). The images
can also be built independently from the repository root:

```sh
docker build -t vmlc-server ./server
docker build -f apps/website/Dockerfile --build-arg VITE_API_URL=https://api.verboheit.org -t vmlc-website .
```

The API image runs as a non-root user and listens on `0.0.0.0:8080`. Apply migrations
separately before starting an API deployment. Configure the website host to serve the
prerendered pages and SPA fallback. See the [operations guide](../ops/README.md) for production
prerequisites, secrets, networking and deployment.

## Waitlist behaviour

- A signup requires a full name, email and relationship to the candidate; phone is optional.
  The selector starts with Nigeria and the API normalizes valid numbers to international format.
- Each normalized email has one entry. Repeat submissions return the same confirmation screen
  and preserve the original details.
- The public API supports joining and loading country calling codes. Keep database access with
  the designated campaign operator until staff permissions and a dashboard are defined.
- Confirmation email is queued in the same write as the signup. A worker retries delivery using
  the provider's [idempotency key](https://resend.com/docs/dashboard/emails/idempotency-keys).
  Monitor the count and age of unsent confirmations and delivery-failure logs; the server has
  no queue metrics or alerting. Idempotency keys reduce duplicates but are not a permanent
  deduplication guarantee.
- The registration-opening email is a separate campaign send. Its copy, recipient handling,
  scheduling and sender still need to be agreed; WhatsApp delivery and permission to use that
  channel are also open.

For production, use HTTPS, maintain PostgreSQL backups, configure trusted browser origins and
enable ingress rate limits. The optional in-process limiter uses the socket peer, ignores
forwarded IP headers, is per instance and may treat all clients behind a reverse proxy as one.
Its bounded table rejects new peers while full. Use an edge limiter that understands the trusted
proxy topology for shared, multi-instance enforcement.

Deploy the website separately with `VITE_API_URL` and `VMLC__HTTP_CORS_TRUSTED_ORIGINS`, or
route `/api` to Go through a same-origin reverse proxy. Unsafe API requests require a trusted
`Origin` (or trusted `Referer` when `Origin` is absent), `Content-Type: application/json`, and
`X-VMLC-CSRF: 1`. Non-browser clients must provide these headers too. CORS and CSRF are not
authentication or rate limiting. Keep credentials on the server.

Existing SQLite data is not migrated automatically; export and migrate it before switching an
existing deployment.

## Portal URL planning

The portal in this repository is currently a placeholder. The prior plan was to keep
`portal.verboheit.org` for the campaign, preserving existing links and allowing separate
deployments and host-scoped sessions. An alternative is to serve the portal under paths on
`verboheit.org`, which would need routing and migration of existing portal links, authentication
callbacks and cookies.

When portal work starts, consider making `/sign-in` on the main site an entry point. If the
portal stays on its subdomain, that path can redirect to the portal login and let the portal
own credentials and sessions. Revisit the hostname decision when candidate, staff and volunteer
routes and authentication are ready.
