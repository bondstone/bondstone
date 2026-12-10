# Working on bondstone

## Build and run

```sh
p=$(mktemp -d)                              # a prefix, as users have: <prefix>/bin and <prefix>/share
go build -o "$p/bin/bondstone" ./cmd/bondstone
mkdir -p "$p/share/bondstone" && cp -R library "$p/share/bondstone/library"
"$p/bin/bondstone" update --restore         # verifies that the installed library is the one pinned
"$p/bin/bondstone" check                    # checks this repository's configuration and documents
"$p/bin/bondstone" check --base=bondstone-v01   # and against its target branch, with the diff rules on the change
"$p/bin/bondstone" check --format json
"$p/bin/bondstone" profile check            # checks the configuration only
"$p/bin/bondstone" packs                    # lists the components, and which are in use
"$p/bin/bondstone" rules                    # lists every rule and built-in check, with the severity in force
"$p/bin/bondstone" explain <name>           # says what a rule, a built-in check or a type asks
"$p/bin/bondstone" pack test library/packs/* library/bridges/* library/adapters/* library/presets/*   # runs the fixtures of the library
```

The engine finds the library only at `<prefix>/share/bondstone/library`, beside the folder that holds the executable. This repository takes its packs, bridges, adapters and presets from the library, pinned in `.bondstone/pins.yaml`, so a binary built into `bin/` without a library beside it stops on `starter-cli`. `.bondstone/profile.yaml` is its only profile. `bin/` is ignored by git.

After a change to a component of `library/`, install the library again and pin again with `bondstone update`, here and in `example/` (copy `example/` to a scratch folder, run `git init` and `git add -A` there, run `bondstone update`, and copy the `.bondstone/pins.yaml` back). `TestPinsOfThisRepository` fails until both are pinned again. Only a user's decision moves a pin: never run `bondstone update` to make a check pass.

## Tests

```sh
go test ./...                                   # unit tests and every scenario script
go test ./cmd/bondstone -run 'TestScripts/req-doc-013'   # the scenarios of one requirement
scripts/verify.sh [<base branch>]               # the tests, then bondstone check and pack test here
```

- Every scenario of a requirement is one testscript file in `testdata/scripts/`, named `req-<cap>-<nnn>-<scenario>.txtar`. It writes a whole repository, runs `git init`, and runs the real binary. Its first two lines are `# bondstone: <requirement>` and `# Scenario: <name>`, exactly as the capability writes them. A scenario of section 17 of `docs/design.md` that runs on a repository of its own is `acceptance-<n>-<part>.txtar`, whose first two lines are `# Acceptance: <n>. <name>` and `# <what the part leaves out or says>: <part>`; it compares `check --format json` with a `want.json` in its archive.
- A scenario with a base builds its history in the script, with commands that git 2.25 has: `git init`, then `git symbolic-ref HEAD refs/heads/main` before the first commit (git 2.25 has no `git init -b`), a commit of the base, `git checkout -q -b work` and the change. The files of the change lie in the archive outside the repository, such as in `change/` beside a folder `repo/`, so that none of them is ever part of the base.
- A change of several commits, merges, amended commits and replace refs are built with commands that git 2.25 has too: `git commit -m <subject> -m <trailer>`, `git commit --cleanup=verbatim -F <file>` for a message from the archive, `git merge --no-ff`, `git commit --amend` and `git replace`. git rewrites a message that is not UTF-8 unless the commit declares another encoding, as with `git -c i18n.commitEncoding=ISO-8859-1 commit`.
- The harness has commands of its own. `engine PREFIX` places a copy of the test binary at `PREFIX/bin/bondstone` and puts `PREFIX/bin` first on `PATH`. `library PREFIX` copies the manifests and templates of every pack, bridge, adapter and preset of `library/` to `PREFIX/share/bondstone/library/`; a script that needs another library edits that copy, or writes one of its own from its archive. Scripts install under `$WORK/.home/`, so that the repository holds nothing of the installation. `expand FILE...` replaces `$NAME` in files with the script's variable, such as `$TODAY` and `$YESTERDAY`, which are dates in UTC. `source PATH DIR` copies a folder of this repository, such as `library/packs/adr`, with every file below it, fixtures included, to `DIR`, where `library PREFIX` would copy only manifests and templates. `empty DIR` fails unless the folder holds nothing. `rev NAME REVISION` sets the variable `NAME` to the full id of the commit that the revision names in the current folder, and `NAME_SHORT` to its first 12 digits. `settime FILE` and `sametime FILE` check that a file was not written. `crlf`, `cr`, `bom`, `noeol`, `mixedeol`, `utf16le`, `latin1` and `gitlink` change files and the index; `noeol` drops the LF at the end of a file, which an archive always writes.
- A scenario that no repository of its own can hold, such as one about this repository or the engine's list of built-in checks, is a Go test instead, whose comment names the scenario: `TestChangeOfThisRepository` in `cmd/bondstone/repository_test.go` (*This repository* of REQ-RUL-028 and acceptance 7, on a git worktree of this repository at HEAD, so that work in progress cannot fail it), `TestThisRepository`, `TestDocumentsOfThisRepository` (*This repository* of REQ-ADP-009), `TestRulesOfThisRepository`, `TestPinsOfThisRepository` and `TestFixturesOfTheLibrary` in `cmd/bondstone/repository_test.go`, which install the library beside the engine as the scripts do, `TestEveryDiagnosticHasAHint` in `cmd/bondstone/hints_test.go`, `TestCheckWithinSeconds` in `cmd/bondstone/repository_test.go`, which generates a repository of 1,000 documents and 10,000 code files (`generated_test.go`) and times `check` on it with and without a base (REQ-HIS-013), `TestEveryCheckIsExplained` in `internal/diag/checks_test.go`, and `TestRegions` in `internal/code/regions_test.go`, whose fixtures, one per scenario of REQ-TAG-004, are in `internal/code/testdata/regions/`, since no command shows a region yet. The fixtures of the unit tests of tracing are in `internal/code/testdata/trace/`, and those of `MergeTouched`, the lines of a merge, in `internal/code/testdata/merge/`. The grammar of commit trailers is tested in `internal/trailer`.
- A test that checks the example, or a copy of it, gives `--date`, such as `--date 2027-01-01`, so that it does not fail once the example's waiver expires.
- `scripts/verify.sh` takes the base branch, such as `bondstone-v01`, as its only argument, which is optional. It runs the tests, then, with the library installed beside the binary it builds, `update --restore` and `check` on this repository and on its example, and `pack test` on every pack, bridge, adapter and preset of `library/`, even when a step fails, and fails when any does. With the base branch, this repository is checked against it, and the example against its own state at the merge base; without it, both are checked without a base. CI passes the branch that a pull request goes to, `bondstone-v01` on a push, and nothing on a pull request from `bondstone-v01`.

