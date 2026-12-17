#!/usr/bin/env bash
set -euo pipefail

target=${1:?environment required}
case "$target" in
  staging)
    stack=vmlc_stag
    overlay=ops/infra/server/stack.stag.yaml
    network=vmlc_stag_data
    secret="vmlc_stag_database_url_${VMLC_STAG_DATABASE_SECRET_VERSION:-v1}"
    ;;
  production)
    stack=vmlc_prod
    overlay=ops/infra/server/stack.prod.yaml
    network=vmlc_prod_data
    secret="vmlc_prod_database_url_${VMLC_PROD_DATABASE_SECRET_VERSION:-v1}"
    ;;
  *) echo "Invalid environment" >&2; exit 1 ;;
esac
[[ "${VMLC_SERVER_IMAGE:-}" =~ @sha256:[0-9a-f]{64}$ ]]
[[ "${VMLC_MIGRATION_IMAGE:-}" =~ @sha256:[0-9a-f]{64}$ ]]
[[ "${GITHUB_RUN_ID:-}" =~ ^[0-9]+$ && "${GITHUB_RUN_ATTEMPT:-}" =~ ^[0-9]+$ ]]
job="${stack}_migration_${GITHUB_RUN_ID}_${GITHUB_RUN_ATTEMPT}"
docker network inspect "$network" >/dev/null
docker secret inspect "$secret" >/dev/null
docker stack config -c ops/infra/server/stack.base.yaml -c "$overlay" >/dev/null

# A unique job is retained for diagnosis if it fails or times out.
docker service create --name "$job" --mode replicated-job --replicas 1 \
  --restart-condition none --with-registry-auth --network "$network" \
  --secret "source=$secret,target=database-url" "$VMLC_MIGRATION_IMAGE" >/dev/null
for ((i=0; i<120; i++)); do
  state=$(docker service ps --no-trunc --format '{{.CurrentState}}' "$job")
  if [[ "$state" == Complete* ]]; then
    docker service rm "$job" >/dev/null
    break
  fi
  if [[ "$state" == Failed* || "$state" == Rejected* ]]; then
    echo "Migration failed; inspect service $job before retrying." >&2
    exit 1
  fi
  if (( i == 119 )); then
    echo "Migration timed out; inspect service $job before retrying." >&2
    exit 1
  fi
  sleep 5
done
docker stack deploy --with-registry-auth -c ops/infra/server/stack.base.yaml -c "$overlay" "$stack"
for ((i=0; i<120; i++)); do
  actual=$(docker service inspect --format '{{.Spec.TaskTemplate.ContainerSpec.Image}}' "${stack}_server")
  replicas=$(docker service ls --filter "name=^${stack}_server$" --format '{{.Replicas}}')
  if [[ "$actual" == "$VMLC_SERVER_IMAGE" && "$replicas" == "1/1" ]]; then
    exit 0
  fi
  sleep 5
done
echo "Server did not converge; inspect ${stack}_server." >&2
exit 1
