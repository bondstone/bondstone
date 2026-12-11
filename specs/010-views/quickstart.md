# Quickstart: validating the views build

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
go test ./...                                                    # everything
go test ./cmd/bondstone -run 'TestScripts/req-vew-'              # the scenarios of CAP-views
go test ./cmd/bondstone -run 'TestScripts/req-(cfg-041|fxt-003|doc-00[12])'
go test ./cmd/bondstone -run 'TestScripts/acceptance-(1|2|3|10|16)-'
go test ./cmd/bondstone -run 'TestViewsOfThisRepository|TestDocumentsOfThisRepository'
go test ./cmd/bondstone -run 'TestFixturesOfTheLibrary'          # every fixture, its views written first
go test ./cmd/bondstone -run 'TestCheckWithinSeconds'            # still within the limits, views made and compared
go test ./internal/diag -run 'TestEveryCheckIsExplained'         # the four checks of views
go test ./internal/text ./internal/markdown ./internal/repo ./internal/views
```

## 2. Generate, then nothing

In a scratch repository with `packs: [adr@^1.0]`, `managed: [docs]`, pins written by `"$p/bin/bondstone" update`, and the two decisions of *A table of decisions* (REQ-VEW-002):

```sh
"$p/bin/bondstone" check                # view.missing at docs/adr/README.md, Fix: bondstone gen; exit 1
"$p/bin/bondstone" gen                  # wrote docs/adr/README.md (view adr/decision-log); Views: 1 written, …
"$p/bin/bondstone" gen                  # Views: 0 written, 0 deleted, 1 unchanged, 0 not written.
"$p/bin/bondstone" check                # nothing about the view; exit 0
file docs/adr/README.md                 # no CRLF, no byte-order mark
```

Then change the title of `ADR-002`: `check` reports `view.stale … Fix: bondstone gen`, and `gen` writes the view only.

## 3. Line endings do not count

```sh
printf '*.md text eol=crlf\n' > .gitattributes && git add -A && git commit -qm crlf
rm docs/adr/README.md && git checkout -- docs/adr/README.md   # now CRLF
"$p/bin/bondstone" check                # nothing about the view
"$p/bin/bondstone" gen                  # 1 unchanged; the file keeps its CRLF and its time of modification
```

## 4. Never over a file written by hand

Replace `docs/adr/README.md` with a README written by hand: `gen` and `check` both report `view.blocked` with no fix, exit 1, and `gen` leaves its bytes as they were. A symbolic link or a folder there, or a view whose file lies in a folder with a `.bondstone/profile.yaml` of its own, is reported the same way.

## 5. Left-over views and `.gitignore`

- Remove the view from a pack of the repository's own: `check` reports `view.orphan` with the fix; `gen` writes `deleted docs/notes/README.md (view notes/index)`.
- List the view's file in `.gitignore`: `check --format json` reports `view.missing` with `fix` `null` and a message that names `.gitignore`; `gen` writes nothing and exits 1.

## 6. This repository and its example

```sh
"$p/bin/bondstone" update --restore
"$p/bin/bondstone" check                          # no diagnostic of a view
"$p/bin/bondstone" check --base=bondstone-v01     # no error and no warning
scripts/verify.sh bondstone-v01
```

On a git worktree of HEAD, or a copy of `example/` committed in a repository of its own, `bondstone gen` writes `Views: 0 written, 0 deleted, <n> unchanged, 0 not written.` and `git status --porcelain` shows nothing.

## 7. Fixtures

```sh
"$p/bin/bondstone" pack test library/packs/* library/bridges/* library/adapters/* library/presets/*
```

Every fixture passes, its views written before each state was committed. A fixture with `gen: false` and no view expects `view.missing`.
