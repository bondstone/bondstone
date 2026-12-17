# Quickstart: validate Library

## Prerequisites

Go as pinned by `go.mod`, git 2.25 or later, and an installed library beside a built engine, as AGENTS.md *Build and run* says:

```sh
p=$(mktemp -d)
go build -o "$p/bin/bondstone" ./cmd/bondstone
mkdir -p "$p/share/bondstone" && cp -R library "$p/share/bondstone/library"
"$p/bin/bondstone" update --restore
```

## The scenarios

```sh
go test ./cmd/bondstone -run 'TestScripts/req-set-'               # init: REQ-SET-008 to REQ-SET-014, hints included
go test ./cmd/bondstone -run 'TestScripts/req-(cfg-022|rul-018|rul-020)'   # every fix offered
go test ./cmd/bondstone -run 'TestScripts/req-adp-010'            # with and without Spec Kit
go test ./cmd/bondstone -run 'TestSkill|TestReadme|TestFormatReference|TestEveryRuleHasAFixture|TestOnlyTheAdapterNamesSpecKit'
go test ./internal/dist                                           # archives, same bytes, checksums, tag, formula, release.yml
go test ./cmd/bondstone -run 'TestPackages|TestInstallScripts'    # REQ-SET-001, 002, 005 on this repository
```

## Build and install by hand

```sh
d=$(mktemp -d)
go run ./cmd/dist -o "$d" -engine 1.0.0 -library 1.0.0
(cd "$d" && sha256sum -c SHA256SUMS)
q=$(mktemp -d)
sh install/install.sh --version 1.0.0 --from "$d" --prefix "$q"
PATH="$q/bin:$PATH" sh install/install.sh library --version 1.0.0 --from "$d"
r=$(mktemp -d) && git -C "$r" init -q && git -C "$r" symbolic-ref HEAD refs/heads/main
"$q/bin/bondstone" -C "$r" init --preset starter-cli --dry-run   # writes nothing
"$q/bin/bondstone" -C "$r" init --preset starter-cli
git -C "$r" add -A && git -C "$r" commit -qm "chore: adopt bondstone"
"$q/bin/bondstone" -C "$r" check                                 # reports nothing
```

Expected: 14 pins, 11 views, `bondstone check reports 0 errors and 0 warnings.`, and an empty check.

## The clean installation and publishing

- CI runs `.github/workflows/packages.yml` on every push: the installation test on Linux, macOS and Windows without Go, and `brew install` of both formulae on macOS.
- Publishing is shown in the user's scratch repository and tap: push `v1.0.0`, `library-v1.0.0`, `v1.1.0-rc.1` on a commit at that version, and `v1.0.1` on a commit at 1.0.0; the last must fail in `plan` and publish nothing, the pre-release must write no formula. Then `brew install <user>/<tap>/bondstone <user>/<tap>/bondstone-library`.

## The whole build

```sh
scripts/verify.sh bondstone-v01
```
