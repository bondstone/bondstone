# Quickstart: validate build `check`

## Prerequisites

- Go as pinned by `go.mod`, and git 2.25 or later on `PATH`.
- A clean checkout of the feature branch.

## Build and run

```sh
go build -o bin/bondstone ./cmd/bondstone
bin/bondstone check                  # this repository: Checked … documents and … items., 0 errors, 0 warnings, exit 0
bin/bondstone check --format json    # the same as one JSON object, with checked
bin/bondstone profile check          # unchanged, except node and detail in its JSON
```

## Scenarios

```sh
go test ./cmd/bondstone -run 'TestScripts/req-doc-'          # every scenario of CAP-documents
go test ./cmd/bondstone -run 'TestScripts/req-doc-013'       # one requirement
go test ./cmd/bondstone -run 'TestScripts/req-out-00[24]'    # the scenarios of CAP-output that run check
go test ./cmd/bondstone -run 'TestThisRepository|TestEveryDiagnosticHasAHint'
go test ./internal/diag -run TestEveryCheckIsExplained
```

Each scenario is a testscript in `testdata/scripts/` that writes a repository, runs `git init`, runs `bondstone check`, and compares the output and exit status with what its THEN says.

## By hand

In a scratch repository with the `adr` pack of this repository copied in, and `managed: [docs]`:

| Do | Expect |
| --- | --- |
| Add two complete decisions | `Checked 2 documents and 0 items.`, exit 0 |
| Remove `## Consequences` from one | `section.missing` with no line, exit 1 |
| Leave `{{ Why }}` in a proposed one | `document.placeholder` warning, exit 0 |
| Save one with CRLF and a byte-order mark | The same output as before |
| Add `descripton:` to the pack | Only `config.invalid`, no `Checked` line, exit 2 |

## Done

```sh
scripts/verify.sh bondstone-v01      # go test ./..., then bondstone check on this repository
```

It passes, and CI passes on Linux, macOS, Windows and git 2.25.
