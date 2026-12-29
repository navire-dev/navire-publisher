#!/bin/sh

set -eu

root=$(git rev-parse --show-toplevel)
script_dir=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
module_dir=$(CDPATH= cd -- "$script_dir/.." && pwd)
module_path=${module_dir#"$root/"}

cd "$module_dir"

if [ -z "${GOTMPDIR:-}" ]; then
  GOTMPDIR="${XDG_CACHE_HOME:-$HOME/.cache}/go/tmp"
  export GOTMPDIR
fi

mkdir -p "$GOTMPDIR"

scope_input=$(mktemp "$GOTMPDIR/pre-push-XXXXXX")

trap 'rm -f "$scope_input"' EXIT
trap 'exit 1' HUP INT TERM

empty_tree=$(git hash-object -t tree /dev/null)
zero_sha=0000000000000000000000000000000000000000

while read -r local_ref local_sha remote_ref remote_sha; do
  [ -z "$local_sha" ] && continue
  [ "$local_sha" = "$zero_sha" ] && continue

  if [ "$remote_sha" = "$zero_sha" ]; then
    git -C "$root" diff --name-only \
      "$empty_tree" "$local_sha" \
      -- "$module_path/" >>"$scope_input"
    continue
  fi

  git -C "$root" diff --name-only \
    "$remote_sha" "$local_sha" \
    -- "$module_path/" >>"$scope_input"
done

scopes=$("$script_dir/scopes.sh" <"$scope_input")

if ! printf '%s\n' "$scopes" | grep -qx go; then
  echo "No pushed Go changes. Skipping Go checks."
  exit 0
fi

echo "Running Go tests..."

if ! go test ./...; then
  echo "Error: Go tests failed. Push aborted."
  exit 1
fi

if printf '%s\n' "$scopes" | grep -qx deps; then
  echo "Running Go vulnerability scan..."

  if ! govulncheck ./...; then
    echo "Error: vulnerabilities found. Push aborted."
    exit 1
  fi
fi
