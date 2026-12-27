# Contributing

Thanks for contributing to VMLC. This guide covers local setup, where to make changes, and the
checks to run. See [architecture](docs/architecture.md) for how the pieces fit together.

## Get started

Install Docker with Compose to run the project locally. For development checks and code
generation, install [mise](https://mise.jdx.dev) and pnpm 12.21.0. The repository configures
Go 1.27.5, Node 26, and sqlc 1.31.1 through mise.

From the repository root, start the application:

```sh
docker compose up --build
```

Open `http://localhost:3000/waitlist`. Compose starts PostgreSQL, applies migrations, and runs
the API and website. Use `localhost`, not `127.0.0.1`: the browser origin must match the
configured trusted origin. `docker compose down` keeps the database volume;
`docker compose down -v` deletes it.

To install dependencies for running checks and generators:

```sh
mise install
pnpm install --frozen-lockfile
```

Trust the mise configuration if prompted.

### Run outside Compose

Running the server on the host requires PostgreSQL and the `golang-migrate` CLI with
PostgreSQL support, in addition to the development tools above. Create a database, export
`VMLC__DATABASE_URL`, and apply migrations before starting the server. The server does not
load `.env` files or run migrations automatically. See the
[platform configuration guide](docs/platform.md#configuration) and `server/.env.example`
for settings.

```sh
mise run server:migrate:up
mise run server:dev
```

In another terminal, start the website from the repository root:

```sh
pnpm --filter vmlc-website dev
```

Vite proxies `/api` to the Go server at port 8080 in development.

## Find the right place

| Path | Purpose |
| --- | --- |
| `apps/website` | React website and waitlist form |
| `apps/portal` | Placeholder for the future portal |
| `packages/contracts` | OpenAPI source and generated bundle |
| `server/cmd/server` | Server entry point |
| `server/config` | Server configuration and validation |
| `server/internal` | Domain, use cases, ports, and adapters |
| `server/migrations` | PostgreSQL schema migrations |
| `server/e2e` | End-to-end tests |

For an API change, update the contract, domain or use case, and HTTP adapter as needed. Add
tests where the behavior lives. The [architecture guide](docs/architecture.md) explains the
server layers.

### Generated files and migrations

- After changing OpenAPI sources, run `mise run contracts:generate`. Include the generated bundle,
  Go contract, and website types. See [the contract guide](packages/contracts/README.md).
- After changing migrations or queries in `server/internal/adapters/postgres/queries/`, run
  `mise run server:generate:sqlc` and include the generated Go files.
- Do not edit generated files by hand. Add new migration files instead of changing migrations
  that may already be applied. See [migration guidance](server/migrations/README) before
  rolling back or changing an existing database.

## Checks

Run these from the repository root:

| Command | What it checks |
| --- | --- |
| `mise run check` | Go tests, vet and lint; website typecheck and lint |
| `mise run server:test:e2e` | PostgreSQL and HTTP integration tests; requires Docker |
| `mise run apps:website:build` | Production website build |
| `mise run build` | Website and Linux AMD64 server builds |

Run `mise tasks` for the full list. The ordinary Go tests do not include tests behind the
`e2e` build tag. Run the end-to-end suite when changing SQL, migrations, confirmation delivery,
or server composition.

For Go formatting, run `golangci-lint fmt` from `server/`; the configured formatters include
both gofmt and golines. The website formatter is `pnpm --filter vmlc-website format`.
The website lint script limits Node's old-generation heap to 512 MiB to reduce memory pressure;
this is not a limit on the process's total memory.
`mise run check` needs a `golangci-lint` binary built with a Go version that supports the
module's Go version; install a compatible release if yours cannot load the project.
CI runs Go tests and vet, website checks and build, generation checks, and the Docker-based
integration tests. It does not currently run golangci-lint.

## Before opening a pull request

- Run the relevant checks and describe any you could not run.
- Include tests for changed behavior and regenerated files where needed.
- Update documentation and example settings when configuration or behavior changes.
- Describe migration or deployment impacts, and include screenshots for visible UI changes.
- Keep secrets and real signup data out of commits, logs, and issues. Report security concerns
  privately to the maintainers.

## Troubleshooting

- **A local write returns 403:** Check the trusted origin, `Content-Type: application/json`, and
  `X-VMLC-CSRF: 1`. `localhost` and `127.0.0.1` are different origins.
- **The server cannot find its database URL:** Export `VMLC__DATABASE_URL`; the server does not
  load `.env` automatically.
- **An editor cannot find a package for an e2e test:** The file uses `//go:build e2e`. Configure
  gopls with `buildFlags: ["-tags=e2e"]`; this repository includes VS Code and Zed settings.
- **Database tests did not run:** Use `mise run server:test:e2e` with Docker running.
