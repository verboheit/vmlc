#!/bin/bash
set -euo pipefail

# Creates, updates, or deletes Docker Swarm secrets from a .env file.
#
# Usage:
#   ./ops/scripts/manage-secrets.sh .env.production                # dry run (preview)
#   ./ops/scripts/manage-secrets.sh .env.production --create        # create secrets
#   ./ops/scripts/manage-secrets.sh .env.production --update        # update secrets (temp-secret rotation)
#   ./ops/scripts/manage-secrets.sh .env.production --delete        # detach from services + remove
#   ./ops/scripts/manage-secrets.sh .env.production --remove        # remove (fails if in use)
#   ./ops/scripts/manage-secrets.sh .env.pem --preview-files        # validate and preview file secrets
#   ./ops/scripts/manage-secrets.sh .env.pem --create-files         # create file secrets, no rotation
# --update requires jq to inspect Swarm service mounts.
#
# File modes require each non-comment line to be KEY=@file:/absolute/path.
# Use a separate, private env file; file contents are sent exactly as-is.
#
# The script maps each line in the env file to a swarm secret named:
#   <prefix>_<lowercased-key>
# For example, PREFIX=vmlc_prod + KEY=DATABASE_URL_V1 → vmlc_prod_database_url_v1

PREFIX="${PREFIX:-}"

ENV_FILE="${1:?Usage: $0 <env_file> [--create|--update|--delete|--remove|--preview|--preview-files|--create-files]}"
MODE="${2:---preview}"

if [[ ! -f "$ENV_FILE" ]]; then
  echo "Error: $ENV_FILE not found"
  exit 1
fi

# Validate mode
case "$MODE" in
  --preview|--create|--update|--delete|--remove|--preview-files|--create-files) ;;
  *) echo "Error: invalid mode"; exit 1 ;;
esac

SECRET_NAME() {
  local raw="$1"
  local key="${raw#"${PREFIX:+${PREFIX}_}"}"
  echo "${PREFIX:+${PREFIX}_}${key,,}"
}

