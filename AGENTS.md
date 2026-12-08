# Working on bondstone

## Build and run

```sh
go build -o bin/bondstone ./cmd/bondstone
bin/bondstone check                         # checks this repository's configuration and documents
bin/bondstone check --format json
bin/bondstone profile check                 # checks the configuration only
```

`bin/` is ignored by git.

## Tests

```sh
go test ./...                                   # unit tests and every scenario script
go test ./cmd/bondstone -run 'TestScripts/req-doc-013'   # the scenarios of one requirement
scripts/verify.sh <base branch>                 # the tests, then bondstone check here
```

- Every scenario of a requirement is one testscript file in `testdata/scripts/`, named `req-<cap>-<nnn>-<scenario>.txtar`. It writes a whole repository, runs `git init`, and runs the real binary. Its first two lines are `# bondstone: <requirement>` and `# Scenario: <name>`, exactly as the capability writes them.
- A scenario that no repository of its own can hold, such as one about this repository or the engine's list of built-in checks, is a Go test instead, whose comment names the scenario: `TestThisRepository`, `TestDocumentsOfThisRepository` and `TestRulesOfThisRepository` in `cmd/bondstone/repository_test.go`, `TestEveryDiagnosticHasAHint` in `cmd/bondstone/hints_test.go`, `TestEveryCheckIsExplained` in `internal/diag/checks_test.go`.
- `scripts/verify.sh` takes the base branch, such as `bondstone-v01`, as its only argument. It runs both steps even when the first fails, and fails when either does.

## Tag text

Code is tagged for the requirement it implements with a comment `// bondstone: <id>` on the line above the function or block. Tests keep tag text (`bondstone: <id>`) only in fixture files under `testdata/` or `fixtures/`, never in strings or comments of code that the profile reads as code: there it would count as a tag. Code that only wires parts together carries no tag.

## git

- bondstone runs only git commands and options that git 2.25 has. Not: `--path-format`, `ls-files --deduplicate`, `ls-files --format`, `log --diff-merges`, `GIT_CONFIG_COUNT`. CI runs git 2.25.1.
- bondstone counts as ignored only what the repository's own `.gitignore` files ignore, never `.git/info/exclude` or `core.excludesFile`. So no `--exclude-standard` and no `check-ignore`.
