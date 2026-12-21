---

description: "Task list for the feature Rules"
---

# Tasks: Rules

**Input**: Design documents from `specs/005-rules/`

**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/violations.md, contracts/configuration.md, contracts/commands.md, quickstart.md

**Tests**: Requested. Every scenario of every requirement under `delivers` has one test, the active requirements this build changes included. Most tests are testscript scripts named `testdata/scripts/req-<cap>-<nnn>-<scenario>.txtar`: each writes a whole repository, runs `git init` and runs the real binary. Its first two lines are `# bondstone: <requirement>` and `# Scenario: <name>`, exactly as the capability writes them. The file name is the scenario's name in lowercase, with words joined by `-` and other punctuation dropped (`A version in package.json` gives `a-version-in-packagejson`, `The fixture's date` gives `the-fixtures-date`).

A scenario that names a component of the library (`adr`, `capability`, `cli`, `bug`, a bridge or `starter-cli`) takes it as users do: `engine $WORK/.home/p`, `library $WORK/.home/p`, the profile names it, and `exec bondstone update` pins it before the command of the scenario. A scenario that names a pack of its own (`notes`, `a`, `b`, a preset `team`) writes it under `.bondstone/packs/`, `.bondstone/bridges/` or `.bondstone/presets/`, where it needs no pin. A scenario that gives two repositories, or two copies of one, writes both in one script, runs `git init` and the command in each (`cd`), and compares their outputs with `cmp` where it says they are identical; a copy whose files have CRLF and a byte-order mark gets them from `crlf` and `bom`, and when that copy's manifest must change too, both copies take the component as a folder of their own with the new harness command `source` (T003), not from the installed library. Each document holds only what its scenario needs, and satisfies every rule of the components in use that the scenario does not name, so that the output is exactly what the scenario says.

The scenarios that the requirements give this repository, the engine's list of checks or the library are Go tests: `TestRulesOfThisRepository`, `TestThisRepository`, `TestDocumentsOfThisRepository`, `TestPinsOfThisRepository` and the new `TestFixturesOfTheLibrary` in `cmd/bondstone/repository_test.go`, `TestEveryDiagnosticHasAHint` in `cmd/bondstone/hints_test.go` and `TestEveryCheckIsExplained` in `internal/diag/checks_test.go`. A Go test's comment names its scenario.

The active requirements this build changes are REQ-CFG-022, REQ-CFG-033, REQ-CFG-037, REQ-DOC-001, REQ-OUT-001, REQ-OUT-002 and REQ-OUT-005. Their scenarios that the design commit 5f06fd2 added or changed get new or changed tests here: *Hints and fixes* and *Fixes for commands that come later* of REQ-CFG-022, *A rule of a pack* of REQ-CFG-037, *A fix after the hint* of REQ-OUT-001, *A fix as data* of REQ-OUT-002, and *Every diagnostic has a hint* and *Every built-in check is explained* of REQ-OUT-005. The wording of every other scenario of these requirements did not change: their scripts and Go tests must still pass, now with rules running.

**Acceptance**: Scenario 18 of section 17 of `docs/design.md`, *Every kind of rule*, without diff rules, runs on small repositories of its own, as section 17 says of every scenario after the sixth. Its tests are three scripts `testdata/scripts/acceptance-18-<part>.txtar`, whose first two lines are `# Acceptance: 18. Every kind of rule` and `# Without diff rules: <part>` (Phase 17).

**Code tags**: A task that implements a requirement puts `// bondstone: <id>` on the line above the function or block that does what the requirement says, and a new command's `run` function gets its `CMD-…`. Each selector key, each kind of requirement, the check of the parts of a rule and each part of `explain` and `pack test` is a function of its own with its own tag, so that a later build that wires in more (diff rules, a base, `context`) adds functions and calls without touching an earlier requirement. Code that only wires parts together gets no tag:

- the stubs and data types of `internal/rules` and `internal/fixtures`, the typed fields of `config.Requirement`, `LinkRef`, the `Written` texts, `Traits.Has`, `Node.Title`, `Node.Owner`, the item range, `Graph.Path`, `Model.SetBy`, `Model.LockedBy`, `Check.Varies`, `Diagnostic.Fix` as a list, and `yamlx.Flow`;
- `rules.Check`, which only calls the node rules and the existence rules in turn; the switch that sends a requirement to its function; `fixtures.Run`, which only finds, reads, runs and compares in turn;
- `checkRepo`, `code.Check` giving the tagged ids, `runCheck` calling `rules.Check` and passing its diagnostics to `gate.Apply`;
- the writers of `diag` that only render a part that a tagged function built, the dispatch in `Main` and the usage hint;
- the tests and their fixtures, but `TestFixturesOfTheLibrary`, which the user agreed carries the tag of REQ-FXT-008, since that requirement is about this repository's library and has no code of its own.

The tags that already exist stay where they are: `REQ-DOC-001` and `CMD-check` in `internal/cli/check.go`, `CMD-profile-check` in `internal/cli/profilecheck.go`, `REQ-CFG-022` in `internal/config/rules.go`, `requirements.go` and `selectors.go`, `REQ-CFG-033` in `internal/config/severities.go` and `internal/gate/gate.go`, `REQ-CFG-037` in `internal/gate/gate.go`, `REQ-DOC-008` in `internal/documents/sections.go`, `REQ-OUT-001` in `internal/diag/report.go` and `internal/text/source.go`, `REQ-OUT-002` in `internal/diag/json.go`, and `REQ-OUT-005` on the registry in `internal/diag/checks.go`.

**Organization**: One phase per user story of spec.md, then the acceptance scenario, Polish and Documents. A script of an early story whose rule asks something that a later story brings, or that shows a filled-in hint, passes only once that story is done; each checkpoint says what passes then. From US1 on, the library's rules run in `check`, so existing scripts outside `req-rul-*` whose documents break a rule of the library fail until T059 brings them in line; `TestDocumentsOfThisRepository` and `TestPinsOfThisRepository` may fail until T099.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies on incomplete tasks)
- **[Story]**: The user story the task belongs to (US1 to US14)

## Path Conventions

A single Go module at the root of the repository, laid out as plan.md shows: `cmd/bondstone/`, `internal/<package>/`, `testdata/scripts/`, and the new `internal/rules/` and `internal/fixtures/`.

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: The two new packages with no behaviour yet, the harness command the fixture scenarios need, and the writer of YAML as written. None of it gets a tag.

- [X] T001 [P] Create the package `internal/rules` with the files that plan.md lists, with no behaviour yet: `check.go` with `Check(r, m, g, tagged)` returning no diagnostic and the type `violation` (data-model.md `violation.rule`, `violation.node`, `violation.file`, `violation.at`, `violation.detail`, `violation.values`, `violation.message`); `select.go` with `Match(sel, n)` returning true for an empty selector and false otherwise; `require.go`, `files.go`, `hints.go` and `concerns.go` with the package clause only. `go build ./...` passes
- [X] T002 [P] Create the package `internal/fixtures` with `find.go`, `read.go`, `repo.go` and `compare.go` and the types of data-model.md: `Component` (`Component.Kind`, `Component.Name`, `Component.Folder`, `Component.Source`), `Fixture` (`Fixture.Name`, `Fixture.Dir`, `Fixture.Description`, `Fixture.Expect`, `Fixture.Date`, `Fixture.HasBase`, `Fixture.Gen`), `Entry` (`Entry.Rule`, `Entry.Node`, `Entry.File`, `Entry.Severity`, `Entry.Suppressed`, `Entry.Detail`, `Entry.Written`) and `Result` (`Result.Component`, `Result.Fixture`, `Result.Outcome`, one of `pass`, `fail`, `skip`, `Result.Reason`, `Result.Missing`, `Result.Unexpected`), and a stub `Run(components, lib, check)` that returns nothing. It imports nothing of `internal/cli`. `go build ./...` passes
- [X] T003 [P] Add the harness command `source PATH DIR` to `cmd/bondstone/script_test.go` (research R14): it copies the folder `PATH` of this repository, such as `library/packs/adr`, with every file below it, fixtures included, to `DIR` in the script's work folder, byte for byte. Register it in `Cmds` beside `engine` and `library`; `library PREFIX` keeps copying only manifests and templates
- [X] T004 [P] Add `Flow(node)` to `internal/yamlx` as research R11 says: a map as `{k: v, …}` in the order written, a list as `[a, b]`, a scalar as written, quoted where the YAML reader would read it otherwise. Add a table test to `internal/yamlx/yamlx_test.go` with a selector, a nested `not`/`any`, a requirement with a pattern in single quotes, a list of globs and a quoted date

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: The configuration keeps rules typed, the graph and the code give the rules what they read, and the diagnostics of rules reach the gate. This is wiring and gets no new tag.

**⚠️ CRITICAL**: No user story work can begin until this phase is complete

- [X] T005 Keep rules typed in `internal/config` as research R2 says:
  - `requirements.go`: while reading a requirement, fill data-model.md `Requirement.Asks`, `Requirement.Place`, `Requirement.Written` (with `yamlx.Flow`), `Requirement.Link`, `Requirement.All`, `Requirement.Where`, `Requirement.Min` (1 unless given), `Requirement.Max` (−1 unless given), `Requirement.Field`, `Requirement.Section`, `Requirement.Text` (compiled with `(?m)` once, at load), `Requirement.Items`, `Requirement.Document`, `Requirement.Tagged`, `Requirement.File`, `Requirement.Key`, `Requirement.Value`, `Requirement.Any`, and for an existence rule `Requirement.Path` and `Requirement.Type`; no raw YAML node outlives loading.
  - `refnames.go`: `resolveLink` records on data-model.md `LinkRef` (`LinkRef.Text`, `LinkRef.Place`, `LinkRef.Links`, `LinkRef.Inverses`) what the name resolved to, instead of only checking it.
  - `selectors.go`: data-model.md `Selector.Written`. `rules.go`: data-model.md `Rule.SelectWritten`, `Rule.FilesWritten`, `Rule.OnWritten`. `traits.go`: `Traits.Has(name)`.

  The existing tags `REQ-CFG-022` stay where they are, nothing that `profile check` reports changes, and every existing test passes (depends on T004)