preview() {
  echo "=== Preview: secrets that would be created from $ENV_FILE ==="
  while IFS='=' read -r key rest || [[ -n "$key" ]]; do
    key="$(echo "$key" | xargs)"
    [[ -z "$key" || "$key" =~ ^# ]] && continue
    local name; name=$(SECRET_NAME "$key")
    echo "  → $name"
  done < "$ENV_FILE"
}

create() {
  while IFS='=' read -r key rest || [[ -n "$key" ]]; do
    key="$(echo "$key" | xargs)"
    [[ -z "$key" || "$key" =~ ^# ]] && continue
    local name; name=$(SECRET_NAME "$key")
    local value="${rest#\"}"; value="${value%\"}"
    if docker secret inspect "$name" &>/dev/null; then
      echo "  ∃ $name (already exists, skipping)"
    else
      echo "$value" | docker secret create "$name" -
      echo "  ✓ $name created"
    fi
  done < "$ENV_FILE"
}

update() {
  if ! command -v jq >/dev/null 2>&1; then
    echo "Error: update requires jq; install it before retrying." >&2
    return 1
  fi
  local -a names=() values=() original_ids=() temp_names=() temp_ids=() service_names=() service_ids=()
  local -A seen=() id_by_name=() replace_by_id=() affected=() removed=()
  local line key value name stem trimmed id temp sid target uid gid mode destination state i temp_index=0
  local secret_listing services_json refs_json selected_ids service_listing
  local -a update_args=()

  stem="${PREFIX:+${PREFIX}_}"
  while IFS= read -r line || [[ -n "$line" ]]; do
    [[ -z "${line//[[:space:]]/}" || "$line" =~ ^[[:space:]]*# ]] && continue
    [[ "$line" == *=* ]] || { echo "Error: invalid assignment; use KEY=value on every input line." >&2; return 1; }
    key="${line%%=*}"; value="${line#*=}"
    key="${key#"${key%%[![:space:]]*}"}"; key="${key%"${key##*[![:space:]]}"}"
    [[ "$key" =~ ^[A-Za-z_][A-Za-z0-9_]*$ ]] || { echo "Error: invalid assignment; use KEY=value on every input line." >&2; return 1; }
    if [[ -n "$stem" && "$key" == "$stem"* ]]; then name="$stem${key#"$stem"}"; else name="$stem$key"; fi
    name="${name,,}"
    [[ "$name" =~ ^[A-Za-z0-9][A-Za-z0-9_.-]{0,254}$ ]] || { echo "Error: invalid secret name; review the prefix and input keys." >&2; return 1; }
    [[ -z "${seen[$name]+x}" ]] || { echo "Error: duplicate secret name; remove duplicate input keys." >&2; return 1; }
    seen[$name]=1
    if [[ "${value:0:1}" == '"' ]]; then value="${value:1}"; fi
    if [[ "${value: -1}" == '"' ]]; then value="${value:0:${#value}-1}"; fi
    trimmed="${value#"${value%%[![:space:]]*}"}"
    [[ "$trimmed" != @file:* ]] || { echo "Error: File references are not supported by update; use the separate file-secret modes." >&2; return 1; }
    [[ -n "${value//[[:space:]]/}" ]] || { echo "Error: blank secret value; provide a nonempty value before updating." >&2; return 1; }
    names+=("$name"); values+=("$value")
  done < "$ENV_FILE"
  ((${#names[@]})) || { echo "Error: no secret assignments found in $ENV_FILE" >&2; return 1; }

  secret_listing="$(docker secret ls --format '{{.ID}}' 2>/dev/null)" || { echo "Error: Retain existing secrets; could not list secrets." >&2; return 1; }
  while IFS= read -r id; do
    [[ -n "$id" ]] || continue
    local secret_info
    secret_info="$(docker secret inspect "$id" 2>/dev/null)" || { echo "Error: Retain existing secrets; could not inspect secrets." >&2; return 1; }
    name="$(jq -er '.[0].Spec.Name' <<< "$secret_info")" || return 1
    id="$(jq -er '.[0].ID' <<< "$secret_info")" || return 1
    id_by_name[$name]="$id"
  done <<< "$secret_listing"
  for name in "${names[@]}"; do
    id="${id_by_name[$name]-}"; original_ids+=("$id")
    if [[ -n "$id" ]]; then
      # Leave room for the suffix under Docker's 64-character name limit.
      temp="${name:0:30}-tmp-${RANDOM}${RANDOM}-$$"; temp_names+=("$temp")
      replace_by_id[$id]="$temp"
    else temp_names+=(""); fi
  done

  service_listing="$(docker service ls --format '{{.Name}}' 2>/dev/null)" || { echo "Error: Retain existing secrets; could not list services." >&2; return 1; }
  inspect_services() {
    local service item
    local -a items=()
    for service in "$@"; do
      item="$(docker service inspect "$service" 2>/dev/null)" || return 1
      items+=("$item")
    done
    printf '%s\n' "${items[@]}" | jq -sc 'add // []'
  }
  if [[ -n "$service_listing" ]]; then
    mapfile -t service_names <<< "$service_listing"
    services_json="$(inspect_services "${service_names[@]}")" || { echo "Error: Retain existing secrets; could not inspect services." >&2; return 1; }
    mapfile -t service_ids < <(jq -r '.[].ID' <<< "$services_json")
  else services_json='[]'; fi
  selected_ids="$(printf '%s\n' "${original_ids[@]}" | jq -Rsc 'split("\n") | map(select(length > 0))')"
  if ! jq -e --argjson ids "$selected_ids" '
      [.[] as $s | ($s.Spec.TaskTemplate.ContainerSpec.Secrets // [])[]
       | select(.SecretID as $sid | $ids | index($sid))]
      | all(.[]; (.File | type == "object") and
          (.File.Name | type == "string" and length > 0 and (contains(",") | not) and (contains("\n") | not)) and
          (.File.UID | type == "string" and test("^[0-9]+$")) and
          (.File.GID | type == "string" and test("^[0-9]+$")) and
          (.File.Mode | type == "number" and . >= 0 and . <= 4095 and floor == .))
    ' <<< "$services_json" >/dev/null; then
    echo "Error: unsupported secret mount; inspect service mounts before retrying." >&2; return 1
  fi

  # The selected values are staged before any service is changed.
  for i in "${!names[@]}"; do
    [[ -n "${original_ids[$i]}" ]] || continue
    echo "Staging ${names[$i]}..."
    id="$(printf '%s\n' "${values[$i]}" | docker secret create "${temp_names[$i]}" - 2>/dev/null)" || {
      echo "Error: Retain existing secrets; could not stage ${names[$i]}." >&2; return 1;
    }
    [[ -n "$id" ]] || { echo "Error: temporary secret inspection returned no ID." >&2; return 1; }
    temp_ids+=("$id")
  done
  for i in "${!names[@]}"; do
    [[ -n "${original_ids[$i]}" ]] && continue
    echo "Creating ${names[$i]}..."
    printf '%s\n' "${values[$i]}" | docker secret create "${names[$i]}" - >/dev/null 2>&1 || { echo "Error: Retain existing secrets; creation failed." >&2; return 1; }
  done

  refs_json="$(jq -c --argjson ids "$selected_ids" '
    [.[] as $s | ($s.Spec.TaskTemplate.ContainerSpec.Secrets // [])[]
     | select(.SecretID as $sid | $ids | index($sid))
     | {service:$s.ID,secret:.SecretID,source:(.SecretName // .SecretID),target:.File.Name,uid:.File.UID,gid:.File.GID,mode:.File.Mode}]
  ' <<< "$services_json")"
  rotate_refs() {
    local current_id current_source replacement current_sid ref_target ref_uid ref_gid ref_mode
    local -a args=()
    while IFS= read -r current_sid; do
      [[ -n "$current_sid" ]] || continue
      args=(service update --detach=false); removed=()
      while IFS=$'\t' read -r current_id current_source ref_target ref_uid ref_gid ref_mode; do
        replacement="${replace_by_id[$current_id]-}"; [[ -n "$replacement" ]] || continue
        if [[ -z "${removed[$current_id]+x}" ]]; then args+=(--secret-rm "$current_source"); removed[$current_id]=1; fi
        printf -v mode '%04o' "$ref_mode"
        args+=(--secret-add "source=$replacement,target=$ref_target,uid=$ref_uid,gid=$ref_gid,mode=$mode")
      done < <(jq -r --arg sid "$current_sid" '.[] | select(.service==$sid) | [.secret,.source,.target,.uid,.gid,(.mode|tostring)] | @tsv' <<< "$refs_json")
      ((${#args[@]} > 3)) || continue
      echo "Updating service $current_sid..."
      docker "${args[@]}" "$current_sid" >/dev/null 2>&1 || { echo "Error: Retain existing secrets; service update failed." >&2; return 1; }
      state="$(docker service inspect "$current_sid" 2>/dev/null | jq -r '.[0].UpdateStatus.State // ""')" || { echo "Error: Retain existing secrets; inspect failed." >&2; return 1; }
      [[ "$state" == completed ]] || { echo "Error: Retain existing secrets; service update did not converge." >&2; return 1; }
      affected[$current_sid]=1
    done < <(jq -r '.[].service' <<< "$refs_json" | sort -u)
  }

  # Switch every referenced old secret to its temporary replacement in one
  # update per affected service, regardless of how many secrets it mounts.
  rotate_refs || return 1
  if [[ -n "$service_listing" ]]; then services_json="$(inspect_services "${service_ids[@]}")" || { echo "Error: Retain existing secrets; inspect failed." >&2; return 1; }; else services_json='[]'; fi
  for id in "${original_ids[@]}"; do
    [[ -n "$id" ]] || continue
    if jq -e --arg id "$id" '[.[] | (.Spec.TaskTemplate.ContainerSpec.Secrets // [])[]? | select(.SecretID==$id)] | length>0' <<< "$services_json" >/dev/null; then
      echo "Error: Retain existing secrets; original remains referenced." >&2; return 1
    fi
  done
  for id in "${original_ids[@]}"; do [[ -z "$id" ]] || docker secret rm "$id" >/dev/null 2>&1 || { echo "Error: Retain existing secrets; removal failed." >&2; return 1; }; done

  local -A final_by_temp_id=()
  for i in "${!names[@]}"; do
    [[ -n "${original_ids[$i]}" ]] || continue
    printf '%s\n' "${values[$i]}" | docker secret create "${names[$i]}" - >/dev/null 2>&1 || {
      echo "Error: Retain existing secrets; could not recreate ${names[$i]}." >&2; return 1;
    }
    final_by_temp_id["${temp_ids[$temp_index]}"]="${names[$i]}"
    ((temp_index+=1))
  done
  replace_by_id=()
  for i in "${!temp_ids[@]}"; do replace_by_id["${temp_ids[$i]}"]="${final_by_temp_id[${temp_ids[$i]}]}"; done
  if [[ -n "$service_listing" ]]; then services_json="$(inspect_services "${service_ids[@]}")" || { echo "Error: Retain existing secrets; inspect failed." >&2; return 1; }; else services_json='[]'; fi
  local temp_ids_json
  temp_ids_json="$(printf '%s\n' "${temp_ids[@]}" | jq -Rsc 'split("\n") | map(select(length > 0))')"
  refs_json="$(jq -c --argjson ids "$temp_ids_json" '
    [.[] as $s | ($s.Spec.TaskTemplate.ContainerSpec.Secrets // [])[]
     | select(.SecretID as $sid | $ids | index($sid))
     | {service:$s.ID,secret:.SecretID,source:(.SecretName // .SecretID),target:.File.Name,uid:.File.UID,gid:.File.GID,mode:.File.Mode}]
  ' <<< "$services_json")"
  rotate_refs || return 1
  if [[ -n "$service_listing" ]]; then services_json="$(inspect_services "${service_ids[@]}")" || { echo "Error: Retain existing secrets; inspect failed." >&2; return 1; }; else services_json='[]'; fi
  for id in "${temp_ids[@]}"; do
    if jq -e --arg id "$id" '[.[] | (.Spec.TaskTemplate.ContainerSpec.Secrets // [])[]? | select(.SecretID==$id)] | length>0' <<< "$services_json" >/dev/null; then
      echo "Error: Retain existing secrets; temporary secret remains referenced." >&2; return 1
    fi
  done
  for id in "${temp_ids[@]}"; do docker secret rm "$id" >/dev/null 2>&1 || { echo "Error: Retain existing secrets; removal failed." >&2; return 1; }; done
  echo "Secrets updated successfully."
}

delete() {
  while IFS='=' read -r key rest || [[ -n "$key" ]]; do
    key="$(echo "$key" | xargs)"
    [[ -z "$key" || "$key" =~ ^# ]] && continue
    local name; name=$(SECRET_NAME "$key")

    if ! docker secret inspect "$name" &>/dev/null; then
      echo "  ~ $name not found, skipping"
      continue
    fi

    echo "  → detaching $name from services"
    local stacks
    stacks=$(docker stack ls --format '{{.Name}}')
    for stack in $stacks; do
      docker stack services "$stack" --format '{{.Name}}' 2>/dev/null | while read -r svc; do
        local has_secret
        has_secret=$(docker service inspect "$svc" --format '{{range .Spec.TaskTemplate.ContainerSpec.Secrets}}{{.SecretName}}{{"\n"}}{{end}}' 2>/dev/null | grep -x "$name" || true)
        if [[ -n "$has_secret" ]]; then
          echo "    → removing from $svc"
          docker service update --secret-rm "$name" "$svc" > /dev/null 2>&1 || true
          sleep 1
        fi
      done
    done

    if docker secret rm "$name" 2>/dev/null; then
      echo "  ✓ $name deleted"
    else
      echo "  ✗ $name could not be deleted (still in use?)"
    fi
  done < "$ENV_FILE"
}

remove() {
  while IFS='=' read -r key rest || [[ -n "$key" ]]; do
    key="$(echo "$key" | xargs)"
    [[ -z "$key" || "$key" =~ ^# ]] && continue
    local name; name=$(SECRET_NAME "$key")
    if docker secret rm "$name" 2>/dev/null; then
      echo "  ✓ $name removed"
    else
      echo "  ~ $name not found or in use"
    fi
  done < "$ENV_FILE"
}

file_secrets() {
  local tmpdir line key path name snapshot line_number=0
  local -a names=() snapshots=()
  local -A seen=()
  umask 077
  tmpdir=$(mktemp -d) || { echo "Error: cannot create private temporary directory" >&2; return 1; }
  FILE_SECRETS_TMPDIR=$tmpdir
  trap 'rm -rf -- "$FILE_SECRETS_TMPDIR"' EXIT
  trap 'exit 1' HUP INT TERM

  while IFS= read -r line || [[ -n "$line" ]]; do
    ((line_number+=1))
    [[ "$line" =~ ^[[:space:]]*(#|$) ]] && continue
    if [[ ! "$line" =~ ^([A-Za-z_][A-Za-z0-9_]*)=@file:(/.*)$ ]]; then
      echo "Error: invalid file reference on line $line_number" >&2; return 1
    fi
    key=${BASH_REMATCH[1]}
    path=${BASH_REMATCH[2]}
    name=$(SECRET_NAME "$key")
    if [[ ! "$name" =~ ^[a-zA-Z0-9][a-zA-Z0-9_.-]*$ || ${#name} -gt 255 ]]; then
      echo "Error: invalid secret name on line $line_number" >&2; return 1
    fi
    if [[ -n ${seen[$name]+present} ]]; then
      echo "Error: duplicate secret name on line $line_number" >&2; return 1
    fi
    seen[$name]=1
    snapshot="$tmpdir/${#names[@]}"
    if [[ ! -f "$path" || ! -r "$path" ]] || ! cat -- "$path" > "$snapshot" 2>/dev/null || [[ ! -s "$snapshot" ]]; then
      echo "Error: file on line $line_number must be readable, regular, and nonempty" >&2; return 1
    fi
    names+=("$name")
    snapshots+=("$snapshot")
  done < "$ENV_FILE"

  local i
  for ((i=0; i<${#names[@]}; i++)); do
    name=${names[$i]}
    if [[ "$MODE" == --preview-files ]]; then
      echo "  → $name"
    elif docker secret inspect "$name" &>/dev/null; then
      echo "  ∃ $name (already exists, skipping)"
    else
      if ! docker secret create "$name" - < "${snapshots[$i]}" > /dev/null 2>&1; then
        echo "Error: failed to create secret $name" >&2; return 1
      fi
      echo "  ✓ $name created"
    fi
  done
}

case "$MODE" in
  --preview-files|--create-files) file_secrets ;;
  --preview) preview ;;
  --create)  create ;;
  --update)  update ;;
  --delete)  delete ;;
  --remove)  remove ;;
esac
