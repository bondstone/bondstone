#!/usr/bin/env bash
# Verify a build before it is merged: the tests, then bondstone's check of this repository.
#
#   scripts/verify.sh <base branch>
#
# Runs every step even when one fails, says which failed, and exits non-zero when any did.
# The binary is built into a temporary folder, never into the working tree, and the library
# of this repository is installed beside it as users have it: the engine finds the library
# at <prefix>/share/bondstone/library for the binary at <prefix>/bin/bondstone. The steps are
# the tests, `bondstone update --restore`, which verifies that the library installed from
# library/ is the one that this repository and its example are pinned to, and `bondstone
# check`, which checks the configuration, the documents and the code tags too. The base is
# not passed to it until build history, and `pack test` comes with build rules, so no fixture
# of the library runs yet.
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

exe=$tmp/bin/bondstone$(go env GOEXE)
if go build -o "$exe" ./cmd/bondstone; then
  mkdir -p "$tmp/share/bondstone"
  cp -R library "$tmp/share/bondstone/library"
  echo "== bondstone update --restore"
  if ! "$exe" update --restore; then
    failed+=("bondstone update --restore")
  fi
  echo "== bondstone check"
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
