#!/usr/bin/env bash
set -euo pipefail

usage() {
  echo "Usage: mise run release -- server/vX.Y.Z-rcN [--dry-run] [--push]"
}

tag=
dry_run=0
push=0
for arg in "$@"; do
  case "$arg" in
    --dry-run) dry_run=1 ;;
    --push) push=1 ;;
    -h|--help) usage; exit 0 ;;
    -*) echo "Unknown option: $arg" >&2; exit 1 ;;
    *) [[ -z "$tag" ]] || { usage >&2; exit 1; }; tag=$arg ;;
  esac
done
[[ "$tag" =~ ^server/v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)-rc(0|[1-9][0-9]*)$ ]] || {
  usage >&2; exit 1
}
cd "$(dirname "$0")/../.."
[[ "$(git symbolic-ref --quiet --short HEAD)" == main ]] || {
  echo "Release must start on main." >&2; exit 1
}
[[ -z "$(git status --porcelain --untracked-files=all)" ]] || {
  echo "Release requires a clean worktree." >&2; exit 1
}
sha=$(git rev-parse HEAD)
git cat-file -e "$sha:.github/workflows/server-integration.yaml" 2>/dev/null || {
  echo "Server integration workflow is not present in the release commit." >&2; exit 1
}
fetch_url=$(git remote get-url --all origin)
push_url=$(git remote get-url --push --all origin)
[[ "$fetch_url" == "$push_url" && "$fetch_url" != *$'\n'* ]] || {
  echo "Origin must have one matching fetch and push URL." >&2; exit 1
}
remote_sha=$(git ls-remote --exit-code origin refs/heads/main | cut -f1)
[[ "$sha" == "$remote_sha" ]] || {
  echo "HEAD must match origin/main." >&2; exit 1
}
remote_tag=$(git ls-remote --tags origin "refs/tags/$tag")
if git show-ref --verify --quiet "refs/tags/$tag" || [[ -n "$remote_tag" ]]; then
  echo "Release tag already exists." >&2; exit 1
fi
printf 'Candidate %s at %s\n' "$tag" "$sha"
if (( dry_run )); then
  echo "Dry run: no tag created or pushed."
  exit 0
fi
git tag -a "$tag" -m "Release $tag"
if (( push )); then
  git push origin "refs/tags/$tag"
else
  echo "Tag created locally. Push it explicitly when ready."
fi
