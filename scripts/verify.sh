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
# library/ is the one that this repository and its example are pinned to, `bondstone check`,
# which checks the configuration, the documents, the code tags and the rules too, and
# `bondstone pack test` on every pack, bridge, adapter and preset of library/, which runs every
# fixture without a base. The base is not passed to it until build history, so `pack test`
# skips the fixtures with a base, which are, by component: adr accepted-edited, decided-deleted,
# start-status, status-step and supersede-passes; bug start-status and status-step;
# bug-capability exempted, passes and scenario-missing; capability start-status and
# status-step; change-adr decided-in-change and superseded-later; change-capability
# capability-forgotten; cli start-status and status-step; release released-edited and
# start-status; starter exempted, passes and spec-forgotten; starter-cli exempted, passes and
# unrecorded. The adapter speckit has none.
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
  echo "== bondstone pack test"
  if ! "$exe" pack test library/packs/* library/bridges/* library/adapters/* library/presets/*; then
    failed+=("bondstone pack test")
  fi
else
  failed+=("go build")
fi

if [ ${#failed[@]} -gt 0 ]; then
  printf 'verify: failed: %s\n' "${failed[@]}" >&2
  exit 1
fi
echo "verify: passed"
