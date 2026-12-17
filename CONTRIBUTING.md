# Contributing

Thanks for helping with the VMLC waitlist release. This guide covers how to set up the repository,
where code belongs, and what to check before opening a pull request. For how the pieces fit
together, read [docs/architecture.md](docs/architecture.md); for product, deployment, and
configuration details, read the root [README.md](README.md). Coding agents should also follow
[AGENTS.md](AGENTS.md).

## Prerequisites

- [mise](https://mise.jdx.dev) (recommended) — pins Go 1.27.5, Node 26, sqlc 1.31.1, and exposes the
  root tasks. Run `mise trust` (if prompted) and `mise install` once after cloning.
- pnpm 12.21.0 (pinned by `packageManager` in `package.json`).
- Go 1.27.5.
- PostgreSQL 16 and the `golang-migrate` CLI with PostgreSQL support for local server work.
- Docker (with Compose) for the all-in-one local stack and the Testcontainers end-to-end tests.

## Getting started

```sh
git clone <repository-url> vmlc
cd vmlc

mise install
pnpm install --frozen-lockfile

# Server: export settings (the server does not read .env files).
export VMLC__DATABASE_URL='postgres://vmlc:vmlc@localhost:5432/vmlc?sslmode=disable'
mise run server:migrate:up
mise run server:dev

# Website, in another terminal. Vite proxies /api to 127.0.0.1:8080.
cp apps/website/.env.example apps/website/.env
mise run apps:website:dev
```

`server/.env.example` lists the server settings; export them in your shell or process manager. The
full setting table lives in [README.md](README.md#run-locally). For a quick check of the website
frontend, open `http://localhost:5173/waitlist`.

If you prefer containers:

```sh
docker compose up --build
# open http://localhost:3000/waitlist
```

Compose starts PostgreSQL, applies migrations in a one-shot container, then starts the API
(`http://localhost:8080`) and the website (`http://localhost:3000`). Use `localhost:3000` in the
browser — `127.0.0.1` is a different origin and the API will reject it. `docker compose down -v`
deletes the database volume.

## Repository layout

```text
apps/website/        Vite + React + TypeScript landing site
apps/portal/         Reserved portal (placeholder)
packages/contracts/  OpenAPI source, bundle, and generation notes
server/              Go API module
  cmd/server/        API entrypoint
  config/            VMLC__ environment binding and validation
  internal/          application, ports, and adapters (see docs/architecture.md)
  migrations/        golang-migrate schema files
  e2e/               Testcontainers end-to-end tests (build tag: e2e)
docs/                Architecture notes
```

## Tasks

Run `mise tasks` for the full list. The tasks you will use most:

| Task | Purpose |
| --- | --- |
| `mise run check` | Fast checks without Docker: website typecheck + lint, Go test + vet + lint. |
| `mise run server:test` | `go test ./...` in `server/`. |
| `mise run server:test:e2e` | Testcontainers tests for PostgreSQL and the assembled waitlist flow. Requires Docker. |
| `mise run server:vet` / `mise run server:lint` | `go vet ./...` and `golangci-lint run ./...` in `server/`. |
| `mise run server:build` | Build the Linux AMD64 binary to `bin/linux_amd64/server`. |
| `mise run server:dev` | Run the API from source. |
| `mise run server:migrate:up` | Apply pending migrations with `VMLC__DATABASE_URL`. |
| `mise run server:generate:sqlc` | Regenerate sqlc code from migrations and queries. |
| `mise run contracts:generate` | Bundle OpenAPI and regenerate the Go contract and website types. |
| `mise run apps:website:dev` / `build` / `typecheck` / `lint` | Website workflows. |
| `mise run build` | Build website and server binaries. |

To format the Go code the way the configured linters expect, run `golangci-lint fmt` from
`server/` (or `gofmt -s -w .`). The website has Prettier configured: `pnpm --filter vmlc-website
format`.

## Where code goes

The short version: follow the dependency direction in
[docs/architecture.md](docs/architecture.md). For a new API capability the usual path is:

1. **Contract** — add or change paths and schemas under `packages/contracts/` (`paths/`,
   `schemas/`, `openapi.yaml`), then run `mise run contracts:generate`. Commit the source, the
   regenerated `openapi.bundle.yaml`, `server/internal/adapters/restapi/contract/api.gen.go`, and
   `apps/website/src/generated/api.ts` together. Never edit the bundle or generated files by hand.
2. **Domain and ports** — add pure validation/normalization in
   `server/internal/application/core/domain`, and the interfaces the application needs in
   `server/internal/ports/waitlist`.
3. **Use case** — implement the operation in `server/internal/application/core/api/...`, depending
   only on ports and domain.
4. **Adapters** — implement the port in `server/internal/adapters/postgres` (sqlc queries) or
   `server/internal/adapters/resend`, and add the HTTP handler in
   `server/internal/adapters/restapi/...`. Keep request validation and response mapping in the HTTP
   adapter, and keep 5xx responses generic.
5. **Wire it** — construction belongs in `server/internal/application/server/server.go` and
   `restapi.New`; nothing else should build adapters.
6. **Tests** — cover the domain rules, handler/validation behavior, and adapter behavior. Add an
   end-to-end case when a change crosses HTTP and PostgreSQL.
7. **Docs and config** — update the README settings table and `server/.env.example` when adding
   settings, and keep comments/doc comments accurate.

### Changing the schema or queries

- The numbered `.up.sql` / `.down.sql` files in `server/migrations/` are the authoritative schema.
  Never edit an already-applied migration; add a new numbered pair.
- Annotated queries live in `server/internal/adapters/postgres/queries/`. After editing migrations
  or queries, run `mise run server:generate:sqlc` and commit the regenerated files under
  `server/internal/adapters/postgres/internal/sqlc/`. CI verifies that regenerated output is clean.
- See `server/migrations/README` for baselining and rollback guidance, and back up any database
  whose data must be kept before running the `down` migration.

### Website changes

- Pages live in `apps/website/src/pages/`, sections in `src/components/`, and API access in
  `src/utils/`.
- Browser settings come through `src/env.ts` and must start with `VITE_`. They are public and baked
  in at build time — never put secrets there, and update `apps/website/.env.example` for new ones.
- API response types are generated; import them from `src/generated/api.ts` instead of retyping
  shapes.
- Keep the UI accessible: labelled controls, keyboard-reachable actions, and the existing skip link
  and landmarks. Use Tailwind utilities and match existing component patterns.

## Testing

- Server unit tests use the standard `testing` package and small hand-written fakes that implement
  the ports; they do not use external assertion libraries. Prefer table-driven tests with `t.Run`.
- `go test ./...` skips the Testcontainers tests. Run them explicitly with
  `mise run server:test:e2e` (or `go test -tags=e2e -count=1 ./internal/adapters/postgres/...
  ./e2e/waitlist` from `server/`). They apply the real migrations, exercise the HTTP-to-database
  path, and simulate confirmation retries against a fake email sender.
- Tests that touch environment variables must isolate them (`t.Setenv`) so they do not leak into
  other tests.
- Website checks: `pnpm --filter vmlc-website exec tsc --noEmit` and `pnpm --filter
  vmlc-website lint`, plus a production build (`pnpm --filter vmlc-website build`).

## Before opening a pull request

- [ ] `mise run check` passes.
- [ ] `golangci-lint run ./...` and `golangci-lint fmt --diff` are clean from `server/` (the lint
      job is not part of CI yet, so run it locally).
- [ ] `mise run server:test:e2e` passes if you touched SQL, migrations, confirmation delivery, or
      server composition.
- [ ] Generated files were regenerated, not hand-edited, and their diffs are included.
- [ ] New settings are documented in the README and example env files.
- [ ] New or changed behavior has tests; comments and docs reflect the change.

CI runs four jobs on every push and pull request: Go tests/vet plus sqlc freshness, website
typecheck/lint/build, OpenAPI regeneration diff, and the PostgreSQL Testcontainers suite.

## Pull requests and commits

- Keep changes focused; separate refactors from behavior changes.
- Use Conventional Commits for commit subjects, for example `feat(server): add waitlist endpoint`
  or `fix(website): handle duplicate signup response`. Explain *why* in the body when it is not
  obvious.
- Describe migration, configuration, and deployment impacts in the PR. Include screenshots for
  visible website changes and note which checks you ran.
- Report security issues privately to the maintainers instead of opening a public issue; signup
  data and API credentials must never end up in issues, logs, or test fixtures.

## Troubleshooting

| Symptom | Fix |
| --- | --- |
| Editor warns "No packages found" for an `e2e` test file | It is excluded by `//go:build e2e`. Use the repository's `.vscode`/`.zed` settings (gopls `buildFlags: ["-tags=e2e"]`) or add the equivalent to your editor. |
| `golangci-lint` refuses to load with "Go language version used to build golangci-lint is lower than the targeted Go version" | Install a golangci-lint release built with Go 1.27 or newer (or run it via `go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@latest run ./...`). |
| API returns 403 for local requests | Unsafe requests need `Origin` (or `Referer`) matching `VMLC__HTTP_CORS_TRUSTED_ORIGINS`, `Content-Type: application/json`, and `X-VMLC-CSRF: 1`. Use `http://localhost:5173` or `http://localhost:3000` consistently, not `127.0.0.1`. |
| `VMLC__EMAIL_*` settings set but no emails send | Both `VMLC__EMAIL_RESEND_API_KEY` and a valid `VMLC__EMAIL_WAITLIST_FROM` are required. The worker polls every 10 seconds; check the server log for delivery failures. |
| Local server fails with "set VMLC__DATABASE_URL" | Export `VMLC__DATABASE_URL`; `.env` files are not loaded automatically. Apply migrations first. |
| `go test ./...` does not run the database tests | They are behind `-tags=e2e`; use `mise run server:test:e2e`. Docker must be running. |
