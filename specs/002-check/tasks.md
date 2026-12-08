---

description: "Task list for the feature Check"
---

# Tasks: Check

**Input**: Design documents from `specs/002-check/`

**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/cli-check.md, quickstart.md

**Tests**: Requested. Every scenario of every requirement under `delivers` has one test. Most are testscript scripts named `testdata/scripts/req-<cap>-<nnn>-<scenario>.txtar` that write a whole repository, run `git init` and run the real binary (research R11). Their first two lines are `# bondstone: <requirement>` and `# Scenario: <name>`, exactly as the capability writes them. The scenario that is about this repository is a Go test. So are the two scenarios of REQ-OUT-005 about the engine's list of checks and its hints. This covers the 83 scenarios of REQ-DOC-001 to REQ-DOC-014. It also covers the scenarios of the active requirements this build changes: REQ-OUT-002 gains `node` and `detail` and the scenario *A problem of a document as data*; REQ-OUT-004 gains the scenario *Violations fail*; REQ-OUT-005 gains the checks of documents and the scripts `req-doc-*`. Go test files carry no tag text, neither in comments nor in strings.

**Code tags**: A task that implements a requirement puts `// bondstone: <id>` on the line above the function or block that does what the requirement says: the check, the reading rule, the renderer. Code that only wires parts together gets no tag. That covers the command dispatch, the five steps of `documents.Check` calling each other, the lookups of the model, the goldmark wrapper and the test harness. A later build that wires in rules, code tags or a base then touches no earlier requirement. `CMD-check` is tagged on the function that runs `check`.

**Organization**: One phase per user story of spec.md. Most scenarios need complete documents, so a script written in an early story can pass only once the checks it relies on exist. Each story's checkpoint says which scripts pass then.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies on incomplete tasks)
- **[Story]**: The user story the task belongs to (US1 to US9)

## Path Conventions

A single Go module at the root of the repository, laid out as plan.md shows: `cmd/bondstone/`, `internal/<package>/`, `testdata/scripts/`.

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: The one new dependency.

- [X] T001 Add `github.com/yuin/goldmark` to `go.mod` and `go.sum` at its latest release (`go get github.com/yuin/goldmark@latest`, then `go mod tidy`). It is only used through its default parser with no extension (research R1)

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Packages that only carry data, wrap a library or wire parts together. None of this code implements a requirement, so none of it is tagged.

**⚠️ CRITICAL**: No user story work can begin until this phase is complete

- [X] T002 [P] Extend `internal/diag/diag.go` with data only, no rendering yet. Add `Diagnostic.Node` and `Diagnostic.Detail` (data-model.md `Diagnostic.Node`, `Diagnostic.Detail`; both `*string`, nil for every diagnostic of the configuration), the type `Checked` (data-model.md `Checked.Documents`, `Checked.Items`) and `Report.Checked` (data-model.md `Report.Checked`: nil unless `check` ran with no error in the configuration)
- [X] T003 [P] Create `internal/markdown/markdown.go`, the only importer of goldmark (research R1). `Parse(text string) Doc` returns `Doc.Blocks` and `Doc.Code` (data-model.md `Doc.Blocks`, `Doc.Code`). `Block` holds `Block.Kind`, `Block.Start`, `Block.End`, `Block.Level`, `Block.Text` and `Block.Lines`, and only top-level blocks are kept. A heading's `Text` is the raw content between the `#` marks or above a setext underline. `Line` holds `Line.Start` and `Line.Text`. `Range` holds `Range.Start` and `Range.End` for every fenced or indented code block and every code span, at any depth. Offsets are into the text given. Write the unit table `internal/markdown/markdown_test.go`. It covers ATX and setext headings with their levels and text. It shows that headings inside a fenced block, an indented block, a block quote or a list are not top level. It covers paragraph lines with their start offsets, the code ranges of fences, indented code and spans, and an unclosed fence that runs to the end
- [X] T004 [P] Add the lookups of research R5 to `internal/config/lookup.go`: `Model.DocumentType`, `Model.LinksFrom`, `Model.LinksTo`, `Model.ItemTypesOf` and `Model.Allows`, computed once after `Load` from the index and the role holders. Add `Type.FirstStatus` in `internal/config/lifecycle.go` (data-model.md `Type.FirstStatus`: empty for a type without a lifecycle). No tag: they resolve names, and the checks that use them are tagged
- [X] T005 Create `internal/documents/check.go` with the types of data-model.md: `Graph` (`Graph.Documents` sorted by path, `Graph.Nodes`, `Graph.ByID`, `Graph.Known`), `Document` (`Document.Path`, `Document.Source`, `Document.Front`, `Document.BodyStart`, `Document.Type`, `Document.Node`, `Document.Items`), `Node` (`Node.ID`, which may be empty, `Node.IDPlace`, `Node.Type`, `Node.Document`, `Node.Item`, `Node.Heading`, `Node.Status`, `Node.StatusPlace`, `Node.StatusKnown`, `Node.Fields`, `Node.Links`), `LinkUse` (`LinkUse.Link`, `LinkUse.Key`, `LinkUse.Targets`) and `Target` (`Target.ID`, `Target.Place`). Add `Check(repo, model) (diags, checked)`, which runs the five steps of data-model.md, find, read, fill, derive and across the graph, as empty functions in the files plan.md names. Wiring only, no tag (depends on T002)
- [X] T006 In `internal/cli/`, add the one command function that `check` and `profile check` share (research R10). It parses `--format` and `-C`, runs, and writes the report, and takes the command's name and what it runs as arguments. Move `profile check` onto it, keeping its tags where they are. Dispatch `check` to a stub `runCheck` in `internal/cli/check.go`. Following contracts/cli-check.md, a command line that cannot be parsed gives the hint `check takes --format text|json and -C <dir>.`, and no command or an unknown one gives the hint `The commands are: check, profile check.`. Every `req-cfg-*` and `req-out-*` script still passes
- [X] T007 [P] Write the Go test `internal/cli/cli_test.go` for the command line of contracts/cli-check.md. `check --frmat json` writes nothing to standard output, names `--frmat` and gives the hint of T006 on standard error, and exits 3. `bondstone` alone and `bondstone nosuch` give the hint `The commands are: check, profile check.` and exit 3

