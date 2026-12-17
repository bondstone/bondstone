# Research: Library

The requirements under `delivers`, the reference CMD-init and the accepted and proposed decisions under `decided-by` fix the behaviour. This file records only how it is built, choosing the simplest way the requirements allow. Nothing was left to clarify.

## R1. init computes everything in memory and writes at the end

**Decision**: `bondstone init` (`internal/cli/init.go`) opens the repository with `repo.Open`, and refuses at once when `.bondstone/profile.yaml` lies on disk at the root, tracked or not, read with `os.Lstat` (REQ-SET-009). It then works only on `repo.With` copies of the repository:

1. It writes the profile text with `*` as the range of every component named without one, loads that configuration as `update` does (R2), and takes from the model the version of each copy taken: the repository's own first, then the installed library's highest. Any error in this pass refuses the run, with this text as the profile.
2. It writes the profile text again with `^<major>.<minor>` of those versions, and the ranges given as given, and loads it as `update` does. An error refuses the run (REQ-SET-011).
3. It plans the pins as `update` plans them, and encodes `.bondstone/pins.yaml` with `pins.Encode` when there is a pin (REQ-SET-010).
4. On the copy that holds the profile and the pins, it plans the views as `gen` does, without writing (R2).
5. On the copy that holds the views too, it runs the check without a base as `check` does, and counts its errors and warnings (REQ-SET-012).
6. Without `--dry-run`, it writes the profile, the pins and the views with `writeFiles` of `internal/cli/edit.go`, which the editing commands already use; with it, it writes nothing (REQ-SET-013).

**Rationale**: Writing nothing before every step has succeeded is what *refuse, writing no file* means, and `repo.With` already gives every later step the repository as it would be. `--dry-run` is then only whether step 6 runs, so it says exactly what `init` would say. The first pass is the only way to learn which copy the loader takes without writing a second resolver: when no copy exists, the loader's own message, such as `the preset team has no manifest: .bondstone/presets/team/preset.yaml is missing, and neither the repository nor the installed library holds the preset team`, is the `config.invalid` that the scenario *A preset that is not installed* expects, at the entry of `extends`.

