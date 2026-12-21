# Quickstart: validating the history build

How to see, end to end, that the build does what its requirements say. The commands are those of AGENTS.md; the expected results are those of the requirements' scenarios, which the tests hold.

## Prerequisites

- Go as pinned by `go.mod`, and git 2.25 or later.
- An installed engine and library, as AGENTS.md builds them:

```sh
p=$(mktemp -d)
go build -o "$p/bin/bondstone" ./cmd/bondstone
mkdir -p "$p/share/bondstone" && cp -R library "$p/share/bondstone/library"
```

## 1. The tests

```sh
go test ./...                                                   # every scenario, unit tests, this repository
go test ./cmd/bondstone -run 'TestScripts/req-his-'             # the scenarios of CAP-history
go test ./cmd/bondstone -run 'TestScripts/acceptance-15-'       # start statuses
go test ./cmd/bondstone -run 'TestCheckWithinSeconds'           # REQ-HIS-013, acceptance 20
go test ./cmd/bondstone -run 'TestFixturesOfTheLibrary'         # fixtures with a base included
go test ./internal/diag -run 'TestEveryCheckIsExplained'
scripts/verify.sh bondstone-v01
```

Expected: all pass.

## 2. A check against a base, by hand

In a scratch repository with the pack `adr` and an accepted `ADR-001` committed on `main`:

```sh
git switch -c work
"$p/bin/bondstone" check --base=main        # Compared with main at <id>. … 0 errors, 0 warnings; exit 0
# edit a line of the section Decision of ADR-001, without committing
"$p/bin/bondstone" check --base=main        # history.immutable on ADR-001 at that line; exit 1
"$p/bin/bondstone" check                    # no Compared with line, nothing about ADR-001; exit 0
"$p/bin/bondstone" check --base main        # refused: write --base=main; exit 3
"$p/bin/bondstone" check --base             # needs target: main in the profile; same as --base=main
```

See [contracts/commands.md](contracts/commands.md) for the texts, and [contracts/diagnostics.md](contracts/diagnostics.md) for those of each check.

## 3. Fixtures with a base

```sh
"$p/bin/bondstone" pack test library/packs/adr          # 10 fixtures: 10 passed, 0 failed, 0 skipped
"$p/bin/bondstone" pack test library/presets/starter    # 3 fixtures: 0 passed, 0 failed, 3 skipped
"$p/bin/bondstone" pack test library/packs/* library/bridges/* library/adapters/* library/presets/*
```

Expected: no fixture fails; the only skipped ones are those with a base of `bug-capability`, `change-capability`, `starter` and `starter-cli`.

## 4. This repository

```sh
"$p/bin/bondstone" update --restore
"$p/bin/bondstone" check --base=bondstone-v01
"$p/bin/bondstone" rules | grep history.         # five checks, at error, warn and info
"$p/bin/bondstone" explain history.immutable     # says it runs only in a check against a base
```

Expected: no error and no warning against the base, as `scripts/verify.sh` also checks, with the example checked against its own state at the base.
