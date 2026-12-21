---

description: "Task list for the feature Load"
---

# Tasks: Load

**Input**: Design documents from `specs/001-load/`

**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/, quickstart.md

**Tests**: Requested. Every scenario of every requirement under `delivers` has one test: a testscript script `testdata/scripts/req-<cap>-<nnn>-<scenario>.txtar` that runs the real binary in a fresh git repository (research R10), or a Go test where the scenario is about the engine itself or this repository. No requirement under `delivers` is active yet, so there is no active one that this build changes. Each script tags its requirement in a comment line `# bondstone: REQ-…` inside the `.txtar`, which `**/testdata/**` keeps out of code. Go test files carry no tag text, neither in comments nor in strings.

**Code tags**: A task that implements a requirement puts `// bondstone: <id>` on the line above the function or block that does what the requirement says: the check, the parser rule, the renderer. Code that only wires parts together (command dispatch, `Load`'s calling of readers, the test harness) gets no tag, so that a later build that wires in more touches no earlier requirement.

**Organization**: One phase per user story of spec.md. Most scenarios need packs, bridges and types to set them up, so some scripts written in an early story pass only once a later story is done. Each story's checkpoint says which pass then.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies on incomplete tasks)
- **[Story]**: The user story the task belongs to (US1 to US8)

## Path Conventions

A single Go module at the root of the repository, `github.com/bondstone/bondstone`: `cmd/bondstone/`, `internal/<package>/`, `testdata/scripts/`, as plan.md lays out.

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: The module, how this repository is worked on, and the checks that every later task runs under.

- [X] T001 Install the current stable Go release, and create `go.mod` for the module `github.com/bondstone/bondstone` with that release on its `go` line; require `go.yaml.in/yaml/v3` and `github.com/rogpeppe/go-internal` (testscript), and write `go.sum` (research R1, R2, R10)
- [X] T002 [P] Add `.gitattributes` with `*.txtar -text` and `testdata/** -text`, so that git never converts line endings in test files on Windows, and add `/bin/` to `.gitignore` for the binary that quickstart.md builds
- [X] T003 [P] Write `AGENTS.md` and `CLAUDE.md`. `AGENTS.md` says: how to build and run bondstone here (`go build -o bin/bondstone ./cmd/bondstone`, `bin/bondstone profile check`), how to run the tests (`go test ./...`, one requirement with `-run 'TestScripts/req-cfg-003'`, and `scripts/verify.sh <base branch>`); that tests keep tag text (`bondstone: <id>`) in fixture files under `testdata/` or `fixtures/`, never in strings or comments of code that the profile reads as code; that bondstone runs only git commands and options that git 2.25 has (no `--path-format`, `ls-files --deduplicate` or `--format`, `log --diff-merges`, `GIT_CONFIG_COUNT`), and CI runs git 2.25.1; and that bondstone counts as ignored only what the repository's own `.gitignore` files ignore, never `.git/info/exclude` or `core.excludesFile`, so no `--exclude-standard` and no `check-ignore`. `CLAUDE.md` holds the one line `@AGENTS.md`
- [X] T004 [P] Write `scripts/verify.sh` (bash, also Git Bash on Windows): it takes the base branch as its only argument and refuses to run without it or when neither `<base>` nor `origin/<base>` resolves; it runs `go test ./...`, then builds the binary into a temporary folder (never into the working tree, since `scripts/build-v1.sh` requires a clean tree afterwards) and runs `bondstone profile check` at the root of the repository; it runs both even when the first fails, prints which failed, and exits non-zero when either does. Until build `check`, `profile check` stands for bondstone's own check, and the base is not yet passed to it
- [X] T005 [P] Write `.github/workflows/ci.yml`: on push and pull request, check out with `fetch-depth: 0` (full history), install Go from `go.mod` (`actions/setup-go` with `go-version-file`), and run `bash scripts/verify.sh <base>`, where the base is the pull request's base branch or else `bondstone-v01`; one job as a matrix over `ubuntu-latest`, `macos-latest` and `windows-latest` with `shell: bash`, and one job on `ubuntu-latest` in the container `ubuntu:20.04` that installs git from the distribution (2.25.1), prints `git --version`, marks the workspace as a safe directory, and runs the same script

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: The packages that only carry data or wire parts together. None of this code implements a requirement, so none of it is tagged.

**⚠️ CRITICAL**: No user story work can begin until this phase is complete

- [X] T006 [P] Create `internal/version/version.go` with the constant `Engine = "1.0.0"`, the version the next release will have (research R6)
- [X] T007 [P] Create `internal/text/place.go` with `Place` (data-model.md `Place.File`, `Place.Line`, `Place.Column`: lines and columns from 1, `Line` 0 for a place without a line), and `internal/diag/diag.go` with `Severity`, `Diagnostic` (data-model.md `Diagnostic.Rule`, `Diagnostic.Severity`, `Diagnostic.Place`, `Diagnostic.Message`, `Diagnostic.Hint`, `Diagnostic.Fix`), `Sink` (collects and carries on), `EnvError` (data-model.md `EnvError.Message`, `EnvError.Hint`), `Outcome` (data-model.md `Outcome`: `ok` 0, `violations` 1, `configuration` 2, `environment` 3) and `Report` (data-model.md `Report.Command`, `Report.Outcome`, `Report.Diagnostics`, `Report.Summary`, `Report.Loaded`, `Report.Error`), without sorting or rendering
- [X] T008 Create `internal/cli/cli.go` with `Main(args []string, stdout, stderr io.Writer) int`, which dispatches `profile check` to a stub in `internal/cli/profilecheck.go`, and `cmd/bondstone/main.go`, which calls `cli.Main(os.Args, os.Stdout, os.Stderr)` and exits with its status
- [X] T009 Create the script harness `cmd/bondstone/script_test.go`: `TestMain` registers the command `bondstone` through testscript's main hook, calling `cli.Main`; `TestScripts` runs every `.txtar` in `testdata/scripts/`. Its setup gives each script its own `HOME` and `XDG_CONFIG_HOME` under `$WORK`, `GIT_CONFIG_NOSYSTEM=1`, and a `$HOME/.gitconfig` with `user.name`, `user.email` and `core.autocrlf=false` (git 2.25 has no `GIT_CONFIG_COUNT`), and sets `$ENGINE` to `version.Engine`, so scripts never write the engine's version as a literal. It adds the commands `crlf FILE…` (LF to CRLF), `cr FILE…` (LF to lone CR), `mixedeol FILE` (alternate LF and CRLF line by line), `bom FILE…` (prepend EF BB BF), `utf16le FILE` (re-encode as UTF-16LE with its byte-order mark), `latin1 FILE` (re-encode as Latin-1) and `gitlink LINK TARGET` (record LINK in the index as a symbolic link, mode 120000, to TARGET, with `git hash-object -w --stdin` and `git update-index --add --cacheinfo`, and create the link in the working tree where the platform allows), so that every script runs byte for byte alike on Linux, macOS and Windows

**Checkpoint**: `go build ./...` and `go test ./...` run; the binary answers `profile check` with a stub.

---

## Phase 3: User Story 1 - Check the profile and say how it ended (Priority: P1) 🎯 MVP

**Goal**: A profile is found at the root of the git working tree, read strictly, and reported on, one line per problem, with an exit status that tells the four outcomes apart.

**Independent Test**: The scenarios of REQ-CFG-001, REQ-CFG-004, REQ-CFG-005, REQ-CFG-006, REQ-CFG-007, REQ-OUT-001, REQ-OUT-003, REQ-OUT-004 and REQ-OUT-005.

### Tests for User Story 1 ⚠️

> **NOTE: Write these tests FIRST, ensure they FAIL before implementation**

- [X] T010 [P] [US1] Scripts for REQ-CFG-001, one per scenario: `testdata/scripts/req-cfg-001-run-from-a-subfolder.txtar`, `req-cfg-001-run-with-c.txtar` (runs in `src/app` and with `-C` from a folder outside the repository, and `cmp`s both outputs), `req-cfg-001-no-profile.txtar`, `req-cfg-001-outside-a-git-working-tree.txtar` (no `git init`; the script's `$WORK` lies in no working tree), `req-cfg-001-nested-profile.txtar`
- [X] T011 [P] [US1] Scripts for REQ-CFG-004: `testdata/scripts/req-cfg-004-problems-in-several-files.txtar`, `req-cfg-004-several-problems-in-one-file.txtar`, `req-cfg-004-what-was-expected.txtar` (the error at line 12 says a list of statuses was expected and text was found), `req-cfg-004-no-follow-on-problem.txtar`
- [X] T012 [P] [US1] Scripts for REQ-CFG-005: `testdata/scripts/req-cfg-005-text-stays-as-written.txtar`, `req-cfg-005-booleans.txtar`, `req-cfg-005-numbers.txtar`, `req-cfg-005-dates.txtar`, `req-cfg-005-unknown-key.txtar`, `req-cfg-005-duplicate-key.txtar` (`types:` on lines 5 and 40, reported at line 40), `req-cfg-005-anchors-aliases-merge-keys-tags.txtar` (four packs, one error in each), `req-cfg-005-second-document.txtar`
- [X] T013 [P] [US1] Scripts for REQ-CFG-006: `testdata/scripts/req-cfg-006-smallest-profile.txtar`, `req-cfg-006-no-target.txtar`, `req-cfg-006-key-this-engine-does-not-read.txtar` (`extends`), `req-cfg-006-comment-marks.txtar`
- [X] T014 [P] [US1] Scripts for REQ-CFG-007: `testdata/scripts/req-cfg-007-engine-not-accepted.txtar` (stderr names `>=99.0` and `$ENGINE`), `req-cfg-007-range-that-cannot-be-read.txtar`
- [X] T015 [P] [US1] Scripts for REQ-OUT-001: `testdata/scripts/req-out-001-one-line-per-problem.txtar` (exactly three lines, `cmp` against a golden file), `req-out-001-same-bytes-every-run.txtar` (three problems in three files; runs twice and `cmp`s both outputs with each other and with one golden file holding `/` paths and LF only, which CI compares on all three platforms), `req-out-001-columns-count-characters.txtar` (`véry` reported at `4:3`)
- [X] T016 [P] [US1] Scripts for REQ-OUT-003: `testdata/scripts/req-out-003-no-profile.txtar`, `req-out-003-command-line-that-cannot-be-parsed.txtar` (`--frmat json`: stdout empty, stderr names `--frmat` and the options, status 3)
- [X] T017 [P] [US1] Scripts for REQ-OUT-004: `testdata/scripts/req-out-004-warnings-do-not-fail.txtar`, `req-out-004-wrong-configuration.txtar`, `req-out-004-environment-wins.txtar`
- [X] T018 [P] [US1] Go test for the REQ-OUT-005 scenario "Every built-in check is explained" in `internal/diag/checks_test.go`: the registry holds at least `config.invalid` (error) and `config.unconnected` (warn); every id matches `^[a-z]+\.[a-z]+(-[a-z]+)*$`, every default severity is `error`, `warn`, `info` or `ignore`, and `Fires`, `Why` and `Fix` are not empty
- [X] T019 [P] [US1] Go test for the REQ-OUT-005 scenario "Every diagnostic has a hint" in `cmd/bondstone/hints_test.go`: run every `testdata/scripts/req-cfg-*.txtar` again through testscript with the harness of T009, where the command `bondstone` also runs `profile check --format json` in the same folder after each `profile check` and fails the script when a diagnostic's `hint` is empty
- [X] T020 [P] [US1] Unit tables in `internal/text/text_test.go` (line starts, `Pos` with columns in characters for multi-byte text), `internal/yamlx/yamlx_test.go` (each refused construct of research R2 and each typed reader: plain `true`/`false` only, `-?[0-9]+` only, `YYYY-MM-DD` plain or quoted and a valid calendar date, scalars as written) and `internal/semver/semver_test.go` (versions exactly `X.Y.Z` without leading zeros, and every comparator of REQ-CFG-008, `^` below 1.0, missing parts as 0, `*`, combined comparators)

### Implementation for User Story 1

- [X] T021 [P] [US1] Implement `text.Source` in `internal/text/source.go` from the bytes of a file (data-model.md `Source.Path`, `Source.Text`, `Source.LineStarts`) with `Pos(offset)` giving line and column, the column counting characters from 1; tag `Pos` with `// bondstone: REQ-OUT-001`
- [X] T022 [P] [US1] Implement `internal/semver/version.go` (data-model.md `Version.Major`, `Version.Minor`, `Version.Patch`: exactly `X.Y.Z`) and `internal/semver/range.go` (data-model.md `Range.Text`, `Range.Comparators`; `Accepts(Version)`), the range grammar as REQ-CFG-008 defines it; tag the range parser and `Accepts` with `// bondstone: REQ-CFG-008`
- [X] T023 [US1] Implement the strict document in `internal/yamlx/doc.go` (data-model.md `Doc.Source`, `Doc.Root`; `Node.Kind`, `Node.Text`, `Node.Style`, `Node.Place`, `Node.Items`, `Node.Pairs`): parse a `Source` with `go.yaml.in/yaml/v3` into `yaml.Node`, report a second document, anchors, aliases, merge keys, tags and duplicate keys (at the second one) as research R2 says, and a syntax error at its line, column 1; tag the walk that refuses them with `// bondstone: REQ-CFG-005`
- [X] T024 [US1] Implement the typed `Reader` in `internal/yamlx/reader.go`: `Map(node, allowed, required)` reports an unknown key naming it and listing the keys allowed there, and a missing required key at the mapping's place; `Text`, `NonEmptyText`, `Bool`, `Int`, `Date`, `Version`, `Range`, `List` read each value as research R2 says and report into a `diag.Sink`, each message saying what was expected and what was found. Tag the typed readers with `// bondstone: REQ-CFG-005`, and the message that says what was expected and what was found with `// bondstone: REQ-CFG-004`
- [X] T025 [P] [US1] Implement the built-in checks registry in `internal/diag/checks.go`: `config.invalid` (error) and `config.unconnected` (warn), each with data-model.md `Check.ID`, `Check.Default`, `Check.Fires`, `Check.Why`, `Check.Fix`, and the hints for each kind of problem, so that every diagnostic is created with a hint that is not empty (data-model.md `Diagnostic.Hint`); tag the registry and the hint lookup with `// bondstone: REQ-OUT-005`
- [X] T026 [US1] Implement sorting and text output in `internal/diag/report.go`, as contracts/cli-profile-check.md says: sort by file, line, column (a place without a line first), rule and message, comparing bytes; one line per diagnostic, `<file>[:<line>:<column>]: <severity> <rule>: <message> Hint: <hint>`, then the summary with singular and plural nouns, every line ending in LF (tag the sort and the renderer with `// bondstone: REQ-OUT-001`); the environment error as `bondstone: <message>` and `Hint: <hint>` on standard error (tag `// bondstone: REQ-OUT-003`); the outcome as the highest present and its exit status (tag `// bondstone: REQ-OUT-004`)
- [X] T027 [US1] Implement `repo.Open(dir)` and `Repo.Read(path)` in `internal/repo/repo.go` (data-model.md `Repo.Root`, `Repo.Files`): the root from `git -C <dir> rev-parse --show-toplevel`, with `/` on Windows, and a failure as the environment error that it runs outside a git working tree (tag the root lookup with `// bondstone: REQ-CFG-001`); the file set from the two `git ls-files` calls of research R7, under `.bondstone/`, with no tag yet (US3 completes and tags it)
- [X] T028 [US1] Read the profile in `internal/config/profile.go` (data-model.md `Profile.Engine`, `Profile.Target`, `Profile.Packs`, `Profile.Bridges`, `Profile.Managed`, `Profile.NotDocuments`, `Profile.Code`, `Profile.Roles`, `Profile.Rules`, `Profile.Views`; `CommentEntry.Files`, `CommentEntry.Marks`): only the keys of REQ-CFG-006, `engine` and `target` required, `code.comments` entries with `files` and non-empty `marks`; keep `packs`, `bridges`, `roles`, `rules` and `views` as nodes for the stories that read them (tag the key table and the comment entries with `// bondstone: REQ-CFG-006`). Check `engine` first: a range that cannot be read is `config.invalid` at `engine`; a range that does not accept `version.Engine` is the environment error that names the range and the running version and ends the run with nothing else reported (tag `// bondstone: REQ-CFG-007`)
- [X] T029 [US1] Implement `config.Load` in `internal/config/load.go` and the `Model` (data-model.md `Model.Profile`, `Model.Packs`, `Model.Bridges`, `Model.Index`, `Model.RoleHolders`, `Model.Counts`) as the two passes of research R12, load then resolve: read every file it is given into the `Sink` and go on after one that cannot be read or parsed (tag that loop with `// bondstone: REQ-CFG-004`); the calls to readers of later stories are wiring and untagged
- [X] T030 [US1] Implement `profile check` in `internal/cli/profilecheck.go`: a `flag.FlagSet` in `ContinueOnError` mode with output discarded, taking `--format text|json` and `-C <dir>` resolved against the current folder (tag the `-C` resolution with `// bondstone: REQ-CFG-001`); a command line that cannot be parsed writes, to standard error only, the unknown option as typed and the options of the command, and exits 3 (tag `// bondstone: REQ-OUT-003`); `bondstone` alone or an unknown command is a usage error; a missing `.bondstone/profile.yaml` at the root is the environment error that names it and says to create it (tag `// bondstone: REQ-CFG-001`). Tag the function that runs the command with `// bondstone: CMD-profile-check`

**Checkpoint**: The profile-only scripts pass: all of REQ-CFG-001, REQ-CFG-006 and REQ-CFG-007, `req-out-003-*`, `req-out-004-environment-wins` up to its pack, and T018, T020. The scripts that need packs, types, fields or links pass from US4–US7 on, and `req-out-004-warnings-do-not-fail` from US6 on.

---

## Phase 4: User Story 2 - Give programs the result as data (Priority: P2)

**Goal**: With `--format json`, the same result as one versioned JSON object.

**Independent Test**: The scenarios of REQ-OUT-002.

### Tests for User Story 2 ⚠️

- [X] T031 [P] [US2] Scripts for REQ-OUT-002: `testdata/scripts/req-out-002-wrong-configuration-as-data.txtar` (`cmp` against a golden JSON object), `req-out-002-nothing-wrong-as-data.txtar`, `req-out-002-text-and-data-agree.txtar` (problems in several files; both outputs compared against goldens that hold the same diagnostics in the same order)

### Implementation for User Story 2

- [X] T032 [US2] Implement the JSON renderer in `internal/diag/json.go`, as contracts/cli-profile-check.md says: keys in the order `version` (1), `command`, `outcome`, `diagnostics`, `summary`, then `loaded` or `error` when present; each diagnostic with `rule`, `severity`, `file`, `line`, `column`, `message`, `hint`, `fix`; `line` and `column` `null` together for a place without a line; `fix` `null` (data-model.md `Diagnostic.Fix`); two-space indentation, HTML escaping off, a final LF; for an environment error, `diagnostics: []`, a zero `summary` and `error` with `message` and `hint`. Tag the renderer with `// bondstone: REQ-OUT-002`
- [X] T033 [US2] In `internal/cli/profilecheck.go`, write the report with the JSON renderer when `--format json` is given, the environment error as JSON on standard output, and a command line that cannot be parsed still as text on standard error

**Checkpoint**: `req-out-002-nothing-wrong-as-data` passes; the other two pass once packs are read (US4, US5).

---

## Phase 5: User Story 3 - Read configuration files alike on every machine (Priority: P3)

**Goal**: The same files give the same model and places on every platform, whatever their line endings and byte-order mark, and as git sees them.

**Independent Test**: The scenarios of REQ-CFG-002 and REQ-CFG-003.

### Tests for User Story 3 ⚠️

- [X] T034 [P] [US3] Scripts for REQ-CFG-002, made byte for byte with the harness commands `crlf`, `bom`, `mixedeol`, `utf16le` and `latin1`: `testdata/scripts/req-cfg-002-crlf-and-bom-read-alike.txtar` (profile, packs, bridges and templates; two repositories, JSON outputs `cmp`ed), `req-cfg-002-places-do-not-move.txtar` (an unknown key at 9:3 in both), `req-cfg-002-mixed-line-endings.txtar` (a folded `description` over four lines), `req-cfg-002-not-utf8.txtar`, `req-cfg-002-utf16-with-bom.txtar`
- [X] T035 [P] [US3] Scripts for REQ-CFG-003: `testdata/scripts/req-cfg-003-ignored-and-not-tracked.txtar`, `req-cfg-003-tracked-although-ignored.txtar` (`git add -f`), `req-cfg-003-other-excludes-do-not-count.txtar` (both `.git/info/exclude` and the file that `core.excludesFile` names in the script's own `$HOME/.gitconfig`), `req-cfg-003-case-counts.txtar` (folder `Adr`, which the script tracks under that exact path so that it runs alike on file systems that ignore case), `req-cfg-003-component-folder-symlink.txtar` and `req-cfg-003-manifest-symlink.txtar` (both made with `gitlink`, so they run on Windows too)
- [X] T036 [P] [US3] Add cases to `internal/text/text_test.go`: a leading byte-order mark is dropped and not counted as a column, CRLF and lone CR become LF, also inside a folded value, invalid UTF-8 and UTF-16 are refused, and `OrigOffset` maps back to the original bytes

### Implementation for User Story 3

- [X] T037 [US3] In `internal/text/source.go`, refuse bytes that are not valid UTF-8, drop and remember a leading byte-order mark (data-model.md `Source.HadBOM`), turn CRLF and lone CR into LF, and keep the map back to original offsets (data-model.md `Source.origOffsets`, `OrigOffset`), as research R4 says; tag the normalisation with `// bondstone: REQ-CFG-002`
- [X] T038 [US3] Complete the file set in `internal/repo/repo.go` (data-model.md `Entry.Path`, `Entry.Symlink`, `Entry.Tracked`): `git ls-files -z -s` for tracked files with mode `120000` as a symbolic link and conflict stages deduplicated in code, `git ls-files -z -o --exclude-per-directory=.gitignore` for untracked files with `os.Lstat` for symbolic links, never `--exclude-standard`; `Lookup(path)` and `HasDir(prefix)` compare paths exactly as git records them; `Read` never opens a symbolic link. Tag the two listings and the exact lookup with `// bondstone: REQ-CFG-003`
- [X] T039 [US3] Add `internal/config/files.go`, through which every configuration file and component folder is read: a path not in the file set is absent; a file or folder that is a symbolic link is `config.invalid` at that path without a line, saying bondstone does not follow it (tag `// bondstone: REQ-CFG-003`); a file that is not UTF-8 is `config.invalid` at the file without a line, saying it is not UTF-8 (tag `// bondstone: REQ-CFG-002`). Read the profile through it in `internal/config/profile.go`

**Checkpoint**: `req-cfg-002-utf16-with-bom` and T036 pass; the other scripts pass once packs are read (US4), and `req-cfg-002-crlf-and-bom-read-alike` once templates and bridges are (US5, US6).

---

## Phase 6: User Story 4 - Load the packs and bridges the profile names (Priority: P4)

**Goal**: Components named by `name@range` are found in the repository's own folders, with valid manifests and names, and only they are read.

**Independent Test**: The scenarios of REQ-CFG-008, REQ-CFG-009, REQ-CFG-010 and REQ-CFG-011.

### Tests for User Story 4 ⚠️

- [X] T040 [P] [US4] Scripts for REQ-CFG-008: `testdata/scripts/req-cfg-008-no-range.txtar`, `req-cfg-008-range-that-cannot-be-read.txtar`, `req-cfg-008-named-twice.txtar`, `req-cfg-008-comparators-combine.txtar` (the pack at 1.4.2, then at 1.5.0), `req-cfg-008-caret-below-1.txtar` (0.3.9, then 0.4.0)
- [X] T041 [P] [US4] Scripts for REQ-CFG-009: `testdata/scripts/req-cfg-009-missing-component.txtar`, `req-cfg-009-folder-without-manifest.txtar`, `req-cfg-009-version-not-accepted.txtar`, `req-cfg-009-unnamed-not-read.txtar`, `req-cfg-009-order-does-not-matter.txtar` (two copies, JSON outputs `cmp`ed)
- [X] T042 [P] [US4] Scripts for REQ-CFG-010: `testdata/scripts/req-cfg-010-version-not-semantic.txtar`, `req-cfg-010-component-for-another-engine.txtar` (names `$ENGINE`), `req-cfg-010-no-description.txtar`, `req-cfg-010-bridge-defines-no-types.txtar`
- [X] T043 [P] [US4] Scripts for REQ-CFG-011: `testdata/scripts/req-cfg-011-names-not-well-formed.txtar`, `req-cfg-011-reserved-component-name.txtar`

### Implementation for User Story 4

- [X] T044 [P] [US4] Implement `semver.ParseRef` in `internal/semver/ref.go` (data-model.md `Ref.Name`, `Ref.Range`, `Ref.Place`) and the reading of a reference list in `internal/config/refs.go`: an entry without a range expects `name@<range>`, a range that cannot be read is named, and an entry naming a component the same list names already is reported at the second entry; tag both with `// bondstone: REQ-CFG-008`
- [X] T045 [P] [US4] Implement names in `internal/config/names.go`: lowercase ASCII letters, digits and `-`, starting with a letter, with a message that says what a name may hold, and `profile` and `bondstone` refused as component names; tag with `// bondstone: REQ-CFG-011`. Every reader of a name of a component, type, field, status, link, inverse, role, rule or view calls it
- [X] T046 [US4] Implement component loading in `internal/config/component.go` (data-model.md `Component.Kind`, `Component.Name`, `Component.Dir`, `Component.Manifest`, `Component.Ref`, `Component.Version`, `Component.Engine`, `Component.Description`, `Component.Unreadable`): find `.bondstone/packs/<name>/pack.yaml` or `.bondstone/bridges/<name>/bridge.yaml` through `internal/config/files.go`; report at the profile's entry a missing manifest, naming its path, and a version that its range does not accept; read no component the profile does not name; mark a component whose manifest cannot be parsed as unreadable. Tag the lookup and the version check with `// bondstone: REQ-CFG-009`
- [X] T047 [US4] Read the manifest keys in `internal/config/component.go`: `version` exactly `MAJOR.MINOR.PATCH`, expecting a semantic version such as `1.0.0`; `engine` a range that accepts `version.Engine`, else `config.invalid` at that `engine` naming the running version; `description` not empty; a pack may have only `types`, `links`, `rules` and `views` besides, a bridge only `requires`, `roles`, `links`, `rules` and `views`. Tag with `// bondstone: REQ-CFG-010`
- [X] T048 [US4] In `internal/config/load.go`, load the components of the profile's `packs` and `bridges` in an order sorted by kind and name, so that the result does not depend on the order of the profile's lists; tag that ordering with `// bondstone: REQ-CFG-009`

**Checkpoint**: The scripts of REQ-CFG-008 to REQ-CFG-011 pass, and so do those of REQ-CFG-003, REQ-CFG-002 except `crlf-and-bom-read-alike`, and REQ-CFG-005 that need only pack keys.

---

## Phase 7: User Story 5 - Read the types of every pack and their templates (Priority: P5)

**Goal**: Types with ids, places, fields, items and traits, each document type with one template.

**Independent Test**: The scenarios of REQ-CFG-012 to REQ-CFG-018 and REQ-CFG-026.

### Tests for User Story 5 ⚠️

- [X] T049 [P] [US5] Scripts for REQ-CFG-012: `testdata/scripts/req-cfg-012-neither-path-nor-item-of.txtar`, `req-cfg-012-both-path-and-item-of.txtar`, `req-cfg-012-section-twice.txtar`
- [X] T050 [P] [US5] Scripts for REQ-CFG-013: `testdata/scripts/req-cfg-013-valid-patterns.txtar`, `req-cfg-013-field-not-required.txtar`, `req-cfg-013-placeholders-that-do-not-fit.txtar`
- [X] T051 [P] [US5] Scripts for REQ-CFG-014: `testdata/scripts/req-cfg-014-valid-path.txtar`, `req-cfg-014-paths-that-do-not-fit.txtar`
- [X] T052 [P] [US5] Scripts for REQ-CFG-015: `testdata/scripts/req-cfg-015-unknown-field-type.txtar`, `req-cfg-015-reserved-field.txtar`, `req-cfg-015-defaults-and-values.txtar`, `req-cfg-015-field-and-link-same-name.txtar`, `req-cfg-015-field-named-like-an-inverse.txtar`, `req-cfg-015-two-links-same-name.txtar`
- [X] T053 [P] [US5] Scripts for REQ-CFG-016: `testdata/scripts/req-cfg-016-item-of-names-no-document-type.txtar`, `req-cfg-016-headings-that-do-not-fit.txtar`, `req-cfg-016-trait-items-do-not-have.txtar`
- [X] T054 [P] [US5] Scripts for REQ-CFG-017: `testdata/scripts/req-cfg-017-status-the-lifecycle-does-not-have.txtar`, `req-cfg-017-no-statuses-or-one-twice.txtar`, `req-cfg-017-default-on-document-type.txtar`, `req-cfg-017-derived-status.txtar`
- [X] T055 [P] [US5] Scripts for REQ-CFG-018: `testdata/scripts/req-cfg-018-unknown-trait.txtar`, `req-cfg-018-finished-without-statuses.txtar`, `req-cfg-018-settings-that-do-not-fit.txtar`
- [X] T056 [P] [US5] Scripts for REQ-CFG-026: `testdata/scripts/req-cfg-026-missing-template.txtar`, `req-cfg-026-template-for-no-document-type.txtar`, `req-cfg-026-template-with-frontmatter.txtar` (an LF copy, and a CRLF copy with a byte-order mark made with `crlf` and `bom`; both at line 1)

### Implementation for User Story 5

- [X] T057 [US5] Read types in `internal/config/types.go` (data-model.md `Pack.Types`; `Type.Name`, `Type.Description`, `Type.ID`, `Type.Path`, `Type.ItemOf`, `Type.Section`, `Type.Heading`, `Type.Fields`, `Type.Sections`, `Type.Traits`, `Type.Place`): `description` and `id` required, `path` for a document type or `item-of`, `section` and `heading` for an item type, never both and never neither, `sections` distinct; tag with `// bondstone: REQ-CFG-012`
- [X] T058 [P] [US5] Parse id patterns in `internal/config/idpattern.go` (data-model.md `IDPattern.Text`, `IDPattern.Parts`): literal text, `{n}`, `{n:K}` with K ≥ 1, `{slug}`, `{<field>}` of a required field, `{document.<field>}` of a required field of the document type in an item type only, and no unmatched brace; tag with `// bondstone: REQ-CFG-013`
- [X] T059 [P] [US5] Parse path patterns in `internal/config/pathpattern.go` (data-model.md `PathPattern.Text`, `PathPattern.Parts`): `/` between folders, ending in `.md`, no placeholders but `{id}` and `{slug}`, each error saying what was expected; tag with `// bondstone: REQ-CFG-014`
- [X] T060 [P] [US5] Read fields in `internal/config/fields.go` (data-model.md `Field.Name`, `Field.Type`, `Field.Required`, `Field.Many`, `Field.Values`, `Field.Pattern`, `Field.Default`, `Field.Description`): the allowed keys, `type` among `text`, `date`, `integer`, `boolean` and `version`, values and a default of the field's type, a default among the values, `today` only for a date, `pattern` only for text (its syntax is checked in US8), and the reserved names `id`, `type`, `title`, `status` and `owner` refused; tag with `// bondstone: REQ-CFG-015`
- [X] T061 [US5] Read item types in `internal/config/items.go` (data-model.md `HeadingPattern.Level`, `HeadingPattern.Parts`): after all types of the pack are read, `item-of` names a document type of the same pack; `heading` starts with 2 to 6 `#` and a space and holds `{id}` and `{title}` once each and nothing else; no `path`, no `sections`, and of the traits only `lifecycle`, `finished`, `code-traceable` and `indexed`; tag with `// bondstone: REQ-CFG-016`
- [X] T062 [US5] Read lifecycles and derived statuses in `internal/config/lifecycle.go` (data-model.md `Lifecycle.Statuses`, `Lifecycle.New`, `Lifecycle.Steps`, `Lifecycle.Default`; `Derived.Status`, `Derived.When`): `statuses` not empty and distinct; `new`, the keys and targets of `steps`, and `default` (item types only) among them; `derived-status` entries with `status` and `when` holding `exists` or `tasks-done`, never together with `lifecycle`; every status the type's own declaration names is one the type has, the error listing them. Tag with `// bondstone: REQ-CFG-017`
- [X] T063 [US5] Read the other traits in `internal/config/traits.go` (data-model.md `Traits.Lifecycle`, `Traits.DerivedStatus`, `Traits.Finished`, `Traits.Owned`, `Traits.Immutable`, `Traits.Supersedable`, `Traits.CodeTraceable`, `Traits.Indexed`): the fixed table of eight traits, an unknown one listing them; `finished` needs a lifecycle or a derived status; `owned` and `indexed` only `true`; `immutable` statuses and fields of the type, where the fields a type has are its own, `title`, `status` with a lifecycle and `owner` when owned; `supersedable.status` a status of the type; `code-traceable` with `needs-code` and `retired` that do not overlap and `severity` among `error`, `warn`, `info` and `ignore`. Tag with `// bondstone: REQ-CFG-018`; `supersedable.link` is checked in T068, once the pack's links are read
- [X] T064 [US5] Read templates in `internal/config/templates.go` (data-model.md `Pack.Templates`): `templates/<type>.md` for each document type, reported at the type's declaration when missing; any other file in `templates/` reported at that file without a line; a template whose first line, after a byte-order mark, is `---` reported at line 1; files taken from the file set through `internal/config/files.go`. Tag with `// bondstone: REQ-CFG-026`

**Checkpoint**: The scripts of REQ-CFG-012 to REQ-CFG-014, REQ-CFG-016, REQ-CFG-017 and REQ-CFG-026 pass, with those of REQ-CFG-015 and REQ-CFG-018 that need no link.

---

## Phase 8: User Story 6 - Read links and bridges, and see how packs connect (Priority: P6)

**Goal**: Links and bridges join packs into one model; names resolve across components; packs that nothing joins are a warning.

**Independent Test**: The scenarios of REQ-CFG-019, REQ-CFG-020, REQ-CFG-021 and REQ-CFG-027.

### Tests for User Story 6 ⚠️

- [X] T065 [P] [US6] Scripts for REQ-CFG-019: `testdata/scripts/req-cfg-019-no-inverse.txtar`, `req-cfg-019-min-above-max.txtar`, `req-cfg-019-type-the-component-cannot-name.txtar`, `req-cfg-019-role-no-type-has.txtar`
- [X] T066 [P] [US6] Scripts for REQ-CFG-020: `testdata/scripts/req-cfg-020-required-pack-not-used.txtar`, `req-cfg-020-required-pack-in-another-version.txtar`, `req-cfg-020-required-bridge-not-used.txtar`, `req-cfg-020-required-role-no-type-has.txtar`, `req-cfg-020-profile-gives-the-role.txtar`, `req-cfg-020-role-for-type-not-required.txtar`
- [X] T067 [P] [US6] Scripts for REQ-CFG-021 and REQ-CFG-027: `testdata/scripts/req-cfg-021-same-type-in-two-packs.txtar`, `req-cfg-021-ambiguous-short-name.txtar`, `req-cfg-021-qualified-name.txtar` (two copies: `a/note` and `c/note`), `req-cfg-027-two-packs-without-bridge.txtar`, `req-cfg-027-packs-joined-by-bridges.txtar`, `req-cfg-027-packs-joined-through-a-role.txtar`, `req-cfg-027-one-pack.txtar`

### Implementation for User Story 6

- [X] T068 [US6] Read links in `internal/config/links.go` (data-model.md `Link.Owner`, `Link.Name`, `Link.Description`, `Link.From`, `Link.To`, `Link.Inverse`, `Link.Min`, `Link.Max`; `Endpoint.Type`, `Endpoint.Role`): `description`, `from`, `to` and `inverse` required, `min` and `max` integers of 0 or more with `min` not above `max`, each end a type, `{role: <role>}` or a list of these; tag with `// bondstone: REQ-CFG-019`. Check `supersedable.link` here: a link of the same pack from the type to the type (tag `// bondstone: REQ-CFG-018`)
- [X] T069 [US6] Read bridges in `internal/config/bridges.go` (data-model.md `Bridge.Requires`, `Bridge.Roles`, `Bridge.Links`): `requires.packs` and `requires.bridges` through `internal/config/refs.go`, each in use by the profile and in a version its range accepts, reported at the `requires` entry; `roles` maps a role to types of the packs the bridge requires; tag with `// bondstone: REQ-CFG-020`
- [X] T070 [US6] Resolve in `internal/config/resolve.go`, after every component is loaded (research R12): the name index of types, links, rules and views and the resolution of `short` and `component/short`, reporting an ambiguous short name with its qualified names and a qualified name whose component is not in use or does not declare it, roles never qualified (data-model.md `Model.Index`, `NameRef.Text`, `NameRef.Place`; tag `// bondstone: REQ-CFG-021`); role holders from every bridge and the profile's `roles` added up (data-model.md `Model.RoleHolders`), every required role and every role in a link end held by some type (tag `// bondstone: REQ-CFG-020` and `// bondstone: REQ-CFG-019` at the two checks); link ends limited to the pack's own types or the types of the packs a bridge requires, the error listing what it may name (tag `// bondstone: REQ-CFG-019`); a name that is both a field and a link, or a link and an inverse, of the same type, reported at the link or the inverse, while two components may declare the same link (tag `// bondstone: REQ-CFG-015`); and a lookup that could land in an unreadable component or declaration counted as found and not reported (tag `// bondstone: REQ-CFG-004`)
- [X] T071 [US6] Compute groups in `internal/config/groups.go`, as data-model.md's Groups section says: union-find over the packs in use, joined by each bridge through the packs it requires, the packs of the types it gives roles to, and those of the types that hold a role it requires or names in a link; when there is more than one group, one `config.unconnected` warning at the profile's `packs`, naming each group as `[a, b]`, groups by smallest pack name and packs inside by name; none while a component in use is unreadable. Tag with `// bondstone: REQ-CFG-027`

**Checkpoint**: The scripts of REQ-CFG-015, REQ-CFG-018 to REQ-CFG-021 and REQ-CFG-027 pass, with those of REQ-CFG-004, REQ-OUT-001, REQ-OUT-002 and REQ-OUT-004 that need bridges.

---

## Phase 9: User Story 7 - Read the parts of every rule and view (Priority: P7)

**Goal**: Rules and views in the full format, read for their keys and shape, with every name in them resolved and no two views writing the same file.

**Independent Test**: The scenarios of REQ-CFG-022, REQ-CFG-023, REQ-CFG-029 and REQ-CFG-030.

### Tests for User Story 7 ⚠️

- [X] T072 [P] [US7] Scripts for REQ-CFG-022: `testdata/scripts/req-cfg-022-kind-and-severity.txtar`, `req-cfg-022-keys-of-another-kind.txtar`, `req-cfg-022-requirements-that-do-not-fit.txtar`, `req-cfg-022-selectors.txtar`, `req-cfg-022-hints-and-fixes.txtar`; and the scenario "The rules of this repository" as `TestRulesOfThisRepository` in `cmd/bondstone/repository_test.go`, which runs `profile check --format json` with `-C` at the root of this repository and expects no diagnostic in any file that declares a rule
- [X] T073 [P] [US7] Scripts for REQ-CFG-023: `testdata/scripts/req-cfg-023-layouts.txtar`, `req-cfg-023-keys-of-another-layout.txtar`, `req-cfg-023-file.txtar`

### Implementation for User Story 7

- [X] T074 [P] [US7] Read selectors and triggers in `internal/config/selectors.go` (data-model.md `Selector.Type`, `Selector.Role`, `Selector.Trait`, `Selector.Status`, `Selector.Finished`, `Selector.Tagged`, `Selector.Fields`, `Selector.All`, `Selector.Any`, `Selector.Not`, `Selector.Base`; `Trigger.Code`, `Trigger.Paths`, `Trigger.Nodes`, `Trigger.Changes`): only the keys REQ-CFG-022 lists, `base` only in a diff rule, `changes` among `added`, `modified` and `deleted`; names inside stay unresolved; tag with `// bondstone: REQ-CFG-022`
- [X] T075 [P] [US7] Read requirements in `internal/config/requirements.go` (data-model.md `Requirement.Asks`, `Requirement.Settings`, `Requirement.Any`): one requirement or a list, each a map with exactly one key from the table of its rule's kind and no settings but that key's, `any` a list of requirements; the errors say that it asks two things, which setting a key does not have, and which kind a key belongs to; tag the table and the check with `// bondstone: REQ-CFG-022`
- [X] T076 [US7] Read rules in `internal/config/rules.go` (data-model.md `Rule.Owner`, `Rule.Name`, `Rule.Kind`, `Rule.Severity`, `Rule.Lock`, `Rule.Known`, `Rule.Description`, `Rule.Select`, `Rule.Files`, `Rule.On`, `Rule.Require`, `Rule.Exempt`, `Rule.Hint`, `Rule.Fix`, `Rule.Place`), for packs, bridges and the profile: `description` required; `kind` among `node`, `exists` and `diff`, `severity` among `error`, `warn`, `info` and `ignore`, each error listing the values; only the keys of its kind, `require` required; `exempt` a trailer key; `hint` and `fix` with no placeholders but those REQ-CFG-022 lists; `fix` starting with `bondstone` and a command. Tag with `// bondstone: REQ-CFG-022`. Name the profile's rules `profile/<name>` (tag `// bondstone: REQ-CFG-006`)
- [X] T077 [US7] Read views in `internal/config/views.go` (data-model.md `View.Owner`, `View.Name`, `View.File`, `View.Layout`, `View.Title`, `View.Reverse`, `View.Select`, `View.Columns`, `View.Follow`, `View.Rows`, `View.MatrixColumns`, `View.Path`), for packs, bridges and the profile: `file` the path of a Markdown file, `layout` among `table`, `tree` and `matrix` with the layouts listed when wrong or missing, and only the keys of that layout, each required one present; names inside stay unresolved. Tag with `// bondstone: REQ-CFG-023`. Name the profile's views `profile/<name>` (tag `// bondstone: REQ-CFG-006`)

**Checkpoint**: The scripts of REQ-CFG-022 and REQ-CFG-023 pass; `TestRulesOfThisRepository` passes once US8 is done.

---

## Phase 10: User Story 8 - Read this repository's whole configuration (Priority: P8)

**Goal**: Patterns that every implementation reads alike, paths that stay inside the repository, and a command that says what it loaded, on this repository too.

**Independent Test**: The scenarios of REQ-CFG-024, REQ-CFG-025 and REQ-CFG-028.

### Tests for User Story 8 ⚠️

- [X] T078 [P] [US8] Scripts for REQ-CFG-024 and REQ-CFG-025: `testdata/scripts/req-cfg-024-valid-pattern.txtar`, `req-cfg-024-patterns-not-every-implementation-reads.txtar`, `req-cfg-025-paths-that-leave-the-repository.txtar`, `req-cfg-025-backslash.txtar`
- [X] T079 [P] [US8] Scripts for REQ-CFG-028: `testdata/scripts/req-cfg-028-one-pack.txtar` (`cmp` against the two expected lines), `req-cfg-028-counts-as-data.txtar`; and the scenario "This repository" as `TestThisRepository` in `cmd/bondstone/repository_test.go`, which runs `profile check` with `-C` at the root of this repository and expects no error, no warning and exit status 0
- [X] T080 [P] [US8] Unit table in `internal/pattern/pattern_test.go`: one or more patterns for each item of research R5, in its order, including an escaped `\(?=` that is no lookaround

### Implementation for User Story 8

- [X] T081 [P] [US8] Implement `pattern.Check` in `internal/pattern/pattern.go` as research R5 says: lookaround, backreference, Go's syntax error from `regexp/syntax.Parse(p, syntax.Perl)`, then the constructs that Go accepts and Rust refuses or reads differently; tag with `// bondstone: REQ-CFG-024`. Call it on a field's `pattern` in `internal/config/fields.go` and a rule's `text` in `internal/config/requirements.go`, reporting at the pattern's place
- [X] T082 [P] [US8] Check every path and glob in `internal/config/paths.go` (data-model.md `PathGlob.Text`, `PathGlob.Place`): relative, `/` between folders, no `..` part, no backslash, no drive letter, saying that the path leaves the repository or that folders are separated by `/`; tag with `// bondstone: REQ-CFG-025`. Call it for `managed`, `not-documents`, `code.include`, `code.exclude`, `code.comments[].files`, a type's `path`, a derived status's files, the paths, globs and files of rules, and a view's `file`
- [X] T083 [US8] Count what was loaded (data-model.md `Model.Counts`; document and item types together, the profile's rules and views included), and, when there is no error, write `Configuration is valid: …` before the summary in `internal/diag/report.go` and `loaded` in `internal/diag/json.go`, as contracts/cli-profile-check.md says; tag the counting in `internal/config/load.go` and both outputs with `// bondstone: REQ-CFG-028`
- [X] T084 [US8] Run `bondstone profile check` on this repository and fix what it reports. A problem in a pack or bridge is fixed in `library/` and in its copy under `.bondstone/` alike, so that the comparison in `.bondstone/profile.yaml` shows no difference; a fix that would weaken a rule or the configuration is not made, but asked of the user. Then `TestRulesOfThisRepository` and `TestThisRepository` pass

**Checkpoint**: `go test ./...` passes with every script, and `scripts/verify.sh bondstone-v01` passes.

---

## Phase 11: Polish & Cross-Cutting Concerns

**Purpose**: The repository, its profile and the Spec Kit companion catch up with what the engine can do from now on, before the last tasks. `pack test` comes with build `rules`, so `scripts/verify.sh` runs no fixture yet, and no fixture is changed or listed in this build.

- [X] T085 Move what the engine reads from now on from `.bondstone/profile.full.yaml` into `.bondstone/profile.yaml`: compare the two; this build reads the profile's `engine`, `target`, `packs`, `bridges`, `managed`, `not-documents`, `code`, `roles`, `rules` and `views`, and not `extends`, `adapters` or `severities`, which stay in the full profile only. Update the comments at the top of both files to say that `bondstone profile check` reads the active profile, and what is still to move
- [X] T086 [P] Correct this repository's documents where they say something the build has made untrue: `companion/spec-kit/extension/by-hand.md` (no longer "No `bondstone` command exists yet": `bondstone profile check` exists), `docs/format.md` where the engine reads the profile, packs or bridges differently from what it says, `AGENTS.md`, and `specs/001-load/quickstart.md` where the counts or messages differ from the output
- [X] T087 Let the commands in `companion/spec-kit` use the bondstone commands that exist now: in `companion/spec-kit/extension/by-hand.md`, add `bondstone profile check` to the steps (run it after any change under `.bondstone/` and before the by-hand check, following its hints until it reports nothing; the rest of the check stays by hand until `bondstone check`), and have the Check step of `companion/spec-kit/extension/commands/speckit.bondstone.design.md`, `speckit.bondstone.decide.md`, `speckit.bondstone.cli.md`, `speckit.bondstone.bug.md`, `speckit.bondstone.release.md` and `speckit.bondstone.finish.md` run `bondstone profile check` where the `bondstone` command is available
- [X] T088 Run `scripts/build-v1.sh reinstall`, and see that `.specify/extensions/bondstone/by-hand.md` and the installed commands now name `bondstone profile check`, so that finish uses it when this build ends
- [X] T089 Run the build, tests and spot checks of `specs/001-load/quickstart.md` by hand, and then `scripts/verify.sh bondstone-v01`; both pass, and the working tree is clean afterwards

---

## Phase 12: Documents (always last)

**Purpose**: The living docs say what was built. One task per node that the frontmatter of spec.md names; the bondstone finish command runs after the last task and is no task itself. The implementing tasks above have tagged the code of every requirement, so each task here activates a requirement whose tags are in place: check with `grep -rn "bondstone: REQ-…" --include=*.go .` that the requirement is tagged in code outside tests before activating it. Statuses move as `.specify/extensions/bondstone/by-hand.md` says: `planned` to `active` for a requirement, `draft` to `active` for a capability, `planned` to `experimental` for a command.

- [X] T090 Update CAP-configuration in `docs/capabilities/CAP-configuration.md` so that it says what was built: every requirement and scenario whose wording the implementation showed to be wrong or unclear, such as a message or a place, corrected in place
- [X] T091 Update CAP-output in `docs/capabilities/CAP-output.md` so that it says what was built, likewise
- [X] T092 Update the reference `docs/cli/CMD-profile-check.md` to match the code (synopsis, options, exit codes, the messages and counts of its examples as this repository gives them now, the machine output), check that its code is tagged `bondstone: CMD-profile-check`, and move CMD-profile-check from `planned` to `experimental`
- [X] T093 Activate REQ-CFG-001 in `docs/capabilities/CAP-configuration.md`, and CAP-configuration with it, from `draft` to `active`
- [X] T094 Activate REQ-CFG-002 in `docs/capabilities/CAP-configuration.md`
- [X] T095 Activate REQ-CFG-003 in `docs/capabilities/CAP-configuration.md`
- [X] T096 Activate REQ-CFG-004 in `docs/capabilities/CAP-configuration.md`
- [X] T097 Activate REQ-CFG-005 in `docs/capabilities/CAP-configuration.md`
- [X] T098 Activate REQ-CFG-006 in `docs/capabilities/CAP-configuration.md`
- [X] T099 Activate REQ-CFG-007 in `docs/capabilities/CAP-configuration.md`
- [X] T100 Activate REQ-CFG-008 in `docs/capabilities/CAP-configuration.md`
- [X] T101 Activate REQ-CFG-009 in `docs/capabilities/CAP-configuration.md`
- [X] T102 Activate REQ-CFG-010 in `docs/capabilities/CAP-configuration.md`
- [X] T103 Activate REQ-CFG-011 in `docs/capabilities/CAP-configuration.md`
- [X] T104 Activate REQ-CFG-012 in `docs/capabilities/CAP-configuration.md`
- [X] T105 Activate REQ-CFG-013 in `docs/capabilities/CAP-configuration.md`
- [X] T106 Activate REQ-CFG-014 in `docs/capabilities/CAP-configuration.md`
- [X] T107 Activate REQ-CFG-015 in `docs/capabilities/CAP-configuration.md`
- [X] T108 Activate REQ-CFG-016 in `docs/capabilities/CAP-configuration.md`
- [X] T109 Activate REQ-CFG-017 in `docs/capabilities/CAP-configuration.md`
- [X] T110 Activate REQ-CFG-018 in `docs/capabilities/CAP-configuration.md`
- [X] T111 Activate REQ-CFG-019 in `docs/capabilities/CAP-configuration.md`
- [X] T112 Activate REQ-CFG-020 in `docs/capabilities/CAP-configuration.md`
- [X] T113 Activate REQ-CFG-021 in `docs/capabilities/CAP-configuration.md`
- [X] T114 Activate REQ-CFG-022 in `docs/capabilities/CAP-configuration.md`
- [X] T115 Activate REQ-CFG-023 in `docs/capabilities/CAP-configuration.md`
- [X] T116 Activate REQ-CFG-024 in `docs/capabilities/CAP-configuration.md`
- [X] T117 Activate REQ-CFG-025 in `docs/capabilities/CAP-configuration.md`
- [X] T118 Activate REQ-CFG-026 in `docs/capabilities/CAP-configuration.md`
- [X] T119 Activate REQ-CFG-027 in `docs/capabilities/CAP-configuration.md`
- [X] T120 Activate REQ-CFG-028 in `docs/capabilities/CAP-configuration.md`
- [X] T121 Activate REQ-OUT-001 in `docs/capabilities/CAP-output.md`, and CAP-output with it, from `draft` to `active`
- [X] T122 Activate REQ-OUT-002 in `docs/capabilities/CAP-output.md`
- [X] T123 Activate REQ-OUT-003 in `docs/capabilities/CAP-output.md`
- [X] T124 Activate REQ-OUT-004 in `docs/capabilities/CAP-output.md`
- [X] T125 Activate REQ-OUT-005 in `docs/capabilities/CAP-output.md`


### Added by the audit before verification

- [X] T126 Match the patterns of `.gitignore` files case included, whatever git's `core.ignorecase` says: `git -c core.ignorecase=false ls-files` in `internal/repo/repo.go`; scenario "Ignore patterns match case exactly" added to REQ-CFG-003, with `testdata/scripts/req-cfg-003-ignore-patterns-match-case-exactly.txtar`
- [X] T127 Design REQ-CFG-029 and REQ-CFG-030 in `docs/capabilities/CAP-configuration.md` as planned, and add them to `delivers` and User Story 7 in spec.md
- [X] T128 [US7] Scripts for REQ-CFG-029 and REQ-CFG-030: `testdata/scripts/req-cfg-029-names-in-selectors.txtar`, `req-cfg-029-names-in-requirements.txtar`, `req-cfg-029-what-every-node-has-and-what-is-not-checked.txtar`, `req-cfg-029-a-status-that-only-another-type-has.txtar`, `req-cfg-029-a-link-that-the-component-may-not-name.txtar`, `req-cfg-029-names-in-views.txtar`, `req-cfg-030-two-views-one-file.txtar`, `req-cfg-030-files-that-differ-only-in-case.txtar`; give the older scripts of REQ-CFG-022, REQ-CFG-023 and REQ-CFG-028 the types, fields and links that their rules and views name
- [X] T129 [US7] Record each name of a rule or a view where it is read, and resolve them all once every component is loaded, in `internal/config/refnames.go`; tag with `// bondstone: REQ-CFG-029`. Report views that write the same file, case ignored; tag with `// bondstone: REQ-CFG-030`
- [X] T130 Activate REQ-CFG-029 and REQ-CFG-030 in `docs/capabilities/CAP-configuration.md`
- [X] T131 Accept the decisions under `decided-by`: ADR-001, ADR-010 to ADR-026; remove ADR-028 and ADR-029, which no part of this build rests on, from `decided-by`
- [X] T132 Correct the counts of the third example of `docs/cli/CMD-profile-check.md`, and say in AGENTS.md which scenarios are Go tests

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: No dependencies. T001 first; T002–T005 in parallel after it.
- **Foundational (Phase 2)**: Depends on Setup. Blocks all user stories.
- **User Stories (Phases 3–10)**: In priority order, P1 to P8. Each story's code builds on the readers of the stories before it: US2 renders US1's report, US3 hardens US1's reading, US4 loads components through US3's `files.go`, US5 reads what US4 loads, US6 resolves across US4 and US5, US7 reads rules and views that name US5's and US6's declarations, US8 adds checks to all of them and runs on this repository.
- **Polish (Phase 11)**: Depends on all user stories. T085–T087 before T088; T089 last.
- **Documents (Phase 12)**: Depends on Polish. T090–T092 first, then T093–T125 in any order, except that T093 and T121 also activate the capabilities.

### Scenario scripts across stories

Each story writes the scripts of the requirements it delivers first, and they fail. Most scenarios set up packs, types, links or bridges, so a script can only pass once the readers it needs exist. Each checkpoint names what passes then; by the end of US8 every script passes.

### Within Each User Story

- Scripts and unit tables first; they fail before the implementation
- Packages that read before the checks that resolve across them
- Tags go in with the code that does what the requirement says, in the same task

### Parallel Opportunities

- T002–T005 in Setup; T006 and T007 in Foundational
- Every script task of a story ([P]): different files
- Within US1: T021, T022 and T025; within US4: T044 and T045; within US5: T058–T060; within US7: T074 and T075; within US8: T081 and T082
- T086 alongside T085

---

## Parallel Example: User Story 1

```bash
# The scripts and unit tables of User Story 1 together:
Task: "Scripts for REQ-CFG-001 in testdata/scripts/req-cfg-001-*.txtar"
Task: "Scripts for REQ-CFG-005 in testdata/scripts/req-cfg-005-*.txtar"
Task: "Scripts for REQ-OUT-001 in testdata/scripts/req-out-001-*.txtar"
Task: "Go test for the built-in checks in internal/diag/checks_test.go"

# Packages with no dependency on each other:
Task: "text.Source in internal/text/source.go"
Task: "Version and Range in internal/semver/"
Task: "Built-in checks registry in internal/diag/checks.go"
```

---

## Implementation Strategy

### MVP First (User Story 1 Only)

1. Complete Phase 1: Setup, so that CI runs `scripts/verify.sh` on every push from the start
2. Complete Phase 2: Foundational
3. Complete Phase 3: User Story 1
4. **STOP and VALIDATE**: the profile-only scripts pass on all four CI jobs; `bondstone profile check` finds, reads and reports a profile without packs

### Incremental Delivery

1. US1 + US2: a profile checked, in text and JSON
2. US3: the same result for every line ending, encoding and git view
3. US4 + US5: packs loaded with their types and templates
4. US6 + US7: bridges, links, names, rules and views; every pack scenario passes
5. US8: patterns, paths and counts; this repository's own configuration passes, and `scripts/verify.sh` with it
6. Polish, then Documents; then `/speckit-bondstone-finish`

---

## Notes

- [P] tasks = different files, no dependencies on incomplete tasks
- A script writes its whole repository in the `.txtar`, runs `git init` and `git add`, and checks standard output, standard error and the exit status; scripts that compare outputs across copies use `cmp`
- Scripts never write the engine's version; they use `$ENGINE`
- No Go file carries tag text but the code that implements a requirement or the command; tests and wiring never do
- Commit after each task or logical group; `scripts/verify.sh bondstone-v01` passes before the merge
