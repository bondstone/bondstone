---

description: "Task list for the feature Sources"
---

# Tasks: Sources

**Input**: Design documents from `specs/014-sources/`

**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/git.md, contracts/messages.md, quickstart.md

**Tests**: Requested. Every scenario of every requirement under `delivers` has one test, the active requirements this build changes included. Most tests are testscript scripts named `testdata/scripts/req-<cap>-<nnn>-<scenario>.txtar`: each writes a whole repository, runs `git init` and runs the real binary. Its first two lines are `# bondstone: <requirement>` and `# Scenario: <name>`, exactly as the capability writes them. The file name of a new script is the scenario's name in lowercase, with words joined by `-` and other punctuation dropped (`The profile's sources come before a preset's` gives `the-profiles-sources-come-before-a-presets`, `CRLF, a byte-order mark and git's conversions count for nothing` gives `crlf-a-byte-order-mark-and-gits-conversions-count-for-nothing`). A scenario that runs a command "and then" another, or "in each" of two copies, is one script. A scenario that names "the repository of" another scenario writes that repository again in its own archive, so that every script runs alone.

**Git sources in scripts**: No script reaches the network. A git source is a repository that the script writes from a folder of its archive, such as `team.git/` beside `repo/`, with `git init`, `git symbolic-ref HEAD refs/heads/main` before its first commit, commits and `git tag`, and names as `$WORKURL/team.git`, where `$WORKURL` is the `file://` URL of `$WORK` that the harness sets (T013); files of the profile and of `want.json` that name it are written with `expand`. Commit ids come from the harness's `rev` (`NAME` and `NAME_SHORT`, the first 12 digits). "No library installed" means no `library` command, and `engine` alone; "the library of this repository installed" runs `engine` and `library`. "Pins that `bondstone update` wrote" runs `exec bondstone update` before the first commit. A clone is made with `git clone -q`, a worktree with `git worktree add`; a source "moved away" is renamed with `mv`. Where a scenario says a file "is not written" or "keeps its bytes", the script saves a copy before and compares with `cmp` after; where it says no output holds a text, it asserts `! stdout` and `! stderr` on it. CRLF and a byte-order mark are made with the harness's `crlf` and `bom`, in the repository before it commits, or in the source's folder before the source commits. Where a scenario gives JSON keys, the script asserts them with `stdout` on the exact text that the JSON writer gives (`"fetched": false`), or compares with a `want.json` of its archive where it gives a whole object. Under `[windows]`, the scripts of *A source in the profile* of REQ-CMP-014 and *Fetched outside the working tree* of REQ-CMP-015 also run with `-C` and `\` between folders, and `$WORKURL` is `file:///C:/…`, as Done When asks.

**Acceptance**: Scenario 9 of section 17 of `docs/design.md`, *Offline*, runs on small repositories of its own, as section 17 gives every scenario after the sixth, in three parts that compare `check --format json` with a `want.json` of their archive (T071): `testdata/scripts/acceptance-9-without-network.txtar`, `acceptance-9-a-source-that-differs.txtar` and `acceptance-9-a-library-that-differs.txtar`, whose first lines are `# Acceptance: 9. Offline` and whose second lines are `# Every command but an update, with the git source out of reach: without-network`, `# Content of a git source that differs from its pin: a-source-that-differs` and `# Content of the installed library that differs from its pin: a-library-that-differs`.

**The active requirements this build changes** are REQ-CMP-002, REQ-CMP-005 to REQ-CMP-013, REQ-CFG-006, REQ-CFG-009, REQ-CFG-031 and REQ-FXT-002, and, by the user's decision of 2026-12-14, REQ-ADO-013 (T038). The design commit d617875 added the scenarios that have no script yet, 46 in all: five of REQ-CMP-002, two of REQ-CMP-005, three of REQ-CMP-006, two of REQ-CMP-007, six of REQ-CMP-008, one of REQ-CMP-009, two of REQ-CMP-010, one of REQ-CMP-012, two of REQ-CMP-013, every scenario of REQ-CMP-014 to REQ-CMP-017 (21), and *A git source in a fixture* of REQ-FXT-002. It changed three scenarios, whose scripts are rewritten after their new text: *Pins that nothing uses* of REQ-CMP-006 (a git source that the profile does not list), *A name that nothing has* of REQ-CMP-009 (`no component from outside the repository`) and *A key this engine does not read* of REQ-CFG-006 (`plugins`, since `sources` is read now; its script is `req-cfg-006-key-this-engine-does-not-read.txtar`). REQ-CMP-011, REQ-CFG-009 and REQ-CFG-031 changed only in their text: their scenarios are unchanged and their scripts must still pass; *A problem in a component of a git source* of REQ-CMP-016 holds REQ-CMP-011 for a component of a source, *No copy fits in a git source* of REQ-CMP-002 REQ-CFG-009's places, and *A source in a preset* of REQ-CMP-014 REQ-CFG-031's `sources`. *This repository and its example* of REQ-CMP-010 stays held by `TestPinsOfThisRepository`. A script of an earlier build whose output changes only because the JSON of `packs` or `update` now has the keys of CMD-packs and CMD-update changes its expected output, never its scenario (T034, T066).

**Code tags**: A task that implements a requirement puts `// bondstone: <id>` on the line above the function or block that does what the requirement says, and only there: the URL without user info (REQ-CMP-017); when two entries are the same source (REQ-CMP-014); how a source is named in output and pins (REQ-CMP-008); how a file of a source is named (REQ-CMP-016); the folder of fetched sources and its bare repository per URL (REQ-CMP-015); reading a source at a commit from git objects, below its path (REQ-CMP-016); the order in which the loader collects sources and searches them (REQ-CMP-002); checking a URL, a ref and a path, and reading the entries of `sources` (REQ-CMP-014); reading `sources` in `.bondstone/pins.yaml` (REQ-CMP-005); fetching a source at its ref, and how a ref is resolved (REQ-CMP-015); planning and writing the pins of sources (REQ-CMP-008); a path the commit lacks, a submodule and a symbolic link in a source's component (REQ-CMP-016); verifying the pins of sources and components from outside (REQ-CMP-006, REQ-CMP-007); fetching a pinned commit and the `fetched` lines (REQ-CMP-010); the sources that a name concerns (REQ-CMP-009); git's environment without a prompt, and removing user info from git's text (REQ-CMP-017); the lines of sources in `packs` (REQ-CMP-013); the policy of fixtures (REQ-FXT-002). Each is a function of its own with its own tag, so that a later build that wires in more (another kind of source, `init`) adds functions and calls without touching an earlier requirement. The tags that already exist stay where they are, also when the tagged function now does more: `REQ-CMP-002` on `firstFitting`, `settle` and `finishComponent`, `REQ-CMP-005` on `readPins`, `REQ-CMP-006` and `REQ-CMP-007` in `VerifyPins`, `REQ-CMP-008`, `REQ-CMP-009` and `REQ-CMP-012` in `internal/pins/`, `REQ-CMP-008`, `REQ-CMP-010` and `REQ-CMP-011` in `internal/cli/update.go`, `REQ-CMP-008` and `CMD-packs` in `internal/diag/report.go`, `REQ-CMP-013` on `Catalogue` and `PinState`, `REQ-CMP-003` and `REQ-CMP-004` in `internal/library/`, `REQ-CFG-006` in `internal/config/profile.go`, `REQ-CFG-009` and `REQ-CFG-031` in `internal/config/component.go` and `copies.go`, `REQ-FXT-002` and `REQ-FXT-003` in `internal/fixtures/`, `REQ-ADO-013` in `internal/known/adopts.go`, `CMD-update`, `CMD-packs` and `CMD-pack-test` on their functions. Code that only wires parts together gets no tag:

- the data types and fields of data-model.md: `sources.Source`, `sources.Store`, `config.SourceEntry`, `config.GitSource`, `config.Policy`, `Model.Sources`, `Model.SourcePins`, `FromGit`, `Component.Git`, `pins.SourcePin`, `pins.SourceChange`, `Change.MovedFrom`, the fields of `diag.UpdatePart`, `diag.PacksPart`, `diag.SourceLine` and `diag.ComponentLine`, the new `Problem` constants;
- `repo.AtTree`, `sources.IsCommit`, `(Store).Has` and the command of `internal/sources/git.go`, which only run git or compare text; `library.FromFiles` and the reader of `Library.Read`; `LoadWith`, `Load` calling it, `Offline`, the policy of `update` and `libraryOf`; `loadRepoWith` and `checkRepoWith`; `FromOutside`; converting a source, a pin or a line into a part;
- the harness's `$WORKURL` and `gitserve`, the tests and their fixtures.

**This repository's own change**: No task edits a line inside a region tagged for a capability that spec.md does not list under `modifies` (CAP-output, CAP-documents, CAP-code, CAP-views, CAP-history, CAP-rules, CAP-exemptions, CAP-editing, CAP-agents, CAP-adapters, CAP-report) or for a command it does not list under `delivers-commands`, but the two that the user decided on 2026-12-14 (plan.md, *Decided by the user*):

- **CAP-adoption**: `inUse` and `pinnedAlike` in `internal/known/adopts.go`, tagged REQ-ADO-013, change once a scenario of REQ-ADO-013 with a git source is designed and CAP-adoption joins `modifies` and REQ-ADO-013 `delivers` (T038, T042).
- **CAP-output**: the blocks of `packs` and `update` inside `WriteJSON` in `internal/diag/json.go` (region `REQ-OUT-002`) and the entries of the map `hints` in `internal/diag/checks.go` (region `REQ-OUT-005`) change; the commit that first edits either, or the last commit of the build, carries the trailer the user agreed to, `Spec-Impact: [CAP-output] the JSON of packs and update gains the keys that CMD-packs and CMD-update give, and the new problems of git sources get their hints`. The JSON types `jsonPacks`, `jsonComponent`, `jsonUpdate` and `jsonChange` and the `Problem` constants lie outside those regions. Nothing else in `internal/diag/json.go` and `checks.go` changes, and `Checks` gets no new check.

New code goes into new files (`internal/sources/`, `internal/repo/tree.go`, `internal/config/sources.go`), and the functions of other regions are called, not changed. In particular: nothing in `internal/repo/commit.go`, `base.go`, `repo.go`, `content.go`, `commits.go`, `ignored.go` or `user.go`; nothing in `internal/history/`, `internal/rules/`, `internal/views/`, `internal/documents/`, `internal/code/`, `internal/gate/`, `internal/tally/`, `internal/athand/` or `internal/editing/`; in `internal/known/` only the two functions above; `config.Load`, `config.ReadPins` and `checkRepo` keep their signatures, so that `known.baseModel`, `samePins`, `testrepo` and every caller inside a tagged region stay as they are; in `internal/cli/check.go` nothing in the regions tagged `REQ-HIS-004`, `REQ-OUT-004`, `REQ-ADO-002`, `CMD-check` or `REQ-DOC-001`; in `internal/diag/report.go` only the regions tagged `CMD-packs` and `REQ-CMP-008` and new functions beside them. Should a task need any other such edit, it stops and brings it to the user; only with the user's agreement does it update that document in this change and add it to `modifies` or `delivers-commands` of spec.md, never a severity, a waiver, a known violation or a trailer the user has not agreed to.