**Alternatives considered**: Writing the profile, then calling `runUpdate` and `runGen` on disk, and deleting the files on failure (a failure half-way would leave files; a dry run would need another path); a resolver of copies of its own in `init` (it would have to agree with the loader in every case, line endings and byte-order marks of a repository's preset included).

## R2. Pins and views come from the code of update and gen

**Decision**: `init` calls the functions that decide what `update` and `gen` write, without changing `runUpdate` or `views.Gen`:

- **Pins**: `config.LoadWith` with `config.Offline` for git sources, `gate.Apply`, `wantedPins`, `pins.Plan`, `pins.PlanSources` and `pins.Encode`, as the default path of `runUpdate` calls them, composed in `planPins` in `internal/cli/init.go`. It never fetches: a git source that a preset lists and that is not fetched is the loader's error, and refuses the run.
- **Views**: `views.Make`, `views.Judge` and `views.Orphans`, as `views.Gen` calls them, and as `madeStale` in `internal/cli/edit.go` already does for the editing commands: the missing and stale views are taken into the copy, the ignored and blocked ones counted as not written, the orphans as deleted, ordered as `gen` orders its changes.

The text lines and the JSON entries of pins and views are those of `diag.UpdatePart` and `diag.GenPart`, so `init` writes the same lines as `update` and `gen` (REQ-SET-010).

**Rationale**: *Exactly as `bondstone update` would* and *exactly as `bondstone gen` would* hold when the same functions decide. A hand-written `docs/adr/README.md` is then counted as not written by the same judgement that `gen` makes. Leaving `runUpdate` and `views.Gen` as they are keeps the change out of the tagged regions of CMD-update, CAP-components and CAP-views, whose behaviour does not change, so the diff rules `starter/living-specs-updated` and `starter-cli/references-updated` ask nothing of their documents.

**Alternatives considered**: Extracting `planPins` from `runUpdate` and a `views.Plan` from `views.Gen` (one composition fewer, but the change would touch the regions tagged CMD-update, REQ-CMP-011 and REQ-VEW-011, and the diff rules would ask for their documents to change, or for an exemption, with no behaviour to describe); calling `runUpdate` and `runGen` with a fake `env` (they write to disk and return reports, not data).

## R3. The target branch

**Decision**: `--target`, else `git symbolic-ref -q refs/remotes/origin/HEAD` without its `refs/remotes/origin/`, else `git symbolic-ref -q HEAD` without its `refs/heads/` (the existing `repo.headBranch`), else refuse with the message of CMD-init. `target.from` is `option`, `origin` or `current`. A new `repo.TargetBranch(root)` returns the branch and where it came from.

**Rationale**: `symbolic-ref -q` is already among the git commands that bondstone runs, and git 2.25 has it. Neither reads the network.

## R4. The text of the profile

**Decision**: `initProfile(engine, target, presets, adapters, managed, code)` writes the fixed lines of REQ-SET-008, joined with LF, without a byte-order mark. `engine` is `^<major>.<minor>` of `version.Engine`, read with `internal/semver`. An entry `name@range` is written bare unless the range holds a space or a comma, or the entry starts with a character that YAML reads otherwise at the start of a value; then it is double-quoted with `yamlx`'s writer, which the editing commands already use. Folders and globs are always double-quoted. A folder given with `\` is refused by the loader as every managed folder is.

## R5. The output of init

**Decision**: `diag.Report` gains `Init *InitPart`, holding `DryRun`, `Target`, `Components`, `Profile`, `Changes`, the embedded `*UpdatePart` and `*GenPart`, `Check` counts and `Refused *EnvError`. A new `internal/diag/init.go` writes it as text and as JSON, in the order of CMD-init's examples and *Machine output*, reusing the writers of the pin and view lines. A refusal goes as the editing commands write theirs: the diagnostics and the summary on standard output, `bondstone init: <message>` and its hint on standard error, exit status 1. The command line is parsed in `internal/cli/command.go`, with `--preset`, `--adapter`, `--managed` and `--code` repeatable, `--target`, `--dry-run`, `--format text|json` and `-C`.

**Rationale**: Every other command writes in `diag`; one more part follows the same shape. `init` is an editing command for the harness, which never runs it a second time with `--format json`.

## R6. Every fix is offered

**Decision**: Once `init` exists, `config.Commands` loses `Built`: it becomes the list of names, and `HasCommand(fix)` becomes `CommandOf(fix) != ""`. Its callers, `rules/hints.go` and `documents/supersession.go`, stay as they are and now offer every fix that names a command; `explain` drops `fix-offered` from the text and the JSON. The scripts `req-cfg-022-fixes-for-commands-that-come-later`, `req-rul-018-a-fix-for-a-command-that-does-not-exist-yet` and `req-rul-020-a-fix-that-this-engine-does-not-offer` are replaced by the scenarios *A fix for each command*, *A fix that init makes possible* and *A fix of init*; `TestFixCommandsThatAreBuilt` in `internal/cli` checks that every name of the list is a command of the command line; `TestSkill` no longer counts any command as one that comes later.

**Rationale**: REQ-CFG-022, REQ-RUL-018 and REQ-RUL-020 now say that this engine has every command a fix may name. A flag that is always true is dead code.

## R7. The packages are built by a Go program from the objects of a commit

**Decision**: A new package `internal/dist` and a small `cmd/dist`, run as `go run ./cmd/dist -o <empty folder> [-engine <version>] [-library <version>] [-commit <rev>]` (HEAD by default). It reads the commit with `repo.AtCommit`, which already reads every file through `ls-tree` and `cat-file --batch`, so every file has the bytes that git stores (REQ-SET-003).

- **Engine** (REQ-SET-001): it reads `const Engine = "…"` from `internal/version/version.go` of the commit and refuses, writing nothing, a version that differs, naming both. It writes `go.mod`, `go.sum`, `cmd/` and `internal/` of the commit into a temporary folder and runs there, for each of the six platforms, `go build -trimpath -buildvcs=false -ldflags="-s -w -buildid=" -o <tmp> ./cmd/bondstone` with `CGO_ENABLED=0`, `GOOS` and `GOARCH`. Each archive holds `bin/bondstone` (`.exe` on Windows, mode 0755), `share/bondstone/skill/bondstone/SKILL.md` and `share/doc/bondstone/LICENSE`.
- **Library** (REQ-SET-002): every file under `library/` of the commit below `share/bondstone/library/`, the license as `share/doc/bondstone-library/LICENSE`, and the companions: for each adapter whose manifest names a `tool.name` that is a folder of `companion/`, that folder's `extension/` and `preset/` below `share/bondstone/library/adapters/<adapter>/companion/`. Both a `.tar.gz` and a `.zip`.
- **Same bytes** (REQ-SET-003): entries sorted by path, the commit's time as every entry's time, uid and gid 0 with no user or group name, mode 0644 or 0755, folders not written as entries; gzip with no name and no time; zip with `Modified` at the commit's time and `archive/zip`'s deflate. Go's build is reproducible with `-trimpath` and an empty build id, for the same toolchain.

**Rationale**: `repo.AtCommit` already gives a commit's bytes regardless of the checkout, and the standard library writes both archive formats with every field under control. A Go program runs the same on every platform, is tested by `go test`, and is code that the profile reads, so its tags count. The companion rule names no tool in Go, as REQ-ADP-010 asks, and keeps the companion's sources in `companion/spec-kit/`, so `scripts/build-v1.sh reinstall` keeps installing from there unchanged.

**Alternatives considered**: `git archive` in a shell script (it converts line endings by `core.autocrlf` and `.gitattributes`, cannot re-root `library/` and the companion or add the binary, and writes `root` as owner; zip and tar would differ between GNU and BSD tools); building the engine in the checkout (a CRLF checkout or untracked files would be built in); `goreleaser` (a new tool whose archives are not built from git objects and whose layout would have to be bent to the prefix).

## R8. SHA256SUMS

**Decision**: Each run of `dist` refuses a folder that is not empty, and writes `SHA256SUMS` over the archives it wrote, sorted by name, `<64 lowercase hex>  <name>\n` (REQ-SET-004). A release builds its one package alone; a test that needs both packages in one folder builds both in one run.

**Rationale**: One run, one list: nothing stale can be listed.

## R9. The install scripts

**Decision**: `install/install.sh` (POSIX sh) and `install/install.ps1` (PowerShell 5.1 and 7), with the options of REQ-SET-005 (`library`, `--version`, `--from`, `--prefix`; `-Version`, `-From`, `-Prefix` in PowerShell). The repository they fetch from is one line at the top, `bondstone/bondstone`, which the release workflow writes when it publishes elsewhere (R11). The latest version is the highest `v<x.y.z>` or `library-v<x.y.z>` that `git ls-remote --tags https://github.com/<repo>` lists, without a pre-release part. Each finds its platform (`uname -s`, `uname -m`; `$env:PROCESSOR_ARCHITECTURE`), fetches or copies the archive and `SHA256SUMS` into a temporary folder, verifies it with `sha256sum`, else `shasum -a 256` (`Get-FileHash`), unpacks it there, and only then replaces the files of the prefix: `bin/bondstone`, `share/bondstone/skill/` and `share/doc/bondstone/` for the engine, `share/bondstone/library/` as a whole and `share/doc/bondstone-library/` for the library. The library's prefix defaults to the parent of the folder of the `bondstone` that `PATH` finds, as started, links not resolved, as the engine looks for its library (ADR-029).

**Rationale**: Verifying and unpacking in a temporary folder before touching the prefix is what *change nothing* needs; removing the library's folder before moving the new one in leaves no older component behind. The folder `install/` is code for this repository's profile, so their tags count.

## R10. The Homebrew formulae

**Decision**: `go run ./cmd/dist formula engine|library <version> <SHA256SUMS> <url-base>` writes a Ruby formula from a template in `internal/dist`: `bondstone` with `on_macos`/`on_linux` and `on_arm`/`on_intel` blocks, each with the URL `<url-base>/<archive>` and its SHA-256, installing `bin/bondstone`, `share/bondstone/skill` and the license; `bondstone-library` with `depends_on "bondstone"`, installing `share/bondstone/library` into `share/"bondstone"`, which Homebrew links to `<HOMEBREW_PREFIX>/share/bondstone/library` (REQ-SET-006). Formula tests in Go compare the text; the scenario *Both formulae* runs only in CI on macOS (`.github/workflows/packages.yml`, job `brew`), with `file://` URLs and a local tap made with `brew tap-new --no-git`, never in `go test`, which must not change a developer's Homebrew.

## R11. The release workflow

**Decision**: `.github/workflows/release.yml` runs on `push: tags: ['v*', 'library-v*']` and nothing else. Its rules are code in `internal/dist`, run as `go run ./cmd/dist tag <tag>`, which prints `package`, `version` and `prerelease` for `$GITHUB_OUTPUT` or fails: a tag that is neither form or no semantic version, and a `v<version>` that is not the engine's own at the commit, naming both (REQ-SET-007). The jobs:

1. `plan`: `dist tag`, then fails when `gh release view <tag>` finds the release.
2. `packages`: calls the reusable `.github/workflows/packages.yml` (R12) with the tagged package's version, which builds it alone into one artifact and the other package of the same commit into another, and installs them on Linux, macOS and Windows.
3. `publish`: creates the release of the tag in `vars.RELEASE_REPOSITORY || github.repository` with the tagged package's archives, `SHA256SUMS`, `install.sh` and `install.ps1` (their repository line set to the release's), `--prerelease` for a pre-release.
4. `tap`: only without a pre-release, writes the formula with `dist formula` and pushes it to `vars.TAP_REPOSITORY || 'bondstone/homebrew-tap'` with the secret `TAP_TOKEN`.

