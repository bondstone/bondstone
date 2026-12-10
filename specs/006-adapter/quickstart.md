# Quickstart: validating the adapter build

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
go test ./...                                              # every scenario, unit tests, this repository
go test ./cmd/bondstone -run 'TestScripts/req-adp-'        # the scenarios of CAP-adapters
go test ./cmd/bondstone -run 'TestFixturesOfTheLibrary'    # the speckit fixture included
scripts/verify.sh bondstone-v01
```

Expected: all pass. `TestPinsOfThisRepository` fails until this repository's pins name `speckit`, which `bondstone update` writes only once the user agrees.

## 2. The library's adapter

```sh
"$p/bin/bondstone" pack test library/adapters/speckit
```

Expected: `pass  adapter speckit  passes` and `1 fixture: 1 passed, 0 failed, 0 skipped`, exit status 0 (REQ-FXT-001).

## 3. A repository with Spec Kit features

In a scratch repository (`git init`), with the profile

```yaml
engine: ^1.0
target: main
extends: [starter-cli@^1.0]
adapters: [speckit@^1.0]
```

run `bondstone update`, then:

| Command | Expected | Requirement |
| --- | --- | --- |
| `bondstone profile check` | `Configuration is valid: 2 presets, 5 packs, 7 bridges, 1 adapter, 7 types, 9 links, 27 rules, 12 views.` | REQ-CFG-028 |
| `bondstone packs` | `adapter  speckit            1.0.0  library  in use, pinned`, between the bridges and the presets, its columns as wide as those of the longest name | REQ-CMP-013 |
| `bondstone explain feature` | the lines of the reference's example | REQ-RUL-021 |
| `bondstone check` with `specs/001-a/spec.md`, every task of its `tasks.md` ticked, linking a planned requirement under `delivers` | `change-capability/delivered-built` on `001-a` | REQ-ADP-009 |

Add `plan.md`, `research.md` and `checklists/requirements.md` next to a spec, without frontmatter: `check` still counts one document per feature (REQ-ADP-003). Convert a spec to CRLF with a byte-order mark: the output of `check --format json` does not change, and the file's bytes and time are left as they were (REQ-ADP-005, 008).

## 4. This repository

After the profile moves onto `speckit@^1.0` and the user has agreed to `bondstone update`:

```sh
"$p/bin/bondstone" update --restore
"$p/bin/bondstone" check
```

Expected at the end of the build, once the finish step has listed the features in the planned release: `Checked … documents …` with every folder of `specs/` among them, `0 errors, 0 warnings`, exit status 0 (REQ-ADP-009, REQ-CFG-028). Before the finish step, `release-change/change-released` warns on each implemented feature, which is expected.
