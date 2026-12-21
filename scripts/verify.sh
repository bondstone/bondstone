#!/usr/bin/env bash
# Verify a build before it is merged: the tests, then bondstone's check of this repository and
# of its example, and that their views are current.
#
#   scripts/verify.sh [<base branch>]
#
# Runs every step even when one fails, says which failed, and exits non-zero when any did.
# The binary is built into a temporary folder, never into the working tree, and the library
# of this repository is installed beside it as users have it: the engine finds the library
# at <prefix>/share/bondstone/library for the binary at <prefix>/bin/bondstone. The steps are
# the tests; `bondstone update --restore`, which verifies that the library installed from
# library/ is the one that this repository is pinned to; `bondstone check`, which checks the
# configuration, the documents, the code tags, the rules and the views too; `bondstone gen`,
# which must write and delete nothing, so that a view edited by hand or forgotten fails; the
# same three steps for example/; and `bondstone pack test` on every pack, bridge, adapter and
# preset of library/.
#
# With a base branch, the check is `bondstone check --base=<base branch>`, or
# `--base=origin/<base branch>` when only that exists, so that it also compares this repository
# with the commit where the work left that branch. The example is no repository of its own, so
# it is copied into one that holds the example as it was at that commit, then as it is now, and
# checked against the former. Without a base branch, both are checked without a base.
#
# `pack test` runs every fixture of every pack, bridge, adapter and preset of library/, with a
# base or without, with their diff rules and the trailers of their messages, its views written
# first unless it says `gen: false`. There is none that it cannot run, and it skips none; a
# fixture that takes components from a git source could not run, since a fixture never fetches,
# and the library holds none.
set -uo pipefail

if [ $# -gt 1 ] || { [ $# -eq 1 ] && [ -z "$1" ]; }; then
  echo "usage: scripts/verify.sh [<base branch>]" >&2
  exit 2
fi
base=${1:-}
cd "$(git rev-parse --show-toplevel)" || exit 2
if [ -n "$base" ] && ! git rev-parse --verify --quiet "$base^{commit}" >/dev/null; then
  if ! git rev-parse --verify --quiet "origin/$base^{commit}" >/dev/null; then
    echo "verify: neither $base nor origin/$base is a commit" >&2
    exit 2
  fi
  base=origin/$base
fi

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
failed=()

# scratch_git runs git in the copy of the example, with settings of its own.
scratch_git() {
  git -C "$tmp/example" -c user.name=verify -c user.email=verify@example.invalid \
    -c commit.gpgsign=false -c core.hooksPath="$tmp/no-hooks" -c core.autocrlf=false "$@"
}

# copy_example makes a repository of the example: with a base, one commit that holds it as it
# was where the work left the base, then one that holds it as it is now.
copy_example() {
  mkdir -p "$tmp/example" && scratch_git init -q || return 1
  if [ -n "$base" ]; then
    local left
    left=$(git merge-base HEAD "$base") || return 1
    git archive "$left:example" | tar -x -C "$tmp/example" || return 1
    scratch_git add -A && scratch_git commit -q --allow-empty -m base || return 1
    find "$tmp/example" -mindepth 1 -maxdepth 1 ! -name .git -exec rm -rf {} + || return 1
  fi
  cp -R example/. "$tmp/example" && scratch_git add -A && scratch_git commit -q --allow-empty -m change
}

# generates_nothing runs bondstone gen in a folder and fails when it writes or deletes a file.
generates_nothing() {
  local out status
  out=$("$exe" gen -C "$1")
  status=$?
  printf '%s\n' "$out"
  [ $status -eq 0 ] && grep -q '^Views: 0 written, 0 deleted, ' <<<"$out"
}

echo "== go test ./..."
# The scripts of cmd/bondstone run the binary and git hundreds of times, twice over for the hints;
# on the slower runners of CI, Windows among them, that takes longer than go test's default of
# 10 minutes.
if ! go test -timeout 30m ./...; then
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
  check=(check)
  if [ -n "$base" ]; then
    check+=("--base=$base")
  fi
  echo "== bondstone ${check[*]}"
  if ! "$exe" "${check[@]}"; then
    failed+=("bondstone ${check[*]}")
  fi
  echo "== bondstone gen"
  if ! generates_nothing .; then
    failed+=("bondstone gen, which must change nothing")
  fi
  if copy_example; then
    check=(check)
    if [ -n "$base" ]; then
      check+=("--base=HEAD~1")
    fi
    echo "== example: bondstone update --restore"
    if ! "$exe" update --restore -C "$tmp/example"; then
      failed+=("bondstone update --restore in the example")
    fi
    echo "== example: bondstone ${check[*]}"
    if ! "$exe" "${check[@]}" -C "$tmp/example"; then
      failed+=("bondstone ${check[*]} in the example")
    fi
    echo "== example: bondstone gen"
    if ! generates_nothing "$tmp/example"; then
      failed+=("bondstone gen in the example, which must change nothing")
    fi
  else
    failed+=("copying the example")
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
