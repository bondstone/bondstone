# Quickstart: validating the diff-rules build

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
go test ./...                                                     # everything
go test ./cmd/bondstone -run 'TestScripts/req-rul-0(2[4-9]|3[0-4])'  # the diff rules
go test ./cmd/bondstone -run 'TestScripts/acceptance-(5|12|18)-'  # the acceptance scenarios
go test ./cmd/bondstone -run 'TestChangeOfThisRepository'         # acceptance 7, on this repository
go test ./cmd/bondstone -run 'TestCheckWithinSeconds'             # under 5 s against a base with 100 changed files
go test ./cmd/bondstone -run 'TestFixturesOfTheLibrary'           # only the three exempted fixtures skipped
go test ./internal/code ./internal/history ./internal/rules       # the line diff, tracing, file changes
scripts/verify.sh bondstone-v01
```

Expected: all pass.

## 2. A forgotten spec, by hand

On a copy of `example/` committed on `main`, with the engine and library of the prerequisites:

```sh
cp -R example "$w" && cd "$w" && git init -q && git symbolic-ref HEAD refs/heads/main
git add -A && git commit -qm base && git checkout -qb work
# edit a line inside send_due_reminders in src/reminders.py
"$p/bin/bondstone" check --base=main --date 2027-01-01
```

Expected: one warning, `profile/specs-updated` on `CAP-reminders`, naming `src/reminders.py`; exit status 0. Add a scenario to `REQ-REM-001` in the document of `CAP-reminders` and run again: nothing reported (REQ-RUL-030, *The example*). With `--format json`, the warning has `"files": ["src/reminders.py"]`.

## 3. A change without a record, on this repository

In a worktree of this repository at HEAD, with the library installed from `library/`:

```sh
"$p/bin/bondstone" check --base=HEAD        # no error, no warning
# edit a line of a Go file in internal/
"$p/bin/bondstone" check --base=HEAD        # change: error starter-cli/change-recorded: internal/… set the rule off, …
```

Expected: exit 0, then 1 (REQ-RUL-028, *This repository*; acceptance 7).

## 4. What a diff rule asks

```sh
"$p/bin/bondstone" explain starter/living-specs-updated
"$p/bin/bondstone" explain capability
```

Expected: the first names what sets the rule off, `{code: true}`, and the trailer `Spec-Impact`, as in the [contract](contracts/commands.md); the second lists `starter/living-specs-updated` and `change-capability/capabilities-updated` among its rules (REQ-RUL-020, 021).

## 5. The library's fixtures

```sh
"$p/bin/bondstone" pack test library/packs/* library/bridges/* library/adapters/* library/presets/*
```

Expected: no fixture fails; the only skipped are `exempted` of `bug-capability`, `starter` and `starter-cli`, each saying it needs exemptions (REQ-FXT-005, 008).

## 6. This repository against its target

```sh
"$p/bin/bondstone" check --base=bondstone-v01
```

Expected: no error and no warning, with `starter-cli/change-recorded` and `starter-cli/references-updated` at `error` as the profile raises them. A violation here is fixed in the documents, never by a severity, a waiver or a trailer.