- [X] T006 [P] Change data-model.md `Diagnostic.Fix` in `internal/diag/diag.go` from `*string` to `[]string`, nil written as `null` in JSON and nothing in text, and update every caller. No diagnostic has a fix yet, so no output changes. The tag `REQ-OUT-002` in `internal/diag/json.go` stays
- [X] T007 [P] Make `Check(r, m, g)` in `internal/code/check.go` also return the ids that a tag covering code names (data-model.md `internal/code` `Check(r, m, g)`), the set it already builds for `code.uncovered` (research R3), and update its caller. The tag `REQ-TAG-007` stays where it is
- [X] T008 Split the body of `runCheck` in `internal/cli/check.go` into `checkRepo(r, lib, source, date)` (data-model.md `internal/cli` `checkRepo`): the configuration (stopping on an error), the documents, the code, then `rules.Check(r, m, g, tagged)`, every diagnostic passed to `gate.Apply` together (research R1). Give `config.Load` the parameter `source *library.Library` (data-model.md `Load(r, lib, source)`), nil from every caller for now. `runCheck` calls `checkRepo`. The tags `REQ-DOC-001` and `CMD-check` stay where they are, no new tag (depends on T001, T005, T007)

**Checkpoint**: `go build ./...` and `go test ./...` pass, and `bondstone check` reports what it reported before.

---

## Phase 3: User Story 1 - Run node rules in every check (Priority: P1) 🎯 MVP

**Goal**: `bondstone check` runs the node rules of the components in use and of the profile on the nodes that a type, a role or a trait selects, and reports a missing section under the rule's full name, at its effective severity, without what a waiver drops.

**Independent Test**: The scenarios of REQ-RUL-001, REQ-RUL-002, REQ-RUL-010, REQ-DOC-001, REQ-CFG-033 and REQ-CFG-037.

### Tests for User Story 1 ⚠️

> **NOTE: Write these tests FIRST, ensure they FAIL before implementation**

- [X] T009 [P] [US1] Write the scripts of REQ-RUL-001 in `testdata/scripts/`:
  - `req-rul-001-a-rule-that-holds-and-one-that-breaks.txtar`: `adr` from the library; `check --format json` gives the one diagnostic the scenario names, its hint with `ADR-002` in place of `{node}`, exit 0. It passes after US2.
  - `req-rul-001-rules-of-presets-and-the-profile.txtar`: a preset `team` of its own in `.bondstone/presets/team/preset.yaml` whose rule `signed` requires `{field: owner}` of `type: adr`, a profile rule `dated` requiring `{field: date}`; exit 1. It passes after US5.
  - `req-rul-001-severities-and-waivers.txtar` and `req-rul-001-ignored.txtar`, as the scenarios say, with `--date 2027-01-01` for the first.
  - `req-rul-001-a-violation-on-an-item.txtar`: `capability` from the library, `REQ-HAB-002` under its heading on line 21; `capability/normative` at `:21:1`. It passes after US5.
  - `req-rul-001-no-diff-rule-without-a-base.txtar`: a profile diff rule `specs-updated` with `on: {code: true}`, `code: {include: ["src/**"]}` and a tagged function in `src/`; nothing about `profile/specs-updated`, exit 0.
  - `req-rul-001-crlf-and-a-byte-order-mark.txtar`: both repositories take `adr` as a pack of their own with `source library/packs/adr .bondstone/packs/adr`; the second gets `crlf` and `bom` on its profile, `pack.yaml` and documents; `cmp` of the two JSON outputs. It passes after US2.
- [X] T010 [P] [US1] Write the scripts of REQ-RUL-002 in `testdata/scripts/`, each with the pack `notes` of its own (the types `note` and `memo`, each with an optional field `summary`, only `memo` with the trait `owned`), and in `req-rul-002-a-qualified-type.txtar` the packs `a` and `b` of its own: `req-rul-002-by-type.txtar`, `req-rul-002-a-list-of-types.txtar`, `req-rul-002-a-qualified-type.txtar`, `req-rul-002-by-role.txtar` and `req-rul-002-by-trait.txtar`. Their rules require a field, so they pass after US5
- [X] T011 [P] [US1] Write the scripts of REQ-RUL-010 in `testdata/scripts/`:
  - `req-rul-010-missing-empty-and-present.txtar`: `adr` from the library, four accepted decisions; `adr/alternatives` on the last three, each with the detail `Alternatives`.
  - `req-rul-010-a-section-of-an-item.txtar`: `capability` from the library; each requirement has a SHALL and a scenario, so that the pack's own rules hold; the profile rule on the requirement without its own `#### Rationale` only.
- [X] T012 [P] [US1] Write `testdata/scripts/req-cfg-037-a-rule-of-a-pack.txtar`: `adr` from the library, waivers of `adr/alternatives` on `ADR-001` and `ADR-002` until 2027-06-30, `check --date 2027-01-01`; one `waiver.unused` at the waiver on `ADR-001`, nothing about `adr/alternatives`

### Implementation for User Story 1

- [X] T013 [US1] In `internal/documents`, keep each item's range of lines below its heading on the node (data-model.md `Node` item range), and add `(*Node).Section(name)` as research R3 says: for a document a level-2 heading of exactly that text up to the next heading of level 2 or higher, for an item a heading deeper than its own and inside it, up to the next heading of the same level or higher; only top-level blocks count as headings; a section of blank lines only is found with empty text. Tag it `// bondstone: REQ-RUL-010`. Move the reading of sections of REQ-DOC-008 in `internal/documents/sections.go` onto it, with no change to what it reports; its tag `REQ-DOC-008` stays
- [X] T014 [US1] In `internal/rules/select.go`, make `Match` require every key it knows to hold, and match `type` (the node's type is one that the names resolved to), `role` (`m.RoleHolders`) and `trait` (`Traits.Has`) as research R5 says, each in a function of its own. Tag those three functions `// bondstone: REQ-RUL-002`. `Match` itself gets its tag in T036
- [X] T015 [US1] In `internal/rules/require.go`, add the switch over data-model.md `Requirement.Asks` (no tag) and the `section` requirement: it breaks, with the section as the detail, unless `Section` finds the section with more than blank lines, with the messages of contracts/violations.md for an absent and a blank section. Tag it `// bondstone: REQ-RUL-010`
- [X] T016 [US1] In `internal/rules/check.go`, run every node rule of the model, in the order of `m.RuleNames()`, skipping diff and existence rules: for each node of `g` that `Match` selects and each requirement of its `require`, make each violation one diagnostic with the rule's full name, its declared severity, the place of contracts/violations.md (the document without a line, or an item's heading, unless the requirement gives another place), `Node`, `Detail` and the message with `<subject>` (research R6). Until T025, its hint is the rule's `hint` as written, or else its description, and `Fix` is nil. Tag this function `// bondstone: REQ-RUL-001`. `Check` only calls it and gets no tag (depends on T014, T015)
- [X] T017 [US1] See that `gate.Apply` treats the diagnostics of rules as it treats those of built-in checks: a severity that a preset or the profile sets for the rule's full name replaces the declared one, `ignore` drops it, and a waiver of the rule on the node drops it and counts as used, so that `waiver.unused` is not reported for it (REQ-CFG-033, REQ-CFG-037). Change `internal/gate/gate.go` only where it does not; its tags stay where they are

**Checkpoint**: The scripts of REQ-RUL-010 and REQ-CFG-037, *Severities and waivers*, *Ignored* and *No diff rule without a base* of REQ-RUL-001 pass. The other scripts of US1 pass after US2 or US5, as T009 and T010 say. The scripts of REQ-DOC-001 and REQ-CFG-033 still pass.

---

## Phase 4: User Story 2 - Say how to fix each violation (Priority: P2)

**Goal**: Every violation has its rule's hint filled in, or the default hint; a fix is offered as one command once the engine has it, in text after the hint and as a list in JSON; the configuration refuses a fix that names no command and a placeholder that a requirement does not give.

**Independent Test**: The scenarios of REQ-RUL-018, REQ-CFG-022, REQ-CFG-039, REQ-OUT-001 and REQ-OUT-002.

### Tests for User Story 2 ⚠️

- [X] T018 [P] [US2] Write the scripts of REQ-RUL-018 in `testdata/scripts/`:
  - `req-rul-018-placeholders-filled-in.txtar`: `capability` and `bug` with the bridges `bug-capability` and `change-capability` from the library, a fixed `BUG-001` delivering the planned `REQ-HAB-002`; the hint of `change-capability/delivered-built` names both ids and holds no `{`. It passes after US4.
  - `req-rul-018-a-rule-without-a-hint.txtar` and `req-rul-018-a-fix-this-engine-has.txtar`, with `adr` from the library; they pass after US5.
  - `req-rul-018-a-fix-for-a-command-that-does-not-exist-yet.txtar`: as the first, an open bug delivering a planned, tagged requirement; `fix` `null`, exit 0. It passes after US5.
  - `req-rul-018-a-value-that-holds-a-space.txtar`: `cli` from the library.
