# Quickstart: validate Adoption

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
go test ./cmd/bondstone -run 'TestScripts/req-ado-'        # CAP-adoption, 58 scripts
go test ./cmd/bondstone -run 'TestScripts/req-rep-'        # CAP-report
go test ./cmd/bondstone -run 'TestScripts/req-out-00[127]' # known in text and JSON; SARIF
go test ./cmd/bondstone -run 'TestScripts/req-fxt-009'     # known violations in fixtures
go test ./cmd/bondstone -run 'TestScripts/acceptance-8'    # scenario 8 of section 17
go test ./internal/known ./internal/gate ./internal/history ./internal/diag ./internal/tally
go test ./...
```

Each passes; `TestScripts` also holds *Every diagnostic has a hint* for `req-ado-` and `req-rep-`, and `TestEveryCheckIsExplained` the three new checks.

## By hand, on a scratch repository

1. Copy `example/` to a scratch folder, `git init`, `git symbolic-ref HEAD refs/heads/main`, commit everything.
2. Remove the section Consequences from an accepted decision, raise a rule in the profile, and run `bondstone check`: errors, exit status 1.
3. `bondstone baseline`: `.bondstone/known.yaml` is created with one entry per error and warning that may be known; `bondstone check` lists them as `info … Known: .bondstone/known.yaml:<line>`, exit status 0, also with `--strict`.
4. Commit on `main`, branch `work`, break another decision, run `bondstone baseline`: `bondstone check --base=main` reports `known.added`, exit status 1; with `--trailer "Known-Violations-Reset: rewritten next quarter"` it is listed as exempted, exit status 0.
5. Restore the decision, `bondstone check`: `known.unmatched`, ` Fix: bondstone baseline --prune`; run it: only that entry goes, every other byte stays.
6. `bondstone check --format sarif | jq '.runs[0].results[] | {ruleId, level, suppressions}'`: known violations carry one suppression `external`, `accepted`.
7. `bondstone report --date 2027-01-01`: nodes, coverage, waivers, known violations and `Exemptions: none counted without --base`, exit status 0.
8. On `main` after merging, `bondstone baseline --adopted=HEAD`: the profile ends with `adopted: <id>`; `--adopted=work`, once `work` has a commit that `main` does not reach, is refused, the profile unchanged.

## The repository

```sh
scripts/verify.sh bondstone-v01
```

It passes: the tests, `update --restore`, `check` and `gen` changing nothing here and in `example/`, and `pack test` on every folder of `library/`. `bondstone check --base=bondstone-v01` reports no error and no warning, and the planned requirements under `delivers` are active and tagged.
