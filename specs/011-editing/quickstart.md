# Quickstart: validating the editing build

How to see, end to end, that the build does what its requirements say. The commands are those of AGENTS.md; the expected results are those of the requirements' scenarios, which the tests hold. The texts are in [contracts/](contracts/).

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
go test ./...                                                     # everything
go test ./cmd/bondstone -run 'TestScripts/req-edt-'               # the scenarios of CAP-editing
go test ./cmd/bondstone -run 'TestScripts/req-(doc-012|rul-018|rul-020|cfg-022)'
go test ./cmd/bondstone -run 'TestScripts/acceptance-(6|10|13|17)-'
go test ./internal/diag -run 'TestEveryCheckIsExplained'          # supersession.status, history.immutable
go test ./cmd/bondstone -run 'TestScripts|TestFixturesOfTheLibrary'   # TestScripts holds Every diagnostic has a hint too
go test ./internal/text ./internal/yamlx ./internal/repo ./internal/editing
```

## 2. Scaffold, step, replace, on the example

```sh
w=$(mktemp -d) && cp -R example/. "$w" && cd "$w"
git init -q && git symbolic-ref HEAD refs/heads/main && git add -A && git commit -qm base && git checkout -qb work
"$p/bin/bondstone" check --date 2027-01-01                        # nothing to report
"$p/bin/bondstone" new adr "Use SQLite" --owner sam --dry-run --date 2027-01-01
git status --porcelain                                            # empty: --dry-run wrote nothing
"$p/bin/bondstone" supersede ADR-003 "Schedule reminders with a background job" --owner sam --date 2027-01-01 --format json
"$p/bin/bondstone" check --base=main --date 2027-01-01            # only placeholders of ADR-004, exit 0
git diff --stat                                                   # ADR-003, CAP-reminders, the decision log; ADR-004 untracked
```

Expected: `supersede` reports `document.id` `"ADR-004"`, `superseded` `accepted -> superseded`, one link moved from `CAP-reminders`; `git diff` of `ADR-003` shows only the status (REQ-EDT-019, acceptance 6).

## 3. A refusal changes nothing

```sh
"$p/bin/bondstone" status ADR-004 accepted --date 2027-01-01; echo "exit $?"
```

Expected: `document.placeholder` errors on `ADR-004`, `bondstone status: the step would add <n> errors; nothing was changed` on standard error, exit 1, and `git diff` as before (REQ-EDT-003).

## 4. Line endings and the byte-order mark

```sh
git stash -qu && git checkout -q main                             # back to the example as it was
f=docs/adr/ADR-002-store-habits-locally-with-sqlite.md
{ printf '\357\273\277'; sed 's/$/\r/' "$f"; } > t && mv t "$f"   # CRLF and a byte-order mark
"$p/bin/bondstone" status ADR-002 deprecated --date 2027-01-01; echo "exit $?"
git diff "$f" | cat -A | grep '^[-+][^-+]'                        # only the status line, CRLF kept
```

Expected: either the step is made, and the file keeps its byte-order mark and every CRLF and differs from the converted file only in `accepted`, now `deprecated`, with the decision log written with LF; or it is refused, because a capability is still constrained by `ADR-002`, and the file keeps every byte (REQ-EDT-001, REQ-EDT-003, REQ-EDT-004). The scripts of REQ-EDT-001 hold the exact cases.

## 5. Fixes offered

```sh
"$p/bin/bondstone" explain change-capability/built-activated   # Fix: bondstone status {target} active, offered
```

Expected: no `(not offered: …)` (REQ-RUL-020); `check --format json` on the scenario of REQ-RUL-018 gives `fix` `["bondstone", "status", "REQ-HAB-002", "active"]`, and running it passes.

## 6. This repository

```sh
scripts/verify.sh bondstone-v01
```

Expected: tests, `update --restore`, `check`, `gen` (changing nothing) and `pack test` on every folder of `library/` pass, here and on the example; `check --base=bondstone-v01` reports no error and no warning.