- [X] T019 [P] [US2] Change `testdata/scripts/req-cfg-022-hints-and-fixes.txtar` as the scenario now says (a rule with `fix: bondstone frobnicate {node}`; the second and third fix each reported with the list of commands of contracts/configuration.md), and write `testdata/scripts/req-cfg-022-fixes-for-commands-that-come-later.txtar`: `profile check` reports nothing, exit 0
- [X] T020 [P] [US2] Write the scripts of REQ-CFG-039 in `testdata/scripts/`: `req-cfg-039-placeholders-that-every-requirement-gives.txtar` (`starter-cli` from the library), `req-cfg-039-a-target-without-all.txtar` (the message of contracts/configuration.md exactly, exit 2), `req-cfg-039-a-list-of-requirements.txtar` and `req-cfg-039-an-existence-rule.txtar`
- [X] T021 [P] [US2] Write `testdata/scripts/req-out-001-a-fix-after-the-hint.txtar` (`cli` from the library; the line of the violation ends with ` Fix: bondstone explain "Machine output"`) and `testdata/scripts/req-out-002-a-fix-as-data.txtar` (the same repository; `fix` is `["bondstone", "explain", "Machine output"]`)
- [X] T022 [P] [US2] Add a table test of the quoting of a fix to `internal/diag/diag_test.go`: a plain argument, an empty one, one with a space, a tab, a `"` and a `\`, as REQ-OUT-001 says

### Implementation for User Story 2

- [X] T023 [US2] Add `internal/config/commands.go` with data-model.md `Commands`: every command a fix may name, in the order of REQ-CFG-022, each with `Built` (`check`, `profile check`, `packs` and `update` true; `rules`, `explain` and `pack test` false until T065, T073 and T088), and `Command(fix)`, the command of one or two words that a fix names. Make the check of a fix in `internal/config/rules.go`, tagged `REQ-CFG-022`, refuse a fix that names no command of the list with the message and hint of contracts/configuration.md; `waive`, `update` and `baseline` keep their message. Its tag stays
- [X] T024 [US2] In `internal/config/rules.go`, check the placeholders of each node and existence rule's `hint` and `fix` as research R2 says: what each requirement gives, their intersection, one `config.invalid` at the hint or the fix per placeholder outside it, after the check of unknown placeholders, with the message, `<why>`, `<allowed>` and hint of contracts/configuration.md; diff rules keep only the check of unknown placeholders. Tag it `// bondstone: REQ-CFG-039`
- [X] T025 [US2] In `internal/rules/hints.go`, implement research R9: the values of a violation (`{node}`, `{document}`, `{file}`, `{status}` or `none`, and `{target}`, `{link}`, `{field}`, `{section}` from its requirement) in data-model.md `violation.values`; `Fill(s, values)`; the default hint of contracts/violations.md, a description without a full stop getting one; `SplitFix(fix, values)`, which splits at runs of spaces and then fills in each argument; and a fix offered only when `config.Commands` says the command is built, else nil. Tag them `// bondstone: REQ-RUL-018`, and make the function of T016 use them in place of its interim hint
- [X] T026 [US2] In `internal/diag/report.go`, make `WriteText` write ` Fix: ` after the hint and the arguments joined by spaces, each that is empty or holds a space, a tab or `"` in double quotes with `"` and `\` escaped by `\`. Tag the quoting function `// bondstone: REQ-OUT-001`. JSON writes the list since T006, under the tag `REQ-OUT-002` that is there

**Checkpoint**: Every script of REQ-CFG-022, REQ-CFG-039, REQ-OUT-001 and REQ-OUT-002, *A value that holds a space* of REQ-RUL-018, and *A rule that holds and one that breaks* and *CRLF and a byte-order mark* of REQ-RUL-001 pass, and so does T022. The others of REQ-RUL-018 pass after US4 and US5.

---

## Phase 5: User Story 3 - Select nodes by status, code, fields and combinations (Priority: P3)

**Goal**: Selectors match by status, by whether a node is finished, by whether code is tagged for it, by the values of its fields, and through `all`, `any` and `not`.

**Independent Test**: The scenarios of REQ-RUL-003 to REQ-RUL-006.

### Tests for User Story 3 ⚠️

- [X] T027 [P] [US3] Write the scripts of REQ-RUL-003 in `testdata/scripts/`: `req-rul-003-by-status.txtar` (`adr`), `req-rul-003-the-default-status-of-an-item.txtar` (`capability`; its rule requires `tagged`, so it passes after US5), `req-rul-003-a-derived-status.txtar` (a pack of its own with the type `feature`, its status derived from `tasks.md` beside it) and `req-rul-003-finished.txtar` (`bug` from the library and the pack `notes` of its own). The rules that require a field pass after US5
- [X] T028 [P] [US3] Write the scripts of REQ-RUL-004 in `testdata/scripts/`, with `capability` and `code: {include: ["src/**"]}`: `req-rul-004-tagged-and-not.txtar`, `req-rul-004-tags-that-do-not-count.txtar` (a tag with only blank lines below it, besides its `code.empty-region`, and a tag in `notes/habits.txt`) and `req-rul-004-a-document-is-not-its-items.txtar`
- [X] T029 [P] [US3] Write the scripts of REQ-RUL-005 in `testdata/scripts/`: `req-rul-005-text-and-lists-of-values.txtar`, `req-rul-005-dates-and-booleans.txtar`, `req-rul-005-a-field-that-holds-a-list.txtar` (packs of their own), `req-rul-005-fields-every-node-has.txtar` (`adr`) and `req-rul-005-a-field-of-an-item.txtar` (a pack of its own whose requirement type has a field `priority`). The rules that require a field or `tagged` pass after US5
- [X] T030 [P] [US3] Write the scripts of REQ-RUL-006 in `testdata/scripts/`, with `adr` from the library and decisions proposed and accepted, owned by `kim` and by `sam`: `req-rul-006-keys-of-one-map.txtar`, `req-rul-006-any-and-not.txtar`, `req-rul-006-nested.txtar` and `req-rul-006-empty-lists-and-an-empty-selector.txtar`
- [X] T031 [P] [US3] Add a table test of `Match` to `internal/rules/select_test.go`: each key alone, a node without a status against `status`, `finished` of a type without the trait, a field not set, a field holding a list, `id`, `title`, `status` and `owner` as text, `all: []`, `any: []`, `{}`, and `not` nested in `any` in `all`

### Implementation for User Story 3

