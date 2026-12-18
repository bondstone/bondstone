#!/usr/bin/env bash
# Acceptance 19 of section 17 of docs/design.md, Installation: the packages built from one commit
# of this repository, installed in a clean environment. It holds both scenarios of REQ-SET-016,
# Installation and The fixtures of the installed library.
#
#   install/test.sh <folder of the engine's package> <folder of the library's package>
#
# Each folder holds the archives of its package and their SHA256SUMS, as go run ./cmd/dist writes
# them. The environment must have git and Spec Kit, and neither Go nor bondstone on PATH. Spec Kit
# is the command specify, or what SPECIFY names, such as
#   SPECIFY='uvx --from git+https://github.com/github/spec-kit.git@v1.4.5 specify'
# Everything is written below a temporary folder, which is removed. It stops at the first step
# that fails, and says which.
set -uo pipefail

# bondstone: REQ-SET-016
step=
begin() {
  step=$1
  echo "== $step"
}
fail() {
  echo "test.sh: failed: $step${1:+: $1}" >&2
  exit 1
}
run() {
  "$@" || fail "$* ended with status $?"
}

[ $# -eq 2 ] || { echo "usage: install/test.sh <engine folder> <library folder>" >&2; exit 2; }
engine=$(cd "$1" && pwd) || exit 2
library=$(cd "$2" && pwd) || exit 2
here=$(cd "$(dirname "$0")" && pwd)
read -r -a specify <<<"${SPECIFY:-specify}"

windows=
case $(uname -s) in
MINGW* | MSYS* | CYGWIN*) windows=1 ;;
esac
# native gives a path as a program of the platform reads it.
native() {
  if [ -n "$windows" ]; then cygpath -w "$1"; else printf '%s\n' "$1"; fi
}
install_package() {
  if [ -n "$windows" ]; then
    local args=()
    [ "$1" != library ] || args+=(library)
    args+=(-Version "$2" -From "$(native "$3")")
    [ -z "$4" ] || args+=(-Prefix "$(native "$4")")
    pwsh -NoProfile -NonInteractive -File "$(native "$here/install.ps1")" "${args[@]}"
  else
    local args=()
    [ "$1" != library ] || args+=(library)
    args+=(--version "$2" --from "$3")
    [ -z "$4" ] || args+=(--prefix "$4")
    sh "$here/install.sh" "${args[@]}"
  fi
}

begin "an environment without Go and without bondstone"
! command -v go >/dev/null 2>&1 || fail "go is on PATH, at $(command -v go)"
! command -v bondstone >/dev/null 2>&1 || fail "bondstone is on PATH, at $(command -v bondstone)"
command -v git >/dev/null 2>&1 || fail "git is not on PATH"
command -v "${specify[0]}" >/dev/null 2>&1 || fail "${specify[0]} is not on PATH"

engine_version=
for archive in "$engine"/bondstone-*-linux-amd64.tar.gz; do
  [ -f "$archive" ] || continue
  engine_version=${archive##*/bondstone-}
  engine_version=${engine_version%-linux-amd64.tar.gz}
done
[ -n "$engine_version" ] || fail "$engine holds no archive of the engine"
library_version=
for archive in "$library"/bondstone-library-*.tar.gz; do
  [ -f "$archive" ] || continue
  library_version=${archive##*/bondstone-library-}
  library_version=${library_version%.tar.gz}
done
[ -n "$library_version" ] || fail "$library holds no archive of the library"

tmp=$(mktemp -d) || fail "no temporary folder"
trap 'cd /; rm -rf "$tmp"' EXIT
prefix=$tmp/prefix
exe=$prefix/bin/bondstone${windows:+.exe}

begin "install the engine $engine_version"
run install_package engine "$engine_version" "$engine" "$prefix"
[ -f "$exe" ] || fail "$exe does not exist"
export PATH="$prefix/bin:$PATH"

begin "install the library $library_version, beside the engine that PATH finds"
run install_package library "$library_version" "$library" ""
[ -d "$prefix/share/bondstone/library" ] || fail "$prefix/share/bondstone/library does not exist"

begin "a new git repository on main"
repo=$tmp/repo
mkdir "$repo" && cd "$repo" || fail
run git init -q
run git symbolic-ref HEAD refs/heads/main
run git config user.name "bondstone installation test"
run git config user.email "installation-test@example.invalid"
run git config commit.gpgsign false
run git config core.autocrlf false

begin "install the skill"
mkdir -p .claude/skills || fail
run cp -R "$prefix/share/bondstone/skill/bondstone" .claude/skills/bondstone
[ -f .claude/skills/bondstone/SKILL.md ] || fail "the skill is not at .claude/skills/bondstone/SKILL.md"

companion=$prefix/share/bondstone/library/adapters/speckit/companion
begin "set up Spec Kit"
# Spec Kit writes Claude Code's skills without Claude Code installed only when told not to look
# for it, as on a clean machine.
run "${specify[@]}" init --here --force --non-interactive --ignore-agent-tools --integration claude --script sh </dev/null
begin "install the companion's extension"
run "${specify[@]}" extension add --dev "$(native "$companion/extension")" </dev/null
begin "install the companion's preset"
run "${specify[@]}" preset add --dev "$(native "$companion/preset")" </dev/null
for command in bug cli decide design finish release; do
  [ -f ".claude/skills/speckit-bondstone-$command/SKILL.md" ] ||
    fail "Spec Kit's agent does not read the companion's command $command, at .claude/skills/speckit-bondstone-$command/SKILL.md"
done

begin "bondstone init --preset starter-cli --adapter speckit"
run bondstone init --preset starter-cli --adapter speckit

begin "commit what was written"
run git add -A
run git commit -qm "chore: adopt bondstone"

begin "bondstone check"
out=$(bondstone check --format json) || fail "$out"
printf '%s\n' "$out"
grep -q '"diagnostics": \[\]' <<<"$out" || fail "the check reports something"

begin "bondstone pack test on every folder of the installed library"
folders=()
for kind in packs bridges adapters presets; do
  for folder in "$prefix/share/bondstone/library/$kind"/*/; do
    folders+=("$(native "${folder%/}")")
  done
done
[ ${#folders[@]} -gt 0 ] || fail "the installed library holds no component"
run bondstone pack test "${folders[@]}"

echo "test.sh: passed"
