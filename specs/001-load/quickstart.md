# Quickstart: validate Load

How to prove the build works, on any of the three platforms.

## Prerequisites

- Go, at the version in `go.mod`.
- git 2.25 or later on `PATH`.
- bash, for `scripts/verify.sh` (Git Bash on Windows).

## Build and run

```sh
go build -o bin/bondstone ./cmd/bondstone
bin/bondstone profile check                 # this repository
bin/bondstone profile check --format json
```

Expected: the output says `Configuration is valid:` with the counts of this repository's packs, bridges, types, links, rules and views, then `0 errors, 0 warnings`, and the exit status is 0 (REQ-CFG-022, REQ-CFG-028).

## Tests

```sh
go test ./...                               # unit tests and every scenario script
go test ./... -run 'TestScripts/req-cfg-003'  # the scenarios of one requirement
scripts/verify.sh bondstone-v01             # tests + bondstone profile check; fails if either fails
```

- Every scenario of the requirements that the feature delivers has one script in `testdata/scripts/`, named after its requirement.
- `go test` builds the binary once and runs each script in a fresh git repository.

## Spot checks by hand

Run each of these in an empty scratch folder after `git init`.

| Set up | Run | Expect |
| --- | --- | --- |
| No `.bondstone/profile.yaml` | `bondstone profile check` | Message on stderr naming `.bondstone/profile.yaml`; exit status 3 |
| A profile `engine: ^1.0`, `target: main` | `bondstone profile check` | `Configuration is valid: 0 packs, 0 bridges, 0 types, 0 links, 0 rules, 0 views.`; exit status 0 |
| The same profile with `engine: ">=99.0"` | `bondstone profile check` | Names `>=99.0` and the running version; exit status 3 |
| Add `packs: [adr@^1.0]`, no pack folder | `bondstone profile check --format json` | One `config.invalid` diagnostic at the entry, naming `.bondstone/packs/adr/pack.yaml`; `outcome` `"configuration"`; exit status 2 |
| `.bondstone/packs/adr/` listed in `.git/info/exclude` | `bondstone profile check` | Not ignored: only the repository's own `.gitignore` files count |
| `--frmat json` | `bondstone profile check --frmat json` | stdout empty, stderr names `--frmat`; exit status 3 |

## CI

The workflow runs `scripts/verify.sh` with full git history on:
- `ubuntu-latest`, `macos-latest` and `windows-latest`;
- `ubuntu:20.04` (git 2.25.1) in a container.

All four must pass.
