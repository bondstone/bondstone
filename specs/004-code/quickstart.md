# Quickstart: validate build `code`

## Prerequisites

- Go as pinned by `go.mod`, and git 2.25 or later on `PATH`.
- A clean checkout of the feature branch.

## Install as users do

```sh
p=$(mktemp -d)
go build -o "$p/bin/bondstone" ./cmd/bondstone
mkdir -p "$p/share/bondstone" && cp -R library "$p/share/bondstone/library"
"$p/bin/bondstone" update --restore     # exit 0
"$p/bin/bondstone" check                # Checked … documents and … items., 0 errors, 0 warnings, exit 0
```

The check now also reads the code tags of every file that `code` in `.bondstone/profile.yaml` names.

## Scenarios

```sh
go test ./cmd/bondstone -run 'TestScripts/req-tag-'          # every scenario of CAP-code but those of REQ-TAG-004
go test ./internal/code -run TestRegions                     # the scenarios of REQ-TAG-004
go test ./cmd/bondstone -run 'TestScripts/req-doc-001'
go test ./cmd/bondstone -run 'TestDocumentsOfThisRepository|TestPinsOfThisRepository'
go test ./cmd/bondstone -run TestEveryDiagnosticHasAHint
go test ./internal/diag -run TestEveryCheckIsExplained
```

## By hand

In a scratch repository with the pack `capability`, a capability `CAP-habits` with `code: HAB` and an active requirement `REQ-HAB-001`, and `code: {include: ["src/**"]}` in the profile:

| Do | Expect |
| --- | --- |
| `bondstone check`, no code yet | `code.uncovered` warning at the heading of `REQ-HAB-001`, exit 0 |
| Add `src/habits.go`: `// bondstone: REQ-HAB-001`, then `func Create() {}` | nothing reported, exit 0 |
| Put a blank line between the tag and the function, below `package habits` | `code.empty-region` at the tag, `code.uncovered` again, exit 0 |
| Change the tag to `REQ-HAB-009` | `code.unknown-node` at `src/habits.go:<line>:15`, exit 1 |
| Save `src/habits.go` with CRLF and a byte-order mark | the same output, byte for byte |
| Remove `code` from the profile | `code.uncovered` for `REQ-HAB-001`, its hint naming `code.include` |
| Add `severities: {code.uncovered: error}` | the same, as an error, exit 1 |

## Done

```sh
scripts/verify.sh bondstone-v01      # go test ./..., then update --restore and check with the library installed
```

It passes, `bondstone check` reports no error and no warning on this repository, and on a copy of `example/` no error and no warning but the `waiver.unused` of its waiver of a rule of a bridge, which `check` reports until rules run (REQ-CFG-037), and CI passes on Linux, macOS, Windows and git 2.25.
