# Quickstart: validating the exemptions build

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
go test ./...                                                   # everything
go test ./cmd/bondstone -run 'TestScripts/req-exm-'             # the scenarios of CAP-exemptions
go test ./cmd/bondstone -run 'TestScripts/acceptance-14-'       # acceptance 14, the bug fix
go test ./cmd/bondstone -run 'TestScripts/req-(cfg-022|cfg-035|out-00[12]|fxt-00[57])'
go test ./cmd/bondstone -run 'TestFixturesOfTheLibrary'         # every fixture passes, none skipped
go test ./cmd/bondstone -run 'TestCheckWithinSeconds'           # still under 5 s, with a trailer read and applied
go test ./internal/trailer ./internal/repo ./internal/code      # the grammar, the commits, the lines of a merge
scripts/verify.sh bondstone-v01
```

Expected: all pass.

## 2. A rename, by hand

On a repository with the preset `starter`, `src/habits.py` tagged for `REQ-HAB-001` of `CAP-habits`, committed on `main`:

```sh
git checkout -qb work
# rename a local variable of create_habit
git commit -qam 'Rename a variable' -m 'Spec-Impact: none (rename of a local variable)'
"$p/bin/bondstone" check --base=main
```

Expected: `starter/living-specs-updated` on `CAP-habits` as `info`, followed by ` Exempted: Spec-Impact: none (rename of a local variable) (commit <12 digits>)`, `0 errors, 0 warnings`, exit status 0. With `--no-exemptions` it is an error, and the exit status is 1.

## 3. Another commit without the trailer

```sh
# edit log_completion
git commit -qam 'Reformat'
"$p/bin/bondstone" check --base=main
```

Expected: the same violation as an error: the second commit changed code traced to `CAP-habits` and carries no trailer. `git commit --amend -m 'Reformat' -m 'Spec-Impact: none (reformat)'` makes it info again, listing both trailers, the first commit's first.

## 4. A typo

```sh
git commit --amend -qm 'Reformat' -m 'Spec-Impact: [] reformat'
"$p/bin/bondstone" check --base=main --format json
```

Expected: an `exemption.malformed` error on the change, `detail` `"Spec-Impact: [] reformat"`, and the violation as an error again.

## 5. A commit hook

```sh
# edit create_habit again, without committing
"$p/bin/bondstone" check --base=HEAD --trailer 'Spec-Impact: none (rename)'
```

Expected: the violation as info, exempted by the trailer with `(next commit)`. `--trailer none`, or `--trailer` without `--base`, exits with status 3 and says why.

## 6. The library and this repository

```sh
"$p/bin/bondstone" pack test library/packs/* library/bridges/* library/adapters/* library/presets/*
"$p/bin/bondstone" update --restore && "$p/bin/bondstone" check --base=bondstone-v01
```

Expected: every fixture passes, `exempted` of `bug-capability`, `starter` and `starter-cli` among them, and none is skipped. Once the commit that edits the call of `runCheck` and `TestCheckWithinSeconds` carries `Spec-Impact: [CAP-documents, CAP-history] <reason>`, as the user agreed, the check of this repository lists those two violations as info and reports no error and no warning. Before that commit, give the trailer with `--trailer` to see the same.