**Organization**: One phase per user story of spec.md, then Polish and Documents. What every story needs to read a source at all is foundational: naming a source, the folder of fetched sources, reading a commit of a bare repository, a library from files, and the loader's policy, collection and search order (REQ-CMP-002's code), so that `update` in US1 can pin what a source holds. A script of an earlier story whose scenario needs a later one passes once that story is done, and each checkpoint says what passes then: *Offline after the update* of REQ-CMP-015 waits for US3 (components of a source verified) and US4 (`update --restore` with sources); *Another ref in the profile* and *A source that is not pinned* are US3's own.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies on incomplete tasks)
- **[Story]**: The user story the task belongs to (US1 to US7)

## Path Conventions

A single Go module at the root of the repository, laid out as plan.md shows: `cmd/bondstone/`, `internal/<package>/`, `testdata/scripts/`, `library/`, whose manifests and templates this build does not change, `example/`, `skill/` and `companion/spec-kit/`.

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: The data types of data-model.md, unused yet. Nothing gets a tag, and no behaviour changes: `go test ./...` passes as before.

- [X] T001 [P] Add the package `internal/sources`, unused yet, with `Source` (`Git`, `URL`, `Ref`, `Path`) and `Store` (`Dir`, `Found`), and the functions and methods of data-model.md *sources* with their signatures, each returning zero values: `ID`, `Name`, `Prefix`, `CheckURL`, `CheckRef`, `CheckPath`, `IsCommit`, `OpenStore`, `Has`, `Fetch`, `FetchPinned`, `Open`, `Redact` (data-model.md `Source`, `Store`). `go build ./...` passes
- [X] T002 [P] Add the fields of data-model.md *pins* in `internal/pins/pins.go`, unused yet: `Pin.Git`, `Pin.Ref`, `Pin.Path` and `Pin.Place()` (data-model.md `Pin.Source`); `SourcePin` with `Git`, `Ref`, `Path`, `Commit` and `Place` (data-model.md `SourcePin`); `Change.MovedFrom`, `Change.Source`, `Change.Git`, `Change.Ref`, `Change.Path` (data-model.md `Change.MovedFrom`); `SourceChange` (data-model.md `SourceChange`). `pins.Source` stays until T030. `go test ./internal/pins/...` passes
- [X] T003 [P] Add the types of data-model.md *config*, unused yet: in the new file `internal/config/sources.go`, `SourceEntry` (a `sources.Source` and the places of the entry and of its `git`, `ref` and `path`), `GitSource` (`Source`, `Entries`, `Pin`, `Commit`, `State`, `Lib`), `SourceState` with `read`, `not pinned`, `not fetched` and `no path`, and `Policy` with its signature (data-model.md `Profile.Sources`, `Model.Sources`, `Policy`); `Profile.Sources` and `Component.Sources` in `internal/config/profile.go` and `component.go`, `Model.Sources` and `Model.SourcePins` in `internal/config/load.go`, `FromGit = "git"` beside `FromLibrary` and `Component.Git *GitSource` in `internal/config/component.go` (data-model.md `FromGit`). Edit no line of a tagged region but to add a field to a struct. `go build ./...` passes
- [X] T004 [P] Add the fields of data-model.md *diag* in `internal/diag/diag.go`, unused yet: `UpdatePart.SourceChanges`, `UpdatePart.Sources` (`PinCounts`), `UpdatePart.Fetched`, `UpdatePart.ShowSources`; `SourceLine` (`Git`, `Ref`, `Path`, `Commit`, `Fetched`) and `PacksPart.Sources`; `ComponentLine.Git`, `ComponentLine.Ref`, `ComponentLine.Path` (data-model.md `UpdatePart.SourceChanges`, `PacksPart.Sources`, `ComponentLine.Git`). Neither writer prints them yet. `go test ./internal/diag/...` passes
- [X] T005 [P] Add to `internal/library/library.go` the unexported field `reader`, a function that gives the bytes of a listed file, and `ErrSubmodule`, unused yet (data-model.md `Library.reader`, `ErrSubmodule`). The tag `REQ-CMP-003` stays where it is. `go test ./internal/library/...` passes

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: A source has a name and an identity; a commit of a bare repository in the folder of fetched sources is read from git objects as a library; the loader takes a policy, collects the sources of the profile and its presets in order, and searches them between the repository and the library. No profile can list a source yet, since `sources` is still an unknown key, so nothing that a user sees changes.

**⚠️ CRITICAL**: No user story work can begin until this phase is complete

- [X] T006 [P] Write unit tests in `internal/sources/source_test.go` (research R1, data-model.md `(Source).ID()`, `(Source).Name()`, `(Source).Prefix()`): the URL without user info of `https://sam:s3cret@example.com/team.git`, `https://sam@example.com/team.git`, `ssh://sam@host/x.git`, `sam@host:team.git` and `file:///tmp/team.git`; two sources whose URLs differ only by user info have one ID, and one that differs by ref or path another; `Name()` is `https://example.com/team.git@v1` and `https://example.com/team.git@v1:bondstone`; `Prefix()` is `<https://example.com/team.git@v1>/` and `<https://example.com/team.git@v1>/bondstone/`; `IsCommit` takes 40 and 64 lowercase hexadecimal digits and nothing else
- [X] T007 [P] Write unit tests in `internal/repo/tree_test.go` for `AtTree` (research R2, R4, data-model.md `AtTree`), on a bare repository made with `internal/testrepo` and `git init --bare`: the files of a commit below a folder, keyed by their path in the repository with `/`; a file committed with CRLF and a byte-order mark read as committed; with `* text eol=crlf` in `.gitattributes` and `core.autocrlf=true`, a file committed with LF read with LF; a symbolic link listed as one; a submodule listed as an entry that cannot be read; a folder the commit lacks gives no file; with `GIT_DIR` and `GIT_INDEX_FILE` set in the environment to another repository, the bare repository is read
- [X] T008 [P] Write unit tests in `internal/library/files_test.go` for `FromFiles` (research R2, data-model.md `FromFiles`): a library made from a listing and a reader finds a pack's manifest and templates, reads them through the reader and never from the disk, gives the same fingerprint as the same files read from a folder, and returns `ErrSubmodule` for an entry that is a submodule
- [X] T009 Write `internal/sources/source.go` (research R1, data-model.md `Source`, `(Source).ID()`, `(Source).Name()`, `(Source).Prefix()`): the URL without user info, in a function of its own tagged `// bondstone: REQ-CMP-017`; `ID()`, URL, NUL, ref, NUL, path, tagged `// bondstone: REQ-CMP-014`; `Name()` tagged `// bondstone: REQ-CMP-008`; `Prefix()` tagged `// bondstone: REQ-CMP-016`; `IsCommit` untagged (depends on T006)
- [X] T010 [P] Write `AtTree(gitDir, commit, under string)` in the new file `internal/repo/tree.go`, the twin of `AtCommit` for a bare repository (research R4, contracts/git.md *Commands*, data-model.md `AtTree`): `git --no-replace-objects --git-dir=<bare> ls-tree -r -z --full-tree <commit> [-- <path>]` and one `cat-file --batch`, with git's local environment variables of contracts/git.md *Environment* removed and `LC_ALL=C`; blobs as stored; symbolic links and submodules marked as such. Untagged: it only runs git. Edit nothing in `internal/repo/commit.go` (depends on T007)
- [X] T011 [P] Write `FromFiles(prefix, files, read)` in `internal/library/library.go`, and let `Read` use the reader when it is set and the disk only without one (research R2, data-model.md `FromFiles`, `Library.reader`): its `Dir` is the prefix, never a path of the machine; a symbolic link and a submodule as an installed library reports them. Wiring, no tag; `REQ-CMP-003` and `REQ-CMP-004` stay where they are (depends on T005, T008)
- [X] T012 Write the command of git for a source in `internal/sources/git.go` (research R4, contracts/git.md *Environment of every command on a bare repository*): `git --no-replace-objects --git-dir=<bare> …`, standard input empty, git's local environment variables removed, `LC_ALL=C`; the rows of prompts and askpass come in US5 (T061). Wiring, no tag
- [X] T013 In `cmd/bondstone/script_test.go`, set the script variable `WORKURL` to the `file://` URL of `$WORK`, with `/` between folders, `file:///C:/…` on Windows, and say so in the comment of the harness's commands. Test code, no tag
- [X] T014 Write the store in `internal/sources/store.go` with unit tests in `internal/sources/store_test.go` (research R4, contracts/git.md *The store*, data-model.md `Store`, `(Store).Has`): `OpenStore(root)` runs `git --no-replace-objects -C <root> rev-parse --git-common-dir` once and makes it absolute against the root, `Found` false when git names none; the bare repository of a URL is `<common dir>/bondstone/sources/<first 24 hex digits of SHA-256 of the URL without user info>`, in a function of its own tagged `// bondstone: REQ-CMP-015`; `Has(url, commit)` is `rev-parse --verify --quiet <commit>^{commit}` on it, false when it does not exist. The tests: the folder of a URL with and without user info is the same; `Has` is false without the bare repository; from a worktree, the common dir is the main working tree's git folder (depends on T009, T012)
- [X] T015 Write `Open(src, commit)` in `internal/sources/open.go`, tagged `// bondstone: REQ-CMP-016`, with unit tests in `internal/sources/open_test.go` (research R2, data-model.md `(Store).Open`): `AtTree` below the source's `path`; only the manifests and the files below `templates/` of the folders `packs/`, `bridges/`, `adapters/` and `presets/`, matched by name exactly, case included; keyed by `Prefix()` and the path in the source's repository; `FromFiles` over them; `hasPath` false when the source has a path and the listing is empty. The tests: a pack below `bondstone/` read through a prefix `<file://…@main>/bondstone/`; a README beside it not listed; `Packs/` not taken for `packs/`; the same fingerprint as the same files from a folder (depends on T010, T011, T014)
- [X] T016 Write the loader's policy and its sources in `internal/config/sources.go`, `load.go`, `copies.go` and `files.go` (research R3, data-model.md `Policy`, `LoadWith`, `Model.Sources`, `GitSource`): `LoadWith(r, lib, source, policy)`, and `Load` calling it with `Offline`, its signature unchanged; `Offline(store)`, the commit of the source's pin, `not pinned` without one, `not fetched` when `Has` is false, untagged; in each round of `settle`, the valid sources of the profile, then those of each preset in the order in which the presets are applied, a source already listed keeping its place, a new one emptying the cache of copies, the rounds ending when neither the picks nor the list change, in a function of its own tagged `// bondstone: REQ-CMP-002`; each source opened with `sources.Open` at the policy's commit, `no path` when `hasPath` is false; `copiesOf` looking in the repository, the source of a component under test, each readable source in order, then the library, in a function of its own tagged `// bondstone: REQ-CMP-002` (the tag `REQ-FXT-003` inside `copiesOf` stays); `libraryOf` in `files.go` taking the library whose prefix is the longest that a path starts with, untagged. Write unit tests in `internal/config/sources_test.go` for `libraryOf`: two sources of one URL and ref, one with `path: a`, one with `path: a/b`, each file goes to the longer prefix that fits (depends on T003, T015)
- [X] T017 In `internal/cli/check.go`, add `loadRepoWith(r, lib, source, policy)` and `checkRepoWith(r, lib, source, policy, date, base)`, and let `loadRepo` and `checkRepo` call them with `nil` for `Offline`, their signatures unchanged, so that no caller changes (research R3). Wiring, no tag. Change no line inside the regions tagged `REQ-HIS-004`, `REQ-OUT-004`, `REQ-ADO-002`, `CMD-check` or `REQ-DOC-001` (depends on T016)
- [X] T018 Run `go test ./...`: everything passes as before, the unit tests of T006–T016 included (depends on T009–T017)

