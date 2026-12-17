# Agent guide

For setup and contribution steps, see [CONTRIBUTING.md](CONTRIBUTING.md).
For the system design, see [docs/architecture.md](docs/architecture.md).

## Work in this repository

- Keep changes focused. Preserve unrelated work and do not commit or push unless asked.
- `apps/website` is the React website; `apps/portal` is a placeholder.
- `packages/contracts` holds the OpenAPI source.
- `server` holds the Go API, database migrations, and confirmation worker.
- Follow existing patterns. Update tests and documentation when behavior or configuration changes.

## Server conventions

- Keep domain rules independent of HTTP, database, and email adapters. Use cases depend on
  domain types and ports, not concrete adapters. Wire dependencies in
  `server/internal/application/server` and the REST adapter.
- Name feature persistence interfaces `DB` in their feature port package and their concrete
  PostgreSQL implementations `Adapter`. Use `pool` for connection pools and `queries` for sqlc
  query objects; domain types represent data rather than database adapters.
- Load and validate server settings through `server/config`. Document new settings in
  `server/.env.example` and the README.
- Add a new migration rather than editing one that may already have been applied.
- Write useful Go doc comments for packages and exported declarations. Explain important
  behavior and invariants; avoid comments that only repeat the code.
- Format Go code with the configured formatters. Handle errors deliberately and preserve error
  identity with `%w` when appropriate. Do not expose internal errors or log personal data,
  request bodies, or provider response bodies.

## API and data safety

- Keep the OpenAPI contract, handlers, and tests in sync. Generated types do not replace request
  validation.
- Preserve the existing request protections, including trusted origins, the CSRF header, request
  size and JSON validation, and middleware order, unless the requested change calls for otherwise.
- Duplicate waitlist emails must not overwrite the original signup. Preserve confirmation
  delivery's claim lease and stable idempotency key unless intentionally changing that behavior.
- Browser `VITE_*` settings are public build-time values; never put secrets in them. Keep UI
  controls labelled and keyboard accessible.

## Generated code

Edit sources, not generated files. Include regenerated output with source changes.

| Source | Command from repository root | Generated output |
| --- | --- | --- |
| `packages/contracts/` OpenAPI sources | `mise run contracts:generate` | `packages/contracts/openapi.bundle.yaml`, `server/internal/adapters/restapi/contract/api.gen.go`, `apps/website/src/generated/api.ts` |
| `server/migrations/` and `server/internal/adapters/postgres/queries/` | `mise run server:generate:sqlc` | `server/internal/adapters/postgres/internal/sqlc/` |

## Checks

Run relevant tests for the change. From the repository root:

```sh
mise run check             # Go tests, vet and lint; website typecheck and lint
mise run server:test:e2e   # PostgreSQL integration tests; requires Docker
mise run apps:website:build
```

Run the end-to-end tests for changes to SQL, migrations, confirmation delivery, or server
composition. These tests use the `e2e` build tag; do not remove it to silence editor warnings.
Use standard Go tests and small fakes where appropriate. Never weaken assertions just to pass.
If a check cannot run, report what blocked it. See [CONTRIBUTING.md](CONTRIBUTING.md#checks)
for more commands and prerequisites.