**Checkpoint**: `go build ./...` and `go test ./...` pass; `bondstone check` runs and reports nothing.

---

## Phase 3: User Story 1 - Find the documents, tell their types and say how the check ended (Priority: P1) 🎯 MVP

**Goal**: `check` checks the configuration and stops on an error. Otherwise it finds the documents as git sees them, reads their frontmatter, loads each as its type or reports why it cannot, and ends with the count and an exit status that tells violations apart.

**Independent Test**: The scenarios of REQ-DOC-001, REQ-DOC-002, REQ-DOC-004, REQ-DOC-005 and REQ-OUT-004 *Violations fail*.

### Tests for User Story 1 ⚠️

> **NOTE: Write these tests FIRST, ensure they FAIL before implementation**

- [X] T008 [P] [US1] Write the scripts for REQ-DOC-001, one per scenario. `testdata/scripts/req-doc-001-nothing-wrong.txtar` uses `cmp` against the two expected lines. `req-doc-001-wrong-configuration-stops-the-check.txtar` expects no `Checked` line and status 2. The other three are `req-doc-001-violations-fail.txtar` (JSON with `checked` `{"documents": 2, "items": 0}`, status 1), `req-doc-001-warnings-do-not-fail.txtar` and `req-doc-001-items-are-counted.txtar`. Each fixture copies the `adr` or `capability` pack of `library/` that its scenario names
- [X] T009 [P] [US1] Write the scenario *This repository* of REQ-DOC-001 as `TestDocumentsOfThisRepository` in `cmd/bondstone/repository_test.go`. Give `checkThisRepository` the command to run as an argument. The new test runs `check --format json -C <root>` and expects no diagnostic, outcome `ok` and exit status 0. `TestThisRepository` and `TestRulesOfThisRepository` keep running `profile check`, since they are the scenarios of REQ-CFG-028 and REQ-CFG-023. The test fails until T054
- [X] T010 [P] [US1] Write the scripts for REQ-DOC-002:
  - `testdata/scripts/req-doc-002-managed-folders-and-places.txtar`
  - `req-doc-002-not-documents.txtar`, with two trees, one with `not-documents` and one without
  - `req-doc-002-generated-files.txtar`, with two trees, where `crlf` and `bom` change the copy
  - `req-doc-002-ignored-and-not-tracked.txtar`, which runs again after `exec git add -f docs/adr/draft.md`
  - `req-doc-002-other-excludes-do-not-count.txtar`, which writes `.git/info/exclude` after `git init` and sets `core.excludesFile` with `exec git config --global`, as `req-cfg-003-other-excludes-do-not-count.txtar` does
  - `req-doc-002-another-repository.txtar`, where `docs/example/` holds `.bondstone/profile.yaml`. The submodule `docs/vendor/` is made with `exec git -C docs/vendor init`, `add`, `commit` and then `exec git add docs/vendor`, which records a gitlink
  - `req-doc-002-case-counts.txtar`
  - `req-doc-002-a-symbolic-link.txtar`, where the harness command `gitlink` records the link
- [X] T011 [P] [US1] Write the scripts for REQ-DOC-004: `testdata/scripts/req-doc-004-no-frontmatter.txtar`, `req-doc-004-not-closed.txtar`, `req-doc-004-not-valid-yaml-or-not-a-mapping.txtar` and `req-doc-004-what-yaml-may-not-hold.txtar` (four decisions, one error each)
- [X] T012 [P] [US1] Write the scripts for REQ-DOC-005: `testdata/scripts/req-doc-005-no-type-one-place.txtar`, `req-doc-005-no-type-two-places.txtar`, `req-doc-005-two-types-in-one-folder.txtar`, `req-doc-005-unknown-type.txtar`, `req-doc-005-ambiguous-type.txtar`, `req-doc-005-misplaced.txtar` (the message names `docs/adr/{id}-{slug}.md`) and `req-doc-005-untyped.txtar`
- [X] T013 [P] [US1] Write the new scenario of REQ-OUT-004 as `testdata/scripts/req-out-004-violations-fail.txtar`. It expects status 1 with both diagnostics listed. Then `cp` writes a version with the section added, and the script expects the warning alone and status 0
- [X] T014 [P] [US1] Write the unit table `internal/config/paths_test.go` for `PathGlob.Match` (ADR-032, research R2). It covers `*` within one folder, `**` across zero or more whole folders, and `?`. It checks that `.`, `+`, `(`, `[` and `{` stand for themselves, that case counts, and that an NFC and an NFD spelling of `é` do not match each other

### Implementation for User Story 1