Go tests cover `dist tag` and `dist formula`, and a test reads `release.yml` as YAML: its only trigger is the two tag patterns; `publish` needs `packages`, which needs `plan`; `tap` needs `publish` and runs only when `prerelease` is `false`. The user's scratch runs show the rest end to end.

**Rationale**: Logic in Go is tested without credentials; the workflow only wires it. Settings with defaults let the same file publish into a scratch repository and tap.

## R12. The installation test

**Decision**: `install/test.sh <engine folder> <library folder>` holds REQ-SET-016: it fails unless neither `go` nor `bondstone` is on `PATH`, then installs the engine and the library into a new prefix with `install.sh` (with `pwsh install.ps1` on Windows), copies the skill, runs `specify init`, `specify extension add --dev` and `specify preset add --dev` from the installed companion, runs `bondstone init --preset starter-cli --adapter speckit`, commits, runs `bondstone check`, and `bondstone pack test` on every installed folder. `.github/workflows/packages.yml` (`workflow_call`) builds the packages with Go in one job and uploads them, then runs `install/test.sh` on `ubuntu-latest`, `macos-latest` and `windows-latest` without `setup-go`, with every folder that holds `go` dropped from `PATH`, and Spec Kit from `uv`; plus the job `brew` of R10. `ci.yml` calls it on every push and pull request; `release.yml` calls it before publishing.

