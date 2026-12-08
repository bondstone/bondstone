#!/usr/bin/env bash
# Verify a build before it is merged: the tests, then bondstone's check of this repository.
#
#   scripts/verify.sh <base branch>
#
# Runs both steps even when the first fails, says which failed, and exits non-zero when either
# did. The binary is built into a temporary folder, never into the working tree.
# bondstone's check of this repository is `bondstone check`, which checks the configuration
# too. The base is not passed to it until build history.
set -uo pipefail

if [ $# -ne 1 ] || [ -z "$1" ]; then
  echo "usage: scripts/verify.sh <base branch>" >&2
  exit 2
fi
base=$1
cd "$(git rev-parse --show-toplevel)" || exit 2
if ! git rev-parse --verify --quiet "$base^{commit}" >/dev/null &&
  ! git rev-parse --verify --quiet "origin/$base^{commit}" >/dev/null; then
  echo "verify: neither $base nor origin/$base is a commit" >&2
  exit 2
fi

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
failed=()

echo "== go test ./..."
if ! go test ./...; then
  failed+=("go test")
fi

echo "== bondstone check"
exe=$tmp/bondstone$(go env GOEXE)
if go build -o "$exe" ./cmd/bondstone; then
  if ! "$exe" check; then
    failed+=("bondstone check")
  fi
else
  failed+=("go build")
fi

if [ ${#failed[@]} -gt 0 ]; then
  printf 'verify: failed: %s\n' "${failed[@]}" >&2
  exit 1
fi
echo "verify: passed"