- [X] T015 [US1] In `internal/repo/repo.go`, list the whole working tree in `Open`, with the same two `git ls-files` calls and no pathspec (research R2). Add `Entry.Gitlink` (data-model.md `Entry.Gitlink`: mode `160000`, nothing listed below it), `Repo.Others` (data-model.md `Repo.Others`: submodules, untracked repositories listed as `dir/`, and folders below the root that hold `.bondstone/profile.yaml`; sorted) and `Repo.InOther`. Tag the code that finds other repositories with `// bondstone: REQ-DOC-002`. `config.Load` still reads only the files under `.bondstone/` that it read before, so every `req-cfg-*` script passes unchanged
- [X] T016 [P] [US1] Implement `PathGlob.Match` in `internal/config/paths.go` as ADR-032 and research R2 say: the glob is compiled once into a regular expression and compared with the path as bytes. Implement `PathPattern.InPlace` in `internal/config/pathpattern.go`: the folder part of a type's `path` matches, with `{id}` and `{slug}` each matching one or more characters but `/`. Tag both with `// bondstone: REQ-DOC-002`
- [X] T017 [US1] Implement the step *find* in `internal/documents/find.go`. A candidate is a `.md` path of the file set that is not below `Repo.Others` and not matched by a glob of `not-documents`. It must also lie below a folder of `managed` or in the place of a document type. Skip a file whose first line, after a byte-order mark, starts with `<!-- Generated by bondstone `. Report an entry that is a symbolic link as `document.unreadable`, saying that bondstone does not follow symbolic links. Tag the function with `// bondstone: REQ-DOC-002`
- [X] T018 [US1] Implement reading the frontmatter in `internal/documents/read.go` (research R3). A first line other than `---` is `document.no-frontmatter` at the file. A frontmatter with no closing `---` is `document.unreadable` at the opening line, saying that it starts on line 1 and is not closed. The YAML is parsed by `yamlx.Parse` from the document's own text up to the closing line, with the opening `---` blanked. Each diagnostic in its scratch sink is reported again as `document.unreadable` at the same place and with the same message, and a root that is not a mapping is `document.unreadable` too. Such a document is not loaded (data-model.md `Document.Front`: a mapping). Tag with `// bondstone: REQ-DOC-004`
- [X] T019 [US1] Implement telling the type in `internal/documents/read.go` with `Model.DocumentType` and `PathPattern.InPlace`. Report `document.no-type` (naming the implied type, or every type whose place it is in), `document.unknown-type` (naming the document types in use, or saying that the name is an item type), `document.ambiguous-type` (naming the qualified types), `document.misplaced` (naming the type's `path`) and `document.untyped`, at the places of contracts/cli-check.md. Load a document only as REQ-DOC-005 says. Tag with `// bondstone: REQ-DOC-005`
- [X] T020 [P] [US1] Add `document.unreadable`, `document.no-frontmatter`, `document.no-type`, `document.unknown-type`, `document.misplaced`, `document.ambiguous-type` and `document.untyped` to `diag.Checks` in `internal/diag/checks.go`, as constants such as `diag.DocumentNoType`, each with its default severity `error` and its explanation (when it fires, why, how to fix) (research R10). Give each diagnostic that T017–T019 create a hint written for its case
- [X] T021 [US1] Make `check` work end to end:
  - In `runCheck` in `internal/cli/check.go`, run `config.Load` first. While it gives an error, report its diagnostics alone with no `checked`. Otherwise run `documents.Check` and report its diagnostics together with the warnings of the configuration. Tag that function with `// bondstone: CMD-check`, and the block that stops on an error in the configuration with `// bondstone: REQ-DOC-001`
  - In `internal/documents/check.go`, count the loaded documents and items (data-model.md `Checked.Documents`, `Checked.Items`), and tag the count with `// bondstone: REQ-DOC-001`
  - Write the line `Checked <n> documents and <m> items.`, with `1 document` and `1 item` in the singular, before the summary in `internal/diag/report.go`. Write `checked` after `summary` in `internal/diag/json.go`, in the key order of contracts/cli-check.md. Tag both with `// bondstone: REQ-DOC-001`
  - The outcome and exit status come from the existing code tagged `REQ-OUT-004`, which needs no new tag

**Checkpoint**: All scripts of REQ-DOC-002 and REQ-DOC-004 pass, and these others: `req-doc-001-nothing-wrong`, `req-doc-001-wrong-configuration-stops-the-check`, and every script of REQ-DOC-005 except `no-type-one-place`, which needs `field.missing` (US5). `req-doc-001-violations-fail`, `-warnings-do-not-fail` and `req-out-004-violations-fail` pass from US5 on, `req-doc-001-items-are-counted` from US6 on, and `TestDocumentsOfThisRepository` after T054.

---

## Phase 4: User Story 2 - Read text alike on every machine (Priority: P2)

**Goal**: LF and CRLF copies, with or without a byte-order mark, give the same graph, diagnostics and places. A file that is not UTF-8 is reported, not misread.

**Independent Test**: The scenarios of REQ-DOC-003.

### Tests for User Story 2 ⚠️

- [X] T022 [P] [US2] Write the scripts for REQ-DOC-003. Each script that compares holds two trees `lf/` and `crlf/`, turns the documents of the second into CRLF with a byte-order mark using the harness commands `crlf` and `bom`, and `cmp`s the outputs. It also checks that each output holds the diagnostics its scenario names, so that it cannot pass on two empty outputs:
  - `testdata/scripts/req-doc-003-crlf-and-a-byte-order-mark-read-alike.txtar`
  - `req-doc-003-places-do-not-move.txtar` (`6:1` and `2:5` in both)
  - `req-doc-003-mixed-line-endings.txtar`, where `mixedeol` changes the copy
  - `req-doc-003-no-cr-in-values.txtar`, using `crlf`
  - `req-doc-003-not-utf-8.txtar`, using `latin1`, with status 1
  - `req-doc-003-utf-16-with-a-byte-order-mark.txtar`, using `utf16le`

### Implementation for User Story 2

- [X] T023 [US2] Add one function to `internal/documents/read.go` that reads the bytes of a file of the file set into a `text.Source`. Documents use it, and so do the files that a derived status reads (US8). It strips the byte-order mark without counting it as a column, and reads CRLF and a lone CR as LF with places unchanged, through `text.Source` as the configuration does. Text that is not valid UTF-8, a UTF-16 byte-order mark included, is `document.unreadable` saying that the file is not UTF-8, and the document is not loaded. Tag it with `// bondstone: REQ-DOC-003`

**Checkpoint**: `req-doc-003-not-utf-8` and `req-doc-003-utf-16-with-a-byte-order-mark` pass. The scripts that compare copies pass once the checks they show exist: `places-do-not-move` from US5 on, `no-cr-in-values` from US6 on, and `crlf-and-a-byte-order-mark-read-alike` and `mixed-line-endings` from US7 on.

---

## Phase 5: User Story 3 - Report each problem on its node, as text and as data (Priority: P3)

**Goal**: Every problem of a document points to what it concerns, carries its node and detail as data, and no problem is reported that only follows from another one.

**Independent Test**: The scenarios of REQ-DOC-014 and REQ-OUT-002.

### Tests for User Story 3 ⚠️

- [X] T024 [P] [US3] Write the scripts for REQ-DOC-014: `testdata/scripts/req-doc-014-places.txtar` (the three lines start as the scenario says), `req-doc-014-node-and-detail-as-data.txtar` and `req-doc-014-a-document-that-is-not-loaded.txtar` (only two diagnostics, both with `node` `null`, and no `link.broken`)
- [X] T025 [P] [US3] Write the new scenario of REQ-OUT-002 as `testdata/scripts/req-out-002-problem-of-a-document-as-data.txtar` (`command` `"check"`, `node` `"ADR-001"`, `detail` `"Consequences"`, `line` and `column` `null`, status 1). Change `testdata/scripts/req-out-002-wrong-configuration-as-data.txtar` so that it also expects `node` and `detail` to be `null`. Update every other script whose expected JSON output lacks `node` and `detail`, which `grep -l '"fix"' testdata/scripts` finds

### Implementation for User Story 3

- [X] T026 [US3] Write `node` and `detail` after `fix` in every diagnostic in `internal/diag/json.go`, as `null` when nil (data-model.md `Diagnostic.Node`, `Diagnostic.Detail`), for `check` and `profile check` alike. Keep the renderer's tag `// bondstone: REQ-OUT-002`, adding it if the renderer lacks it
- [X] T027 [US3] In `internal/documents/report.go`, add the one way the documents package creates a diagnostic. It takes the place of a key, a value, a field-block line, an item heading or a placeholder, or the file when something is missing. It also takes the node's id, or nil for a document that is not loaded, and the detail of the rule that REQ-DOC-014 lists (contracts/cli-check.md for the rest). Add `Graph.Known` (data-model.md `Graph.Known`: the ids that documents not loaded state or that their places name), filled by the read step, so that no later check reports on them (research R7). Tag the constructor and the filling of `Known` with `// bondstone: REQ-DOC-014`. Move the diagnostics of T017–T019 and T023 onto it

**Checkpoint**: `req-out-002-wrong-configuration-as-data` and every older script pass with `node` and `detail`. `req-doc-014-*` and `req-out-002-problem-of-a-document-as-data` pass once their checks exist (US5, US7).

---

## Phase 6: User Story 4 - Check ids and where documents live (Priority: P4)

**Goal**: Every node has an id that fits its type and that no other node has, and every document lives where its id says.

**Independent Test**: The scenarios of REQ-DOC-006.

### Tests for User Story 4 ⚠️

- [X] T028 [P] [US4] Write the scripts for REQ-DOC-006: `testdata/scripts/req-doc-006-ids-that-fit.txtar`, `req-doc-006-no-id.txtar` (no `link.broken`), `req-doc-006-ids-that-do-not-fit.txtar` (four `id.format`, with the values of `{version}` and `{document.code}`), `req-doc-006-not-where-the-place-says.txtar`, `req-doc-006-the-slug-is-not-checked.txtar` and `req-doc-006-used-twice.txtar` (four `id.duplicate`, each naming the other's place)
- [X] T029 [P] [US4] Write the unit table `internal/config/patterns_test.go` for the compiled patterns of research R6. For `IDPattern.Match`, it covers `{n:3}` with three and more digits, `{slug}`, `{version}` and `{document.code}`, and `checked` false when a field has no value. For `PathPattern.Fits` and `PathPattern.IDFrom`, it covers the id filled in, any slug, and the id that a place names

### Implementation for User Story 4

- [X] T030 [P] [US4] Implement `IDPattern.Match` in `internal/config/idpattern.go` as research R6 says (data-model.md `IDPattern.Match`: `checked` is false when a field it needs has no readable value). Tag it with `// bondstone: REQ-DOC-006`
- [X] T031 [P] [US4] Implement `PathPattern.Fits` and `PathPattern.IDFrom` in `internal/config/pathpattern.go` as research R6 says. Tag both with `// bondstone: REQ-DOC-006`
- [X] T032 [US4] Implement the ids in `internal/documents/ids.go` (data-model.md `Node.ID`: may be empty). A document without an id is `id.missing` at the file and is checked further with the id that its place names (`IDFrom`). An id that does not fit is `id.format`, giving the pattern and the values of the fields it uses, and it is not checked when `checked` is false. A path that does not fit is `id.place`, naming the path the id should have with `{slug}`. Every node of an id used more than once is `id.duplicate`, naming the places of the others, with the id as detail. Fill `Graph.ByID` with documents and items. Register `id.missing`, `id.format`, `id.place` and `id.duplicate` in `internal/diag/checks.go` with explanations and hints. Tag the checks with `// bondstone: REQ-DOC-006`

**Checkpoint**: All scripts of REQ-DOC-006 pass, except the parts about items, which pass from US6 on.

---

## Phase 7: User Story 5 - Check fields, sections and placeholders (Priority: P5)

**Goal**: Each document has the fields and sections its type asks for, with values that fit, and placeholders left from scaffolding are reported.

**Independent Test**: The scenarios of REQ-DOC-007, REQ-DOC-008 and REQ-DOC-010.

### Tests for User Story 5 ⚠️

- [X] T033 [P] [US5] Write the scripts for REQ-DOC-007: `testdata/scripts/req-doc-007-missing-fields.txtar`, `req-doc-007-an-unknown-key.txtar`, `req-doc-007-an-inverse.txtar` (the message says to write `supersedes: ADR-001` in `ADR-002`), `req-doc-007-values-that-do-not-fit.txtar` (five `field.invalid`), `req-doc-007-text-stays-as-written.txtar`, `req-doc-007-one-value-or-many.txtar` and `req-doc-007-a-status-that-is-derived.txtar`
- [X] T034 [P] [US5] Write the scripts for REQ-DOC-008: `testdata/scripts/req-doc-008-a-missing-section.txtar`, `req-doc-008-a-section-with-only-blank-lines.txtar` (two trees, `crlf` and `bom` on the copy, both reporting `Context`) and `req-doc-008-headings-that-do-not-count.txtar`
- [X] T035 [P] [US5] Write the scripts for REQ-DOC-010: `testdata/scripts/req-doc-010-in-the-first-status.txtar` (status 0), `req-doc-010-after-the-first-status.txtar` (status 1), `req-doc-010-a-type-without-a-lifecycle.txtar`, `req-doc-010-over-several-lines.txtar` (one diagnostic at line 12) and `req-doc-010-not-placeholders.txtar`

### Implementation for User Story 5

- [X] T036 [US5] Implement the fields of a document in `internal/documents/fields.go` as research R4 says. It requires `id`, `type`, `title`, `status` with a lifecycle, `owner` when owned, and the required fields. A key without a value counts as missing. Every other key must be a field of the type or a link from it (`Model.LinksFrom`); link keys are only recognised here, and US7 reads them. Values are read with the readers of `yamlx`, Go's `regexp` for `pattern`, `values`, and one value or a list by `many`. Report `field.missing`, `field.unknown` and `field.invalid`, with the field as detail. For an inverse key, the message names the link to write in the other node (`Model.LinksTo`). For a `status` in a type with a derived status, the message says that its status follows from files. Set `Node.Status`, `Node.StatusPlace` and `Node.StatusKnown` (data-model.md `Node.StatusKnown`: false when the status is missing or invalid). Register `field.missing`, `field.unknown` and `field.invalid` with explanations and hints. Tag the checks with `// bondstone: REQ-DOC-007`
- [X] T037 [US5] Implement the sections in `internal/documents/sections.go`, from the top-level blocks of `markdown.Parse`. Each section of the type must be a level-2 heading whose text is exactly its name, followed by a block other than blank lines before the next heading of level 1 or 2. A missing one is `section.missing` at the file, with the section as detail; the message and hint are those of the reference's example. Register `section.missing`. Tag the check with `// bondstone: REQ-DOC-008`
- [X] T038 [US5] Implement the placeholders in `internal/documents/sections.go`. Every `{{` in the body outside `Doc.Code`, up to the next `}}`, also across lines, is reported at its start. It is a warning while `Node.Status` is `Type.FirstStatus()`, and an error in any other status, in a status that is not known and in a type without a lifecycle (research R7). The message and hint are those of the reference's example. Register `document.placeholder`; its explanation says that it is a warning while the document is in the first status of its lifecycle. Tag the scan with `// bondstone: REQ-DOC-010`

**Checkpoint**: All scripts of REQ-DOC-007, REQ-DOC-008 and REQ-DOC-010 pass, and so do `req-doc-001-violations-fail`, `req-doc-001-warnings-do-not-fail`, `req-doc-005-no-type-one-place`, `req-out-004-violations-fail`, `req-out-002-problem-of-a-document-as-data` and `req-doc-003-places-do-not-move`.

---

## Phase 8: User Story 6 - Read items (Priority: P6)

**Goal**: Items such as requirements are read from their section, with their own ids, fields and statuses, and a malformed item heading is reported.

**Independent Test**: The scenarios of REQ-DOC-009.

### Tests for User Story 6 ⚠️

- [X] T039 [P] [US6] Write the scripts for REQ-DOC-009: `testdata/scripts/req-doc-009-items-and-their-content.txtar` (`Checked 1 document and 2 items.`), `req-doc-009-headings-that-are-no-items.txtar`, `req-doc-009-headings-elsewhere.txtar`, `req-doc-009-a-field-block-that-does-not-fit.txtar`, `req-doc-009-prose-is-no-field-block.txtar` and `req-doc-009-default-status.txtar`

### Implementation for User Story 6

- [X] T040 [US6] Implement items in `internal/documents/items.go`:
  - For each item type of `Model.ItemTypesOf`, read the top-level headings in its `section` at the level of its `heading` pattern. `{id}` is text without spaces and `{title}` is text that is not empty. A heading that does not fit is `document.item-heading`, with the pattern.
  - An item's content runs to the next heading of the same or a higher level.
  - A field block is the first paragraph when its first line matches the expression of research R4. Each of its lines is `key: value` or `field.invalid` at that line, with the line's text as detail (contracts/cli-check.md). Values are parsed by `yamlx` at their own places and checked by the field checks of T036, and link keys are kept for US7.
  - Without `status`, an item has its type's `default`, or it is `field.missing` at its heading.
  - Items go into `Graph.Nodes`, `Graph.ByID` and the count of `checked`. Their ids are checked by T032.
  - Register `document.item-heading`. Tag the reading of headings and field blocks with `// bondstone: REQ-DOC-009`

**Checkpoint**: All scripts of REQ-DOC-009 pass, and so do `req-doc-001-items-are-counted`, `req-doc-003-no-cr-in-values` and the item cases of REQ-DOC-006.

---

## Phase 9: User Story 7 - Check links (Priority: P7)

**Goal**: Links join the nodes into one graph: every target exists, has a type the link allows, and the counts hold.

**Independent Test**: The scenarios of REQ-DOC-011.

### Tests for User Story 7 ⚠️

- [X] T041 [P] [US7] Write the scripts for REQ-DOC-011:
  - `testdata/scripts/req-doc-011-links-that-hold.txtar`
  - `req-doc-011-broken-links.txtar`, whose hint for the path says to write `ADR-001`
  - `req-doc-011-a-target-of-another-type.txtar`
  - `req-doc-011-a-target-by-role.txtar`, with a bridge that gives `bug` the role `change`
  - `req-doc-011-itself.txtar`
  - `req-doc-011-too-few-or-too-many.txtar`
  - `req-doc-011-named-twice.txtar`
  - `req-doc-011-an-ambiguous-link.txtar`
  - `req-doc-011-a-link-of-an-item.txtar`, which reports at the line in the field block

### Implementation for User Story 7

- [X] T042 [US7] Implement links in `internal/documents/links.go`, reading the link keys that T036 and T040 kept, by short or qualified name, into `Node.Links` (data-model.md `LinkUse.Key`, `Target.Place`).
  - A short name that more than one component in use declares from the type is `link.ambiguous`, with the link as detail, and is not read.
  - A value that is not an id or a list of ids, and an id named twice, is `field.invalid`.
  - A target that is no node and not in `Graph.Known` is `link.broken`. When it looks like a path, the hint says to write the id instead, and names that id when the path is the place of a node.
  - A target whose type `Model.Allows` refuses is `link.target-type`, naming the link's `to`.
  - A node that names itself is `link.self`.
  - Fewer distinct targets than `min`, or more than `max`, is `link.count`. It is reported at the key, or at the file or the item's heading when the key is absent.
  - A target that more than one node has is not checked for `link.target-type` or `link.self` (research R7).
  - Register `link.broken`, `link.target-type`, `link.self`, `link.count` and `link.ambiguous`, using the message and hint of the reference's example for `link.broken`. Tag the checks with `// bondstone: REQ-DOC-011`

**Checkpoint**: All scripts of REQ-DOC-011 and REQ-DOC-014 pass, and so do `req-doc-003-crlf-and-a-byte-order-mark-read-alike` and `req-doc-003-mixed-line-endings`.

---

## Phase 10: User Story 8 - Check supersession, with statuses derived from files (Priority: P8)

**Goal**: Replacements form single chains with the right statuses, and a status can follow from files.

**Independent Test**: The scenarios of REQ-DOC-012 and REQ-DOC-013.

### Tests for User Story 8 ⚠️

- [X] T043 [P] [US8] Write the scripts for REQ-DOC-012: `testdata/scripts/req-doc-012-a-chain.txtar`, `req-doc-012-replaced-but-not-superseded.txtar`, `req-doc-012-replaced-twice.txtar`, `req-doc-012-replaced-by-a-final-status.txtar`, `req-doc-012-a-cycle.txtar`, `req-doc-012-superseded-by-nothing.txtar` (a warning, status 0) and `req-doc-012-no-steps-no-final-status.txtar`
- [X] T044 [P] [US8] Write the scripts for REQ-DOC-013 on a test pack with the type `memo` (path `docs/memos/{id}/memo.md`, supersedable with the status `retired`). Each fixture names `docs/memos/*/tasks.md` under `not-documents`, as settled in research R8:
  - `testdata/scripts/req-doc-013-a-file-exists.txtar`, run again after `rm retired.txt` and `git add -A`
  - `req-doc-013-tasks-done.txtar`, with three runs
  - `req-doc-013-tasks-in-code.txtar`
  - `req-doc-013-tasks-with-crlf-and-a-byte-order-mark.txtar`, using `crlf` and `bom`
  - `req-doc-013-the-first-that-holds.txtar`
  - `req-doc-013-an-ignored-file-does-not-exist.txtar`

### Implementation for User Story 8

- [X] T045 [P] [US8] Add `Tasks(text) []Task` to `internal/markdown/markdown.go` (data-model.md `Task.Line`, `Task.Done`). Its tasks are the lines outside `Doc.Code` that match the expression of research R8, and a task is done unless it holds `[ ]`. Add its rows to `internal/markdown/markdown_test.go`: `-` and `*`, indentation with spaces and tabs, `[x]` and `[X]`, the end of the line after `]`, `[ ]`, a task inside a fence, and `-[x]` and `- [x]a`, which are not tasks. Tag `Tasks` with `// bondstone: REQ-DOC-013`
- [X] T046 [P] [US8] Add `Type.IsFinal(status)` to `internal/config/lifecycle.go` (data-model.md `Type.IsFinal`: false for a type without a lifecycle or without steps). A status is final when no step leaves it. Tag it with `// bondstone: REQ-DOC-012`
- [X] T047 [US8] Implement the step *derive* in `internal/documents/derived.go` as research R8 says. For each document of a type with `derived-status`, the first entry that holds gives the status. `exists` holds when the path joined to the document's folder is in the file set. `tasks-done` holds when the file is in the file set, is no symbolic link, reads as UTF-8 through the function of T023, and has at least one task and none open. A file that cannot be read makes the condition false. When no entry holds, there is no status. Tag the function with `// bondstone: REQ-DOC-013`
- [X] T048 [US8] Implement supersession in `internal/documents/supersession.go` as research R9 says, for each type with `supersedable`, from the nodes its `link` names:
  - `supersession.status`, at the replaced document's `status`
  - `supersession.multiple`, at its `id`, naming the successors
  - `supersession.final`, for a successor whose status `IsFinal` and is not the trait's status
  - `supersession.cycle`, on every node of a strongly connected component of more than one node (Tarjan), at the target that names the next one
  - the warning `supersession.dangling`, for a node in the trait's status that no successor names
  
  Use the file as the place when the status is derived, and skip any status that is not known. Register all five checks with their default severities. Tag the checks with `// bondstone: REQ-DOC-012`

**Checkpoint**: All scripts of REQ-DOC-012 and REQ-DOC-013 pass, and with them every `req-doc-*` script.

---

## Phase 11: User Story 9 - Explain every check of documents (Priority: P9)

**Goal**: The tool explains every check that the earlier stories added, and every diagnostic in their scenarios has a hint.

**Independent Test**: The scenarios of REQ-OUT-005.

### Tests for User Story 9 ⚠️

- [X] T049 [P] [US9] Extend the Go test of *Every built-in check is explained* in `internal/diag/checks_test.go`. It holds the whole list of REQ-OUT-005 with each default severity: every check `error` except `config.unconnected` and `supersession.dangling`, which are `warn`. `document.placeholder` is `error` by default, and a warning only in the first status. Every id must match `^[a-z]+\.[a-z]+(-[a-z]+)*$`, and when it fires, why and how to fix must not be empty. The explanation of `document.placeholder` must say that it is a warning while the document is in the first status of its lifecycle
- [X] T050 [P] [US9] Extend *Every diagnostic has a hint*. In `cmd/bondstone/script_test.go`, `checkHints` also runs again after `check`, as `check --format json`. In `cmd/bondstone/hints_test.go`, `TestEveryDiagnosticHasAHint` runs `req-doc-*.txtar` as well as `req-cfg-*.txtar`

### Implementation for User Story 9

- [X] T051 [US9] Complete `internal/diag/checks.go` until T049 and T050 pass. Every check of CAP-documents has its explanation, and every diagnostic that the documents package creates carries a hint written for its case. The registry keeps its tag `// bondstone: REQ-OUT-005`

**Checkpoint**: `go test ./...` passes, except `TestDocumentsOfThisRepository` (T054).

---

## Phase 12: Polish & Cross-Cutting Concerns

**Purpose**: The repository, its profile, `scripts/verify.sh` and the Spec Kit companion catch up with what the engine can do from now on, before the last tasks. `pack test` comes with build `rules` and does not exist yet. So `scripts/verify.sh` runs no fixture in this build, and no fixture is changed or listed.

- [X] T052 Make `scripts/verify.sh` run `bondstone check` instead of `bondstone profile check`, under the heading `== bondstone check`, with the failure named `bondstone check`. Update its header comment: it runs `bondstone check`, which checks the configuration too, and the base is not passed to it until build `history`
- [X] T053 Move what the engine can do from now on from `.bondstone/profile.full.yaml` to `.bondstone/profile.yaml`. Compare the two. This build reads `managed` and `not-documents` as documents, and both are in the active profile already. `extends` and `severities` (build `configuration`) and `adapters` (build `adapter`) stay in the full profile only. Update the comments at the top of both files: `bondstone check` reads the active profile and checks this repository's documents with it. Say what is still to move
- [X] T054 Run `go build -o bin/bondstone ./cmd/bondstone && bin/bondstone check` at the root and correct this repository's documents in `docs/adr/`, `docs/capabilities/` and `docs/cli/` as its hints say, until it reports no error and no warning, and `TestDocumentsOfThisRepository` passes. A problem in a pack or bridge is fixed in `library/` and in its copy under `.bondstone/` alike, so that the `diff -r` in `.bondstone/profile.yaml` shows no difference. A fix that would weaken the configuration, such as a `not-documents` entry for a real document, is not made: ask the user instead
- [X] T055 [P] Correct this repository's documents that the build has made untrue:
  - `AGENTS.md`: run `bin/bondstone check`. Name `TestDocumentsOfThisRepository` among the Go tests of *This repository*. `scripts/verify.sh` runs `bondstone check`. `-run 'TestScripts/req-doc-013'` is an example of running one requirement
  - `docs/format.md`, where the engine reads documents, frontmatter, items, field blocks, placeholders or derived statuses differently from what it says
  - `specs/002-check/quickstart.md`, where the counts or messages differ from the output
- [X] T056 Let the commands in `companion/spec-kit` use the bondstone commands that exist now: `bondstone check` and `bondstone profile check`.
  - In `companion/spec-kit/extension/by-hand.md`:
    - The opening says that `bondstone profile check` and `bondstone check` exist.
    - The row *Check the configuration* says that `bondstone check` runs it too.
    - The row *Check* says that `bondstone check` exists, and that `--base <target>` comes later.
    - *Check* runs `bondstone check` first and follows its hints until it reports nothing. Only what it does not check yet stays by hand: against the target branch, a new node's status, steps of a status and immutability; code tags; and the rules of the profile, packs and bridges.
  - In the *Check* step of `speckit.bondstone.design.md`, `speckit.bondstone.decide.md`, `speckit.bondstone.cli.md`, `speckit.bondstone.bug.md`, `speckit.bondstone.release.md` and `speckit.bondstone.finish.md` under `companion/spec-kit/extension/commands/`, run `bondstone check` where the `bondstone` command is available, instead of `bondstone profile check`, and the rest by hand as `by-hand.md` says
- [X] T057 Run `scripts/build-v1.sh reinstall`. See that `.specify/extensions/bondstone/by-hand.md` and the installed commands (`.claude/skills/speckit-bondstone-*/`) now name `bondstone check`, so that finish uses it when this build ends
- [X] T058 Run the build, the scenarios and the by-hand table of `specs/002-check/quickstart.md`, then `scripts/verify.sh bondstone-v01`. Both pass, and the working tree holds no file that the runs wrote

---

## Phase 13: Documents (always last)

**Purpose**: The living docs say what was built. There is one task per node that the frontmatter of spec.md names. The bondstone finish command runs after the last task and is no task itself; it accepts ADR-004, ADR-007 and ADR-031 once the user agrees. The implementing tasks above tagged the code of every requirement. Before activating a requirement, check with `grep -rn "bondstone: REQ-…" --include=*.go . | grep -v _test.go` that it is tagged in code outside tests. Statuses move as `.specify/extensions/bondstone/by-hand.md` says: `planned` to `active` for a requirement, `draft` to `active` for a capability, `planned` to `experimental` for a command.

- [X] T059 Update CAP-documents in `docs/capabilities/CAP-documents.md` so that it says what was built. Correct in place every requirement and scenario whose wording the implementation showed to be wrong or unclear, such as a message, a place or a count
- [X] T060 Update CAP-output in `docs/capabilities/CAP-output.md` so that it says what was built: REQ-OUT-002 with `node` and `detail`, REQ-OUT-004 with *Violations fail*, and REQ-OUT-005 with the list of checks as the registry holds it
- [X] T061 Update the reference `docs/cli/CMD-check.md` to match the code: the synopsis, the options, the exit codes, the messages of its examples as the engine writes them, and the machine output with `checked`, `node` and `detail`. Check that its code is tagged `bondstone: CMD-check`, and move CMD-check from `planned` to `experimental`
- [X] T062 Update the reference `docs/cli/CMD-profile-check.md` to match the code: its machine output now has `node` and `detail`, always `null`, and the hint for no command now lists `check`. CMD-profile-check is `experimental` already and stays so
- [X] T063 Activate REQ-DOC-001 in `docs/capabilities/CAP-documents.md`, and CAP-documents with it, from `draft` to `active`
- [X] T064 Activate REQ-DOC-002 in `docs/capabilities/CAP-documents.md`
- [X] T065 Activate REQ-DOC-003 in `docs/capabilities/CAP-documents.md`
- [X] T066 Activate REQ-DOC-004 in `docs/capabilities/CAP-documents.md`
- [X] T067 Activate REQ-DOC-005 in `docs/capabilities/CAP-documents.md`
- [X] T068 Activate REQ-DOC-006 in `docs/capabilities/CAP-documents.md`
- [X] T069 Activate REQ-DOC-007 in `docs/capabilities/CAP-documents.md`
- [X] T070 Activate REQ-DOC-008 in `docs/capabilities/CAP-documents.md`
- [X] T071 Activate REQ-DOC-009 in `docs/capabilities/CAP-documents.md`
- [X] T072 Activate REQ-DOC-010 in `docs/capabilities/CAP-documents.md`
- [X] T073 Activate REQ-DOC-011 in `docs/capabilities/CAP-documents.md`
- [X] T074 Activate REQ-DOC-012 in `docs/capabilities/CAP-documents.md`
- [X] T075 Activate REQ-DOC-013 in `docs/capabilities/CAP-documents.md`
- [X] T076 Activate REQ-DOC-014 in `docs/capabilities/CAP-documents.md`
- [X] T077 REQ-OUT-002 in `docs/capabilities/CAP-output.md` is active already. Check that the JSON renderer in `internal/diag/json.go` carries `bondstone: REQ-OUT-002`, and leave its status
- [X] T078 REQ-OUT-004 in `docs/capabilities/CAP-output.md` is active already. Check that the outcome and exit status code in `internal/diag/` carries `bondstone: REQ-OUT-004`, and leave its status
- [X] T079 REQ-OUT-005 in `docs/capabilities/CAP-output.md` is active already. Check that the registry in `internal/diag/checks.go` carries `bondstone: REQ-OUT-005`, and leave its status

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: No dependencies.
- **Foundational (Phase 2)**: Depends on Setup. T005 after T002. T006 before T007. Blocks all user stories.
- **User Stories (Phases 3–11)**: In priority order, P1 to P9. Each check works on what the stories before it read:
  - US2 hardens US1's reading, and US3 gives every diagnostic its node and detail.
  - US4 needs the loaded documents. US5 fills them, and US6 adds items with field blocks that reuse US5's field checks.
  - US7 reads the link keys that US5 and US6 kept, and needs US4's ids and US3's known ids.
  - US8 needs US7's links and US2's reading.
  - US9 covers every check of US1–US8.
- **Polish (Phase 12)**: Depends on all user stories. T052–T056 in any order, except T054 after T053. T057 after T056. T058 last.
- **Documents (Phase 13)**: Depends on Polish. T059–T062 first. Then T063–T079 in any order, except that T063 also activates the capability.

### Scenario scripts across stories

Each story first writes the scripts of the requirements it delivers, and they fail. A scenario's fixture is a complete repository, so a script can only pass once every check that its documents would trip exists and is satisfied. Each checkpoint names what passes then, and by the end of US8 every script passes.

### Within Each User Story

- Scripts and unit tables first; they fail before the implementation
- Lookups and patterns in `internal/config` before the checks in `internal/documents` that use them
- Tags go in with the code that does what the requirement says, in the same task; each new check goes into `diag.Checks` in the task that first reports it

### Parallel Opportunities

- T002, T003 and T004 in Foundational; T007 alongside T005
- Every script task of a story ([P]): different files
- Within US1: T014, T016 and T020; within US4: T029, T030 and T031; within US8: T045 and T046; within US9: T049 and T050
- T055 alongside T053 and T054

---

## Parallel Example: User Story 1

```bash
# The scripts and unit tables of User Story 1 together:
Task: "Scripts for REQ-DOC-001 in testdata/scripts/req-doc-001-*.txtar"
Task: "Scripts for REQ-DOC-002 in testdata/scripts/req-doc-002-*.txtar"
Task: "Scripts for REQ-DOC-004 in testdata/scripts/req-doc-004-*.txtar"
Task: "Scripts for REQ-DOC-005 in testdata/scripts/req-doc-005-*.txtar"
Task: "Script req-out-004-violations-fail.txtar"
Task: "TestDocumentsOfThisRepository in cmd/bondstone/repository_test.go"
Task: "Unit table for PathGlob.Match in internal/config/paths_test.go"

# Then, with no dependency on each other:
Task: "PathGlob.Match and PathPattern.InPlace in internal/config/"
Task: "The checks of documents in internal/diag/checks.go"
```

---

## Implementation Strategy

### MVP First (User Story 1 Only)

1. Complete Phase 1: Setup
2. Complete Phase 2: Foundational
3. Complete Phase 3: User Story 1
4. **STOP and VALIDATE**: `bondstone check` finds the documents, loads each as its type or says why not, and ends with `Checked …` and the right exit status

### Incremental Delivery

1. US1: documents found and typed, with the count and the outcome
2. US2 + US3: the same result for every line ending and encoding, and every problem on its node
3. US4 + US5: ids, fields, sections and placeholders; a complete decision passes
4. US6 + US7: items and links; capabilities and their requirements pass
5. US8 + US9: supersession and derived statuses, every check explained; every script passes
6. Polish: this repository passes `bondstone check`, and `scripts/verify.sh` runs it
7. Documents; then `/speckit-bondstone-finish`

---

## Notes

- [P] tasks = different files, no dependencies on incomplete tasks
- A script writes its whole repository in the `.txtar`, runs `git init` and `git add`, and checks standard output, standard error and the exit status; scripts that compare copies use `cmp`
- Scripts never write the engine's version; they use `$ENGINE`
- No Go file carries tag text but the code that implements a requirement or the command; tests and wiring never do
- Commit after each task or logical group; `scripts/verify.sh bondstone-v01` passes before the merge
