# Quickstart: validate build `configuration`

## Prerequisites

- Go as pinned by `go.mod`, and git 2.25 or later on `PATH`.
- A clean checkout of the feature branch.

## Install as users do

The engine finds the library only at `<prefix>/share/bondstone/library/` beside `<prefix>/bin/bondstone` (REQ-CMP-001). Install both into a scratch prefix:

```sh
p=$(mktemp -d)
go build -o "$p/bin/bondstone" ./cmd/bondstone
mkdir -p "$p/share/bondstone" && cp -R library "$p/share/bondstone/library"
"$p/bin/bondstone" update --restore     # Every pinned component is installed as pinned: 14 components., exit 0
"$p/bin/bondstone" profile check        # Configuration is valid: 2 presets, 5 packs, 7 bridges, …, exit 0
"$p/bin/bondstone" check                # Checked … documents and … items., 0 errors, 0 warnings, exit 0
"$p/bin/bondstone" packs                # Library: …, then every component, those of starter-cli in use, pinned
```

`bin/bondstone` built into the working tree has no library beside it, so in this repository it stops with `config.invalid` for every component of `starter-cli`.

## Scenarios

```sh
go test ./cmd/bondstone -run 'TestScripts/req-cmp-'                  # every scenario of CAP-components
go test ./cmd/bondstone -run 'TestScripts/req-cfg-03[1-8]'           # presets, severities, locks, waivers, date
go test ./cmd/bondstone -run 'TestScripts/req-out-00[456]'           # environment, explanations, --strict
go test ./cmd/bondstone -run 'TestThisRepository|TestDocumentsOfThisRepository|TestRulesOfThisRepository|TestPinsOfThisRepository'
go test ./cmd/bondstone -run TestEveryDiagnosticHasAHint
go test ./internal/diag -run TestEveryCheckIsExplained
```

A scenario that needs the library runs `engine $WORK/.home/p` and `library $WORK/.home/p` before `exec bondstone`, and edits that copy of the library when it needs another one.

## By hand

In a scratch repository with `engine: ^1.0`, `target: main` and `extends: [starter@^1.0]`, with the prefix above:

| Do | Expect |
| --- | --- |
| `bondstone profile check` | `config.invalid` at `starter@^1.0` and at the entries of `<library>/presets/starter/preset.yaml`, not pinned, exit 2 |
| `bondstone update` | 4 `pinned` lines and `Pins: 4 pinned, 0 moved, 0 unpinned, 0 unchanged.`; `.bondstone/pins.yaml` written |
| `bondstone update` again | `Pins: 0 pinned, 0 moved, 0 unpinned, 4 unchanged.`; the file is not touched |
| Change a word in `$p/share/bondstone/library/packs/adr/templates/adr.md` | `profile check` and `check` stop: `pack adr 1.0.0 in the installed library differs from its pin`, exit 3 |
| `bondstone update adr` | `moved pack adr 1.0.0, content changed`, exit 0 |
| Add `severities: {link.broken: warn}` and a decision with a broken link | `check` reports it as a warning, exit 0; `check --strict` exit 1 |
| Add a waiver of `link.broken` on that decision `until: 2026-12-31` | `check --date 2026-12-31` reports nothing; `--date 2027-01-01` reports `waiver.expired` and the broken link |
| Save the profile with CRLF and a byte-order mark | The same output as before |

## Done

```sh
scripts/verify.sh bondstone-v01      # go test ./..., then update --restore and check with the library installed
```

It passes, `bondstone check` reports no error and no warning on this repository, and CI passes on Linux, macOS, Windows and git 2.25.
