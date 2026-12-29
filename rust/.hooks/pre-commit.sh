#!/bin/sh

set -eu

root=$(git rev-parse --show-toplevel)
changed=$(git diff --cached --name-only -- rust/)
[ -n "$changed" ] || exit 0

cd "$root/rust"
make check