**Checkpoint**: A source at a commit in the folder of fetched sources reads as a library, and the loader would search it; no profile can list one yet.

---

## Phase 3: User Story 1 - Name git sources and fetch and pin them with update (Priority: P1) 🎯 MVP

**Goal**: The profile and a preset may list `sources`, checked for what a source must be; `bondstone update` fetches each into a bare repository of the common git folder and writes and moves the pins of sources and of their components in `.bondstone/pins.yaml`, which keeps its line endings and is read back whatever they are. A failed fetch or a ref that names nothing stops the update and changes no pin.

**Independent Test**: The scripts of REQ-CMP-014, REQ-CMP-015, the new scripts of REQ-CMP-005, REQ-CMP-008 and REQ-CMP-012, and the rewritten script of REQ-CFG-006 pass, but *Offline after the update*, which waits for US3 and US4; the unit tests of `sources`, `pins` and reading `sources` pass.

### Tests for User Story 1

> Write these tests first, and see them fail before the implementation.

- [X] T019 [P] [US1] Write unit tests in `internal/sources/check_test.go` for `CheckURL`, `CheckRef` and `CheckPath` (research R1, data-model.md `CheckURL`, `CheckRef`): `https`, `http`, `ssh`, `git` and `file` URLs and `sam@host:team.git` taken; `C:team` (a host of one character), `../team`, `/srv/team`, `ext::sh -c touch% x`, `fd::1` and `-u` refused, each with why; a URL with user info gives the URL without it; full commit ids of 40 and 64 digits, `v1`, `main`, `refs/heads/x` and `release/1.0` taken; `--upload-pack=x`, `a..b`, `x.lock`, `@{`, `a b`, `x~1`, `x^`, `x:y`, `x?`, `x*`, `x[`, `x\y`, `x/`, `x.`, `/x` and an empty ref refused, as `git check-ref-format` does; a path `bondstone/x` taken, `../x`, `./x`, `/x`, `a\b`, `a//b`, `-x` and `""` refused. None runs git
- [X] T020 [P] [US1] Write unit tests in `internal/sources/fetch_test.go` for the choice of a ref from the list of `ls-remote` (research R5, contracts/git.md *Resolving a name*): with `refs/tags/v1` and `refs/heads/v1` listed, `v1` is the tag; `refs/heads/v1` itself the branch; `main` with only `refs/heads/main`; `origin` with `refs/remotes/origin/HEAD`; `HEAD` with `HEAD`; `v9` with neither, nothing
- [X] T021 [P] [US1] Write unit tests in `internal/pins/pins_test.go` for `Encode`, `Plan` and `PlanSources` (research R7, data-model.md `Encode`, `Plan`, `PlanSources`): the header, `pins:` with the keys in the order of REQ-CMP-008, `git`, `ref` and `path` only with `source: git` and `path` only when the source has one, then `sources:` sorted by `git`, `ref` and `path`, byte by byte; no `pins:` without a pin of a component; nil when nothing is pinned; over old bytes with CRLF and a byte-order mark both kept (REQ-CMP-012); `Plan` moves a pin whose place changed and sets `MovedFrom` to `library` or the source's name; `PlanSources` gives `pinned`, `moved` with the previous commit, `unpinned` and `unchanged`, in the order of the file
- [X] T022 [P] [US1] Write unit tests in `internal/config/sources_test.go` for reading `sources` and in `internal/config/pins_test.go` for reading the pins of sources (research R3, R7, contracts/messages.md *Configuration errors*, data-model.md `Profile.Sources`, `SourcePin`): a profile's and a preset's entries with the places of each entry and of its `git`, `ref` and `path`; a preset manifest with CRLF and a byte-order mark gives the same entries at the same places; an unknown key, a missing `git` or `ref`, a value that starts with `-`, a second entry of one source in one list (also when only the user info differs) each a `config.invalid` at its place, the message of contracts/messages.md, no message holding the user info; in `.bondstone/pins.yaml`, a commit that is no full id, a URL with user info (whose message does not repeat it), a key `path` with `source: library`, a second entry of one source and a pin whose source no entry of `sources` pins each a `config.invalid` at its place
- [X] T023 [P] [US1] Write the five scripts of REQ-CMP-014:
  - `testdata/scripts/req-cmp-014-a-source-in-the-profile.txtar` for *A source in the profile*: `team.git` whose tag `v1` holds the preset `team` 1.0.0 in `bondstone/presets/team/`, the profile with `path: bondstone` and `extends: [team@^1.0]`, no library, `update`; `profile check` reports nothing, exit status 0; under `[windows]`, the same with `-C` and `\` between folders
  - `req-cmp-014-a-source-in-a-preset.txtar` for *A source in a preset*: the same `team.git`, the preset `local` in `.bondstone/presets/local/` listing the source and extending `team@^1.0`, the profile extending `local@^1.0` with no `sources`; `update`, then `profile check` reports nothing, exit status 0
  - `req-cmp-014-what-a-source-must-be.txtar` for *What a source must be*: the six entries of the scenario; `profile check` reports six `config.invalid` errors at those places, exit status 2; with `GIT_TRACE` set to a file of `$WORK`, the file holds no `ls-remote` and no `fetch`
  - `req-cmp-014-the-same-source-twice.txtar` for *The same source twice*: `config.invalid` at the second entry naming `https://example.com/team.git@v1`; `! stdout sam` and `! stderr sam`; exit status 2
  - `req-cmp-014-crlf-and-a-byte-order-mark.txtar` for *CRLF and a byte-order mark*: two copies, the profile of one converted with `crlf` and `bom`, the unknown key `refs` at line 8, column 7; `profile check --format json` in each, the outputs equal with `cmp`, and both hold `"line": 8` and `"column": 7`
- [X] T024 [P] [US1] Write the seven scripts of REQ-CMP-015:
  - `req-cmp-015-fetched-outside-the-working-tree.txtar` for *Fetched outside the working tree*: the repository of *The first pins from a git source* of REQ-CMP-008, its profile committed; `update`, exit status 0; `git status --porcelain` is exactly ` M .bondstone/pins.yaml` or `?? .bondstone/pins.yaml`; the folder that `git rev-parse --git-common-dir` names holds `bondstone/sources/` with one folder; under `[windows]`, the same with `-C` and `\` between folders
  - `req-cmp-015-offline-after-the-update.txtar` for *Offline after the update*: the repository with the pack `notes` and `notes/NOTE-1.md`, `update`, committed; each of the eleven commands of the scenario run once and its stdout saved; `mv team.git gone.git`; each run again, its stdout compared with `cmp` and its exit status the same; `update` then exit status 3 naming `$WORKURL/team.git@v1`, `.bondstone/pins.yaml` compared with `cmp` (passes once US3 and US4 are done)
  - `req-cmp-015-every-worktree-shares-what-was-fetched.txtar` for *Every worktree shares what was fetched*: that repository, `git worktree add ../wt -b other`, `mv team.git gone.git`; `check` in `../wt` reads the source as pinned, with the exit status of the main working tree; and, for Done When's two worktrees that pin different commits, a second worktree whose branch was updated to a later commit of `team.git` before it moved away: `check` in each reads its own pinned commit
  - `req-cmp-015-a-commit-as-the-ref.txtar` for *A commit as the ref*: `team.git` with a commit that is the tip of no branch and no tag (made on a branch that is then deleted), its id as `ref`, written with `expand`; `update`; `.bondstone/pins.yaml` holds `commit: <that id>`, exit status 0
  - `req-cmp-015-a-tag-before-a-branch.txtar` for *A tag before a branch*: `team.git` with a tag `v1` and a branch `v1` at another commit; `update`; the pinned commit is that of the tag
  - `req-cmp-015-a-ref-that-names-nothing.txtar` for *A ref that names nothing*: `ref: v9`; `update --format json`: `"outcome": "environment"`, `error.message` names `$WORKURL/team.git@v9` and says that the source has no tag, branch or commit `v9`; `! exists .bondstone/pins.yaml`; exit status 3
  - `req-cmp-015-a-source-that-cannot-be-reached.txtar` for *A source that cannot be reached*: `$WORKURL/missing.git`; `update` says that `…/missing.git@v1` could not be fetched with what git reported; `! exists .bondstone/pins.yaml`; exit status 3
- [X] T025 [P] [US1] Write the two new scripts of REQ-CMP-005:
  - `req-cmp-005-sources-that-do-not-fit.txtar` for *Sources that do not fit*: the three entries of the scenario; `profile check` reports three `config.invalid` errors in `.bondstone/pins.yaml`, at `abc123`, at the URL (`! stdout sam`), and at the entry that names `https://example.com/other.git`; exit status 2
  - `req-cmp-005-pins-of-sources-with-crlf-and-a-byte-order-mark.txtar` for *Pins of sources with CRLF and a byte-order mark*: two copies of *The first pins from a git source* after its update, the pins of one with `crlf` and `bom`; `profile check --format json` in each, equal with `cmp`, exit status 0 each
- [X] T026 [P] [US1] Write the six new scripts of REQ-CMP-008:
  - `req-cmp-008-the-first-pins-from-a-git-source.txtar` for *The first pins from a git source*: `team.git` whose tag `v1` holds the preset `team` with `packs: [notes@^1.0]` and the pack `notes` of *The same on every platform* of REQ-CMP-004; `update` writes exactly the five lines of the scenario, the commit with `$V1_SHORT` from `rev`; exit status 0; then `profile check` reports nothing, exit status 0
  - `req-cmp-008-the-file-with-a-source.txtar` for *The file with a source*: the preset and the pack below `bondstone/`, `path: bondstone`; `update`; `.bondstone/pins.yaml` compared with `cmp` to a file of the archive written with `expand`, holding exactly the lines of the scenario and the fingerprint `sha256:c0df3923d3b9fed0a631299bede99631a102a9f7125b625021f7d05a2611a89c` for `notes`
  - `req-cmp-008-nothing-changed-in-a-git-source.txtar` for *Nothing changed in a git source*: `update` twice; the second writes the two counting lines and does not write the file (`cmp` with a copy), exit status 0
  - `req-cmp-008-a-branch-that-moved-on.txtar` for *A branch that moved on*: `ref: main`, `update`, then a commit on `main` of `team.git` that changes a word of the template of `notes`; `check` exit status 0, reading the pinned template; `update` writes the four lines of the scenario with both short ids, exit status 0
  - `req-cmp-008-from-the-library-to-a-git-source.txtar` for *From the library to a git source*: the library installed, `packs: [adr@^1.0]`, `update`; then `sources` added and `team.git` holding a byte-for-byte copy of the library's `adr` (`source library/packs/adr team.git/packs/adr`); `update` writes the four lines of the scenario, exit status 0
  - `req-cmp-008-a-source-that-nothing-lists-any-more.txtar` for *A source that nothing lists any more*: after the update, `sources` and `extends` removed; `update` writes the five lines of the scenario, `! exists .bondstone/pins.yaml`, exit status 0
- [X] T027 [P] [US1] Write `testdata/scripts/req-cmp-012-crlf-and-a-byte-order-mark-stay-with-sources.txtar` for *CRLF and a byte-order mark stay with sources* of REQ-CMP-012: two copies of *A branch that moved on* after its first update, the pins of one with `crlf` and `bom`, a new commit on `main` of `team.git`; `update` in each; the first starts with a byte-order mark, ends every line in CRLF and holds the new commit, and converted back to LF without the mark equals the second with `cmp`
- [X] T028 [P] [US1] Rewrite `testdata/scripts/req-cfg-006-key-this-engine-does-not-read.txtar` after the new text of *A key this engine does not read* of REQ-CFG-006: a profile with `plugins: [team]`; `profile check` reports `plugins` as an unknown key of the profile, exit status 2

