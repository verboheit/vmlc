# VMLC operations

`stack.base.yaml` and its `stack.stag.yaml` and `stack.prod.yaml` overlays are a Docker
Swarm deployment scaffold. The base alone requests
zero replicas; either overlay starts one server replica. The website is deployed separately.
No ports are published: configure an existing TLS-terminating reverse proxy to route
the VMLC hostname and `/api/` to the appropriate stack's `server:8080`. Match the
hostname as well as the path so Retreev's routes are not intercepted. The proxy must
preserve the browser's Origin and limit abusive traffic.
The API's in-memory rate limiter sees the proxy's address, not individual clients.

## Prerequisites

- A Swarm manager, an external overlay network shared with the proxy, and a
  reachable PostgreSQL database with TLS, backups and tested restoration. This stack does
  not create or back up PostgreSQL.
- Push the server image to a registry reachable by all nodes; use an immutable image
  digest. Configure the separately deployed website to reach the correct environment's API.
- Create Swarm secrets for the database URL and a Resend sending-only key scoped to the
  verified domain. Provision them securely on a manager without putting values in shell
  history or repository files. Secret names must already exist; mount permissions in
  the stack match the server image's nonroot UID 65532.
- Set `VMLC_SERVER_IMAGE` in the manager's deployment environment. For staging, also set
  `VMLC_STAG_EMAIL_FROM` and `VMLC_STAG_TRUSTED_ORIGINS`. Production uses the
  corresponding `VMLC_PROD_` variables. Use separate databases, secrets and network
  configuration for each environment, and never send staging confirmations to real users.
  The production sender can be
  `Verboheit <waitlist@mail.verboheit.org>`; trusted origins must match browser origins
  exactly, for example `https://verboheit.org`.

## Shared Swarm namespace

Use the stack names `vmlc_stag` and `vmlc_prod` below, which produce services
`vmlc_stag_server` and `vmlc_prod_server`. Do not deploy over a Retreev stack.
External resources are global to the Swarm, so the overlays use separate VMLC names:

| Environment | External ingress network | Database secret | Resend secret |
| --- | --- | --- | --- |
| Staging | `vmlc_stag_ingress` | `vmlc_stag_database_url_v1` | `vmlc_stag_resend_api_key_v1` |
| Production | `vmlc_prod_ingress` | `vmlc_prod_database_url_v1` | `vmlc_prod_resend_api_key_v1` |

Provision these resources before deploying; the stack does not create them. Attach the
appropriate proxy service to each VMLC network and route only the matching VMLC hostname.
Do not join VMLC to Retreev's internal networks or reuse its secrets, database, database
roles, registry image names, or deployment runner credentials. If PostgreSQL is shared,
create separate VMLC databases and least-privilege roles, and account for the shared
failure and backup domain.

For secret rotation, create a new namespaced secret and select its suffix using
`VMLC_STAG_DATABASE_SECRET_VERSION`, `VMLC_STAG_RESEND_SECRET_VERSION`,
`VMLC_PROD_DATABASE_SECRET_VERSION`, or `VMLC_PROD_RESEND_SECRET_VERSION`. Each defaults
to `v1`; for example, `v2` selects `vmlc_prod_database_url_v2`. Keep suffixes simple,
such as `v2`, and do not reuse names. Swarm secrets are immutable.

Namespaces do not reserve CPU, memory, disk, registry bandwidth, proxy capacity or
ports. Size and monitor both applications together before rollout; set resource limits
after measuring actual headroom, and verify VMLC deployment cannot alter Retreev routing.

## Release

The server release pipeline is defined in `.github/workflows/server-integration.yaml`
and `.github/workflows/server-deployment.yaml`. The website is not part of this release.
Configure these prerequisites before pushing a candidate:

- Protect `main`, candidate and stable tags, workflow files, and the `production`
  GitHub environment. Configure required reviewers for `production`; do not require
  approval for `staging` if it should deploy automatically. Environment protection and
  trusted tag creation are essential: privileged runners execute candidate source.
- Register isolated, trusted self-hosted Linux runners labelled `vmlc-staging` and
  `vmlc-production` on or securely connected to their respective Swarm managers.
  Each needs Docker manager access and permission to pull the GHCR packages. Docker
  access is effectively root access; do not run untrusted pull requests on these runners.
  Set the environment-specific sender, origin and optional secret-version GitHub
  environment variables listed above. Provision registry and proxy access separately.
- Ensure each environment's namespaced ingress network and secrets exist. The migration
  job joins that network and must reach its environment's PostgreSQL instance. Review
  database backups and migration compatibility before release.

From a clean `main` checkout matching `origin/main`, create and push an annotated
candidate tag:

```sh
mise run release -- server/v1.2.3-rc1 --dry-run
mise run release -- server/v1.2.3-rc1 --push
```

The integration workflow tests the server and PostgreSQL integration and builds runtime and
migration images once. After successful integration, the deployment workflow automatically
runs a migration job and deploys those immutable digests to staging. Its successful staging
run stores a receipt for 90 days. Both workflows must exist on the default branch for
automatic delivery. Confirm the
staging application and email flow manually; Swarm replica convergence is not an HTTP
readiness or end-to-end check.

Promote the exact successful **Server deployment** staging run using its GitHub Actions
run ID (not the integration run ID):

```sh
mise run promote -- 123456789
```

The production workflow checks the successful staging receipt, deploys the same source
and image digests after the GitHub environment gate, then publishes a stable tag and
GitHub Release. If publication fails after deployment, investigate before retrying;
the database and service may already have changed. A successful migration is never
automatically reversed, and failed migration jobs are retained for investigation. The
migration CLI receives the database URL as an argument inside the job container; restrict
manager/node access and avoid collecting secret-bearing process arguments or logs.

### Manual deployment

1. Back up the database and apply the matching numbered migrations **before** deploying.
   Use golang-migrate with PostgreSQL support from a secure administrative environment
   that can reach the database. Supply the database URL securely; CLI arguments can be
   visible in process listings. The migration files are in `server/migrations/`.
   Migrations are not applied by the stack or server, and Swarm does not provide Compose's
   migration dependency ordering. Verify success before continuing.
2. From a Swarm manager, validate and deploy:

   ```sh
   # Staging:
   docker stack config -c ops/stack.base.yaml -c ops/stack.stag.yaml
   docker stack deploy -c ops/stack.base.yaml -c ops/stack.stag.yaml vmlc_stag
   docker stack services vmlc_stag

   # Production, after independent review and migration:
   docker stack config -c ops/stack.base.yaml -c ops/stack.prod.yaml
   docker stack deploy -c ops/stack.base.yaml -c ops/stack.prod.yaml vmlc_prod
   docker stack services vmlc_prod
   ```

3. Configure and verify TLS and routing at the proxy. Test a waitlist signup and its
   confirmation email, and inspect service logs without exposing personal data or secrets.
   Confirm backups and monitoring independently.

For rollback, redeploy previously recorded image digests and secret references. Only roll
back schema changes after checking compatibility and taking a backup; down migrations can
destroy data. To rotate a secret, create a new Swarm secret, update its reference, and
redeploy; remove old secrets only after they are no longer used.