- [X] T032 [US3] Add data-model.md `Node.Title` and `Node.Owner` in `internal/documents`, as text: a document's `title` and `owner`, an item's title from its heading. No tag
- [X] T033 [US3] In `internal/rules/select.go`, match `status` (the node's status, an item's default and a derived status included; an empty status matches none) and `finished` (the status is under the type's `finished`; a type without the trait has none) as research R5 says. Tag them `// bondstone: REQ-RUL-003`
- [X] T034 [US3] In `internal/rules/select.go`, match `tagged` against the ids of T007. Tag it `// bondstone: REQ-RUL-004`
- [X] T035 [US3] In `internal/rules/select.go`, match `fields` as research R5 says: each field set, and one of its values equal to one of the selector's, compared as the field's type reads them (a boolean by its truth, an integer by its value, a date, a version and text by their text, quoted or not); `id`, `title`, `status` and `owner` as text; a list matches when one item does. Tag it `// bondstone: REQ-RUL-005`
- [X] T036 [US3] In `internal/rules/select.go`, add `all`, `any` and `not` as REQ-RUL-006 says, nested to any depth, and tag `Match`, which requires every key to hold, together with them `// bondstone: REQ-RUL-006`. Each key keeps its function, so that a later key adds a function and one call

**Checkpoint**: T031, every script of REQ-RUL-006, *By status* and *A derived status* of REQ-RUL-003 if their rules ask a section, *Fields every node has*, and the scripts of REQ-RUL-004 pass. The scripts whose rules require a field or `tagged` pass after US5.

---

## Phase 6: User Story 4 - Require links (Priority: P4)

**Goal**: A rule requires that every target of a link, or every source through its inverse, matches a selector, or that a number of them do.

**Independent Test**: The scenarios of REQ-RUL-007 and REQ-RUL-008.

### Tests for User Story 4 ⚠️

- [X] T037 [P] [US4] Write the scripts of REQ-RUL-007 in `testdata/scripts/`, with `adr`, `capability` and `adr-capability` from the library: `req-rul-007-targets-that-do-not-match.txtar` (`constrained-by` on line 7; two violations at the columns of `ADR-001` and `ADR-003` on line 7, and `link.broken` for `ADR-009`), `req-rul-007-an-inverse.txtar` and `req-rul-007-no-targets.txtar`
- [X] T038 [P] [US4] Write the scripts of REQ-RUL-008 in `testdata/scripts/`: `req-rul-008-at-least-one.txtar` (`cli`, `capability` and `cli-capability`), `req-rul-008-where-and-min-by-default.txtar`, `req-rul-008-at-most.txtar` and `req-rul-008-counting-an-inverse.txtar` (`adr`, `capability` and `adr-capability`; the repeated id counts once, besides what the built-in checks report about it)

### Implementation for User Story 4

- [X] T039 [US4] In `internal/rules/require.go`, build data-model.md `inverse` once per check, and give a node's targets under a `LinkRef` (its `Links` whose link is one the name resolved to) and its sources (the nodes that name it under a link whose inverse the name is), each existing node once, as research R6 says. Tag it `// bondstone: REQ-RUL-007, REQ-RUL-008`
- [X] T040 [US4] Add the `link` requirement with `all`: one violation per target, or source, that does not match, with its id as the detail, at the target's id (`Target.Place`) for a link and at the node for an inverse, with the messages of contracts/violations.md, and `{target}` and `{link}` among its values. Tag it `// bondstone: REQ-RUL-007`
- [X] T041 [US4] Add the `link` requirement without `all`: count what matches `where` (all without it), break below `Min` or above `Max` (data-model.md `Requirement.Min`, `Requirement.Max`) with the link as written as the detail and the count message of contracts/violations.md, and `{link}` among its values. Tag it `// bondstone: REQ-RUL-008`

**Checkpoint**: Every script of REQ-RUL-007 and REQ-RUL-008, and *Placeholders filled in* of REQ-RUL-018 pass.

---

## Phase 7: User Story 5 - Require what a node holds (Priority: P5)

**Goal**: A rule requires a field, text that matches a pattern, a number of items, an item's document in a given state, and whether code is tagged for a node.

**Independent Test**: The scenarios of REQ-RUL-009 and REQ-RUL-011 to REQ-RUL-014.

### Tests for User Story 5 ⚠️

- [X] T042 [P] [US5] Write the scripts of REQ-RUL-009 in `testdata/scripts/`: `req-rul-009-set-and-not.txtar` (`bug` from the library; three `bug/cause-stated` with the detail `cause`, and `field.invalid` on the last) and `req-rul-009-a-field-of-an-item.txtar`
- [X] T043 [P] [US5] Write the scripts of REQ-RUL-011 in `testdata/scripts/`: `req-rul-011-normative-words-and-scenarios.txtar` (`capability`), `req-rul-011-in-a-section.txtar` (`adr`, the pattern `'^Owner approved\.$'`) and `req-rul-011-crlf-and-a-byte-order-mark.txtar` (`cmp` of the two JSON outputs)
- [X] T044 [P] [US5] Write the scripts of REQ-RUL-012 in `testdata/scripts/`: `req-rul-012-an-active-capability-without-requirements.txtar` and `req-rul-012-at-most.txtar`
- [X] T045 [P] [US5] Write `testdata/scripts/req-rul-013-an-active-requirement-in-a-draft-capability.txtar`: the violation at the heading of the active requirement of the draft capability only, its hint naming that requirement and its capability
- [X] T046 [P] [US5] Write the scripts of REQ-RUL-014 in `testdata/scripts/`: `req-rul-014-planned-but-tagged.txtar` (`cli`, a warning on `CMD-export` only) and `req-rul-014-required-to-be-tagged.txtar` (besides `code.empty-region` at the tag that covers no code)

### Implementation for User Story 5

- [X] T047 [US5] Add the `field` requirement: it breaks, with the field as the detail, when the node does not write the field, or writes null, empty text or an empty list; a value its type does not allow still sets it. `{field}` among its values. Tag it `// bondstone: REQ-RUL-009`
- [X] T048 [US5] Add `(*Node).Text()` in `internal/documents` (research R3: a document's body below its frontmatter, an item's lines below its heading up to its end, from the normalised source), and the `text` requirement in `internal/rules/require.go`: the pattern matches somewhere in `Text()`, or with `section` in the section, which breaks when absent; the detail is the section or none; `{section}` among its values with `section`. Tag both `// bondstone: REQ-RUL-011`
- [X] T049 [US5] Add the `items` requirement: count the items of the type in the node that match `where`, break below `Min` or above `Max` with the item type as written as the detail. Tag it `// bondstone: REQ-RUL-012`
- [X] T050 [US5] Add the `document` requirement: it breaks on the item, with no detail, when the item's document does not match. Tag it `// bondstone: REQ-RUL-013`
- [X] T051 [US5] Add the `tagged` requirement: it breaks, with no detail, when its value differs from whether the node is in the ids of T007. Tag it `// bondstone: REQ-RUL-014`

**Checkpoint**: Every script of US5, and every script of US1, US2 and US3 that waited for a field, text or `tagged`, pass.

---

## Phase 8: User Story 6 - Require a value in a structured file (Priority: P6)

**Goal**: A rule compares a field of a node, or a fixed value, with a value in a JSON, YAML or TOML file by its text.

**Independent Test**: The scenarios of REQ-RUL-015.

### Tests for User Story 6 ⚠️

- [X] T052 [P] [US6] Write the scripts of REQ-RUL-015 in `testdata/scripts/`, with a pack of its own whose type `module` has a text field `version` and the path `modules/{id}/module.md`: `req-rul-015-a-version-in-packagejson.txtar`, `req-rul-015-text-as-written.txtar`, `req-rul-015-a-nested-key-and-a-fixed-value.txtar`, `req-rul-015-files-that-cannot-be-read.txtar` (the symbolic link behind `[!symlink] skip`, or its module left out where the platform has none; each message says what was found, as contracts/violations.md lists) and `req-rul-015-crlf-and-a-byte-order-mark.txtar` (`cmp` of the two JSON outputs; the folded YAML value holds no CR)

### Implementation for User Story 6

- [X] T053 [US6] Add `github.com/pelletier/go-toml/v2` to `go.mod` and `go.sum` (research R7; ADR-039, proposed), and nothing else
- [X] T054 [US6] In `internal/rules/files.go`, implement data-model.md `readKey(r, path, key)` as research R7 says: the file from the git file set (absent, ignored, a symbolic link and a gitlink each give their problem), through `text.NewSource`, parsed by its extension (JSON with `UseNumber`, YAML as a `yaml.Node` with aliases followed, TOML validated with `toml.Unmarshal` and its scalar's raw text from the `unstable` parser), keys followed map by map, giving the scalar's text or the problem of contracts/violations.md. In `internal/rules/require.go`, add the `file` requirement: `{dir}` and `{stem}` from the node's document, a `/` after an empty `{dir}` at the start dropped, the node's side being its field as text by its type, or `value`, the detail being the path as filled in, `{field}` among its values with `field`. Tag both `// bondstone: REQ-RUL-015`

**Checkpoint**: Every script of REQ-RUL-015 passes.

---

## Phase 9: User Story 7 - Require one of several conditions (Priority: P7)

**Goal**: `any` holds when one of its requirements does; a list of requirements reports the violations of each.

**Independent Test**: The scenarios of REQ-RUL-016.

### Tests for User Story 7 ⚠️

- [X] T055 [P] [US7] Write the scripts of REQ-RUL-016 in `testdata/scripts/`: `req-rul-016-one-of-two-links.txtar` (`capability`, `bug`, `bug-capability` and `change-capability` from the library; `detail` `null`) and `req-rul-016-a-list-of-requirements.txtar` (`adr`; the details `date` and `Alternatives`)

### Implementation for User Story 7

- [X] T056 [US7] In `internal/rules/require.go`, check each requirement of a list on its own and report the violations of each, and add `any`: it holds when one of its requirements gives no violation, and otherwise breaks once on the node with no detail and the message of contracts/violations.md, giving no value beyond those of every node requirement. Tag them `// bondstone: REQ-RUL-016`

**Checkpoint**: Every script of REQ-RUL-016 passes.

---

## Phase 10: User Story 8 - Require a document beside a file (Priority: P8)

**Goal**: Existence rules ask, of every file that git has and that a glob matches, a document at a place derived from its path, of a type when one is named.

**Independent Test**: The scenarios of REQ-RUL-017.

### Tests for User Story 8 ⚠️

- [X] T057 [P] [US8] Write the scripts of REQ-RUL-017 in `testdata/scripts/`: `req-rul-017-every-package-has-a-readme.txtar` (one error at `lib/go.mod` without a line, `node` `null`, `detail` `"lib/README.md"`, exit 1), `req-rul-017-a-document-of-a-type.txtar` (the pack `notes` of its own), `req-rul-017-what-git-does-not-have.txtar` (an ignored, untracked `build/go.mod` and `example/` with a profile of its own) and `req-rul-017-several-globs.txtar`

### Implementation for User Story 8

- [X] T058 [US8] Add data-model.md `Graph.Path` in `internal/documents` (no tag), and in `internal/rules/check.go` run every existence rule as research R8 says: each path of the file set, sorted, that is no gitlink, lies in no other repository and that a glob of `files` matches; `{dir}` and `{stem}` filled from it; a violation on that file, without a line and without a node, with the filled path as the detail and the messages of contracts/violations.md, unless the file set has that path, case and all, and with `type` unless `Graph.Path` has a document of that type there. Tag it `// bondstone: REQ-RUL-017`. `Check` calls it after the node rules
- [X] T059 [US8] Fix the existing scripts that the rules now change. Run `go test ./cmd/bondstone -run TestScripts`, and for each script outside `req-rul-*`, `req-cfg-037-a-rule-of-a-pack`, `req-cfg-039-*` and `req-out-00[12]-a-fix-*` that fails because a rule of the library now reports a violation:
  - when the scenario says nothing of the part of the document the rule asks for, give the document what the rule asks, such as `## Alternatives` in an accepted decision, a SHALL and a scenario in a requirement, or `## Machine output` in a command, so that the script still shows only its scenario;
  - when the scenario relies on what the rule asks for, expect the violation in the script;
  - when the scenario says that nothing is reported, or gives the whole output, and neither keeps the script true to it, change the script so that it is, and note the scenario for T105 to T109, which correct its wording.

  No severity, `ignore` or waiver hides a violation

**Checkpoint**: Every script passes, `req-rul-*` up to REQ-RUL-018 included. `TestDocumentsOfThisRepository` and `TestPinsOfThisRepository` may still fail until T099.

---

## Phase 11: User Story 9 - Report a rule that no node or file can satisfy (Priority: P9)

**Goal**: A requirement whose parts do not fit together is a configuration error where the rule is written.

**Independent Test**: The scenarios of REQ-CFG-040.

### Tests for User Story 9 ⚠️

- [X] T060 [P] [US9] Write the scripts of REQ-CFG-040 in `testdata/scripts/`, each running `profile check`, exit 2, with the messages of contracts/configuration.md: `req-cfg-040-min-above-max.txtar`, `req-cfg-040-files-that-cannot-be-compared.txtar`, `req-cfg-040-placeholders-in-paths.txtar`, `req-cfg-040-a-document-of-a-type-that-is-no-markdown.txtar`, `req-cfg-040-the-document-of-something-that-is-no-item.txtar` (`capability` from the library) and `req-cfg-040-items-that-a-type-does-not-hold.txtar` (`adr` and `capability`)

### Implementation for User Story 9

- [X] T061 [US9] In `internal/config/requirements.go`, report each case of research R2 for REQ-CFG-040 as `config.invalid` at its place, with the message and hint of contracts/configuration.md: `Min` above `Max` with the default 1 (data-model.md `Requirement.Min`, `Requirement.Max`); `File` without `Key`, with an empty one, or with another extension (data-model.md `Requirement.File`, `Requirement.Key`); a placeholder other than `{dir}` and `{stem}` or a lone brace in `File` or an existence rule's `Path` (data-model.md `Requirement.Path`); `Path` with `Type` not ending in `.md`; and, once names are resolved, a `document` requirement whose rule's `select.type` names a type that is no item type or names none, and an `items` requirement whose item type no type of `select.type` holds, a requirement inside `any` judged against the same `select`. Tag them `// bondstone: REQ-CFG-040`

**Checkpoint**: Every script of REQ-CFG-040 passes, and every other script still does.

---

## Phase 12: User Story 10 - List every rule in force (Priority: P10)

**Goal**: `bondstone rules` lists every rule and built-in check with its kind, effective severity, the layer that set it and its lock.

**Independent Test**: The scenarios of REQ-RUL-019.

### Tests for User Story 10 ⚠️

- [X] T062 [P] [US10] Write the scripts of REQ-RUL-019 in `testdata/scripts/`: `req-rul-019-rules-and-checks.txtar` (a preset `team` of its own, `adr` from the library; the lines the scenario names, the column layout and the last line of contracts/commands.md, exit 0), `req-rul-019-as-data.txtar` (one entry per line, in the same order, with every key the scenario names), `req-rul-019-a-wrong-configuration.txtar` (exit 2, no rule listed) and `req-rul-019-diff-rules-are-listed.txtar` (`starter-cli` from the library)

### Implementation for User Story 10

- [X] T063 [US10] Add data-model.md `Model.SetBy(name)` and `Model.LockedBy(name)` in `internal/config/severities.go`, recording which layer set a severity while the layers are applied (research R4), and data-model.md `Check.Varies` in `internal/diag/checks.go`, true for `document.placeholder` and `code.uncovered` only. No new tag; the tags `REQ-CFG-033` and `REQ-OUT-005` stay
- [X] T064 [US10] Add data-model.md `RulesPart` (`RuleLine.Name`, `RuleLine.Kind`, `RuleLine.Component`, `RuleLine.Description`, `RuleLine.Severity`, nil for `varies`, `RuleLine.Default`, nil for a check that `Varies`, `RuleLine.SetBy`, `RuleLine.Locked`) to `Report` in `internal/diag`, and write it in text and JSON in the shapes of `docs/cli/CMD-rules.md` and contracts/commands.md: columns as wide as their widest entry plus two spaces, no line ending in a space, and the count line. No tag
- [X] T065 [US10] Add `internal/cli/rules.go`: `runRules` checks the configuration as `profile check` does (`loadVerified` and `gate.Apply`), stops with its diagnostics and exit 2 on an error, and otherwise lists `m.RuleNames()` and `diag.Checks` together, sorted by full name, as research R10 says. Tag `runRules` `// bondstone: CMD-rules` and the function that builds the lines `// bondstone: REQ-RUL-019`. `Main` dispatches `rules`, the usage hint lists it, and `rules` is `Built` in `config.Commands`

**Checkpoint**: Every script of REQ-RUL-019 passes.

---

## Phase 13: User Story 11 - Explain a rule, a type or a built-in check (Priority: P11)

**Goal**: `bondstone explain <name>` says what a rule, a type or a check asks, for this configuration and this engine, and refuses a name that names nothing or more than one thing.

**Independent Test**: The scenarios of REQ-RUL-020 to REQ-RUL-023.

### Tests for User Story 11 ⚠️

- [X] T066 [P] [US11] Write the scripts of REQ-RUL-020 in `testdata/scripts/`: `req-rul-020-a-rule-of-the-library.txtar` (`starter-cli`; the parts in the order of contracts/commands.md, the fix with ` (not offered: this engine has no command status)`), `req-rul-020-a-short-name.txtar` and `req-rul-020-as-data.txtar` (`adr`)
- [X] T067 [P] [US11] Write the scripts of REQ-RUL-021 in `testdata/scripts/`: `req-rul-021-a-type-of-the-library.txtar` (`starter-cli`), `req-rul-021-rules-that-concern-a-type.txtar` (`adr`) and `req-rul-021-a-qualified-name.txtar` (the packs `a` and `b` of its own)
- [X] T068 [P] [US11] Write the scripts of REQ-RUL-022 in `testdata/scripts/`: `req-rul-022-a-check.txtar` and `req-rul-022-the-check-that-cannot-change.txtar`
- [X] T069 [P] [US11] Write the scripts of REQ-RUL-023 in `testdata/scripts/`, each exit 1 with the line of contracts/commands.md: `req-rul-023-unknown.txtar`, `req-rul-023-ambiguous.txtar` and `req-rul-023-a-type-and-a-rule-of-the-same-name.txtar`
- [X] T070 [P] [US11] Add a table test of `Concerns` to `internal/rules/concerns_test.go`: `type`, `role`, `trait` and `status` true and false for a type, other keys possible, `not` of possible, `all` and `any` of mixed values, a diff rule by its `nodes` trigger and an existence rule by its `type`

### Implementation for User Story 11

- [X] T071 [US11] In `internal/rules/concerns.go`, implement data-model.md `Concerns(m, rule, t)` in three values as research R12 says. Tag it `// bondstone: REQ-RUL-021`
- [X] T072 [US11] Add data-model.md `ExplainPart` and `Refusal` (`Refusal.Message`, `Refusal.Names`; outcome `violations`, exit 1) to `Report` in `internal/diag`, written in text and JSON in the shapes of `docs/cli/CMD-explain.md` and contracts/commands.md. No tag
- [X] T073 [US11] Add `internal/cli/explain.go` as research R12 says: `runExplain` takes exactly one name, checks the configuration as `rules` does (exit 2 on an error), and looks the name up. Each part is a function of its own with its tag: the lookup, the refusal of a name that names nothing (the closest names by Levenshtein distance, up to five) or several (`// bondstone: REQ-RUL-023`); a rule with its parts as written, severity, layer, lock, hint and fix, with the reason when the fix is not offered (`// bondstone: REQ-RUL-020`); a type from the model in the order of the reference, with the rules that `Concerns` keeps (`// bondstone: REQ-RUL-021`); and a check from `diag.Checks`, `config.invalid` saying that its severity cannot change (`// bondstone: REQ-RUL-022`). Tag `runExplain` `// bondstone: CMD-explain`. `Main` dispatches `explain`, the usage hint lists it, and `explain` is `Built` in `config.Commands` (depends on T071, T072)

**Checkpoint**: T070 and every script of REQ-RUL-020 to REQ-RUL-023 pass.

---

## Phase 14: User Story 12 - Test a component by its fixtures (Priority: P12)

**Goal**: `bondstone pack test` runs each fixture without a base as a repository of its own, apart from the user's git settings, compares what it expects with what is reported, and skips fixtures with a base.

**Independent Test**: The scenarios of REQ-FXT-001 to REQ-FXT-007.

### Tests for User Story 12 ⚠️

- [X] T074 [P] [US12] Write the scripts of REQ-FXT-001 in `testdata/scripts/`: `req-fxt-001-a-pack-whose-fixtures-pass.txtar` (`source library/packs/adr src/packs/adr`, then `rm` of every fixture with `base/`), `req-fxt-001-a-fixture-that-fails.txtar`, `req-fxt-001-not-a-component.txtar` (empty standard output, exit 3) and `req-fxt-001-no-fixtures.txtar`
- [X] T075 [P] [US12] Write the scripts of REQ-FXT-002 in `testdata/scripts/`, with the messages of contracts/commands.md: `req-fxt-002-what-a-fixture-lacks.txtar`, `req-fxt-002-entries-of-expect.txtar`, `req-fxt-002-waivers-need-a-date.txtar` and `req-fxt-002-crlf-and-a-byte-order-mark.txtar` (two components; the outputs compared after replacing the folder of each)
- [X] T076 [P] [US12] Write the scripts of REQ-FXT-003 in `testdata/scripts/`: `req-fxt-003-a-bridge-and-the-packs-beside-it.txtar` (`source` of `adr`, `capability` and `adr-capability` into `src/`, no library installed), `req-fxt-003-a-component-of-the-library-that-is-not-pinned.txtar` and `req-fxt-003-the-fixtures-date.txtar`
- [X] T077 [P] [US12] Write the scripts of REQ-FXT-004 in `testdata/scripts/`: `req-fxt-004-any-order-as-many-as-listed.txtar`, `req-fxt-004-detail-only-when-given.txtar`, `req-fxt-004-severity-counts.txtar`, `req-fxt-004-something-not-expected.txtar` and `req-fxt-004-a-wrong-configuration-in-a-fixture.txtar`
- [X] T078 [P] [US12] Write `testdata/scripts/req-fxt-005-a-pack-with-both.txtar`: `source library/packs/adr library/packs/adr`; the five fixtures the scenario names as skipped with the reason of contracts/commands.md, exit 0
- [X] T079 [P] [US12] Write the scripts of REQ-FXT-006 in `testdata/scripts/`: `req-fxt-006-the-users-git-settings.txtar` (`HOME` set to a folder with the `.gitconfig`, hooks folder and template folder of the scenario) and `req-fxt-006-nothing-left-behind.txtar` (`TMPDIR`, `TMP` and `TEMP` set to a folder that is empty afterwards, and `git status --porcelain --ignored` empty)
- [X] T080 [P] [US12] Write `testdata/scripts/req-fxt-007-pass-fail-and-skip-as-data.txtar`
- [X] T081 [P] [US12] Add a table test of the pairing to `internal/fixtures/compare_test.go`: entries with `detail` paired first, an entry without `node` and `file`, repeated entries, a severity that differs, and `suppressed`, which no diagnostic of this build pairs with

### Implementation for User Story 12

- [X] T082 [US12] Take the source under test as a second library in `internal/config/copies.go` and `load.go` (research R13): its copies come after the repository's own `.bondstone/` and before the installed library, data-model.md `Copy.Source` `FromSource`, named `<source>/…` in output, and need no pin. Tag the function that takes a copy from it without a pin `// bondstone: REQ-FXT-003`
- [X] T083 [US12] In `internal/fixtures/find.go`, find the components as research R13 says: each folder given, relative to the current folder, holding `<kind>.yaml` and lying in `<kind>s/`, else an environment error (exit 3); without folders, those of `.bondstone/packs`, `bridges` and `presets` at the root of the git working tree, sorted by kind and name; the source is the folder above `<kind>s/`; and the fixtures of each, sorted. Tag it `// bondstone: REQ-FXT-001`
- [X] T084 [US12] In `internal/fixtures/read.go`, read and check each fixture as REQ-FXT-002 and contracts/commands.md say: `fixture.yaml` through `yamlx` as configuration is, each key of data-model.md `Fixture` and `Entry`, `head/.bondstone/profile.yaml`, waivers needing `date`, `message` only with `base/`; each problem a `config.invalid` at its place, relative to the current folder, and none of the component's fixtures run then. Tag it `// bondstone: REQ-FXT-002`
- [X] T085 [US12] In `internal/fixtures/repo.go`, build each fixture's repository as research R13 says: `head/` copied byte for byte into `os.MkdirTemp`, then `git init --template=<empty>`, `add -A` and `commit --no-verify` with no `GIT_*` of the user, `HOME` and `XDG_CONFIG_HOME` empty, `GIT_CONFIG_NOSYSTEM=1`, fixed author, committer and dates, and the `-c` settings it lists; run `checkRepo` there with the fixture's `date` or today, the installed library and the source; a check that cannot run becomes the `config.invalid` of contracts/commands.md; the folders made writable and removed afterwards. Tag the running of the check `// bondstone: REQ-FXT-003` and the environment and removal `// bondstone: REQ-FXT-006`
- [X] T086 [US12] In `internal/fixtures/compare.go`, pair entries with diagnostics as research R13 says, giving `Result.Missing` and `Result.Unexpected`, tagged `// bondstone: REQ-FXT-004`; and skip a fixture with `base/` with the reason of contracts/commands.md, tagged `// bondstone: REQ-FXT-005`. `Run` only finds, reads, runs and compares in turn, and gets no tag
- [X] T087 [US12] Add data-model.md `FixturesPart` (`FixturesPart.Results`, `FixturesPart.None`, `FixturesPart.Tested`) to `Report` in `internal/diag`, written in text as contracts/commands.md says, untagged, and in JSON in the shape of REQ-FXT-007 (`component` with `kind`, `name`, `folder`; `fixture`; `result`; `reason`; `missing` as written; `unexpected` in the shape of `diagnostics`; `tested`), tagged `// bondstone: REQ-FXT-007`
- [X] T088 [US12] Add `internal/cli/packtest.go`: `runPackTest` takes folders, needs a git working tree only without them, reads no profile around them, passes `checkRepo` to `fixtures.Run`, and ends with exit 2 when a fixture is wrong, else 1 when one failed, else 0. Tag it `// bondstone: CMD-pack-test`. `Main` dispatches `pack test`, the usage hint lists it, and `pack test` is `Built` in `config.Commands` (depends on T082–T087)

**Checkpoint**: T081 and every script of REQ-FXT-001 to REQ-FXT-007 pass, and every other script still does.

---

## Phase 15: User Story 13 - Pass the fixtures of the library (Priority: P13)

**Goal**: Every fixture without a base of the library's packs, bridges and presets passes.

**Independent Test**: The scenario of REQ-FXT-008, through `TestFixturesOfTheLibrary`.

### Tests for User Story 13 ⚠️

- [X] T089 [US13] Write `TestFixturesOfTheLibrary` in `cmd/bondstone/repository_test.go`, with the comment `// The library: no fixture of library/ fails.` and, on the line above the function, `// bondstone: REQ-FXT-008`, as the user agreed: with `runInstalled`, it runs `pack test --format json` on every folder of `library/packs/`, `library/bridges/` and `library/presets/`, and fails on any fixture whose `result` is `"fail"`, on any diagnostic, and on an exit status other than 0

### Implementation for User Story 13

- [X] T090 [US13] Run `TestFixturesOfTheLibrary` and make it pass. For each fixture without a base that fails:
  - its head now breaks a rule that this build runs and its description does not concern: give the head what the rule asks, as T059 does for scripts;
  - its expect lacks a violation that its description shows, or lists one that this engine reports otherwise: correct `expect`;
  - the engine is wrong: fix the engine, and add the scenario that it lacked;
  - a component's rule is wrong: fix it in `library/`, and since a manifest is fingerprinted, pin this repository and `example/` again with `bondstone update` as AGENTS.md says, only once the user agrees.

  A fixture's own files are not fingerprinted, so a change to a fixture moves no pin. Note every fixture changed for T100

**Checkpoint**: `TestFixturesOfTheLibrary` passes.

---

## Phase 16: User Story 14 - Give every diagnostic a hint (Priority: P14)

**Goal**: Every diagnostic of rules and fixtures has a hint, and every built-in check is explained, its default marked where it varies.

**Independent Test**: The scenarios of REQ-OUT-005.

### Tests for User Story 14 ⚠️

- [X] T091 [P] [US14] Extend *Every diagnostic has a hint*, `TestEveryDiagnosticHasAHint` in `cmd/bondstone/hints_test.go`: it also runs `req-rul-*.txtar`, `req-fxt-*.txtar` and `acceptance-*.txtar`, and `checkHints` in `cmd/bondstone/script_test.go` also reruns `rules`, `explain` and `pack test` with `--format json`, checking the diagnostics of each and the `unexpected` diagnostics of each fixture. Update its comment
- [X] T092 [P] [US14] Extend *Every built-in check is explained*, `TestEveryCheckIsExplained` in `internal/diag/checks_test.go`: `Varies` is true for `document.placeholder` and `code.uncovered` and false for every other check

### Implementation for User Story 14

- [X] T093 [US14] Correct the hints in `internal/rules`, `internal/fixtures` and `internal/config` and the explanations in `internal/diag/checks.go` until T091 and T092 pass. The registry keeps its tag `REQ-OUT-005`

**Checkpoint**: `go test ./...` passes, except `TestDocumentsOfThisRepository` and `TestPinsOfThisRepository` where T099 is still open, and the acceptance scripts of Phase 17.

---

## Phase 17: Acceptance - Every kind of rule (scenario 18 of section 17, without diff rules)

**Purpose**: Each selector, requirement and kind of rule of section 7 of `docs/design.md` that runs without a base has a test, also those that the library does not use, each on a small repository of its own, never the example.

Each script writes a pack `kinds` of its own in `.bondstone/packs/kinds/` (no library, no pin) with the types it needs, a profile with one rule per thing it tests, named after it (such as `select-role` or `require-link-all`), and documents on which each rule holds for one node and breaks for another. It runs `check --format json` and compares the output with a file `want.json` in its archive with `cmp`, so that each rule is reported exactly where it breaks and nowhere else.

- [X] T094 [P] Write `testdata/scripts/acceptance-18-selectors.txtar`: one rule per selector key, `type` (one name, a list, a qualified name), `role`, `trait`, `status`, `finished`, `tagged` (with `code: {include: ["src/**"]}` and a tagged function), `fields` (text, a date, a boolean, a list), the keys of one map together, `all`, `any` and `not`, each with `require: {section: Notes}`
- [X] T095 [P] Write `testdata/scripts/acceptance-18-node-requirements.txtar`: one rule per requirement of a node rule, `link` with `all`, `link` with `where`, `min` and `max`, an inverse with a count, `field`, `section`, `text` with and without `section`, `items` with `where`, `document`, `tagged: true`, `tagged: false`, `file` on JSON, YAML and TOML with `field` and with `value`, a path given and one derived with `{dir}` and `{stem}`, a missing file and a missing key, `any`, and a list of requirements; one rule also has a `hint` and a `fix` that name `{node}` and the value of its requirement, so the filled hint and `fix` appear in `want.json`
- [X] T096 [P] Write `testdata/scripts/acceptance-18-existence-rules.txtar`: an existence rule without `type`, satisfied by any file at the derived path, one with `type`, broken by a document of another type and by none, a file at the root, where `{dir}` is empty, and a file that git ignores

**Checkpoint**: The three acceptance scripts pass, and with T091 every diagnostic in them has a hint.

---

## Phase 18: Polish & Cross-Cutting Concerns

**Purpose**: Before the last tasks, this repository, its example, `scripts/verify.sh` and the Spec Kit companion catch up with what the engine can do from now on: run node and existence rules, list and explain rules, types and checks, and test components by their fixtures.

- [X] T097 Move what the engine can do from now on from `.bondstone/profile.full.yaml` to `.bondstone/profile.yaml`. Compare the two: the full profile differs only by `adapters` (build `adapter`), so no key moves. Update the comment at the top of `.bondstone/profile.yaml`: `bondstone check` reads this one and checks this repository's configuration, documents, code tags and the node and existence rules of the components it takes and of the profile; the two rules it raises to errors are diff rules, which run once a check compares with a base. Update that of `.bondstone/profile.full.yaml` to match
- [X] T098 Remove the exception for `waiver.unused` on `discovery-capability/realised` from `TestPinsOfThisRepository` in `cmd/bondstone/repository_test.go`, with its comment: the example's waiver now drops a violation (spec.md Done When)
- [X] T099 Install the engine and the library into a scratch prefix as `specs/005-rules/quickstart.md` says, and run `bondstone update --restore` and `bondstone check` at the root and in a copy of `example/` (`git init` and `git add -A` there). Fix what the rules report in the documents, in `docs/` or `example/docs/`, until both report no error and no warning, but `cli/planned-untagged` on CMD-rules, CMD-explain and CMD-pack-test, which T112 to T114 resolve by moving them to experimental (research R15). Never add a severity, `ignore`, a waiver or a `not-documents` entry to make the check pass: ask the user instead. A problem in a library component is fixed in `library/`, and both repositories are pinned again with `bondstone update` as AGENTS.md says, only once the user agrees (depends on T059, T093, T097, T098)
- [X] T100 [P] Make `scripts/verify.sh` run every fixture it can run: after `bondstone check`, under the heading `== bondstone pack test`, run `"$exe" pack test` on every folder of `library/packs/`, `library/bridges/` and `library/presets/`, with the failure named `bondstone pack test`. The fixtures that this build's checks change were fixed in T090; run it, and fix any other that fails the same way. In its header comment, say that it runs every fixture without a base of the library, and list the others, which `pack test` skips until a check against a base exists (build `history`): the fixtures with `base/` of each component, by component, as `pack test` names them
- [X] T101 [P] Correct this repository's documents that the build has made untrue:
  - `AGENTS.md`: *Build and run* adds `bondstone rules`, `bondstone explain <name>` and `bondstone pack test library/packs/* library/bridges/* library/presets/*`; *Tests* names the harness command `source`, `TestFixturesOfTheLibrary` among the Go tests, and the scripts `acceptance-<n>-<part>.txtar` of section 17 with their first two lines; `scripts/verify.sh` runs `pack test` too; *Tag text* says that a requirement about this repository itself, such as REQ-FXT-008, is tagged on the Go test that holds it, the one exception to tag text in tests.
  - `docs/format.md`, section 7 *Rules* and section 13 *Fixtures*, where the engine reads rules, requirements, placeholders or fixtures differently from what it says.
  - `specs/005-rules/quickstart.md`, where the counts, messages or outputs differ from what the engine writes.
- [X] T102 Let the commands in `companion/spec-kit` use the bondstone commands that exist now: `check` with rules, `rules`, `explain` and `pack test`.
  - In `companion/spec-kit/extension/by-hand.md`:
    - The opening lists `bondstone rules`, `bondstone explain` and `bondstone pack test` among the commands that exist, and says that `bondstone check` also runs the node and existence rules.
    - *Steps*: the row *What a type or a rule asks* becomes `bondstone explain <name>`, which exists, with nothing by hand; add a row *List the rules in force*, `bondstone rules`, which exists; and a row *Test a component*, `bondstone pack test`, which exists, run after changing a pack, bridge or preset in `.bondstone/`, fixtures with a base skipped until a check against a base exists.
    - *Check*: `bondstone check` runs every node and existence rule of the profile, its presets, packs and bridges, at its effective severity and without what a waiver drops; when a violation offers a fix (` Fix:` in text, `fix` in JSON), run it instead of editing by hand, since a fix never adds a waiver, moves a pin or records known violations; when a hint is not enough, run `bondstone explain <rule>`. What stays by hand is the comparison with the target branch: statuses moved along `steps`, immutable documents, and the diff rules that the change sets off. Drop *`bondstone check` does not run the rules yet*.
  - In the *Check* step of `speckit.bondstone.design.md`, `speckit.bondstone.decide.md`, `speckit.bondstone.cli.md`, `speckit.bondstone.bug.md`, `speckit.bondstone.release.md` and `speckit.bondstone.finish.md` under `companion/spec-kit/extension/commands/`: run the fix a violation offers, and `bondstone explain <rule>` when its hint is not enough.
  - In `speckit.bondstone.design.md`, `speckit.bondstone.decide.md` and `speckit.bondstone.cli.md`: before writing a document, `bondstone explain <type>` says what its type and the rules that concern it ask.
- [X] T103 Run `scripts/build-v1.sh reinstall`. Check that `.specify/extensions/bondstone/by-hand.md`, the installed commands in `.claude/skills/speckit-bondstone-*/` and the tasks command in `.claude/skills/speckit-tasks/` now name `bondstone rules`, `bondstone explain` and `bondstone pack test`, and say that `bondstone check` runs the rules and offers fixes, so that finish uses them when this build ends (depends on T102)
- [X] T104 Run the install, the scenarios and the by-hand table of `specs/005-rules/quickstart.md`, then `scripts/verify.sh bondstone-v01`. Both pass, but for the three `cli/planned-untagged` warnings of T099, and the working tree holds no file that the runs wrote (depends on T099–T103)

---

## Phase 19: Documents (always last)

**Purpose**: The living docs say what was built. There is one task per node that the frontmatter of spec.md names. The bondstone finish command runs after the last task and is no task itself; it accepts ADR-036, ADR-037, ADR-038 and ADR-039, and the decisions under `decided-by` that are still proposed, once the user agrees.

The implementing tasks above tagged the code of every requirement, and T089 tagged REQ-FXT-008. Statuses move as `.specify/extensions/bondstone/by-hand.md` says: `planned` to `active` for a requirement and a command's `planned` to `experimental`, `draft` to `active` for a capability. After each activation, `bondstone check` with the prefix of T099 reports no `code.uncovered` for the requirement; if it does, its code is not tagged, and the task that implements it is reopened.

- [X] T105 Update CAP-rules in `docs/capabilities/CAP-rules.md` so that it says what was built: correct in place every requirement and scenario of REQ-RUL-001 to REQ-RUL-023 whose wording the implementation showed to be wrong or unclear, such as a message, a place, a detail or an order
- [X] T106 Update CAP-fixtures in `docs/capabilities/CAP-fixtures.md` so that it says what was built: correct REQ-FXT-001 to REQ-FXT-008 where the implementation showed them wrong or unclear, and add to REQ-FXT-002 what research R13 found uncovered, as the user agreed: a fixture whose check cannot run, such as a head profile whose `engine` range does not accept the engine or a pin of a component that the installed library does not hold, is reported as a `config.invalid` error at its `head/.bondstone/profile.yaml`, is listed neither as passed nor as failed, and the command ends with exit status 2
- [X] T107 Update CAP-configuration in `docs/capabilities/CAP-configuration.md` so that it says what was built: REQ-CFG-022, REQ-CFG-033, REQ-CFG-037, REQ-CFG-039 and REQ-CFG-040, their messages and the scenarios that T059 noted
- [X] T108 Update CAP-documents in `docs/capabilities/CAP-documents.md` so that it says what was built: REQ-DOC-001 runs the node and existence rules, and its scenarios read as their scripts now run
- [X] T109 Update CAP-output in `docs/capabilities/CAP-output.md` so that it says what was built: REQ-OUT-001 and REQ-OUT-002 with the fix, REQ-OUT-005 with the list of checks as the registry holds it and the scripts it covers, and the scenarios that T059 noted
- [X] T110 Update the reference `docs/cli/CMD-check.md` to match the code: rules in the description, the example of a rule's violation with its hint and ` Fix: ` exactly as the engine writes it, and `fix` as a list in the JSON table. CMD-check is `experimental` already, is tagged on `runCheck`, and stays so
- [X] T111 Update the reference `docs/cli/CMD-profile-check.md` to match the code: the messages of REQ-CFG-022, REQ-CFG-039 and REQ-CFG-040 as the engine writes them. CMD-profile-check is `experimental` already, is tagged on `profileCheck` in `internal/cli/profilecheck.go`, and stays so
- [X] T112 Update the reference `docs/cli/CMD-rules.md` to match the code, its examples and JSON exactly as the engine writes them, and move CMD-rules from `planned` to `experimental`. `cli/planned-untagged` no longer reports it
- [X] T113 Update the reference `docs/cli/CMD-explain.md` to match the code, the texts of contracts/commands.md where it lacks them, and move CMD-explain from `planned` to `experimental`
- [X] T114 Update the reference `docs/cli/CMD-pack-test.md` to match the code, the texts of contracts/commands.md where it lacks them, and what research R13 found uncovered, as in T106, and move CMD-pack-test from `planned` to `experimental`
- [X] T115 Activate REQ-RUL-001 in `docs/capabilities/CAP-rules.md`, and CAP-rules with it, from `draft` to `active`
- [X] T116 Activate REQ-RUL-002 in `docs/capabilities/CAP-rules.md`
- [X] T117 Activate REQ-RUL-003 in `docs/capabilities/CAP-rules.md`
- [X] T118 Activate REQ-RUL-004 in `docs/capabilities/CAP-rules.md`
- [X] T119 Activate REQ-RUL-005 in `docs/capabilities/CAP-rules.md`
- [X] T120 Activate REQ-RUL-006 in `docs/capabilities/CAP-rules.md`
- [X] T121 Activate REQ-RUL-007 in `docs/capabilities/CAP-rules.md`
- [X] T122 Activate REQ-RUL-008 in `docs/capabilities/CAP-rules.md`
- [X] T123 Activate REQ-RUL-009 in `docs/capabilities/CAP-rules.md`
- [X] T124 Activate REQ-RUL-010 in `docs/capabilities/CAP-rules.md`
- [X] T125 Activate REQ-RUL-011 in `docs/capabilities/CAP-rules.md`
- [X] T126 Activate REQ-RUL-012 in `docs/capabilities/CAP-rules.md`
- [X] T127 Activate REQ-RUL-013 in `docs/capabilities/CAP-rules.md`
- [X] T128 Activate REQ-RUL-014 in `docs/capabilities/CAP-rules.md`
- [X] T129 Activate REQ-RUL-015 in `docs/capabilities/CAP-rules.md`
- [X] T130 Activate REQ-RUL-016 in `docs/capabilities/CAP-rules.md`
- [X] T131 Activate REQ-RUL-017 in `docs/capabilities/CAP-rules.md`
- [X] T132 Activate REQ-RUL-018 in `docs/capabilities/CAP-rules.md`
- [X] T133 Activate REQ-RUL-019 in `docs/capabilities/CAP-rules.md`
- [X] T134 Activate REQ-RUL-020 in `docs/capabilities/CAP-rules.md`
- [X] T135 Activate REQ-RUL-021 in `docs/capabilities/CAP-rules.md`
- [X] T136 Activate REQ-RUL-022 in `docs/capabilities/CAP-rules.md`
- [X] T137 Activate REQ-RUL-023 in `docs/capabilities/CAP-rules.md`
- [X] T138 Activate REQ-FXT-001 in `docs/capabilities/CAP-fixtures.md`, and CAP-fixtures with it, from `draft` to `active`
- [X] T139 Activate REQ-FXT-002 in `docs/capabilities/CAP-fixtures.md`
- [X] T140 Activate REQ-FXT-003 in `docs/capabilities/CAP-fixtures.md`
- [X] T141 Activate REQ-FXT-004 in `docs/capabilities/CAP-fixtures.md`
- [X] T142 Activate REQ-FXT-005 in `docs/capabilities/CAP-fixtures.md`
- [X] T143 Activate REQ-FXT-006 in `docs/capabilities/CAP-fixtures.md`
- [X] T144 Activate REQ-FXT-007 in `docs/capabilities/CAP-fixtures.md`
- [X] T145 Activate REQ-FXT-008 in `docs/capabilities/CAP-fixtures.md`; T089 tagged `TestFixturesOfTheLibrary` for it
- [X] T146 Activate REQ-CFG-039 in `docs/capabilities/CAP-configuration.md`
- [X] T147 Activate REQ-CFG-040 in `docs/capabilities/CAP-configuration.md`
- [X] T148 REQ-CFG-022 in `docs/capabilities/CAP-configuration.md` is active already. Check that `internal/config/rules.go` carries `bondstone: REQ-CFG-022` on the check of a fix, and leave its status
- [X] T149 REQ-CFG-033 in `docs/capabilities/CAP-configuration.md` is active already. Check that `internal/config/severities.go` and `internal/gate/gate.go` carry `bondstone: REQ-CFG-033`, and leave its status
- [X] T150 REQ-CFG-037 in `docs/capabilities/CAP-configuration.md` is active already. Check that `internal/gate/gate.go` carries `bondstone: REQ-CFG-037`, and leave its status
- [X] T151 REQ-DOC-001 in `docs/capabilities/CAP-documents.md` is active already. Check that `internal/cli/check.go` carries `bondstone: REQ-DOC-001`, and leave its status
- [X] T152 REQ-OUT-001 in `docs/capabilities/CAP-output.md` is active already. Check that `internal/diag/report.go` carries `bondstone: REQ-OUT-001` on the writer and the quoting of a fix, and leave its status
- [X] T153 REQ-OUT-002 in `docs/capabilities/CAP-output.md` is active already. Check that `internal/diag/json.go` carries `bondstone: REQ-OUT-002`, and leave its status
- [X] T154 REQ-OUT-005 in `docs/capabilities/CAP-output.md` is active already. Check that the registry in `internal/diag/checks.go` carries `bondstone: REQ-OUT-005`, and leave its status

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: No dependencies. T001 to T004 in parallel.
- **Foundational (Phase 2)**: Depends on Setup. T005 after T004; T006 and T007 in parallel with it; T008 last. Blocks all user stories.
- **User Stories (Phases 3–16)**: In priority order, P1 to P14. Each builds on what the stories before it run:
  - US2 fills in the hints and fixes of the violations of US1.
  - US3 adds selector keys to the `Match` of US1.
  - US4, US5, US6 and US7 add requirements to the switch of US1; US7 combines those of US4 to US6.
  - US8 adds existence rules beside the node rules of US1, and brings the existing scripts in line once every kind of requirement runs (T059).
  - US9 judges the requirements of US4 to US8 in the configuration.
  - US10 and US11 read the model only; US11's `Concerns` judges selectors as US3 matches them.
  - US12 runs the whole check of US1–US9 in each fixture; US13 runs the library's fixtures with it.
  - US14 covers the diagnostics of every story before it.
- **Acceptance (Phase 17)**: Depends on US1–US9; its hints are checked once T091 is done.
- **Polish (Phase 18)**: Depends on all user stories and on Phase 17. T097 and T098 first, then T099. T100 and T101 alongside T099. T102 before T103. T104 last.
- **Documents (Phase 19)**: Depends on Polish. T105–T114 first. Then T115–T154 in any order, except that T115 and T138 also activate their capability.

### Scenario scripts across stories

Each story first writes the scripts of the requirements it delivers, and they fail. A script whose rule asks something that a later story brings, or that shows a filled-in hint or a fix, passes only once that story is done; each checkpoint names what passes then. By the end of US8 every script up to REQ-RUL-018 passes, and by the end of US14 every script does.

### Within Each User Story

- Scripts and unit tests come first, and they fail before the implementation.
- The configuration and the graph (`internal/config`, `internal/documents`) come before `internal/rules`, which reads them; `internal/rules` and `internal/fixtures` come before `internal/cli`, which calls them.
- Each implementing task tags the function that does what its requirement says, and nothing that only wires.

### Parallel Opportunities

- T001 to T004; T006 and T007 alongside T005.
- Within each story, every script task and unit test task marked [P].
- The script tasks of a later story as soon as its requirements are clear, since they only add files to `testdata/scripts/`.
- T094 to T096 together.
- In Polish, T100 and T101 alongside T099.

---

## Parallel Example: User Story 1

```bash
# The scripts of the requirements of User Story 1, together:
Task: "Write the scripts of REQ-RUL-001 in testdata/scripts/"
Task: "Write the scripts of REQ-RUL-002 in testdata/scripts/"
Task: "Write the scripts of REQ-RUL-010 in testdata/scripts/"
Task: "Write testdata/scripts/req-cfg-037-a-rule-of-a-pack.txtar"

# Then, one after another, since each uses the one before:
Task: "Section of a node in internal/documents"
Task: "type, role and trait in internal/rules/select.go"
Task: "The section requirement in internal/rules/require.go"
Task: "Run every node rule in internal/rules/check.go"
Task: "Severities and waivers of rules in internal/gate/gate.go"
```

---

## Implementation Strategy

### MVP First (User Story 1 Only)

1. Complete Phase 1: Setup.
2. Complete Phase 2: Foundational.
3. Complete Phase 3: User Story 1.
4. **STOP and VALIDATE**: `adr/alternatives` is reported on an accepted decision without Alternatives, at the severity in force, and a waiver of it drops it and counts as used.

### Incremental Delivery

1. Setup and Foundational: `check` calls the rules, which report nothing yet.
2. US1: node rules run with type, role and trait, and sections (MVP).
3. US2: hints are filled in and fixes offered; the configuration refuses what no violation could fill.
4. US3: every selector key.
5. US4 to US7: every requirement of a node rule.
6. US8: existence rules; the existing scripts are brought in line.
7. US9: requirements whose parts do not fit are refused.
8. US10 and US11: `rules` and `explain`.
9. US12 and US13: `pack test`, and the library's fixtures pass.
10. US14: every diagnostic has a hint.
11. Acceptance 18, Polish, then Documents; then the finish command.

---

## Notes

- [P] tasks = different files, no dependencies on incomplete tasks.
- Commit after each task or logical group.
- Never weaken the configuration, move a pin or accept a decision without the user.
- Tag text stays out of Go files, but the tag of REQ-FXT-008 on `TestFixturesOfTheLibrary`, which the user agreed to: code that holds tags is a fixture under `testdata/`.
