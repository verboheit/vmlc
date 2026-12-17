# API contract

Use camelCase for JSON property names. `openapi.yaml` is the root of the source contract; `paths/` and `schemas/` contain reusable definitions. Add a `parameters/` directory when shared parameters are needed. Edit these sources, not the generated `openapi.bundle.yaml` or generated Go and TypeScript files. Validation and routing remain in the HTTP adapter; generated types do not validate requests at runtime. The server also accepts JSON null for string fields as Go's JSON decoder does, and applies additional email and phone validation described by the handler.

From the `vmlc` directory, install the pinned workspace dependencies with `pnpm install --frozen-lockfile`, then run:

```sh
pnpm generate:api
```

This bundles the source with the pinned Redocly CLI and generates TypeScript types and the Go strict std-http-server contract from `openapi.bundle.yaml` using the pinned `openapi-typescript` and `oapi-codegen` versions. Go may download the generator on first use. Commit source changes, the bundle, `server/internal/adapters/restapi/contract/api.gen.go`, and `apps/website/src/generated/api.ts` together. Rerun generation and check for an empty diff in generated files to verify they are up to date. To bundle without generating types, run `pnpm bundle:api`.

The contract describes application responses, not the standard library's default responses for unsupported methods or static-file routes. Changes to the schema must be reconciled with the handler's normalization, validation, and response behavior.