### Implementation for User Story 1

- [X] T029 [P] [US1] Write `CheckURL`, `CheckRef` and `CheckPath` in `internal/sources/check.go`, each tagged `// bondstone: REQ-CMP-014` (research R1, data-model.md `CheckURL`, `CheckRef`): the forms, the refusals and the reasons of T019, running no git (depends on T009, T019)
- [X] T030 [US1] Read `sources` in the profile and in presets (research R3, contracts/messages.md *Configuration errors*, data-model.md `Profile.Sources`, `Component.Sources`): in `internal/config/sources.go`, a reader of one list, tagged `// bondstone: REQ-CMP-014`, that checks each entry's keys and values with `CheckURL`, `CheckRef` and `CheckPath`, refuses a value that starts with `-` and a second entry of one source in that list, and keeps the places; `sources` joins the keys of the profile in the region of `internal/config/profile.go` tagged `REQ-CFG-006`, which reads it into `Profile.Sources`, and the keys of a preset in `presetManifest` in `internal/config/component.go`, tagged `REQ-CFG-031`, which reads it into `Component.Sources`; `peek` in `internal/config/copies.go` reads it quietly, as it reads what a preset names. The tags stay where they are (depends on T016, T022, T029)
- [X] T031 [US1] Read the pins of sources in `internal/config/pins.go` (research R7, data-model.md `SourcePin`, `Pin.Source`, `Model.SourcePins`): `readPins`, tagged `REQ-CMP-005`, reads `pins` and `sources`; a new function tagged `// bondstone: REQ-CMP-005` reads one entry of `sources` with the keys of REQ-CMP-005, a URL through `CheckURL` whose user info is refused without being repeated, a commit by `IsCommit`, a second entry of one source; a pin's `git`, `ref` and `path` only with `source: git`, and a pin whose source no entry pins; `Model.SourcePins` in the order of the file. Replace `pins.Source` by two constants, `library` and `git`, in `internal/pins/pins.go`, and adjust `internal/cli/update.go`. `ReadPins` in `internal/config/known.go` keeps its signature (depends on T002, T022, T030)
- [X] T032 [P] [US1] Write `Fetch(src)` in `internal/sources/fetch.go`, tagged `// bondstone: REQ-CMP-015`, and the choice of a ref from the list of `ls-remote` in a function of its own tagged `// bondstone: REQ-CMP-015` (research R5, contracts/git.md *Commands*, *Resolving a name*, contracts/messages.md *Environment errors*, data-model.md `(Store).Fetch`): `git init --bare -q` when the bare repository is missing; for a name, `ls-remote <git>`, the choice of T020, `-c gc.auto=0 fetch --no-tags -q <git> <full ref>` and `rev-parse --verify FETCH_HEAD^{commit}`; for a commit id, every branch and tag fetched to `refs/bondstone/heads/*` and `refs/bondstone/tags/*`, then the commit looked for; each commit kept by `update-ref refs/bondstone/<commit> <commit>`; a source fetched once per run; a failed `ls-remote` or `fetch` an environment error that names the source with git's last line, a name or commit the source lacks the error of a ref that names nothing, a store that cannot be written its error. Git's text goes through one untagged function, which US5 makes remove the user info (T062) (depends on T014, T020)
- [X] T033 [P] [US1] Write the pins of sources in `internal/pins/` (research R7, data-model.md `Encode`, `Plan`, `PlanSources`): `Encode(pins, sources, old)` in `encode.go`, whose tags `REQ-CMP-008` and `REQ-CMP-012` stay, writing both lists as T021 says; in `plan.go`, `Plan` compares a pin's place too and sets `MovedFrom` (the tag `REQ-CMP-008` stays), and `PlanSources(current, wanted, moving)` in a function of its own tagged `// bondstone: REQ-CMP-008` (depends on T002, T021)
- [X] T034 [US1] Let `bondstone update` fetch and pin sources (research R9, *Without names*, CMD-update, data-model.md `runUpdate`, `FromOutside`):
  - In `internal/config/pins.go`, `(*Model).FromOutside()`, the components taken from the library or a git source, sorted as pins are; `FromLibrary` stays until US3 (T048). Untagged.
  - In `internal/cli/update.go`, a policy that fetches each listed source at its ref with `Fetch` and reads it at the commit fetched, so that a source that a preset lists is fetched once the preset is found; a fetch that fails stops the run with exit status 3 before anything is planned; the wanted pins of `FromOutside()` with their place; `PlanSources` with every source moving; `pins.yaml` written by `Encode` only when a pin changed, deleted when none is left; `ShowSources` when the configuration lists a source or the file pinned one. In the regions tagged `CMD-update`, `REQ-CMP-008` and `REQ-CMP-011`, whose tags stay.
  - In `internal/diag/report.go`, in the region tagged `REQ-CMP-008`: the lines of sources before those of components, `, now from <source>` or `, now from the library` for a component whose place changed, and the line `Sources:` after `Pins:` when `ShowSources`, as REQ-CMP-008 and CMD-update give them.
  - In `internal/diag/json.go`, the keys of CMD-update *Machine output*: in each entry of `changes`, `source`, `git`, `ref`, `path` and `moved-from`; then `source-changes`, `sources` and `fetched` (empty until T054), in that order, in `jsonUpdate` and `jsonChange` and the block of `update` in `WriteJSON` (CAP-output: the trailer the user agreed to). Update the JSON of `update` that `internal/cli/cli_test.go` expects, changing nothing else of it.
  (depends on T016, T017, T031, T032, T033)
- [X] T035 [US1] Run `go test ./internal/sources/... ./internal/pins/... ./internal/config/...` and `go test ./cmd/bondstone -run 'TestScripts/(req-cmp-01[45]|req-cmp-005|req-cmp-008|req-cmp-012|req-cfg-006|req-cfg-031|req-cfg-009)-'`: all pass but *Offline after the update*; then `go test ./...` passes but that script (depends on T023–T034)

**Checkpoint**: A profile or a preset lists a git source; `bondstone update` fetches it, pins it and its components, and every other command reads it offline at its pin.

---

## Phase 4: User Story 2 - Take components from a source at its pinned commit (Priority: P2)

**Goal**: Every command finds a component in the repository first, then in the git sources in the order of the profile and its presets, then in the library; reads a source's component from the objects of its pinned commit, below its `path` only, with the same fingerprint as the same files from the library; names its files by the source's URL and ref; and reports a path the commit lacks, a symbolic link and a submodule. A change that takes a component of a git source at another pin than its base newly adopts its rules.

**Independent Test**: The scripts of REQ-CMP-002 and REQ-CMP-016, the existing scripts of REQ-CFG-009, and the new script of REQ-ADO-013 pass.

### Tests for User Story 2

- [X] T036 [P] [US2] Write the five new scripts of REQ-CMP-002:
  - `req-cmp-002-a-git-source-comes-before-the-library.txtar` for *A git source comes before the library*: `team.git` with `adr` 1.1.0 on `main` (`source library/packs/adr`, then its `version` edited), the library installed, `update`; `packs` lists `adr` 1.1.0 from `$WORKURL/team.git@main` as in use and pinned, the library's as available; exit status 0
  - `req-cmp-002-the-repository-comes-before-a-git-source.txtar` for *The repository comes before a git source*: that repository with `adr` 1.0.0 in `.bondstone/packs/adr/`, `update` again; `packs` lists the repository's copy in use, the source's and the library's available
  - `req-cmp-002-the-profiles-sources-come-before-a-presets.txtar` for *The profile's sources come before a preset's*: `team.git`, `org.git` and `tools.git` as the scenario gives them, no library, `update`; `packs --format json`: the copy of `team.git` `"used": true`, that of `tools.git` `"used": false`, exit status 0
  - `req-cmp-002-a-preset-finds-what-lies-beside-it.txtar` for *A preset finds what lies beside it*: `profile check` reports nothing, exit status 0
  - `req-cmp-002-no-copy-fits-in-a-git-source.txtar` for *No copy fits in a git source*: `adr@^2.0`; `profile check` reports `config.invalid` at the entry, listing 1.1.0 in `<$WORKURL/team.git@main>/packs/adr/` and 1.0.0 in `<library>/packs/adr/`; exit status 2
- [X] T037 [P] [US2] Write the six scripts of REQ-CMP-016:
  - `req-cmp-016-the-same-fingerprint-as-from-the-library.txtar` for *The same fingerprint as from the library*: `notes` of REQ-CMP-004 in `team.git` with LF; `update`; the pins hold `sha256:c0df3923d3b9fed0a631299bede99631a102a9f7125b625021f7d05a2611a89c`; exit status 0
  - `req-cmp-016-crlf-a-byte-order-mark-and-gits-conversions-count-for-nothing.txtar` for *CRLF, a byte-order mark and git's conversions count for nothing*: two sources and two repositories, the files of one source converted with `crlf` and `bom` before it commits, the other committed with LF, `* text eol=crlf` in its `.gitattributes`, and `git config --global core.autocrlf true`; `update` in each pins that fingerprint, exit status 0
  - `req-cmp-016-a-problem-in-a-component-of-a-git-source.txtar` for *A problem in a component of a git source*: the manifest with `descripton` at line 14, column 5, once with LF and once with `crlf` and `bom`; `update` in each writes `<$WORKURL/team.git@main>/bondstone/packs/adr/pack.yaml:14:5: error config.invalid: ` and a message that names `descripton`; `! exists .bondstone/pins.yaml`; exit status 2
  - `req-cmp-016-a-symbolic-link-in-a-component.txtar` for *A symbolic link in a component*: `[!symlink] skip`; `templates/adr.md` committed in `team.git` as a symbolic link; `update` reports `config.invalid` at `<$WORKURL/team.git@main>/packs/adr/templates/adr.md` saying that it is a symbolic link, which bondstone does not follow; no pins; exit status 2
  - `req-cmp-016-only-below-the-path.txtar` for *Only below the path*: `update` pins the source and the library's `adr`, exit status 0; `packs` lists no line with `git`
  - `req-cmp-016-a-path-that-the-commit-does-not-have.txtar` for *A path that the commit does not have*: `path: tools`; `update` reports `config.invalid` at `tools` in the profile, saying that `$WORKURL/team.git@main` has no folder `tools` at `$MAIN_SHORT`; no pins; exit status 2
- [X] T038 [US2] Design, as the user decided on 2026-12-14, a scenario of REQ-ADO-013 in `docs/capabilities/CAP-adoption.md`, with `/speckit-bondstone-design`, which changes documents only: *A component of a git source pinned at another commit*, in which a base commit on `main` takes the pack `adr` 1.0.0 from a git source pinned at one commit, without a rule that the same version declares at a later commit of the source; the change moves the pins with `bondstone update` and records what that rule finds with `bondstone baseline`; and `bondstone check --base=main` reports no `known.added`, since `adr` is not in use at the base with the pin in use now. The requirement's text stays as it is unless the design shows it unclear. Then add `CAP-adoption` to `modifies` and `REQ-ADO-013` to `delivers` in the frontmatter of `specs/014-sources/spec.md`, and `REQ-ADO-013 (CAP-adoption)` to the line **Delivers** of User Story 2; run `bondstone gen`
- [X] T039 [US2] Write `testdata/scripts/req-ado-013-a-component-of-a-git-source-pinned-at-another-commit.txtar` for the scenario of T038, with the history of a base as AGENTS.md says (`git symbolic-ref HEAD refs/heads/main`, `git checkout -q -b work`), the pack's new rule in a later commit of `team.git`; `check --base=main` reports no `known.added` and exits 0; and a copy in which the source stays at its pinned commit, so that the entry is added, reports `known.added`, exit status 1 (depends on T038)

