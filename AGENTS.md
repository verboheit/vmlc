# AGENTS.md

Instructions for coding agents working in this repository. Humans should read
[CONTRIBUTING.md](CONTRIBUTING.md); architecture details live in
[docs/architecture.md](docs/architecture.md) and product/deployment details in
[README.md](README.md). This file is the normative list of conventions — follow it over
pre-existing code when they disagree, and update it when you intentionally change a convention.

## Repository map

- `apps/website/` — Vite 6 + React 19 + TypeScript SPA (Tailwind v4, React Router v7).
- `apps/portal/` — placeholder, no code yet.
- `packages/contracts/` — OpenAPI 3.0.3 source; generates Go contract, TS types, and bundle.
- `server/` — Go 1.27 module: `cmd/server`, `config/`, `internal/` (ports/adapters/application),
  `migrations/`, `e2e/`.
- `docs/` — architecture notes.
- `mise.toml`, `server/mise.toml`, `apps/website/mise.toml` — task runner definitions.

## Commands

Run from the repository root unless noted. Use `mise` so tool versions match the pinned ones.

```sh
mise install                                 # Go 1.27.5, Node 26, sqlc 1.31.1
pnpm install --frozen-lockfile
mise run check                               # website typecheck+lint, server test+vet+lint
mise run server:test                         # go test ./... (unit, no Docker)
mise run server:test:e2e                     # Testcontainers e2e (needs Docker)
mise run server:lint                         # golangci-lint run ./... (from server/)
mise run server:vet
mise run server:build                        # bin/linux_amd64/server
mise run server:generate:sqlc                # after migrations/queries changes
mise run contracts:generate                  # after packages/contracts changes
mise run apps:website:typecheck              # pnpm exec tsc --noEmit
mise run apps:website:lint                   # eslint, max-warnings 0
mise run apps:website:build
```

Go formatting: `golangci-lint fmt` or `gofmt -s -w .` from `server/`. Website formatting:
`pnpm --filter vmlc-website format`.

## Architecture rules (do not violate)

- Dependencies point inward: `domain` → `ports` → `application use cases` ← `adapters`.
- `internal/application/core/domain` imports only the standard library and `phonenumbers`.
  No HTTP, SQL, logging, or config types.
- `internal/ports/waitlist` contains interfaces only; it imports `domain` and the standard library.
- Use cases in `internal/application/core/api/waitlist` depend on ports and domain, never concrete
  adapters.
- Each adapter implements its port and imports no other adapter. `sqlc` and `contract` generated
  packages are imported only by their owning adapter.
- Wiring/construction of adapters and use cases happens only in
  `internal/application/server/server.go` and `restapi.New`.
- All configuration is loaded through the `config` package from `VMLC__`-prefixed environment
  variables. Validate cross-field rules in `config` and keep `server/.env.example` and the README
  table in sync.
- Persistence access goes through sqlc queries; schema changes go through new numbered migration
  files in `server/migrations/` (never edit an applied migration).

## Generated files — never edit by hand

| Generated file | Regenerate with |
| --- | --- |
| `packages/contracts/openapi.bundle.yaml` | `mise run contracts:generate` (or `pnpm bundle:api`) |
| `server/internal/adapters/restapi/contract/api.gen.go` | `mise run contracts:generate` |
| `apps/website/src/generated/api.ts` | `mise run contracts:generate` |
| `server/internal/adapters/postgres/internal/sqlc/*.go` | `mise run server:generate:sqlc` |

Edit the OpenAPI sources under `packages/contracts/` or the SQL under
`server/internal/adapters/postgres/queries/` and migrations, then regenerate. Commit source and
generated output together. CI fails when generated output is stale.

The project settings in `.vscode/settings.json` and `.zed/settings.json` pass
`-tags=e2e` to gopls so `//go:build e2e` files resolve. Do not remove `//go:build e2e` from e2e
tests or `//go:build e2e`-style gates without an explicit request.

## Go conventions

- Target Go 1.27 and prefer current standard-library APIs over third-party or experimental
  equivalents (`any` not `interface{}`, `errors.AsType`, `errors.Is`, `errors.Join`,
  `strings.SplitSeq`, `slices.Backward`, stdlib `uuid`). The `exptostd` and `predeclared` linters
  enforce this area; do not add a new dependency for something the standard library provides.
- Wrap errors with context and `%w`: `fmt.Errorf("join waitlist: %w", err)`, starting lowercase
  without punctuation. Use `errors.Is`/`errors.Join` for classification and aggregation. Never
  compare error strings.
- Do not leak internals in HTTP responses. Unexpected/persistence errors map to generic messages;
  5xx bodies are forced to `serverErrorMessage`. Never log request bodies, emails, full names,
  phone numbers, or provider error payloads — log metadata such as `request_id`, `method`, and
  `reason`.
- Use `slog` with `ErrorContext(ctx, ...)` for request-scoped logging. (The confirmation worker in
  `confirmation.go` still uses the stdlib `log`; do not add new stdlib `log` calls elsewhere.)
