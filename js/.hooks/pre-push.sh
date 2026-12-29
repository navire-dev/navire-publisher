#!/bin/sh

set -eu

root=$(git rev-parse --show-toplevel)
script_dir=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
module_dir=$(CDPATH= cd -- "$script_dir/.." && pwd)

scope_input=$(mktemp)
trap 'rm -f "$scope_input"' EXIT
trap 'exit 1' HUP INT TERM

empty_tree=$(git hash-object -t tree /dev/null)
zero_sha=0000000000000000000000000000000000000000

while read -r local_ref local_sha remote_ref remote_sha; do
  [ -z "$local_sha" ] && continue
  [ "$local_sha" = "$zero_sha" ] && continue

  if [ "$remote_sha" = "$zero_sha" ]; then
    git -C "$root" diff --name-only "$empty_tree" "$local_sha" -- js/ >>"$scope_input"
    continue
  fi

  git -C "$root" diff --name-only "$remote_sha" "$local_sha" -- js/ >>"$scope_input"
done

if [ ! -s "$scope_input" ]; then
  echo "No pushed JavaScript changes. Skipping JavaScript checks."
  exit 0
fi

cd "$module_dir"
echo "Running JavaScript checks before push..."

if ! make all; then
  echo "Error: JavaScript checks failed. Push aborted."
  exit 1
fi