### Implementation for User Story 2

- [X] T040 [US2] Report what a source's component cannot be read for, in `internal/config/sources.go`, in a function of its own tagged `// bondstone: REQ-CMP-016` (research R2, R3, contracts/messages.md *Configuration errors*): a source in the state `no path`, `config.invalid` at the `path` of each entry that names it, `<source> has no folder <path> at <12>`; a symbolic link as for the installed library; a submodule, `<file> is a submodule, which bondstone does not follow`. Add `ProblemSourceEntry`, `ProblemSourcePath` and `ProblemSubmodule` to the `Problem` constants, outside the region tagged `REQ-OUT-005`, and their hints of contracts/messages.md to the map `hints` of `internal/diag/checks.go` (CAP-output: the trailer the user agreed to). Let the reader of T030 use `ProblemSourceEntry` (depends on T030, T037)
- [X] T041 [US2] Load a component from a source (research R2, data-model.md `FromGit`): in `loadComponent` of `internal/config/component.go`, tagged `REQ-CFG-009`, a copy from a git source is fingerprinted as one of the library, and its `Component.Git` set; in `noCopy` of `internal/config/copies.go`, tagged `REQ-CFG-009`, the place of a copy from a source is `<file://…@ref>/…/<kind>s/<name>/`; `finishComponent`, tagged `REQ-CMP-002`, takes `FromGit`. The tags stay where they are (depends on T016, T036)
- [X] T042 [US2] In `internal/known/adopts.go`, as the user decided and T038 designed (research R12): `inUse` compares pins for every component not of the repository, and `pinnedAlike` compares the pin's place too, its source, URL, ref and path. The tags `REQ-ADO-013` stay where they are; nothing else in `internal/known/` changes (depends on T031, T039)
- [X] T043 [US2] Run `go test ./cmd/bondstone -run 'TestScripts/(req-cmp-002|req-cmp-016|req-cfg-009|req-ado-013)-'` and `go test ./internal/known/...`: all pass; then `go test ./...` passes but *Offline after the update* (depends on T036–T042)

**Checkpoint**: A source supplies components in its place in the search order, read from its pinned commit, and named by its URL and ref.

---

## Phase 5: User Story 3 - Require a pin for every source, and verify it offline (Priority: P3)

**Goal**: A source, or a component of one, that is not pinned, or is pinned from another place, is a configuration error that names `bondstone update`; a pinned commit that is not fetched, or a component of a source that differs from its pin, is an environment error before anything else is reported.

**Independent Test**: The new and the rewritten scripts of REQ-CMP-006 and REQ-CMP-007, and the existing ones, pass.

### Tests for User Story 3

- [X] T044 [P] [US3] Write the three new scripts of REQ-CMP-006 and rewrite one:
  - `req-cmp-006-a-source-that-is-not-pinned.txtar` for *A source that is not pinned*: no pins; `profile check` reports one `config.invalid`, at the entry of `sources`, naming `$WORKURL/team.git@v1` and `bondstone update`, nothing about `team@^1.0`; exit status 2
  - `req-cmp-006-another-ref-in-the-profile.txtar` for *Another ref in the profile*: `update`, then `ref: v2`; `profile check` reports the source `…@v2` as not pinned, nothing about the pin of `v1`; exit status 2
  - `req-cmp-006-pinned-from-another-place.txtar` for *Pinned from another place*: the library installed, `update`, then the source added to the profile and its pin alone added to `.bondstone/pins.yaml` (written from the archive with `expand`); `profile check` reports `config.invalid` at `adr@^1.0`, saying that it is pinned from the library and taken from `$WORKURL/team.git@main`, naming `bondstone update`; exit status 2
  - Rewrite `req-cmp-006-pins-that-nothing-uses.txtar` after *Pins that nothing uses*: the pins also hold a `sources` entry of a source that the profile does not list; `profile check` reports nothing about the pins, exit status 0
- [X] T045 [P] [US3] Write the two new scripts of REQ-CMP-007:
  - `req-cmp-007-a-source-that-is-not-fetched.txtar` for *A source that is not fetched*: *The first pins from a git source* after its update, committed, `git clone -q . ../clone`; `profile check --format json` in the clone: `"outcome": "environment"`, `"diagnostics": []`, `error.message` naming `$WORKURL/team.git@v1` and `$V1_SHORT` and `not fetched`, `error.hint` naming `bondstone update --restore`; exit status 3
  - `req-cmp-007-content-that-differs-from-the-pin-of-a-git-source.txtar` for *Content that differs from the pin of a git source*: the fingerprint of the preset `team` in `.bondstone/pins.yaml` replaced by the one it has at another commit of `team.git`; `check` says that the preset `team` 1.0.0 of `$WORKURL/team.git@v1` differs from its pin, nothing else; exit status 3

### Implementation for User Story 3

- [X] T046 [US3] Verify the pins of sources and of components from outside in `VerifyPins` of `internal/config/pins.go` (research R8, contracts/messages.md, data-model.md `(*Model).VerifyPins()`, `(*Model).PinState(c)`): sources first, then components; a listed source without a pin of its URL, ref and path, `config.invalid` at each entry that names it, with the hint of `ProblemNotPinned`, in a function of its own tagged `// bondstone: REQ-CMP-006`; a pinned commit the store lacks, the environment error with the hint of `update --restore`, in a function of its own tagged `// bondstone: REQ-CMP-007`; the components of `FromOutside()`; a pin from another place, `config.invalid` at each entry that names the component, `ProblemPinnedElsewhere`, in a function of its own tagged `// bondstone: REQ-CMP-006`; a component of a source at another version or fingerprint, the environment error of contracts/messages.md, several joined by `; `, in a function of its own tagged `// bondstone: REQ-CMP-007`; an environment error still wins over every diagnostic. `PinState` gives the state of a copy of a source too. Add `ProblemPinnedElsewhere` and its hint to the map `hints` of `internal/diag/checks.go` (CAP-output: the trailer the user agreed to). The tags of `VerifyPins` and `PinState` stay where they are (depends on T031, T044, T045)
- [X] T047 [US3] In `internal/config/copies.go`, while a listed source cannot be read, `not pinned` or `not fetched`, report no component for which no copy was found, since that source might hold it, in a function of its own tagged `// bondstone: REQ-CMP-006` (research R3) (depends on T016, T044)
- [X] T048 [US3] Remove `FromLibrary()` of `*Model` from `internal/config/pins.go` once nothing calls it (research R8); `FromLibrary`, the place, stays (depends on T046)
- [X] T049 [US3] Run `go test ./cmd/bondstone -run 'TestScripts/(req-cmp-00[67])-'` and `go test ./internal/config/...`: all pass; then `go test ./...` passes but *Offline after the update* (depends on T044–T048)

**Checkpoint**: Every source and every component from outside is pinned from where it is taken, and a check stops on a pin that does not hold before it reports anything else.

---

## Phase 6: User Story 4 - Restore what is pinned in a new clone, and update only named components (Priority: P4)

**Goal**: `bondstone update --restore` fetches exactly the pinned commits that are missing, moves no pin, and then verifies; `bondstone update <name>` moves a source as a whole when it names one of its components; an update that meets an invalid configuration, in a component of a source too, changes no pin.

**Independent Test**: The new and rewritten scripts of REQ-CMP-009 and REQ-CMP-010, the existing scripts of REQ-CMP-009 to REQ-CMP-011, and *Offline after the update* of REQ-CMP-015 pass.

### Tests for User Story 4

- [X] T050 [P] [US4] Write `testdata/scripts/req-cmp-009-a-component-of-a-git-source.txtar` for *A component of a git source*: *A branch that moved on* of REQ-CMP-008 before its second update, with a word of the preset `team` changed in the same commit as the template of `notes`; `update notes` writes the five lines of the scenario, exit status 0. Rewrite `req-cmp-009-a-name-that-nothing-has.txtar` after *A name that nothing has*: `update adrr` says that no component from outside the repository and no pin is named `adrr`, `.bondstone/pins.yaml` compared with `cmp`, exit status 1
- [X] T051 [P] [US4] Write the two new scripts of REQ-CMP-010:
  - `req-cmp-010-a-new-clone.txtar` for *A new clone*: *A branch that moved on* after its first update, committed, cloned, a new commit on `main` of `team.git`; `update --restore` in the clone writes `fetched $WORKURL/team.git@main $PINNED_SHORT` and `Every pinned component is installed as pinned: 2 components.`, the pins compared with `cmp`, exit status 0; then `check` in the clone exits 0, reading `notes` as pinned
  - `req-cmp-010-a-pinned-commit-that-is-gone.txtar` for *A pinned commit that is gone*: before the restore, `main` of `team.git` reset to the commit before the pinned one, the tags that hold it deleted, `git reflog expire --expire=now --all` and `git gc -q --prune=now` in `team.git`; `update --restore` in the clone says that the commit `$PINNED_SHORT` of `$WORKURL/team.git@main` that is pinned cannot be fetched and that only the user can agree to move the pin with `bondstone update`; pins compared with `cmp`; exit status 3

### Implementation for User Story 4

- [X] T052 [P] [US4] Write `FetchPinned(src, commit)` in `internal/sources/fetch.go`, tagged `// bondstone: REQ-CMP-010` (research R5, contracts/git.md, data-model.md `(Store).FetchPinned`): every branch and tag fetched, the commit kept by `update-ref`, the error of contracts/messages.md when it is still missing (depends on T032)
- [X] T053 [US4] Write `--restore` in `internal/cli/update.go`, in the region tagged `REQ-CMP-010`, whose tag stays (research R9, *`--restore`*, CMD-update): each pinned source whose commit is missing fetched with `FetchPinned`, one `fetched` entry each; then `VerifyPins` as for every command; nothing planned or written; the count of every verified component, from the library and from sources; every verified pin of a source counted as unchanged (depends on T046, T052)
- [X] T054 [US4] Write the `fetched` lines (research R9, CMD-update): the text line `fetched <source> <12>` in `internal/diag/report.go`, in a function of its own tagged `// bondstone: REQ-CMP-010` that `writeUpdate` calls; the key `fetched`, with `git`, `ref`, `path` and `commit`, in the block of `update` in `WriteJSON` of `internal/diag/json.go` (CAP-output: the trailer the user agreed to) (depends on T034, T053)
- [X] T055 [US4] Write a named update in `internal/cli/update.go` (research R9, *With names*, REQ-CMP-009): a first load reading each pinned source at its pin, fetching a missing pinned commit, and each unpinned source at its ref; the sources that a name concerns, in a function of its own tagged `// bondstone: REQ-CMP-009`; a second load reading those at their ref's commit when one moved; only their pins, those of the named components and those of every component taken from them change, through `Plan`'s `touched` and `PlanSources`' `moving`; a name that is neither a component from outside the repository nor a pin refused with `no component from outside the repository and no pin is named "<name>"` and the hint of contracts/messages.md *Lines*. The tags `CMD-update` and `REQ-CMP-009` stay where they are (depends on T034, T052)
- [X] T056 [US4] In `internal/cli/update.go`, in the region tagged `REQ-CMP-011`, whose tag stays (research R9, REQ-CMP-011): the update resolves a source or a component not pinned or pinned from another place, a pin at a version not accepted, a pinned source not fetched and a pinned component that differs; every other problem, in a component of a source too, stops it with exit status 2 and changes no pin (depends on T046, T055)
- [X] T057 [US4] Run `go test ./cmd/bondstone -run 'TestScripts/(req-cmp-009|req-cmp-01[01]|req-cmp-015)-'`: all pass, *Offline after the update* included; then `go test ./...` passes (depends on T050–T056)