## Tag text

Code is tagged for the requirement it implements with a comment `// bondstone: <id>` on the line above the function or block. Tests keep tag text (`bondstone: <id>`) only in fixture files under `testdata/` or `fixtures/`, never in strings or comments of code that the profile reads as code: there it would count as a tag, and `bondstone check` reports it as one, as it reports an active requirement or an experimental command that no tag names. The exception is a requirement that has no code of its own, such as REQ-FXT-008 and REQ-ADP-009, which are about this repository, and REQ-HIS-013, which is about speed: each is tagged on the Go test that holds it, `TestFixturesOfTheLibrary`, `TestDocumentsOfThisRepository` and `TestCheckWithinSeconds`. REQ-RUL-034 has no code of its own either, since it holds when every rule of `starter-cli` runs: it is tagged with REQ-RUL-024 on `rules.Diff`, which runs the diff rules beside the node rules. Neither has REQ-EXM-007, which holds when the rules of `starter-cli` and exemptions run together: it is tagged with REQ-EXM-005 on `(*Exemptions).Apply`. Code that only wires parts together carries no tag.

## git

- bondstone runs only git commands and options that git 2.25 has. A check against a base uses `ls-tree -r -z --full-tree`, `cat-file --batch`, `merge-base [--is-ancestor]`, `for-each-ref --format=%(upstream)`, `symbolic-ref -q`, `rev-parse --is-shallow-repository` and, for the commits of the change, `rev-list`. Commit messages are read from the objects through `cat-file --batch`, never through `git log`. Every git command of `internal/repo` runs with `--no-replace-objects`, so that a replace ref of a clone changes nothing. Not: `--path-format`, `ls-files --deduplicate`, `ls-files --format`, `log --diff-merges`, `GIT_CONFIG_COUNT`. CI runs git 2.25.1.
- Diff rules need no git command beyond these: the files of both versions are those that the file sets list, and bondstone compares them, and their lines, itself. Never `git diff`.
- bondstone counts as ignored only what the repository's own `.gitignore` files ignore, never `.git/info/exclude` or `core.excludesFile`. So no `--exclude-standard` and no `check-ignore`.