**Rationale**: A clean environment has no Go, so the test cannot be a Go test. One script serves CI and the release.

## R13. The README and its tests

**Decision**: A `README.md` at the root, as REQ-SET-015 lists. Each hook is a fenced block whose first line names its file, such as `# .git/hooks/pre-commit`, so a test can find it; the agent stop hook is a Claude Code `.claude/settings.json` block whose command is `bondstone check --base >&2 || exit 2`, since status 2 tells Claude Code to go on. `cmd/bondstone/readme_test.go` holds the four scenarios: every `bondstone …` line of a code block is parsed by `cli.ParseOnly(args)`, which calls `command` with no function to run, and `command` returns after parsing when it has none, before it opens a repository; the hooks run in a repository set up with `init` on an installed library, with a bare `origin`; the CI block is read as YAML.

## R14. The skill and the companion say that init exists

**Decision**: `skill/bondstone/SKILL.md` gains the part for a repository without a profile, in the order of REQ-AGT-011, and its `description` names `.bondstone/profile.yaml` and setting bondstone up; it is copied to `.claude/skills/bondstone/SKILL.md`. `TestSkill` gains *Setting a repository up*. The companion's `by-hand.md`, its commands and `AGENTS.md` name `init`; then `scripts/build-v1.sh reinstall` installs the companion from `companion/spec-kit/`.

## R15. The completeness of the library

**Decision**:

- REQ-ADP-010: two scripts, `req-adp-010-without-an-adapter.txtar` and `req-adp-010-with-spec-kit.txtar`, and a Go test `TestOnlyTheAdapterNamesSpecKit` in `cmd/bondstone/repository_test.go`. Today no file outside the adapter names it, which the test keeps so.
- REQ-FXT-010: a Go test `TestEveryRuleHasAFixture` in `cmd/bondstone/repository_test.go`. Every pack, bridge and preset of `library/` already has a passing fixture and one per rule, a diff rule with a `base/`; the test keeps it so.
- REQ-CFG-042: a Go test `TestFormatReference` in `cmd/bondstone/format_test.go` reads the tables and lists of `docs/format.md` and compares them with what the engine exports: `config.Vocabulary()`, built from the key lists that `internal/config` already holds (`packKeys`, `profileKeys`, `requirementKeys` and the rest), its traits, selector keys, placeholders and `config.Commands`; `fixtures.Keys`; and `diag.Checks` with their default severities. `docs/format.md` is corrected where it differs.

**Rationale**: The lists exist; exporting them once lets one test about this repository compare them.

## R16. Tags

**Decision**: CMD-init on `runInit`; REQ-SET-008 on `initProfile` and `repo.TargetBranch`; REQ-SET-009 on the check of an existing profile; REQ-SET-010 with REQ-SET-013 on the step that writes or not; REQ-SET-011 on the two loads; REQ-SET-012 on the count of the check; REQ-SET-014 on the JSON writer of `InitPart`. REQ-SET-001 to REQ-SET-004 on the functions of `internal/dist` that build, read the version, pack and list checksums; REQ-SET-006 on the formula; REQ-SET-007 on `dist tag`; REQ-SET-005 in shell and PowerShell comments of the install scripts; REQ-SET-016 on `install/test.sh`, which holds it. REQ-SET-015, REQ-ADP-010, REQ-FXT-010 and REQ-CFG-042 have no code of their own and are tagged on the Go tests that hold them, as AGENTS.md says for such requirements. REQ-CFG-022, REQ-RUL-018 and REQ-RUL-020 keep their tags; REQ-AGT-011 stays on `TestSkill`.