**Checkpoint**: A new clone restores what is pinned with `bondstone update --restore`, and a named update moves a source as a whole.

---

## Phase 7: User Story 5 - Never prompt, and never show a URL's user info (Priority: P5)

**Goal**: git runs for a source without a terminal or an askpass program, using only what git already has, and a user name or password in a source's URL is written to no output, hint, message of git or file, `pins.yaml` included.

**Independent Test**: The scripts of REQ-CMP-017 and the unit tests of `Redact` and of git's environment pass.

### Tests for User Story 5

- [X] T058 [US5] Add the harness command `gitserve NAME DIR USER:PASSWORD` to `cmd/bondstone/script_test.go` (research R13): it serves the repositories of `DIR` over HTTP on `127.0.0.1` with `git http-backend`, found with `git --exec-path`, behind `net/http/cgi`, answers 401 to a request without those credentials, sets `$NAME` to its port, and stops when the script ends. Test code, no tag
- [X] T059 [P] [US5] Write unit tests in `internal/sources/redact_test.go` and `internal/sources/git_test.go` (research R6, contracts/git.md *Environment*, data-model.md `Redact`): `Redact` replaces the URL as written by the URL without user info, then each remaining user info, user name and password, also inside a longer line and URL-encoded as git writes it; a URL without user info changes nothing; the command of a source that may reach a URL has `GIT_TERMINAL_PROMPT=0`, `GIT_ASKPASS` empty, no `SSH_ASKPASS`, `SSH_ASKPASS_REQUIRE=never`, `GIT_ALLOW_PROTOCOL=https:http:ssh:git:file`, `LC_ALL=C` and standard input empty
- [X] T060 [P] [US5] Write the three scripts of REQ-CMP-017:
  - `req-cmp-017-no-prompt.txtar` for *No prompt*: `gitserve PORT srv sam:s3cret` without a credential helper; `GIT_ASKPASS` and `SSH_ASKPASS` set to a program of the archive that writes a file when it runs (a shell script, and a `.bat` under `[windows]`); `update` stops with an environment error naming `http://127.0.0.1:$PORT/team.git@main`, exit status 3; `! exists` of that file
  - `req-cmp-017-the-user-info-stays-hidden.txtar` for *The user info stays hidden*: `https://sam:s3cret@127.0.0.1:1/team.git`; `update`, and `update --format json`, each exit status 3 naming `https://127.0.0.1:1/team.git@v1`; `! stdout sam`, `! stderr sam`, `! stdout s3cret`, `! stderr s3cret` after each
  - `req-cmp-017-pins-without-the-user-info.txtar` for *Pins without the user info*: `gitserve PORT srv sam:s3cret`, the URL with those credentials; `update` exit status 0; `.bondstone/pins.yaml` names `http://127.0.0.1:$PORT/team.git`; `! grep sam` and `! grep s3cret` in it, in stdout, and in every file below the folder of fetched sources; then `profile check` reports nothing

### Implementation for User Story 5

- [X] T061 [US5] Write, in `internal/sources/git.go`, the environment of a git command that may reach a URL, in a function of its own tagged `// bondstone: REQ-CMP-017` (research R6, contracts/git.md *Environment*): the variables of T059, and on Unix a session of its own, with `Setsid` in `internal/sources/session_unix.go` and nothing in `internal/sources/session_other.go`; `ls-remote` and `fetch` of `Fetch` and `FetchPinned` run with it (depends on T012, T032, T052, T059)
- [X] T062 [US5] Write `Redact(src, text)` in `internal/sources/redact.go`, tagged `// bondstone: REQ-CMP-017` (research R6, data-model.md `Redact`), and let the untagged function through which git's text goes (T032) call it, so that every message and hint that names what git reported holds no user info. The URL with its user info goes only to `ls-remote` and `fetch` as an argument; no remote is configured in the store (depends on T032, T059)
- [X] T063 [US5] Run `go test ./internal/sources/...` and `go test ./cmd/bondstone -run 'TestScripts/req-cmp-017-'`: all pass; then `go test ./...` passes (depends on T058–T062)

**Checkpoint**: No git command of bondstone can ask for a credential, and no user info of a URL leaves the configuration.

---

## Phase 8: User Story 6 - List the components of git sources (Priority: P6)

**Goal**: `bondstone packs` lists the copies of each git source at its pinned commit beside those of the repository and the library, with their pin state, and says which source is not fetched.

**Independent Test**: The new scripts of REQ-CMP-013, and the existing ones, pass.

### Tests for User Story 6

- [X] T064 [P] [US6] Write the two new scripts of REQ-CMP-013:
  - `req-cmp-013-a-git-source.txtar` for *A git source*: the repository of *A git source comes before the library* of REQ-CMP-002; `packs` writes `Source: $WORKURL/team.git@main, pinned at $MAIN_SHORT` after the line of the library, and the line of `adr` 1.1.0 from the source in use and pinned before that of the library's `adr` 1.0.0 available; exit status 0
  - `req-cmp-013-a-source-that-is-not-fetched.txtar` for *A source that is not fetched*: committed after its update and cloned; `packs --format json` in the clone: `sources` with one entry, `"git": "$WORKURL/team.git"`, `"ref": "main"`, `"path": null`, the pinned `commit` and `"fetched": false`; no `"source": "git"`; the library's `adr` `"used": false`; exit status 0

### Implementation for User Story 6

- [X] T065 [US6] List the copies and the lines of sources (research R10, CMD-packs, data-model.md `PacksPart.Sources`, `ComponentLine.Git`): in `Catalogue` of `internal/config/catalogue.go`, tagged `REQ-CMP-013`, the components of each readable source in the order of `copiesOf`, each line from a source with `Source` `git` and its `Git`, `Ref` and `Path`, the pin state of a copy in use from a source as `PinState` gives it; the lines of sources, those of `Model.Sources` in their order and then those that only the pins name, each with its pin's commit and whether the store has it, in a function of its own tagged `// bondstone: REQ-CMP-013`, which `runPacks` of `internal/cli/packs.go` (tagged `CMD-packs`) puts in `PacksPart.Sources`. The tags stay where they are (depends on T046, T064)
- [X] T066 [US6] Write the lines of sources: in `writePacks` of `internal/diag/report.go`, tagged `CMD-packs`, one line `Source: <source>, pinned at <12>`, `pinned but not fetched` or `not pinned` per source after the line of the library, and the source named in a component's line, as CMD-packs gives them; in `internal/diag/json.go`, `sources` after `looked-in` and `git`, `ref` and `path` last in each component, as CMD-packs *Machine output* gives them, in `jsonPacks`, `jsonComponent` and the block of `packs` in `WriteJSON` (CAP-output: the trailer the user agreed to). Update the JSON of `packs` that `internal/cli/cli_test.go` and any script expect, adding `"sources": []` and the three keys and changing nothing else (depends on T065)
- [X] T067 [US6] Run `go test ./cmd/bondstone -run 'TestScripts/req-cmp-013-'` and `go test ./internal/cli/...`: all pass; then `go test ./...` passes (depends on T064–T066)

**Checkpoint**: `bondstone packs` shows where each copy comes from, sources included.

---

## Phase 9: User Story 7 - Keep fixtures from fetching (Priority: P7)

**Goal**: A fixture whose head profile lists a git source cannot run, since its new repository has nothing fetched, and is reported as such without reaching the source.

**Independent Test**: The new script of REQ-FXT-002, the existing scripts of CAP-fixtures, and `TestFixturesOfTheLibrary` pass.

### Tests for User Story 7

- [X] T068 [US7] Write `testdata/scripts/req-fxt-002-a-git-source-in-a-fixture.txtar` for *A git source in a fixture* of REQ-FXT-002: a pack of the repository whose fixture's head profile lists `$WORKURL/team.git@v1` with a `.bondstone/pins.yaml` that pins it, both written with `expand`, and `team.git` whose tag `v1` holds what the profile names; with `GIT_TRACE` set to a file of `$WORK`, `pack test` reports `config.invalid` at `head/.bondstone/profile.yaml` of the fixture, saying that its check cannot run because the source is not fetched, lists the fixture neither as passed nor as failed, exit status 2; the trace holds no `ls-remote` and no `fetch`

### Implementation for User Story 7

- [X] T069 [US7] Write the policy of fixtures, `NeverFetched`, in `internal/config/sources.go`, tagged `// bondstone: REQ-FXT-002` (research R11, data-model.md `Policy`): every listed source `not fetched`, pinned or not, without asking git. In `internal/cli/packtest.go`, tagged `CMD-pack-test`, let the closures `check` and `gen` call `checkRepoWith` and `loadRepoWith` with it; in `internal/fixtures/repo.go`, where the check of a fixture that cannot run is reported (the tag `REQ-FXT-003` stays), give the message and hint of contracts/messages.md *Environment errors* for a source (depends on T017, T046, T068)
- [X] T070 [US7] Run `go test ./cmd/bondstone -run 'TestScripts/req-fxt-|TestFixturesOfTheLibrary'`: all pass; then `go test ./...` passes (depends on T068, T069)

**Checkpoint**: `bondstone pack test` never fetches, and says why a fixture with a git source cannot run.

---

## Phase 10: Polish & Cross-Cutting Concerns

**Purpose**: Acceptance 9; then, before the last tasks, this repository, `scripts/verify.sh` and the Spec Kit companion catch up with what the engine can do from now on: list git sources in the profile and presets, fetch and pin them with `bondstone update`, fetch what is pinned in a new clone with `bondstone update --restore`, and read them offline everywhere else.

- [X] T071 [P] Write the three parts of scenario 9 of section 17 of `docs/design.md`, *Offline*, each on a small repository of its own: the library of this repository installed, a profile with `packs: [adr@^1.0]` from the library and `sources: [{git: "$WORKURL/team.git", ref: v1}]` with `extends: [team@^1.0]` from the source, the preset `team` naming the pack `notes`, a decision and a note of the repository's own, and pins that `bondstone update` wrote, committed. Each compares `check --format json` with a `want.json` of its archive written with `expand`:
  - `testdata/scripts/acceptance-9-without-network.txtar`: `check`, `check --base=HEAD`, `gen`, `profile check`, `packs`, `rules`, `explain note`, `context`, `report` and `update --restore` run and their output saved; `team.git` moved away; each run again with the same output and exit status, the JSON of `check` equal to `want.json`, `"outcome": "ok"`; `update` alone stops with exit status 3, the pins unchanged
  - `acceptance-9-a-source-that-differs.txtar`: the fingerprint of `notes` in `.bondstone/pins.yaml` replaced by the one of another commit of `team.git`; `check --format json` equal to `want.json`, `"outcome": "environment"`, the message naming the pack `notes` of `$WORKURL/team.git@v1`; exit status 3
  - `acceptance-9-a-library-that-differs.txtar`: a word of a template of `adr` changed in the installed library; `check --format json` equal to `want.json`, `"outcome": "environment"`, the message naming the pack `adr`; exit status 3
