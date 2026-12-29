#!/bin/sh

set -eu

root=$(git rev-parse --show-toplevel) || exit 1
cd "$root/js" || exit 1

staged=$(git -C "$root" diff --cached --name-only --diff-filter=ACDMRT -- js/)

if [ -z "$staged" ]; then
  echo "No staged JavaScript changes. Skipping JavaScript checks."
  exit 0
fi

echo "Running JavaScript checks..."
if ! make check; then
  echo "Error: JavaScript checks failed. Commit aborted."
  exit 1
fi
