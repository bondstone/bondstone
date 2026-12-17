# Contract: building, installing and publishing the packages

CAP-setup fixes what the archives hold, what the install scripts do and when a package is published. This file fixes only the interfaces it leaves open: the command that builds, the options of the scripts, and the settings of the workflow.

## `go run ./cmd/dist`

```text
go run ./cmd/dist -o <folder> [-engine <version>] [-library <version>] [-commit <rev>]
go run ./cmd/dist tag <tag>
go run ./cmd/dist formula engine|library <version> <SHA256SUMS> <url-base>
```

| Case | Output | Status |
| --- | --- | --- |
| Built | one line `wrote <archive>` per archive, then `wrote SHA256SUMS`, on stdout | 0 |
| `-engine` is not the engine's version | `dist: <v> is not the engine's version <engine>` on stderr; nothing written | 1 |
| `-o` names a folder that is not empty | `dist: <folder> is not empty` on stderr; nothing written | 1 |
| Neither `-engine` nor `-library` | `dist: give -engine <version>, -library <version> or both` | 2 |
| `tag v1.0.0` on a commit at 1.0.0 | `package=engine`, `version=1.0.0`, `prerelease=false`, one per line | 0 |
| `tag library-v1.1.0-rc.1` | `package=library`, `version=1.1.0-rc.1`, `prerelease=true` | 0 |
| `tag v1.0.1` on a commit at 1.0.0 | `dist: the tag v1.0.1 names 1.0.1, which is not the engine's version 1.0.0` | 1 |
| `tag` of any other form | `dist: <tag> is neither v<version> nor library-v<version>` | 1 |
| `formula` | the Ruby formula on stdout | 0 |

`-commit` defaults to `HEAD`, read from the git objects of the repository that holds the current folder. A version is a semantic version without a leading `v`.

## `install.sh` and `install.ps1`

```text
install.sh [library] [--version <v>] [--from <folder>] [--prefix <dir>]
install.ps1 [library] [-Version <v>] [-From <folder>] [-Prefix <dir>]
```

On success they print `installed <package> <version> into <prefix>` and, when `<prefix>/bin` is not on `PATH`, one line that says how to add it. On failure they print `install: <reason>` on stderr and exit 1, having changed nothing. The repository whose releases they read is the value of one line at the top of each script, `bondstone/bondstone`, which the release workflow sets to the repository it publishes into.

## `.github/workflows/release.yml`

| Setting | Kind | Default | Use |
| --- | --- | --- | --- |
| `RELEASE_REPOSITORY` | repository variable | `github.repository` | where the release is created |
| `TAP_REPOSITORY` | repository variable | `bondstone/homebrew-tap` | where the formula is written, as `Formula/<name>.rb` |
| `TAP_TOKEN` | secret | none | a token that can push to the tap; the tap job fails without it |
| `RELEASE_TOKEN` | secret | `GITHUB_TOKEN` | a token that can create releases in `RELEASE_REPOSITORY` when it is another repository |

Jobs: `plan` → `packages` (reusable `packages.yml`) → `publish` → `tap` (only when `prerelease` is `false`).

## `.github/workflows/packages.yml`

`workflow_call` with the inputs `engine-version` and `library-version`; also called by `ci.yml` with the engine's version for both. Jobs: `build` (Linux, Go; artifacts `engine` and `library`), `install` (Linux, macOS, Windows; no Go; `install/test.sh`), `brew` (macOS; local tap with `file://` URLs).
