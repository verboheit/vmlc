# VMLC PostgreSQL

This stack defaults to one PostgreSQL 19 instance as `vmlc_postgres_server`, hosting
separate `vmlc_stag` and `vmlc_prod` databases. Staging and production have distinct
database roles and data networks, but share the database process, host, storage,
administrator, resource limits, backup and failure domain. This is not high
availability or complete staging/production isolation.

## Provision

1. Choose exactly one Swarm node for the database, verify its persistent disk and
   label it `vmlc_postgres_data=true`. Do not apply that label to multiple nodes:
   the local Docker volume is node-specific and Swarm does not replicate it.
2. On that node, create the external local volume `vmlc_postgres_data`. On a Swarm
   manager create the external overlay networks `vmlc_stag_data` and
   `vmlc_prod_data`, preferably with `--opt encrypted` where supported. Only the
   appropriate application, migration job and PostgreSQL should join each network.
3. Securely create the Swarm secret `vmlc_postgres_admin_password_v1` with a strong
   password. Do not put the password in a command argument, shell history, or Git.
   The secret initializes the PostgreSQL superuser `vmlc_admin` only when the data
   directory is empty. Changing this secret later does **not** change an existing
   PostgreSQL password.
4. The stack defaults to `postgres:19-alpine`. For production, set
   `VMLC_POSTGRES_IMAGE` to a reviewed PostgreSQL **19** image pinned by digest;
   the override is not automatically checked for its major version. From a Swarm manager:

   ```sh
   docker stack config -c ops/infra/postgres/stack.yaml
   docker stack deploy -c ops/infra/postgres/stack.yaml vmlc_postgres
   docker stack services vmlc_postgres
   ```

   Wait until PostgreSQL is ready before continuing. No database port is published.
5. On the database node, open an interactive `psql` session inside the PostgreSQL
   container as `vmlc_admin` against `postgres`. Access to the container and Docker
   socket is privileged. Create separate login roles and databases:

   ```sql
   CREATE ROLE vmlc_stag LOGIN;
   CREATE ROLE vmlc_prod LOGIN;
   CREATE DATABASE vmlc_stag OWNER vmlc_stag;
   CREATE DATABASE vmlc_prod OWNER vmlc_prod;
   REVOKE CONNECT ON DATABASE vmlc_stag FROM PUBLIC;
   REVOKE CONNECT ON DATABASE vmlc_prod FROM PUBLIC;
   GRANT CONNECT ON DATABASE vmlc_stag TO vmlc_stag;
   GRANT CONNECT ON DATABASE vmlc_prod TO vmlc_prod;
   \password vmlc_stag
   \password vmlc_prod
   ```

   Enter separate strong passwords at the prompts; do not put password SQL in a
   command line or migration file. Verify each role cannot connect to the other
   database. The roles own their own databases because the migration job must create
   and alter schema objects; separate migration and runtime roles are not configured.
6. Create the application database URL Swarm secrets named in `ops/README.md`,
   using the matching role, password and database, and host `vmlc_postgres_server`
   on port `5432`. URL-encode credentials. Configure and verify TLS before using
   `sslmode=verify-full`; the stock stack does **not** configure PostgreSQL TLS or
   issue certificates. Encrypted overlays protect network traffic between Swarm
   nodes but do not replace PostgreSQL TLS or authentication.

## Operations

Back up both databases and test restoration to a separate instance before accepting
production data. A named volume is not a backup. Monitor disk, database health,
connections and backup age; do not assume Swarm task status proves database readiness.
Coordinate PostgreSQL upgrades, migrations and maintenance for both environments.
PostgreSQL 19 stores its data under the mounted `/var/lib/postgresql` directory.
An existing PostgreSQL 16 volume cannot be upgraded just by changing the image or
mount path; plan and test a proper major-version upgrade or backup and restore first.

To rotate the admin password, change the PostgreSQL role password explicitly and
coordinate a new Swarm secret; replacing `POSTGRES_PASSWORD_FILE` alone has no effect
on an initialized volume. Never remove the volume or deploy against an empty replacement
without a tested restoration plan. A failed node requires recovery of its volume or
restoration from backup; the placement constraint intentionally prevents automatic
startup on an empty volume elsewhere.