- [X] T072 Run `go test ./...`: every test passes, the scripts of earlier builds included. Where one fails because the JSON of `packs` or `update` has the keys of CMD-packs and CMD-update (T034, T066), change its expected output, never its scenario; for anything else, find whether the engine misreads a requirement and fix it, or bring it to the user. Run `go test ./cmd/bondstone -run 'TestCheckWithinSeconds'`: REQ-HIS-013 still holds, since a repository that lists no source runs no new git command (depends on T071)
- [X] T073 [P] Move what the engine can do from now on from the full profile to the active one: the full profile of section 16.3 of `docs/design.md` has been the active one since build adapter; the key this build reads, `sources`, is not part of it, and this repository takes its components from the installed library alone, pinned, as AGENTS.md says, so no key moves. Add to the comment at the top of `.bondstone/profile.yaml` that the profile and a preset could list git repositories under `sources`, which only `bondstone update` fetches and pins and every other command reads offline at their pinned commit, and that this repository lists none. Change no severity, waiver or `not-documents` entry, and list no source
- [X] T074 Make `scripts/verify.sh` run every fixture it can run: `pack test` on `library/packs/* library/bridges/* library/adapters/* library/presets/*`, as it does; run it and `go test ./cmd/bondstone -run TestFixturesOfTheLibrary`, and see none failing and none that cannot run. Where a fixture fails because this build's checks changed what it reports, such as a pin read with `sources`, fix its files, never a manifest or a template, so that no pin moves; where only a change of a manifest, a template or a view would make it pass, stop and bring the failure to the user, and only with the user's agreement does the component change and get installed and pinned again here and in `example/` as AGENTS.md says. In the header comment of `scripts/verify.sh`, keep the list of fixtures that it cannot run, or that there is none, true, and say that a fixture with a git source could not run, and that the library holds none (depends on T072)
- [X] T075 [P] Correct this repository's documents that the build has made untrue:
  - `AGENTS.md`: *Tests* names the unit tests of `internal/sources` (URL, ref and path, the choice of a ref, `Redact`, git's environment, the store, `Open`), of `repo.AtTree`, of `library.FromFiles`, of `Encode`, `Plan` and `PlanSources` in `internal/pins`, and of reading `sources` and `libraryOf` in `internal/config`; the harness's `$WORKURL` and `gitserve NAME DIR USER:PASSWORD`; that scripts name their git sources by `$WORKURL` and never reach the network. *git* lists, as Done When asks, the commands of contracts/git.md: `rev-parse --git-common-dir` on the repository only when a source is listed; on a bare repository of the store, with `--git-dir` and git's local environment variables removed, `rev-parse --verify --quiet`, `ls-tree -r -z --full-tree` and `cat-file --batch` for every command that reads a source, and `init --bare`, `ls-remote`, `fetch --no-tags` with `gc.auto=0`, `rev-parse --verify FETCH_HEAD^{commit}` and `update-ref` for `update` alone; that only `update` reaches a URL, and how git runs without a prompt
  - `docs/format.md`: `pins.yaml` as REQ-CMP-005 and REQ-CMP-008 now read and write it, with `sources` and the keys of a pin from a git source; `sources` of the profile and presets with what each key must be; and, among what a fixture cannot hold, that a fixture cannot take components from a git source
  - `specs/014-sources/quickstart.md`, where a count, a line or an output differs from what the engine writes
- [X] T076 Let the commands in `companion/spec-kit` use the bondstone commands that exist now, `update` with git sources among them:
  - In `companion/spec-kit/extension/by-hand.md`: the opening says that the profile and presets may list git sources, that `bondstone update` fetches them and pins each source by its commit and its components by version and fingerprint, and is still run only when the user agrees, that every other command reads them offline, and that `bondstone update --restore` fetches what is pinned in a new clone and moves no pin; *Where things are*: a component comes from the repository, a git source or the installed library, in that order, and the folder of fetched sources lies in the git folder; *Steps*: the row *Verify the pins* says that `bondstone update --restore` also fetches pinned commits that a clone lacks; *Check*: an environment error that a source is pinned but not fetched is resolved by `bondstone update --restore`; any other environment error about pins is reported, and the user asked before `bondstone update`; *Always*: never list a source, or change one's `ref` or `path`, without the user, and never put a user name or password in a source's URL
  - In `companion/spec-kit/extension/commands/`: `speckit.bondstone.finish.md` and `speckit.bondstone.release.md` run `bondstone update --restore` before their check where a source is listed. Change nothing else
- [X] T077 Run `scripts/build-v1.sh reinstall`. Check that `.specify/extensions/bondstone/by-hand.md`, the installed commands in `.claude/skills/speckit-bondstone-*/`, `.claude/skills/speckit-tasks/` and `.specify/templates/` now say what T076 wrote, so that finish uses them when this build ends, and that `.claude/skills/bondstone/SKILL.md` is still the copy of `skill/bondstone/SKILL.md` (depends on T076)
- [X] T078 Run `bondstone gen` at the root and on a copy of the example after T073–T077, since documents changed, and copy back and commit what it writes (depends on T075, T077)
- [X] T079 [P] Check that `.github/workflows/ci.yml` runs `go test ./...` on Linux, macOS and Windows and on Linux with git 2.25 (`ubuntu:20.04`), with `git http-backend` available for `gitserve`, so that the scripts of sources, of CRLF and byte-order marks, of `core.autocrlf` and `.gitattributes`, and the lines under `[windows]` run on each, as the Done When of spec.md asks; change nothing if it does, and say what is missing otherwise
- [X] T080 Run `bondstone update --restore`, `bondstone check --base=bondstone-v01 --trailer 'Spec-Impact: [CAP-output] the JSON of packs and update gains the keys that CMD-packs and CMD-update give, and the new problems of git sources get their hints'` and `bondstone check` at the root, and the check of the example as `scripts/verify.sh` runs it, with the engine and the library installed into a scratch prefix as AGENTS.md says. Fix what they report in the documents, in `docs/`, `specs/*/spec.md` or `example/docs/`, by an offered fix, or by running `bondstone gen`, until both report no error and no warning, every feature of `specs/` included, but what the Documents phase and finish resolve: requirements of this build that are planned while their code is tagged, ADR-068 to ADR-071 proposed, and this feature, implemented and in no release. A `starter/living-specs-updated` or `starter-cli/references-updated` on a capability or a command that this build does not modify, but CAP-output under the agreed trailer, means a region tagged for it was edited: undo that edit, or bring it to the user. Commit the edits of `internal/diag/json.go` and `checks.go` with that trailer, if no commit carries it yet. Never add a severity, `ignore`, a waiver, a known violation, another trailer or a `not-documents` entry, and never run `bondstone update` or `bondstone baseline`, to make the check pass: ask the user instead (depends on T073, T074, T078)
- [X] T081 Run the tests, the commands and the expectations of `specs/014-sources/quickstart.md`, the steps by hand on scratch repositories included, then `scripts/verify.sh bondstone-v01` and `scripts/verify.sh` without an argument. Both pass, but for what T080 leaves to the Documents phase and finish; the working tree holds no file that the runs wrote (depends on T073–T080)

---

## Phase 11: Documents (always last)

**Purpose**: The living docs say what was built. There is one task per node that the frontmatter of spec.md names, CAP-adoption and REQ-ADO-013 included since T038. The bondstone finish command runs after the last task and is no task itself; it lists the feature in the planned release, and accepts ADR-068, ADR-069, ADR-070 and ADR-071 only when the user agrees. ADR-010, ADR-012 and ADR-033 are accepted already.

The implementing tasks above tagged the code of every requirement. Statuses move with `bondstone status <id> <status>`, from a binary built and installed into a scratch prefix as AGENTS.md says, with `-C` at the root of this repository: `planned` to `active` for REQ-CMP-014 to REQ-CMP-017, whose capability CAP-components is active already. Every command under `delivers-commands` is `experimental` already and stays so. `bondstone status` writes the views each step makes stale; run `bondstone gen` only where the check offers it. Where `bondstone status` refuses, it lists the errors the step would add: fix those, or reopen the task that implements the node, never edit the status by hand to get past it. After each activation, `bondstone check --base=bondstone-v01` reports no `code.uncovered` and no `history.step` for the node; if it reports `code.uncovered`, its code is not tagged, and the task that implements it is reopened. The capabilities and references say what they promise in their own words, citing no section, principle or decision number of `docs/design.md` or `docs/format.md`.

- [X] T082 Update CAP-components in `docs/capabilities/CAP-components.md` so that it says what was built: correct in place every requirement and scenario of REQ-CMP-002, REQ-CMP-005 to REQ-CMP-017 whose wording the implementation showed to be wrong or unclear, such as a line of `update` or `packs`, a message of a source, the count of `--restore`, or the steps of a history
- [X] T083 Update CAP-configuration in `docs/capabilities/CAP-configuration.md` so that it says what was built: REQ-CFG-006 with `sources` among the keys read and *A key this engine does not read* as its script runs; REQ-CFG-009 with a git source among the places a component is loaded from; REQ-CFG-031 with `sources` in a preset
- [X] T084 Update CAP-fixtures in `docs/capabilities/CAP-fixtures.md` so that it says what was built: REQ-FXT-002 and *A git source in a fixture* as its script runs, with the message `pack test` gives
- [X] T085 Update CAP-adoption in `docs/capabilities/CAP-adoption.md` so that it says what was built: REQ-ADO-013 and the scenario of T038 as its script runs, with what counts as the same pin of a component from outside the repository
- [X] T086 Update the reference `docs/cli/CMD-update.md` to match the code: fetching, the three modes, the lines of sources and `fetched`, the counts, the exit statuses of a fetch that fails and a ref that names nothing, the JSON with its keys in order, and its examples as `update` writes them. CMD-update is `experimental` and stays so
- [X] T087 Update the reference `docs/cli/CMD-packs.md` to match the code: the lines `Source:`, a copy from a source, `sources` and `git`, `ref` and `path` in JSON, and its examples as `packs` writes them. Experimental, stays so
- [X] T088 Update the reference `docs/cli/CMD-profile-check.md` to match the code: sources read and checked, a source not pinned or not fetched, and its examples as `profile check` writes them. Experimental, stays so
- [X] T089 Update the reference `docs/cli/CMD-check.md` to match the code: sources read offline at their pins, a source not fetched as an environment error before anything else. Experimental, stays so
- [X] T090 Update the reference `docs/cli/CMD-pack-test.md` to match the code: a fixture with a git source cannot run, and why. Experimental, stays so
- [X] T091 Update the reference `docs/cli/CMD-gen.md` to match the code: sources read offline at their pins, never fetched. Experimental, stays so
- [X] T092 Update the reference `docs/cli/CMD-context.md` to match the code, as T091 says for `gen`. Experimental, stays so
- [X] T093 Update the reference `docs/cli/CMD-new.md` to match the code, as T091 says. Experimental, stays so
- [X] T094 Update the reference `docs/cli/CMD-status.md` to match the code, as T091 says. Experimental, stays so
- [X] T095 Update the reference `docs/cli/CMD-supersede.md` to match the code, as T091 says. Experimental, stays so
- [X] T096 Update the reference `docs/cli/CMD-waive.md` to match the code, as T091 says. Experimental, stays so
- [X] T097 Update the reference `docs/cli/CMD-baseline.md` to match the code, as T091 says. Experimental, stays so
- [X] T098 Update the reference `docs/cli/CMD-report.md` to match the code, as T091 says. Experimental, stays so
- [X] T099 Update the reference `docs/cli/CMD-rules.md` to match the code, as T091 says. Experimental, stays so
- [X] T100 Update the reference `docs/cli/CMD-explain.md` to match the code, as T091 says. Experimental, stays so
- [X] T101 Activate REQ-CMP-014 in `docs/capabilities/CAP-components.md` with `bondstone status REQ-CMP-014 active`; T009, T029 and T030 tagged its code
- [X] T102 Activate REQ-CMP-015 with `bondstone status REQ-CMP-015 active`; T014 and T032 tagged its code
- [X] T103 Activate REQ-CMP-016 with `bondstone status REQ-CMP-016 active`; T009, T015 and T040 tagged its code
- [X] T104 Activate REQ-CMP-017 with `bondstone status REQ-CMP-017 active`; T009, T061 and T062 tagged its code
- [X] T105 REQ-CMP-002 is active already. Check that the collection and the search order of sources carry `bondstone: REQ-CMP-002` (T016), and that `firstFitting`, `settle` and `finishComponent` keep theirs, and leave its status
- [X] T106 REQ-CMP-005 is active already. Check that reading an entry of `sources` in `.bondstone/pins.yaml` carries `bondstone: REQ-CMP-005` (T031), and `readPins` its own, and leave its status
- [X] T107 REQ-CMP-006 is active already. Check that the checks of a source not pinned and of a pin from another place, and the silence while a source cannot be read, carry `bondstone: REQ-CMP-006` (T046, T047), and leave its status
- [X] T108 REQ-CMP-007 is active already. Check that the checks of a source not fetched and of a source's component that differs carry `bondstone: REQ-CMP-007` (T046), and leave its status
- [X] T109 REQ-CMP-008 is active already. Check that `Name()`, `PlanSources` and the lines of sources carry `bondstone: REQ-CMP-008` (T009, T033, T034), and leave its status
- [X] T110 REQ-CMP-009 is active already. Check that the sources that a name concerns carry `bondstone: REQ-CMP-009` (T055), and leave its status
- [X] T111 REQ-CMP-010 is active already. Check that `FetchPinned` and the `fetched` lines carry `bondstone: REQ-CMP-010` (T052, T054), and the region of `--restore` its own, and leave its status
- [X] T112 REQ-CMP-011 is active already. Check that the region of `internal/cli/update.go` that stops an update carries `bondstone: REQ-CMP-011`, unchanged in place (T056), and leave its status
- [X] T113 REQ-CMP-012 is active already. Check that `Encode` still carries `bondstone: REQ-CMP-012` (T033), and leave its status
- [X] T114 REQ-CMP-013 is active already. Check that the lines of sources carry `bondstone: REQ-CMP-013` (T065), and `Catalogue` and `PinState` theirs, and leave its status
- [X] T115 REQ-CFG-006 in `docs/capabilities/CAP-configuration.md` is active already. Check that the region of `internal/config/profile.go` that reads `sources` carries `bondstone: REQ-CFG-006` (T030), and leave its status
- [X] T116 REQ-CFG-009 is active already. Check that `loadComponent` and `noCopy` carry `bondstone: REQ-CFG-009` (T041), and leave its status
- [X] T117 REQ-CFG-031 is active already. Check that `presetManifest` carries `bondstone: REQ-CFG-031` (T030), and leave its status
- [X] T118 REQ-FXT-002 in `docs/capabilities/CAP-fixtures.md` is active already. Check that `NeverFetched` carries `bondstone: REQ-FXT-002` (T069), and the reader of a fixture its own, and leave its status
- [X] T119 REQ-ADO-013 in `docs/capabilities/CAP-adoption.md` is active already. Check that `inUse` and `pinnedAlike` in `internal/known/adopts.go` carry `bondstone: REQ-ADO-013`, unchanged in place (T042), and leave its status

---

## Phase 12: Audit before verification

**Purpose**: The gaps that the audit of the build against section 4.8 of `docs/design.md` found, closed in this build.

- [X] T120 CI fails on Windows in *CRLF, a byte-order mark and git's conversions count for nothing* of REQ-CMP-016: `update-ref` cannot write `refs/bondstone/<commit>.lock` in the bare repository of a source, `Filename too long`, since its path passes 260 characters below a long working folder. Run every git command on a bare repository of a source, and its `init --bare`, with `-c core.longpaths=true` (`repo.LongPaths`, `repo.BareCommand`, `ensure` in `internal/sources/fetch.go`), which Git for Windows needs and every other git ignores; hold it with `TestBareCommandLongPaths` in `internal/repo/tree_test.go`, and list it in AGENTS.md and contracts/git.md
- [X] T121 The `summary` of `docs/cli/CMD-packs.md`, and so the command reference that `bondstone gen` writes, names the git sources too
- [X] T122 `testdata/scripts/acceptance-9-without-network.txtar` runs every command but an update without the source: `new`, `status`, `supersede`, `waive`, `baseline` and `pack test` too; and holds with `GIT_TRACE` that none of them runs `ls-remote` or `fetch` or reaches the source, which the update at its end does
- [X] T123 Principle 5 for what a source holds: REQ-CMP-016 says that a file of a source that is not UTF-8 is a `config.invalid` error, with the scenario *A file that is not UTF-8* and its script `testdata/scripts/req-cmp-016-a-file-that-is-not-utf-8.txtar`

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: No dependencies. T001 to T005 in parallel.
- **Foundational (Phase 2)**: Depends on Setup; blocks every user story. The tests T006, T007 and T008 in parallel; then T009, T010 and T011 in parallel; T012 and T013 beside them; T014 after T009 and T012; T015 after T010, T011 and T014; T016 → T017 → T018.
- **User Stories (Phases 3–9)**: In priority order. US1 first, since every other story needs a source listed, fetched and pinned. US2 needs US1's reading of `sources` and pins (T030, T031). US3 needs US1's pins of sources. US4 needs US1's `Fetch` and update and US3's `VerifyPins`. US5 needs US1's and US4's fetches. US6 needs US3's `PinState`. US7 needs US3's `VerifyPins` and the foundational `checkRepoWith`.
- **Polish (Phase 10)**: Depends on every user story. T071 first; T073, T075 and T079 in parallel; T074 after T072; T076 → T077 → T078; T080 after T073, T074 and T078; T081 last.
- **Documents (Phase 11)**: Depends on Polish. The updates of capabilities and references come first; then REQ-CMP-014 to REQ-CMP-017 are activated in order, and the active requirements checked.

### User Story Dependencies

- **US1 (P1)**: After Foundational. *Offline after the update* passes after US3 and US4.
- **US2 (P2)**: After US1 (T030, T031). T038 designs before T039 and T042.
- **US3 (P3)**: After US1 (T031, T034).
- **US4 (P4)**: After US1 (T032, T034) and US3 (T046).
- **US5 (P5)**: After US1 (T032) and US4 (T052).
- **US6 (P6)**: After US3 (T046).
- **US7 (P7)**: After US3 (T046) and Foundational (T017).

### Within Each User Story

- Tests are written first and fail before the implementation.
- In `internal/sources/`: the name and identity before the store; the store before `Open` and `Fetch`; `Fetch` before `FetchPinned`; git's command before its environment without a prompt and `Redact`.
- In `internal/config/`: the policy and the collection of sources before reading `sources`; reading `sources` before the pins of sources; the pins before `VerifyPins`; `VerifyPins` before `PinState` of a source and the lines of `packs`.
- In `internal/cli/update.go`: fetching and pinning before `--restore`, names and the stop of REQ-CMP-011.
- In `internal/diag/`: the text and JSON of `update` (T034) before `fetched` (T054); the hints of new problems with the task that reports them.
- The run of a story's scripts closes it.

### Parallel Opportunities

- Setup: T001 to T005.
- Foundational: the tests T006 to T008; `AtTree` (T010) and `FromFiles` (T011) beside the name of a source (T009).
- Every test task marked [P] within a story: each is a file, or a set of files, of its own.
- In US1, `CheckURL` (T029), `Fetch` (T032) and the pins (T033), in three packages.
- In US4, `FetchPinned` (T052) beside the scripts.
- US5's tests beside US6 and US7, in other files.
- Polish: T073, T075 and T079 beside each other.

---

## Parallel Example: User Story 1

```bash
# Write the unit tests and scripts of User Story 1 together:
Task: "Write unit tests in internal/sources/check_test.go"
Task: "Write unit tests in internal/sources/fetch_test.go"
Task: "Write unit tests in internal/pins/pins_test.go"
Task: "Write unit tests in internal/config/sources_test.go and pins_test.go"
Task: "Write the five scripts of REQ-CMP-014"
Task: "Write the seven scripts of REQ-CMP-015"
Task: "Write the six new scripts of REQ-CMP-008"

# Then the implementation, in different packages:
Task: "CheckURL, CheckRef and CheckPath in internal/sources/check.go"
Task: "Fetch in internal/sources/fetch.go"
Task: "Encode, Plan and PlanSources in internal/pins/"
```

## Parallel Example: Foundational

```bash
# Independent parts in different packages:
Task: "AtTree in internal/repo/tree.go"
Task: "FromFiles and the reader of Library.Read in internal/library/library.go"
Task: "ID, Name and Prefix in internal/sources/source.go"
```

---

## Implementation Strategy

### MVP First (User Story 1 Only)

1. Complete Phase 1: Setup.
2. Complete Phase 2: Foundational.
3. Complete Phase 3: User Story 1.
4. **Stop and validate**: on scratch repositories, a profile with `sources: [{git: "file://<abs>/team", ref: v1}]` is checked, `bondstone update` fetches and pins the source and its components, and `bondstone profile check` reads them offline and reports nothing.

### Incremental Delivery

1. Setup and Foundational: a source reads as a library from the folder of fetched sources; the loader would search it.
2. US1: list, fetch and pin (MVP).
3. US2: the search order, reading below the path, problems of a source's component; REQ-ADO-013 with a git source.
4. US3: every source and component pinned from where it is taken, and verified offline.
5. US4: `--restore` in a new clone, and named updates.
6. US5: no prompt, no user info.
7. US6: `packs` with sources.
8. US7: fixtures never fetch.
9. Polish: acceptance 9, the profile's comment, verify.sh, the documents, the companion.
10. Documents: REQ-CMP-014 to REQ-CMP-017 active with `bondstone status`, then `/speckit-bondstone-finish`.

---

## Notes

- [P] tasks touch different files and depend on no incomplete task.
- [Story] maps a task to its user story for traceability.
- Only `bondstone update` reaches the network, and `--restore` only to fetch a pinned commit that is missing; no other command, test included, ever reaches anything but a `file://` repository or the harness's `gitserve` on `127.0.0.1`.
- Never weaken the configuration to make a check pass, by a severity, a waiver, a known violation or a trailer the user has not agreed to; the only trailer agreed is the `Spec-Impact: [CAP-output]` above. Never run `bondstone update` on this repository or its example without the user; `bondstone update --restore` moves nothing. A component of `library/` changes, and is pinned again here and in `example/`, only with the user's agreement. Neither this repository nor the example lists a source.
- Never write or edit a view or `.bondstone/pins.yaml` by hand outside a script's archive: the editing commands, `bondstone gen` and `bondstone update` write them.
- Tag text stays in fixture files under `testdata/` or `fixtures/`; no requirement of this build lacks code of its own.
- No git command or option that git 2.25 lacks; the new ones are those of contracts/git.md, which AGENTS.md lists (T075).
- Commit after each task or logical group.
