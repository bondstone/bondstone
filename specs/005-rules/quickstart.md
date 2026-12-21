# Quickstart: validate build `rules`

## Prerequisites

- Go as pinned by `go.mod`, and git 2.25 or later on `PATH`.
- A clean checkout of the feature branch.

## Install as users do

```sh
p=$(mktemp -d)
go build -o "$p/bin/bondstone" ./cmd/bondstone
mkdir -p "$p/share/bondstone" && cp -R library "$p/share/bondstone/library"
"$p/bin/bondstone" update --restore     # exit 0
"$p/bin/bondstone" check                # the library's node rules now run too; 0 errors, 0 warnings, exit 0
"$p/bin/bondstone" rules                # every rule and built-in check, one line each, exit 0
"$p/bin/bondstone" explain requirement  # the type, its traits, links and the rules that concern it
"$p/bin/bondstone" pack test library/packs/* library/bridges/* library/presets/*   # no fixture fails, exit 0
```

## Scenarios

```sh
go test ./cmd/bondstone -run 'TestScripts/req-rul-'           # every scenario of CAP-rules
go test ./cmd/bondstone -run 'TestScripts/req-fxt-'           # every scenario of CAP-fixtures but REQ-FXT-008
go test ./cmd/bondstone -run 'TestScripts/req-cfg-0(22|33|37|39|40)'
go test ./cmd/bondstone -run 'TestScripts/req-(doc-001|out-00[12])'
go test ./cmd/bondstone -run 'TestFixturesOfTheLibrary'       # REQ-FXT-008
go test ./cmd/bondstone -run 'TestThisRepository|TestDocumentsOfThisRepository|TestPinsOfThisRepository'
go test ./cmd/bondstone -run TestEveryDiagnosticHasAHint
go test ./internal/diag -run TestEveryCheckIsExplained
go test ./internal/rules ./internal/fixtures
```

## By hand

In a scratch repository with the packs `adr` and `capability` and the bridge `adr-capability` from the installed library, pinned by `bondstone update`:

| Do | Expect |
| --- | --- |
| Two accepted decisions, one without `## Alternatives`; `bondstone check` | `adr/alternatives` warning on that decision, its hint filled in, exit 0 |
| Add `severities: {adr/alternatives: error}` | the same as an error, exit 1; `bondstone rules` shows `error` set by `profile` |
| Waive `adr/alternatives` on that decision until next year | nothing about it, and no `waiver.unused` |
| A capability with `constrained-by: [ADR-001]`, where `ADR-001` is rejected | `adr-capability/open-decisions` at the column of `ADR-001` |
| A profile rule `dated` with `require: {field: date}`, `fix: bondstone explain {field}` | `Fix: bondstone explain date` after the hint; in JSON `["bondstone", "explain", "date"]` |
| Change the fix to `bondstone status {node} accepted` | `fix` `null`, the hint stays; `bondstone explain profile/dated` says the fix is not offered |
| Give the same rule `hint: Look at {target}.` | `bondstone check` stops with `config.invalid` at the hint, exit 2 |
| `bondstone explain alternative` | `the closest is adr/alternatives`, exit 1 |
| Save the profile and the documents with CRLF and a byte-order mark | the same output, byte for byte |

## Done

```sh
scripts/verify.sh bondstone-v01      # go test ./..., then update --restore and check with the library installed
```

It passes; `bondstone check` reports no error and no warning on this repository and on a copy of `example/`, whose waiver of `discovery-capability/realised` now drops a violation; and CI passes on Linux, macOS, Windows and git 2.25.