- Comments: complete sentences, capitalized, ending with a period (`godot`), on prose comments and
  doc comments. Document every exported identifier and every package (one package comment per
  package). Explain *why* and invariants, not line-by-line *what*. Do not leave `TODO`, `NOTE`,
  `FIXME`, `HACK`, or `OPTIMIZE` markers (`godox`) — resolve them or record them in the PR/issue.
- Formatting: `gofmt -s` and `golines` at 100 columns (tabs count as 4). Keep imports grouped
  standard library, third-party, local module, matching the existing files.
- No unused code or speculative abstractions. Do not silently swallow errors; where an error is
  deliberately ignored (for example on an already-failed response write), comment why or use the
  established pattern.

## HTTP and contract conventions

- The OpenAPI contract in `packages/contracts` is the source of truth for paths, methods, schemas,
  and status codes. Keep handler behavior and tests aligned with it; validation and routing stay in
  the HTTP adapter because generated types do not validate at runtime.
- Request handling order is fixed in `restapi.(*API).Handler`: RequestID → recoverPanics → CORS →
  rate limiters → CSRF → strict body validation → generated handler. Do not bypass, reorder, or
  weaken these layers to make a test pass.
- Unsafe `/api/` requests must keep requiring a trusted `Origin` (or `Referer` fallback), exactly
  one `X-VMLC-CSRF: 1`, and `Content-Type: application/json`. Non-browser clients must send them
  too.
- `POST /api/waitlist` keeps the 4096-byte body limit, rejects unknown JSON fields and trailing
  values, and returns 202 for both new and duplicate emails (idempotent `ON CONFLICT DO NOTHING`).
- User-facing errors use the `contract.Message` envelope with `Content-Type: application/json;
  charset=utf-8` and `Cache-Control: no-store`. Validation errors return the domain message with
  400; persistence failures return 503 with a generic retry message.
- Request IDs: accept a single canonical lowercase UUID from `X-Request-ID`, otherwise generate
  one; never reflect or log arbitrary client-supplied text.
- When adding middleware, choose the position in `Handler()` deliberately, cover it with tests,
  and update `docs/architecture.md` if the order changes.
- Confirmation delivery depends on stable `confirmation_id` idempotency keys and the 15-minute
  claim lease (`FOR UPDATE SKIP LOCKED`). Preserve both when changing queue behavior.

## Frontend conventions

- TypeScript strict mode; no `any` unless justified with a lint suppression comment. Generated API
  types come from `apps/website/src/generated/api.ts`; import them rather than redeclaring shapes.
- All browser-exposed settings go through `apps/website/src/env.ts` and must be `VITE_*` prefixed.
  They are public and baked into the build: never put secrets there, and update
  `apps/website/.env.example` for new variables.
- Pages in `src/pages/`, reusable sections in `src/components/`, API helpers in `src/utils/`.
  Follow the existing Tailwind and component patterns; avoid ad-hoc CSS.
- Keep the UI accessible: labels for inputs, visible focus states, keyboard navigation, and the
  existing skip link/landmarks. Do not remove accessibility affordances for styling convenience.
- `pnpm --filter vmlc-website lint` runs with `--max-warnings 0`; leave it clean.

## Testing expectations

- Use the standard `testing` package. Table-driven tests with `t.Run` are the norm; fakes are small
  hand-written structs implementing the relevant port interface. Do not add assertion or mocking
  libraries.
- Isolate environment variables with `t.Setenv`. Do not depend on external services in unit tests.
- End-to-end tests use Testcontainers behind `-tags=e2e` (`e2e/waitlist` and
  `internal/adapters/postgres/...`). Never weaken or skip assertions to make tests pass; if a real
  bug blocks a change, report it.
- A behavior change needs a test at the layer where the behavior lives (domain rules in domain
  tests, request mapping/statuses in restapi tests, SQL behavior in adapter or e2e tests).

## Definition of done

1. Change is scoped to the request; no drive-by refactors or unrelated formatting.
2. Generated files regenerated when their sources changed; no hand edits in generated files.
3. `mise run check` passes; run `mise run server:test:e2e` when touching SQL, migrations,
   confirmation delivery, or server composition.
4. `golangci-lint run ./...` passes from `server/` (CI does not run it, so it is on you), and the
   website has no new TypeScript or ESLint findings.
5. New/changed settings and behavior are reflected in `README.md`, `.env.example` files,
   `docs/architecture.md`, and doc comments.
6. Do not commit, push, change branches, or touch unrelated untracked files unless asked.

## Notes and gotchas

- The root `.golangci.yaml` was inherited from another project (some path exclusions reference
  files that do not exist here). Do not rely on those exclusions; keep new code clean without them.
- If `golangci-lint` reports "Go language version used to build golangci-lint is lower than the
  targeted Go version", use a newer release or run
  `go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@latest run ./...` from `server/`.
- The server never loads `.env` files; settings must be exported in the environment. Migrations are
  never applied automatically at startup.
- `VITE_*` values are baked into the website bundle at build time; server secrets are read at
  runtime.
- Local CORS/CSRF failures are usually an origin mismatch: `http://localhost:3000` and
  `http://127.0.0.1:3000` are different origins, and `VMLC__HTTP_CORS_TRUSTED_ORIGINS` must contain
  the browser-visible origin.
