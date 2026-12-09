---

description: "Task list for the feature Adapter"
---

# Tasks: Adapter

**Input**: Design documents from `specs/006-adapter/`

**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/configuration.md, contracts/documents.md, contracts/commands.md, quickstart.md

**Tests**: Requested. Every scenario of every requirement under `delivers` has one test, the active requirements this build changes included. Most tests are testscript scripts named `testdata/scripts/req-<cap>-<nnn>-<scenario>.txtar`: each writes a whole repository, runs `git init` and runs the real binary. Its first two lines are `# bondstone: <requirement>` and `# Scenario: <name>`, exactly as the capability writes them. The file name of a new script is the scenario's name in lowercase, with words joined by `-` and other punctuation dropped (`The folder's name` gives `the-folders-name`, `Two adapters, one place` gives `two-adapters-one-place`); a script that exists keeps its name.

A scenario that names the library's adapter `speckit`, or another component of the library (`adr`, `bug`, `capability`, `change-capability`, `starter`, `starter-cli`), takes it as users do: `engine $WORK/.home/p`, `library $WORK/.home/p`, the profile names it, and `exec bondstone update` pins it before the command of the scenario. A scenario that names the adapter `tracker` writes it in the archive at `.bondstone/adapters/tracker/adapter.yaml` exactly as REQ-ADP-001 gives it (version 1.0.0, `engine: ^1.0`, `tool: {name: tracker, tested: ["^2.0"]}`, `roles: {change: [story]}`, one type `story` with `path: stories/{id}.md`, `id: "ST-{n}"`, `title: {key: name}`, `status: {key: state}`, `links: {key: refs}` and the traits `lifecycle: {statuses: [open, done]}` and `finished: [done]`), where it needs no pin; other adapters of a scenario (`a`, `b`, the adapters of REQ-ADP-002) are written the same way. A scenario that gives two copies of a repository writes both in one script, runs `git init` and the command in each (`cd`), and compares their outputs with `cmp`; a copy with CRLF and a byte-order mark gets them from `crlf` and `bom`, and a copy of `speckit` whose manifest changes is taken as a folder of its own with `source library/adapters/speckit …`. Each document and each file of a tool holds only what its scenario needs, and satisfies every rule of the components in use that the scenario does not name, so that the output is exactly what the scenario says.

The scenarios that the requirements give this repository or the library are Go tests in `cmd/bondstone/repository_test.go`: *This repository* of REQ-CFG-028 is `TestThisRepository`, *This repository* of REQ-ADP-009 is `TestDocumentsOfThisRepository`, and *The library* of REQ-FXT-008 is `TestFixturesOfTheLibrary`. `TestEveryDiagnosticHasAHint` in `cmd/bondstone/hints_test.go` covers every new script as it covers every `req-*` script; no built-in check is new, so `TestEveryCheckIsExplained` does not change.

The active requirements this build changes are REQ-CFG-006, 008, 009, 010, 020, 021, 023, 024, 028, 029, 030, 031, REQ-CMP-002, 004, 005, 006, 008, 013, REQ-DOC-002, 004, 005, 007, 010, 011, REQ-FXT-001, 003, 008 and REQ-RUL-002 and 021. The design commit 63fcf36 added a scenario to REQ-CFG-006, 009, 020, 021, 028, 029, 030, 031, REQ-CMP-002, 004, 006, 008, 013, REQ-FXT-001, 003 and REQ-RUL-002 and 021, each of which gets a new test here, and changed *A key this engine does not read* of REQ-CFG-006, *No range* of REQ-CFG-008, *Order does not matter* of REQ-CFG-009, *A component made for another engine* of REQ-CFG-010, *One pack* and *Counts as data* of REQ-CFG-028, *A preset of the repository* and *The presets of the library* of REQ-CFG-031, *In use and available* of REQ-CMP-013 and *The library* of REQ-FXT-008, whose tests change here. Every other scenario of these requirements is unchanged: its script or Go test must still pass. REQ-CFG-023, REQ-CFG-024, REQ-CMP-005 and REQ-DOC-002 to 011 gained no scenario of their own; what they now say of adapters is held by the scenarios of CAP-adapters.

**Code tags**: A task that implements a requirement puts `// bondstone: <id>` on the line above the function or block that does what the requirement says. The reader of an adapter's manifest, the reader of an adapter's type, the match of a place, the branch that sends a tool's file away from `load`, and each part that the tool reader reads (id, title, status, links) is a function of its own with its own tag, so that a later build that wires in more (`new`, `status` and `supersede` refusing an adapter's type, `gen` writing an adapter's view, git sources, a base) adds functions and calls without touching an earlier requirement. Code that only wires parts together gets no tag:

- the new kind `config.AdapterKind` and the fourth kind added to the lists that walk the kinds, where the function that walks them is tagged already (`library.Kinds`, `settle`, `loadPacksAndBridges`, the harness command `library`);
- the data types and fields of data-model.md: `Tool`, `Type.Reading` and `Type.Adapted`, `Profile.Adapters`, `Component.Adapters`, `Model.Adapters`, `Counts.Adapters`, and the helper that finds the owner of a type among packs and adapters;
- `components()` listing adapters, the call of the views reader of a pack for an adapter's views, the call of `refs` for `adapters`, the dispatch in `read` once a tool's file is told apart;
- the writers of `diag` that only render a part that a tagged function built;
- the tests and their fixtures, but the two Go tests of this repository that the user agreed carry a tag: `TestFixturesOfTheLibrary` for REQ-FXT-008, as now, and `TestDocumentsOfThisRepository` for REQ-ADP-009, which has no code of its own (plan.md, *Code tags*).

The tags that already exist stay where they are, also when the tagged function now walks adapters too: `REQ-CFG-006` in `internal/config/profile.go`, `REQ-CFG-008` in `internal/config/refs.go` and `internal/semver/`, `REQ-CFG-009` and `REQ-CFG-010` in `internal/config/component.go` and `copies.go`, `REQ-CFG-020` in `internal/config/bridges.go` and `resolve.go`, `REQ-CFG-021` in `resolve.go`, `REQ-CFG-023` in `internal/config/views.go`, `REQ-CFG-024` in `internal/config/fields.go` and `internal/pattern/pattern.go`, `REQ-CFG-028` in `internal/config/load.go` and `internal/diag/`, `REQ-CFG-029` and `REQ-CFG-030` in `internal/config/refnames.go`, `REQ-CFG-031` in `component.go`, `REQ-CMP-002` in `copies.go`, `REQ-CMP-004` in `internal/library/fingerprint.go`, `REQ-CMP-005`, `REQ-CMP-006` and `REQ-CMP-013` in `internal/config/pins.go` and `catalogue.go`, `REQ-CMP-008` in `internal/pins/` and `internal/cli/update.go`, `REQ-DOC-002`, `004` and `005` in `internal/documents/find.go` and `read.go`, `REQ-DOC-007` in `fields.go`, `REQ-DOC-010` in `sections.go`, `REQ-DOC-011` in `links.go`, `REQ-FXT-001` in `internal/fixtures/find.go`, `REQ-FXT-003` in `copies.go` and `internal/fixtures/repo.go`, `REQ-RUL-002` in `internal/rules/select.go`, and `REQ-RUL-021` in `internal/cli/explain.go` and `internal/rules/concerns.go`.

**Organization**: One phase per user story of spec.md, then Polish and Documents. A script that names `speckit` passes only once US2 takes adapters from the library; a script whose output holds the counts of `profile check` changes in US1 and passes from then on; each checkpoint says what passes then. `TestThisRepository`, `TestDocumentsOfThisRepository` and `TestPinsOfThisRepository` pass with the profile as it is until T102 moves it onto `speckit@^1.0`, and again once the user has agreed to the pin of T103.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies on incomplete tasks)
- **[Story]**: The user story the task belongs to (US1 to US9)

## Path Conventions

A single Go module at the root of the repository, laid out as plan.md shows: `cmd/bondstone/`, `internal/<package>/`, `testdata/scripts/`, and `library/adapters/speckit/`, which this build does not change.

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: The fourth kind of component, the data types of data-model.md, and a harness that installs adapters. None of it gets a tag, and no behaviour changes: `go test ./...` passes as before.

- [ ] T001 [P] Add `AdapterKind Kind = "adapter"` to `internal/config/component.go` beside `PackKind`, `BridgeKind` and `PresetKind`, with its folder `adapters` and its manifest `adapter.yaml` wherever a kind gives them (data-model.md `Kind`). Do not yet add it to any list that walks the kinds
- [ ] T002 [P] Add the data types of data-model.md, unused yet: `Tool` (`Tool.Name`, `Tool.Tested`, each range with its text) and `Component.Tool` in `internal/config/component.go`; `Reading` (`Reading.TitleKey`, `Reading.TitleLevel`, `Reading.TitlePattern`, `Reading.TitleText`, `Reading.StatusKey`, `Reading.LinksInFront`, `Reading.LinksKey`), `Type.Reading` and `Type.Adapted()` in `internal/config/types.go`; `Profile.Adapters` in `internal/config/profile.go`; `Component.Adapters` for a preset; and `Model.Adapters` beside `Packs` and `Bridges` in `internal/config/load.go`. `go build ./...` passes
- [ ] T003 [P] Make the harness command `library PREFIX` in `cmd/bondstone/script_test.go` (`installLibrary`) copy the manifest `adapter.yaml` and the `templates/` of every folder of `library/adapters/` too, as it copies those of packs, bridges and presets, and not their fixtures, so that `library/adapters/speckit/adapter.yaml` lands in `PREFIX/share/bondstone/library/adapters/speckit/`. `TestFixturesOfTheLibrary` and the other Go tests that call `installLibrary` take it too

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Every code that looks up a type, a role or a view among packs looks among adapters too, so that an adapter's types are ordinary types to rules, explain and the document reader. This is wiring and gets no new tag; with no adapter loaded yet, nothing changes.

**⚠️ CRITICAL**: No user story work can begin until this phase is complete

- [ ] T004 Make `components()` in `internal/config/resolve.go` list packs, bridges, then adapters (research R1), so that the index of names, link and rule resolution, views, view files and counts take adapters in. Add one helper that finds the component that declares a type among `Model.Packs` and `Model.Adapters` (research R4), and use it in `resolveType`, `resolveQualified`, `notInScope` and `typesIn` in `internal/config/resolve.go`, in `Model.DocumentType` and `Model.Types` in `internal/config/lookup.go` (types of packs, then of adapters, each by component name, data-model.md `Model`), and in `typesNamed` in `internal/cli/explain.go`. Leave `scopeOf` as it is until T081. `go test ./...` passes unchanged

**Checkpoint**: Foundation ready. An adapter can now be loaded and its types looked up.

---

## Phase 3: User Story 1 - Load an adapter of the repository (Priority: P1) 🎯 MVP

**Goal**: The profile may name an adapter; the engine reads its manifest and types from `.bondstone/adapters/`, refuses what an adapter or its type may not have, and counts what it loaded.

**Independent Test**: The scripts of REQ-ADP-001, REQ-ADP-002, REQ-CFG-006, 008, 009, 010 and 028 pass, but *The Spec Kit adapter of the library* and *An adapter* of REQ-CFG-028, which pass once US2 is done.

### Tests for User Story 1

> Write these tests first, and see them fail before the implementation.

- [ ] T005 [P] [US1] Write `testdata/scripts/req-adp-001-an-adapter-of-the-repository.txtar` for *An adapter of the repository* of REQ-ADP-001, with the adapter `tracker`: `profile check` writes exactly the two lines `Configuration is valid: 0 presets, 0 packs, 0 bridges, 1 adapter, 1 type, 0 links, 0 rules, 0 views.` and `0 errors, 0 warnings`, exit status 0
- [ ] T006 [P] [US1] Write `testdata/scripts/req-adp-001-the-spec-kit-adapter-of-the-library.txtar` for *The Spec Kit adapter of the library* of REQ-ADP-001: installed library, `adapters: [speckit@^1.0]`, `exec bondstone update`, then `profile check` writes `… 1 adapter, 1 type, 0 links, 0 rules, 1 view.` and `0 errors, 0 warnings`
- [ ] T007 [P] [US1] Write `testdata/scripts/req-adp-001-what-an-adapter-does-not-have.txtar` for *What an adapter does not have* of REQ-ADP-001: `links` and `rules` added to `tracker` give the two `config.invalid` errors of contracts/configuration.md, at each key, saying that an adapter has none
- [ ] T008 [P] [US1] Write `testdata/scripts/req-adp-001-what-an-adapter-must-have.txtar` for *What an adapter must have* of REQ-ADP-001: four adapters in use, without `tool`, with `tool: {name: tracker}`, with `tested: [2.x]` and with `types: {}`; each error at the place and with the message that the scenario and contracts/configuration.md give, the range one as REQ-CFG-008 gives it
- [ ] T009 [P] [US1] Write `testdata/scripts/req-adp-001-roles-of-its-own-types-only.txtar` for *Roles of its own types only* of REQ-ADP-001: the pack `bug` in use from the installed library, `roles: {change: [story, bug]}` gives `config.invalid` at `bug` in `roles`, listing `story`
- [ ] T010 [P] [US1] Write `testdata/scripts/req-adp-001-crlf-and-a-byte-order-mark.txtar` for *CRLF and a byte-order mark* of REQ-ADP-001: two copies of `tracker`, the second through `crlf` and `bom`, each with an unknown key at line 9, column 3 of `adapter.yaml`; `profile check --format json` of both are identical (`cmp`) and name line 9, column 3
- [ ] T011 [P] [US1] Write `testdata/scripts/req-adp-002-the-place-holds-the-id.txtar` for *The place holds the id* of REQ-ADP-002: `path: stories/story.md` and `path: stories/{id}/{id}.md` each give the `config.invalid` of contracts/configuration.md at `path`, saying `never` and `2 times`
- [ ] T012 [P] [US1] Write `testdata/scripts/req-adp-002-an-id-without-fields.txtar` for *An id without fields* of REQ-ADP-002: `id: "ST-{number}"` gives the `config.invalid` of contracts/configuration.md at `id`
- [ ] T013 [P] [US1] Write `testdata/scripts/req-adp-002-titles-that-do-not-fit.txtar` for *Titles that do not fit* of REQ-ADP-002: the four types give four errors, the level, the pattern without a group, the lookaround as REQ-CFG-024 gives it, and the key `name`
- [ ] T014 [P] [US1] Write `testdata/scripts/req-adp-002-status-and-lifecycle.txtar` for *Status and lifecycle* of REQ-ADP-002: `status` without a lifecycle, `steps` in the lifecycle, and a lifecycle without `status` give the three errors of contracts/configuration.md
- [ ] T015 [P] [US1] Write `testdata/scripts/req-adp-002-what-a-type-of-an-adapter-does-not-have.txtar` for *What a type of an adapter does not have* of REQ-ADP-002: `fields`, `sections`, the trait `owned` and `links: header` give four errors, as contracts/configuration.md writes them
- [ ] T016 [P] [US1] Write `testdata/scripts/req-cfg-006-adapters.txtar` for the new scenario *Adapters* of REQ-CFG-006 (`tracker`, nothing reported, exit status 0), and change `testdata/scripts/req-cfg-006-key-this-engine-does-not-read.txtar` to the changed scenario: the profile holds `sources: [{git: "https://example.com/team.git", ref: v1}]`, and `sources` is the unknown key
- [ ] T017 [P] [US1] Change `testdata/scripts/req-cfg-008-no-range.txtar` to the changed scenario *No range* of REQ-CFG-008: `packs: [adr]` and `adapters: [speckit]`, and it reports that `adr@<range>` and `speckit@<range>` were expected
- [ ] T018 [P] [US1] Write `testdata/scripts/req-cfg-009-a-missing-adapter.txtar` for *A missing adapter* of REQ-CFG-009 (`adapters: [jira@^1.0]`, `config.invalid` at the entry naming `.bondstone/adapters/jira/adapter.yaml`, exit status 2), and change `testdata/scripts/req-cfg-009-order-does-not-matter.txtar` to the changed scenario: both copies name packs, bridges and adapters of their own in different orders, with problems in those components, and `profile check --format json` gives identical outputs
- [ ] T019 [P] [US1] Change `testdata/scripts/req-cfg-010-component-for-another-engine.txtar` to the changed scenario *A component made for another engine* of REQ-CFG-010: a pack and an adapter, each with `engine: ">=99.0"`, give `config.invalid` at the `engine` of each, naming the running version
- [ ] T020 [P] [US1] Change the counts of REQ-CFG-028: `testdata/scripts/req-cfg-028-one-pack.txtar` expects `Configuration is valid: 0 presets, 1 pack, 0 bridges, 0 adapters, 1 type, 1 link, 1 rule, 1 view.` and `testdata/scripts/req-cfg-028-counts-as-data.txtar` the `loaded` of the changed scenario, with `"adapters": 0` between `bridges` and `types`; write `testdata/scripts/req-cfg-028-an-adapter.txtar` for *An adapter*: the same repository with `adapters: [speckit@^1.0]`, installed library and `exec bondstone update`, expects `… 1 adapter, 2 types, 1 link, 1 rule, 2 views.`
- [ ] T021 [P] [US1] Add `0 adapters` to the expected output of every other script that holds the counts of `profile check` (research R8): in text `… N bridges, 0 adapters, N types …`, in JSON `"adapters": 0` between `bridges` and `types`, in `testdata/scripts/req-cfg-001-run-from-a-subfolder.txtar`, `req-cfg-003-other-excludes-do-not-count.txtar`, `req-cfg-003-tracked-although-ignored.txtar`, `req-cfg-006-smallest-profile.txtar`, `req-cfg-013-valid-patterns.txtar`, `req-cfg-015-two-links-same-name.txtar`, `req-cfg-021-same-type-in-two-packs.txtar`, `req-cfg-029-what-every-node-has-and-what-is-not-checked.txtar`, `req-cfg-031-a-preset-of-the-repository.txtar` (*A preset of the repository*, changed: `1 preset, 1 pack, 0 bridges, 0 adapters, 1 type, 1 link, 2 rules, 0 views.`), `req-cfg-031-the-presets-of-the-library.txtar` (*The presets of the library*, changed: `2 presets, 5 packs, 7 bridges, 0 adapters,`) and `req-out-004-warnings-do-not-fail.txtar`. Search `testdata/` again for `Configuration is valid:` and `"loaded"` so that none is left out
- [ ] T022 [P] [US1] Add a unit test of the adapter manifest's keys to `internal/config/adapters_test.go`: a valid `tracker` gives one component of kind `adapter` with `Tool.Name`, `Tool.Tested` with its texts, one type with `Adapted()` and the `Reading` of each title, status and links form (data-model.md `Reading.TitleKey`, `Reading.TitleLevel`, `Reading.TitlePattern`, `Reading.TitleText`, `Reading.StatusKey`, `Reading.LinksInFront`, `Reading.LinksKey`), and a pack's type has `Reading` nil

### Implementation for User Story 1

- [ ] T023 [US1] Read `adapters` in the profile in `internal/config/profile.go`, with `refs` as `packs` and `bridges` are, into `Profile.Adapters` (data-model.md `Profile.Adapters`), so that it is no unknown key any more and its entries are read as `name@range` (REQ-CFG-006, REQ-CFG-008). The tags `REQ-CFG-006` on the profile's reader and `REQ-CFG-008` on `refs` stay where they are and cover it
- [ ] T024 [US1] Load the adapters that the profile names in `internal/config/copies.go`: `settle` and `loadPacksAndBridges` walk the kinds pack, bridge, adapter (research R1), from `.bondstone/adapters/<name>/adapter.yaml` of the repository, into `Model.Adapters`; a missing one names `.bondstone/adapters/<name>/adapter.yaml` with the message of every kind. The existing `REQ-CFG-009` tags cover it (REQ-CFG-009)
- [ ] T025 [US1] Accept an adapter's manifest in `manifest` in `internal/config/component.go`: `version`, `engine` and `description` as for every kind, and the keys of an adapter, `tool`, `types`, `roles` and `views` (REQ-CFG-010; its tag stays). Write `readAdapter` with the tag `// bondstone: REQ-ADP-001`: `tool` required, with `name`, non-empty text, and `tested`, a non-empty list of ranges read with the range reader of REQ-CFG-008 (data-model.md `Tool.Name`, `Tool.Tested`); `types` required and holding at least one type; `roles` read with the bridge's roles reader, each type named one of the adapter's own, else the error that lists its types; `views` read with the views reader of a pack; `links` and `rules` present but not allowed, with the message and hint of contracts/configuration.md. Give each new problem a `Problem` value with its hint in `internal/diag/` (depends on T002, T024)
- [ ] T026 [US1] Create `internal/config/adapters.go` with `readAdapterType`, tagged `// bondstone: REQ-ADP-002`, which reads only `description`, `path`, `id`, `title`, `status`, `links` and `traits` (research R3) into a `config.Type` of kind `DocumentType` whose `Pack` is the adapter and whose `Reading` says where its title, status and links are (data-model.md `Type.Reading`, `Reading.TitleKey`, `Reading.StatusKey`, `Reading.LinksInFront`, `Reading.LinksKey`): `path` with `pathPattern` and `{id}` exactly once; `id` with `idPattern`, whose message names the adapter case; `traits` with `readTraits` after a first pass that allows only `lifecycle` with `statuses`, `derived-status`, `finished` and `indexed`; `status` and `lifecycle` both or neither; `links` either `frontmatter` or `{key: …}`; any other key of a pack's type refused with the message that lists what an adapter's type has. Each message and hint as contracts/configuration.md gives it, as a `Problem` in `internal/diag/`. Call it from `readAdapter` (depends on T025)
- [ ] T027 [US1] In `internal/config/adapters.go`, write the reader of `title` as a function of its own, tagged `// bondstone: REQ-ADP-002, REQ-CFG-024`: `{key: k}` or `{heading: n, pattern: p}`, the level an integer from 1 to 6, the pattern read with the pattern reader of REQ-CFG-024, so that lookaround, a backreference and a syntax error give its messages, and with at least one group (`regexp.NumSubexp`), into `Reading.TitleKey`, or `Reading.TitleLevel`, `Reading.TitlePattern` and `Reading.TitleText` (data-model.md) (depends on T026)
- [ ] T028 [US1] Count adapters in `count()` in `internal/config/load.go` into `Counts.Adapters` (data-model.md `Counts.Adapters`), the types and views of adapters among `types` and `views`; write `N adapter(s)` between bridges and types in the text line of `internal/diag/report.go` and `adapters` between `bridges` and `types` in `loaded` in `internal/diag/json.go`, singular for 1 (contracts/commands.md, *profile check*). The `REQ-CFG-028` tags on `count()` and the writers stay and cover it
- [ ] T029 [US1] Run `go test ./cmd/bondstone -run 'TestScripts/(req-adp-00[12]|req-cfg-0(06|08|09|10|28))'` and `go test ./internal/config/...`: all pass but the two scripts that name `speckit`; then `go test ./...`, whose only failures are scripts that name `speckit` (depends on T023–T028)

**Checkpoint**: An adapter of the repository loads, is counted, and every key it or its types may not have is refused.

---

## Phase 4: User Story 2 - Take adapters from the installed library, pinned and listed (Priority: P2)

**Goal**: An adapter is found, fingerprinted, pinned, verified and listed by `bondstone packs` as every other component is, and a copy in the repository wins over the library's.

**Independent Test**: The scripts of REQ-CMP-002, 004, 005, 006, 008 and 013 pass, and so do *The Spec Kit adapter of the library* of REQ-ADP-001, *No range* of REQ-CFG-008 and *An adapter* of REQ-CFG-028.

### Tests for User Story 2

- [ ] T030 [P] [US2] Write `testdata/scripts/req-cmp-002-an-adapter-of-the-repository-comes-first.txtar` for *An adapter of the repository comes first* of REQ-CMP-002: `source library/adapters/speckit .bondstone/adapters/speckit`, installed library, no pins; `profile check` reports nothing, exit status 0, and `packs` lists the repository's copy of `speckit` as in use and the library's as available
- [ ] T031 [P] [US2] Write `testdata/scripts/req-cmp-004-an-adapter.txtar` for *An adapter* of REQ-CMP-004: pins written by `update`, then the installed `adapter.yaml` through `crlf` and `bom`, and, in a second step, a word changed in `fixtures/passes/head/specs/…/spec.md` of the installed copy (copied there with `source`); `update --restore` says each time that every pinned component is installed as pinned, exit status 0
- [ ] T032 [P] [US2] Write `testdata/scripts/req-cmp-006-an-adapter-that-is-not-pinned.txtar` for *An adapter that is not pinned* of REQ-CMP-006: `config.invalid` at `speckit@^1.0` saying that the adapter `speckit` is not pinned and naming `bondstone update`, exit status 2
- [ ] T033 [P] [US2] Write `testdata/scripts/req-cmp-008-an-adapter.txtar` for *An adapter* of REQ-CMP-008: `extends: [starter@^1.0]` and `adapters: [speckit@^1.0]`, `update` writes the six lines of the scenario, `pinned adapter speckit 1.0.0` after the bridge and before the preset, and in `.bondstone/pins.yaml` the entry `kind: adapter` stands between the bridge's and the preset's
- [ ] T034 [P] [US2] Write `testdata/scripts/req-cmp-013-an-adapter-in-use.txtar` for *An adapter in use* of REQ-CMP-013 (`packs --format json`: `kind` `"adapter"`, `used` `true`, `pin` `"pinned"`, `named-by` `["profile"]`, after the last bridge and before the first preset; text line `adapter speckit 1.0.0 library in use, pinned`), and change `testdata/scripts/req-cmp-013-in-use-and-available.txtar` to the changed scenario: the adapter `speckit` of the library is listed as available, between the bridges and the presets

### Implementation for User Story 2

- [ ] T035 [US2] Add `adapter` to `library.Kinds` in `internal/library/library.go`, in the order pack, bridge, adapter, preset (data-model.md `internal/library`), so that the library's `adapters/<name>/adapter.yaml` is found by the lookup of REQ-CMP-002 and fingerprinted from its manifest and `templates/` by REQ-CMP-004; the tags on the lookup in `internal/config/copies.go` and on `internal/library/fingerprint.go` stay and cover it. Check that the lookup in `copies.go` takes the repository's `.bondstone/adapters/<name>/` before the library's
- [ ] T036 [US2] Accept `kind: adapter` in the reader of the pins in `internal/config/pins.go` (REQ-CMP-005; its tag stays), so that an adapter's pin is read, verified and required as every other kind's (REQ-CMP-006, whose message names `the adapter <name>` through the kind)
- [ ] T037 [US2] Order `adapter` after `bridge` and before `preset` in `kindOrder` in `internal/pins/pins.go`, and put `// bondstone: REQ-CMP-008` on the function that sorts the entries by kind and name if it has no tag yet; check that `update` in `internal/cli/update.go` writes `pinned adapter`, `moved adapter` and `unpinned adapter` through the kind (contracts/commands.md, *update*)
- [ ] T038 [US2] List adapters in the catalogue of `bondstone packs` in `internal/config/catalogue.go`: every copy in `.bondstone/adapters/` and in the library's `adapters/`, its state as for every kind, sorted packs, bridges, adapters, presets, then by name, the repository's copy first, with `kind` `adapter` (data-model.md `ComponentLine.Kind`); the tag `REQ-CMP-013` on the catalogue stays and covers it
- [ ] T039 [US2] Run `go test ./cmd/bondstone -run 'TestScripts/(req-cmp-|req-adp-001|req-cfg-0(08|28))'`: all pass; then `go test ./...` (depends on T035–T038)

**Checkpoint**: The library's `speckit` loads, pins, verifies and lists like every other component.

---

## Phase 5: User Story 3 - Read a tool's files as documents (Priority: P3)

**Goal**: A tool's file is found by its place alone, whatever type it states; its id, title and status are read as its adapter says; nothing else of it is checked or written.

**Independent Test**: The scripts of REQ-ADP-003, 004, 005, 006 and 008 pass, and every script of REQ-DOC-002, 004, 005, 007 and 010 still passes.

### Tests for User Story 3

- [ ] T040 [P] [US3] Write `testdata/scripts/req-adp-003-only-the-files-in-the-place.txtar` for *Only the files in the place* of REQ-ADP-003: `speckit`, `specs/001-a/spec.md` and the other files of the scenario, none with frontmatter; `check` reports nothing and counts one document
- [ ] T041 [P] [US3] Write `testdata/scripts/req-adp-003-a-type-it-states-counts-for-nothing.txtar` for *A type it states counts for nothing* of REQ-ADP-003: `adr` and `tracker`, `stories/ST-1.md` with `type: adr`, `id: ADR-001` and `name: Export stories`; what the scenario says `check` reports, and nothing about `type` or `id`
- [ ] T042 [P] [US3] Write `testdata/scripts/req-adp-003-in-a-managed-folder.txtar` for *In a managed folder* of REQ-ADP-003: an adapter of the repository with `path: docs/specs/{id}/spec.md`, `managed: [docs]`, and `docs/specs/001-a/spec.md` and `plan.md` without frontmatter; `check` reports what the scenario says of `plan.md` and nothing of `spec.md`
- [ ] T043 [P] [US3] Write `testdata/scripts/req-adp-003-two-adapters-one-place.txtar` for *Two adapters, one place* of REQ-ADP-003: the adapters `a` and `b`, `changes/C-1.md`; `document.ambiguous-type` at the file, naming `a/change` and `b/change`, with the message and hint of contracts/documents.md
- [ ] T044 [P] [US3] Write `testdata/scripts/req-adp-003-a-symbolic-link.txtar` for *A symbolic link* of REQ-ADP-003, making the link as `testdata/scripts/req-doc-002-a-symbolic-link.txtar` makes it, so that it runs where that script runs: `document.unreadable` at `specs/002-b/spec.md`
- [ ] T045 [P] [US3] Write `testdata/scripts/req-adp-004-the-folders-name.txtar` for *The folder's name* of REQ-ADP-004: `speckit`, the rule `seen`, `specs/003-snooze-reminder/spec.md` with `id: 007-other`; `profile/seen` is reported on `003-snooze-reminder`, and nothing on `007-other`
- [ ] T046 [P] [US3] Write `testdata/scripts/req-adp-004-a-name-that-does-not-fit.txtar` for *A name that does not fit* of REQ-ADP-004: the folder `specs/snooze-reminder/`; `id.format` at the file naming `{n:3}-{slug}`, with the hint of contracts/documents.md, and the rule still reported on `snooze-reminder`
- [ ] T047 [P] [US3] Write `testdata/scripts/req-adp-004-used-twice.txtar` for *Used twice* of REQ-ADP-004: the types `story` and `epic` of one adapter, `stories/X-1.md` and `epics/X-1.md`; `id.duplicate` as REQ-DOC-006 gives it
- [ ] T048 [P] [US3] Write `testdata/scripts/req-adp-005-from-a-heading.txtar` for *From a heading* of REQ-ADP-005: `speckit`, the rule `snooze`, the specs of the scenario; `profile/snooze` on `003-snooze-reminder` only
- [ ] T049 [P] [US3] Write `testdata/scripts/req-adp-005-the-first-heading-that-matches.txtar` for *The first heading that matches* of REQ-ADP-005: a fenced code block with `# Feature Specification: Example` and the heading `# Overview` before the heading; the output is that of *From a heading*
- [ ] T050 [P] [US3] Write `testdata/scripts/req-adp-005-no-title.txtar` for *No title* of REQ-ADP-005: the rule `titled`, and `specs/005-a/spec.md` whose only heading is `# Snooze`; `profile/titled` on `005-a` only
- [ ] T051 [P] [US3] Write `testdata/scripts/req-adp-005-from-a-key.txtar` for *From a key* of REQ-ADP-005: `tracker`, the rule `export`, `ST-1` and `ST-2`; `profile/export` on `ST-1` only
- [ ] T052 [P] [US3] Write `testdata/scripts/req-adp-005-crlf-and-a-byte-order-mark.txtar` for *CRLF and a byte-order mark* of REQ-ADP-005: two copies of the repository of *From a heading*, the second's specs through `crlf` and `bom`; the outputs of `check --format json` are identical
- [ ] T053 [P] [US3] Write `testdata/scripts/req-adp-006-from-a-key.txtar` for *From a key* of REQ-ADP-006: `tracker`, the rule `done`, `ST-1` to `ST-3`; `profile/done` on `ST-1` only
- [ ] T054 [P] [US3] Write `testdata/scripts/req-adp-006-a-status-the-lifecycle-does-not-have.txtar` for *A status the lifecycle does not have* of REQ-ADP-006: `ST-4` with `state: closed`; `field.invalid` at the value naming `open` and `done`, with the hint of contracts/documents.md, and no `profile/done` on `ST-4`
- [ ] T055 [P] [US3] Write `testdata/scripts/req-adp-006-crlf-and-a-byte-order-mark.txtar` for *CRLF and a byte-order mark* of REQ-ADP-006: two copies of the repository of *From a key*, every story of the second through `crlf` and `bom`; identical outputs
- [ ] T056 [P] [US3] Write `testdata/scripts/req-adp-008-nothing-else.txtar` for *Nothing else* of REQ-ADP-008: `speckit`, `specs/001-a/spec.md` without frontmatter and headings, with `{{ to do }}` and `[NEEDS CLARIFICATION: when?]`; `check` reports nothing, exit status 0
- [ ] T057 [P] [US3] Write `testdata/scripts/req-adp-008-a-file-that-cannot-be-read.txtar` for *A file that cannot be read* of REQ-ADP-008: the frontmatter that is not closed and the Latin-1 heading (`latin1`); `document.unreadable` at each, as the scenario says
- [ ] T058 [P] [US3] Write `testdata/scripts/req-adp-008-left-as-they-are.txtar` for *Left as they are* of REQ-ADP-008: the spec through `crlf` and `bom`, `settime` before and `sametime` after `check`, `profile check`, `packs` and `explain feature`, and `cmp` with a copy taken before, so that its bytes and time are as they were (research R7)
- [ ] T059 [P] [US3] Add unit tests of `PathPattern.Match` to `internal/config/paths_test.go`: the whole path only, `{id}` one or more characters but `/`, `{slug}` a slug, a path in a deeper folder, a path with a prefix or a suffix that does not fit, and the id given back (data-model.md `PathPattern`)
- [ ] T060 [P] [US3] Add a table test of the title read from a heading to `internal/documents/tool_test.go`: the first top-level heading of the level that matches; a heading in a fenced code block, a block quote and a list is passed over; a setext heading; closing `#` marks and surrounding spaces are not part of the title; a heading of another level; no heading that matches gives no title (research R6)

### Implementation for User Story 3

- [ ] T061 [US3] Add `PathPattern.Match(path) (id string, ok bool)` to `internal/config/pathpattern.go`, tagged `// bondstone: REQ-ADP-003, REQ-ADP-004`: the whole path against the pattern, `{id}` as `([^/]+)`, `{slug}` as the slug expression, compiled once when the pattern is read, and the text of `{id}` given back (data-model.md `PathPattern`). `InPlace`, `Fits` and `IDFrom` do not change
- [ ] T062 [US3] In `find` in `internal/documents/find.go`, keep a `.md` file that `Match`es the place of an adapter's type in use, whether or not it lies in a managed folder or a pack type's place, before `not-documents`, generated files and other repositories are left out as for every document; put this in a function of its own tagged `// bondstone: REQ-DOC-002, REQ-ADP-003` (depends on T061)
- [ ] T063 [US3] In `read` in `internal/documents/read.go`, after the checks of a symbolic link, a read error, a generated file and UTF-8, which apply to every file, ask which adapter types' places a path `Match`es, in a function of its own tagged `// bondstone: REQ-ADP-003, REQ-DOC-004, REQ-DOC-005`: two or more is `document.ambiguous-type` at the file naming them, with the message and hint of contracts/documents.md, and the file is not loaded; one sends it to `readTool` and never to `load`, so that neither `document.no-frontmatter` nor any check of a type, place or stated id reaches it; none goes on to `load` as now (depends on T061)
- [ ] T064 [US3] Create `internal/documents/tool.go` with `readTool`, which reads the source with the reader every document uses (UTF-8, no byte-order mark, LF) and adds the node of a tool's file, with no `Fields`, set keys, items or owner (data-model.md `Document`, `Node`). Write as a function of its own, tagged `// bondstone: REQ-ADP-008, REQ-DOC-004`, the reading of its frontmatter: only when line 1 is `---`, with the reader of REQ-DOC-004, whose problems are `document.unreadable` and leave the file unloaded; a file without that line has no frontmatter. Make `notLoaded` in `read.go` note the id that a tool's place gives too, so that a link to an unreadable feature is not reported as broken (research R6) (depends on T063)
- [ ] T065 [US3] In `internal/documents/tool.go`, write the id of a tool's file as a function of its own tagged `// bondstone: REQ-ADP-004`: the text of `{id}` from `Match`, whatever the frontmatter says; when the type's id pattern does not match it, `id.format` at the file naming the pattern, with the hint of contracts/documents.md, and the node keeps the id. Uniqueness stays with `ids()` (REQ-DOC-006) (depends on T064)
- [ ] T066 [US3] In `internal/documents/tool.go`, write the title of a tool's file as a function of its own tagged `// bondstone: REQ-ADP-005`: with `Reading.TitleKey`, the text of that top-level key; with `Reading.TitleLevel` and `Reading.TitlePattern` (data-model.md), the first group of the pattern in the first top-level heading block of that level, in order, whose text matches, from `markdown.Parse`; the body is parsed only in this case; no match is no title (depends on T064)
- [ ] T067 [US3] In `internal/documents/tool.go`, write the status of a tool's file as a function of its own tagged `// bondstone: REQ-ADP-006, REQ-DOC-007`: with `Reading.StatusKey` (data-model.md), the text of that key, checked against the lifecycle's statuses, `field.invalid` at the value naming them, with the hint of contracts/documents.md, and then no status; without a key, nothing, so that `derive()` gives a derived status as for every loaded document (REQ-DOC-013) (depends on T064)
- [ ] T068 [US3] In `Check` in `internal/documents/check.go`, call `fill` only for the documents of a pack's types, in a condition of its own tagged `// bondstone: REQ-ADP-008, REQ-DOC-007, REQ-DOC-010`, so that no field, section, placeholder or item of a tool's file is checked; keep the order of data-model.md, *Reading order in `Check`* (depends on T064)
- [ ] T069 [US3] Run `go test ./internal/... ./cmd/bondstone -run 'Test|TestScripts/(req-adp-00[3-68]|req-doc-)'`: all pass; then `go test ./...` (depends on T062–T068)

**Checkpoint**: A tool's files are nodes with an id, a title and a status, and nothing else of them is checked or written.

---

## Phase 6: User Story 4 - Link a tool's files and give them a role (Priority: P4)

**Goal**: Links are read where the adapter says; a role that an adapter gives satisfies a bridge that needs it; a rule selects a tool's files by that role.

**Independent Test**: The scripts of REQ-ADP-007, the new scenarios of REQ-CFG-020 and REQ-RUL-002 pass, and every script of REQ-DOC-011 still passes.

### Tests for User Story 4

- [ ] T070 [P] [US4] Write `testdata/scripts/req-adp-007-links-in-the-frontmatter.txtar` for *Links in the frontmatter* of REQ-ADP-007: `capability`, `change-capability` and `speckit` from the installed library, `CAP-habits` with `REQ-HAB-001`, and `specs/001-a/spec.md` with the frontmatter of the scenario; exactly what it says `check` reports
- [ ] T071 [P] [US4] Write `testdata/scripts/req-adp-007-links-under-a-key.txtar` for *Links under a key* of REQ-ADP-007: `tracker`, the stories of the scenario; `field.unknown` at `deliver` listing the links from `story`, `field.invalid` at the `refs` that is not a map, with the message and hint of contracts/documents.md, and what else the scenario says
- [ ] T072 [P] [US4] Write `testdata/scripts/req-adp-007-crlf-and-a-byte-order-mark.txtar` for *CRLF and a byte-order mark* of REQ-ADP-007: two copies of the repository of *Links in the frontmatter*, the second's spec through `crlf` and `bom`; identical outputs
- [ ] T073 [P] [US4] Write `testdata/scripts/req-cfg-020-an-adapter-gives-the-role.txtar` for *An adapter gives the role* of REQ-CFG-020, as the scenario gives it: the bridge's required role `change` is held by the adapter's type, and the bridge is not refused
- [ ] T074 [P] [US4] Write `testdata/scripts/req-rul-002-by-a-role-that-an-adapter-gives.txtar` for *By a role that an adapter gives* of REQ-RUL-002: `speckit`, a profile rule with `select: {role: change}` and `require: {section: Never}`, and the feature `001-a`; `profile/<rule>` on `001-a`

### Implementation for User Story 4

- [ ] T075 [US4] In `resolveRoles` in `internal/config/resolve.go`, add the role assignments of every adapter in use to `RoleHolders`, with those of bridges and the profile (research R2), in a block tagged `// bondstone: REQ-CFG-020, REQ-RUL-002`, so that a bridge's required role is satisfied by an adapter's type and `{role: …}` selects its files; the tag `REQ-CFG-020` already on `resolveRoles` stays
- [ ] T076 [US4] In `internal/documents/tool.go`, write the links of a tool's file as a function of its own tagged `// bondstone: REQ-ADP-007, REQ-DOC-011`, filling the pairs that the link checker reads (`Node.written`): with `Reading.LinksInFront`, the top-level keys that `linksNamed` finds for the type, and no other key; with `Reading.LinksKey` (data-model.md), every pair of the map under that key, a pair whose key names no link `field.unknown` listing the links from the type, and a value that is not a map `field.invalid`, each with the message and hint of contracts/documents.md. The checks of REQ-DOC-011 then run as for every node (depends on T064)
- [ ] T077 [US4] Run `go test ./cmd/bondstone -run 'TestScripts/(req-adp-007|req-cfg-020|req-rul-002|req-doc-011)'`: all pass; then `go test ./...` (depends on T075, T076)

**Checkpoint**: The links and rules that bridges declare on `change` hold for a tool's files.

---

## Phase 7: User Story 5 - Resolve names and views of an adapter (Priority: P5)

**Goal**: An adapter's types share the namespace of every type in use; an adapter's view names only its own types and no link; no two views write one file.

**Independent Test**: The new scripts of REQ-CFG-021, 029 and 030 pass, and every other script of REQ-CFG-021, 023, 029 and 030 still passes.

### Tests for User Story 5

- [ ] T078 [P] [US5] Write `testdata/scripts/req-cfg-021-a-type-of-a-pack-and-of-an-adapter.txtar` for *A type of a pack and of an adapter* of REQ-CFG-021, as the scenario gives it: the short name is ambiguous, and the message names `<pack>/<type>` and `<adapter>/<type>`
- [ ] T079 [P] [US5] Write `testdata/scripts/req-cfg-029-names-in-the-view-of-an-adapter.txtar` for *Names in the view of an adapter* of REQ-CFG-029: `tracker` with the table of the scenario, and `capability` and `change-capability` from the installed library; two `config.invalid` errors, at `feature` and at `delivers`, with the messages and hint of contracts/configuration.md, *Names*
- [ ] T080 [P] [US5] Write `testdata/scripts/req-cfg-030-a-view-of-an-adapter.txtar` for *A view of an adapter* of REQ-CFG-030: `speckit` and a profile view `list` with `file: specs/README.md`; the two errors at each `file`, naming `profile/list` and `speckit/features`

### Implementation for User Story 5

- [ ] T081 [US5] In `scopeOf` in `internal/config/resolve.go`, make the components whose types a name may refer to those that declare types, packs and adapters: an adapter's scope is itself, a pack's itself, a bridge's the packs it requires, a preset's and the profile's every pack and adapter in use (research R4), so that a short name declared by a pack and an adapter is ambiguous through the code that finds it ambiguous between two packs, and an adapter's view names only its own types with the message of contracts/configuration.md. Keep the tag `REQ-CFG-021`; messages keep their words where packs are concerned
- [ ] T082 [US5] In `internal/config/refnames.go`, give an adapter an empty link scope, in a function of its own tagged `// bondstone: REQ-CFG-029`: a `link` requirement, a tree's `follow`, a matrix's `path` and a table column that is a link or an inverse, in an adapter's view, is `config.invalid` with the message and hint of contracts/configuration.md, *Names*
- [ ] T083 [US5] Check that the views of an adapter, read in T025 with the views reader of a pack, are read as REQ-CFG-023 says (its tag in `internal/config/views.go` stays) and take part in the check of REQ-CFG-030 in `internal/config/refnames.go` under the name `<adapter>/<view>`; change nothing else
- [ ] T084 [US5] Run `go test ./cmd/bondstone -run 'TestScripts/req-cfg-0(21|23|29|30)'`: all pass; then `go test ./...` (depends on T081–T083)

**Checkpoint**: Names and views of adapters resolve as those of packs do.

---

## Phase 8: User Story 6 - Name an adapter in a preset (Priority: P6)

**Goal**: A preset names adapters as it names packs and bridges.

**Independent Test**: The scripts of REQ-CFG-031 pass.

### Tests for User Story 6

- [ ] T085 [US6] Write `testdata/scripts/req-cfg-031-a-preset-that-names-an-adapter.txtar` for *A preset that names an adapter* of REQ-CFG-031: the repository of *A preset of the repository* with `adapters: [tracker@^1.0]` in the preset `team` and `tracker` with one type; `profile check` writes `Configuration is valid: 1 preset, 1 pack, 0 bridges, 1 adapter, 2 types, 1 link, 2 rules, 0 views.` and `0 errors, 0 warnings`

### Implementation for User Story 6

- [ ] T086 [US6] Read `adapters` in a preset in `internal/config/component.go`, with `refs` into `Component.Adapters` (data-model.md), as `packs` and `bridges` are, under the tag `REQ-CFG-031` that is there; make `settle` in `internal/config/copies.go` take the adapters that presets name as it takes their packs and bridges, so that ranges from the profile and the presets combine
- [ ] T087 [US6] Run `go test ./cmd/bondstone -run 'TestScripts/req-cfg-031'`: all pass; then `go test ./...` (depends on T086)

**Checkpoint**: A team's preset can carry its tool.

---

## Phase 9: User Story 7 - Read Spec Kit features as changes (Priority: P7)

**Goal**: A Spec Kit feature is a change whose status follows from its spec, plan and task list, and the library's bridges report a finished feature that did not build what it delivers.

**Independent Test**: The scripts of REQ-ADP-009 pass; *This repository* passes once T102 and T103 are done.

### Tests for User Story 7

- [ ] T088 [P] [US7] Write `testdata/scripts/req-adp-009-statuses-from-files.txtar` for *Statuses from files* of REQ-ADP-009: `speckit`, the rules `is-implemented`, `is-planned` and `is-specified`, and the features of the scenario; each rule on the feature the scenario names, and nothing else
- [ ] T089 [P] [US7] Write `testdata/scripts/req-adp-009-a-finished-feature-is-a-change.txtar` for *A finished feature is a change* of REQ-ADP-009: `starter-cli` and `speckit`, `code: {include: ["src/**"]}`, `CAP-habits`, `src/habits.py` and the feature of the scenario; exactly the violations it names, `change-capability/delivered-built` among them
- [ ] T090 [P] [US7] Write `testdata/scripts/req-adp-009-crlf-and-a-byte-order-mark.txtar` for *CRLF and a byte-order mark* of REQ-ADP-009: two copies of the repository of *Statuses from files*, every file of `specs/` of the second through `crlf` and `bom`; identical outputs
- [ ] T091 [P] [US7] In `cmd/bondstone/repository_test.go`, make `TestDocumentsOfThisRepository` hold *This repository* of REQ-ADP-009 too: besides no error and no warning, `checked.documents` counts one document for each folder of `specs/` that holds a `spec.md`, on top of the documents of `docs/`. Name the scenario in its comment and tag it `// bondstone: REQ-ADP-009`, the second exception to tag text in tests after REQ-FXT-008 (plan.md, *Code tags*). It passes once T102 and T103 are done

### Implementation for User Story 7

- [ ] T092 [US7] Run the scripts of REQ-ADP-009. Where one fails, fix the engine where it does not do what an earlier requirement says; change nothing in `library/adapters/speckit/adapter.yaml`, which research R10 keeps as it is so that no pin moves; if a change there is needed, stop and ask the user, since it moves the pins of this repository and `example/` (AGENTS.md)
- [ ] T093 [US7] Run `go test ./cmd/bondstone -run 'TestScripts/req-adp-009'`: all pass (depends on T092)

**Checkpoint**: Spec Kit features are changes, and the library's bridges hold for them.

---

## Phase 10: User Story 8 - Explain a type of an adapter (Priority: P8)

**Goal**: `bondstone explain feature` says what the feature type reads, which links it may have and which rules concern it.

**Independent Test**: The scripts of REQ-RUL-021 pass.

### Tests for User Story 8

- [ ] T094 [US8] Write `testdata/scripts/req-rul-021-a-type-of-an-adapter.txtar` for *A type of an adapter* of REQ-RUL-021: `starter-cli` and `speckit`, `exec bondstone update`, then `explain feature` writes the lines of the example in `docs/cli/CMD-explain.md` exactly, as contracts/commands.md, *explain*, gives them line by line, and `explain feature --format json` holds `tool` `{"name": "spec-kit", "tested": ["=1.4.5"]}`, `title`, `status` and `links` as the adapter writes them, and empty `fields` and `sections`

### Implementation for User Story 8

- [ ] T095 [US8] In `internal/cli/explain.go`, write the parts of an adapter's type as a function of its own tagged `// bondstone: REQ-RUL-021`, called from `explainType` when `Type.Adapted()`: the first line naming the adapter, the tool and its tested ranges; `Place:` with `recognised by its place alone`; `Title:`, `Status:` and `Links:` as contracts/commands.md gives them; no `Fields:` and no `Sections:` line; and in `internal/diag/` the JSON parts `tool`, `title`, `status` and `links`, or `null` (data-model.md `ExplainPart`). Make `kindOf` and `byComponent` know the kind `adapter`, ranked after bridges and before presets. Which rules concern the type stays with `rules.Concerns` (research R9)
- [ ] T096 [US8] Run `go test ./cmd/bondstone -run 'TestScripts/req-rul-021'`: all pass; then `go test ./...` (depends on T095)

**Checkpoint**: An agent can ask what a feature reads before it writes one.

---

## Phase 11: User Story 9 - Test an adapter by its fixtures (Priority: P9)

**Goal**: An adapter's fixtures run as every component's do, a bridge's fixture can use an adapter beside it, and the library's `speckit` fixture passes.

**Independent Test**: The scripts of REQ-FXT-001 and 003 and `TestFixturesOfTheLibrary` pass.

### Tests for User Story 9

- [ ] T097 [P] [US9] Write `testdata/scripts/req-fxt-001-an-adapter-whose-fixtures-pass.txtar` for *An adapter whose fixtures pass* of REQ-FXT-001: `source library/adapters/speckit src/adapters/speckit` in a new repository; `pack test src/adapters/speckit` writes `pass  adapter speckit  passes` and `1 fixture: 1 passed, 0 failed, 0 skipped`, exit status 0. Change the refusal that `testdata/scripts/req-fxt-001-not-a-component.txtar` expects for `docs`, which now names `adapter.yaml` too, to the message of contracts/commands.md, *pack test*, which names the four manifests and the four folders
- [ ] T098 [P] [US9] Write `testdata/scripts/req-fxt-003-an-adapter-beside-the-bridge-under-test.txtar` for *An adapter beside the bridge under test* of REQ-FXT-003: `source` of `library/packs/capability`, `library/bridges/change-capability` and `library/adapters/speckit` into `src/`, without the fixtures of the bridge, and one fixture of the bridge written in the archive, whose head profile names the three, has no pins, holds a finished feature that delivers a planned requirement, and whose `expect` holds `change-capability/delivered-built` on the feature; no library installed; `pack test src/bridges/change-capability` passes it
- [ ] T099 [P] [US9] Make `TestFixturesOfTheLibrary` in `cmd/bondstone/repository_test.go` walk `library/adapters/` too, beside `packs`, `bridges` and `presets`, for the changed scenario *The library* of REQ-FXT-008; its tag stays

### Implementation for User Story 9

- [ ] T100 [US9] In `internal/fixtures/find.go`, accept a folder that holds `adapter.yaml` and lies in a folder `adapters` as a component of kind `adapter` (data-model.md `internal/fixtures`), under the tag `REQ-FXT-001` that is there, and refuse any other folder with the message of contracts/commands.md, *pack test*; a fixture's line names the kind, `pass  adapter speckit  passes`. Without a folder, `pack test` also walks `.bondstone/adapters/`. Check that the source under test, through `library.Kinds` and the lookup in `internal/config/copies.go` tagged `REQ-FXT-003`, finds an adapter beside the component under test
- [ ] T101 [US9] Run `go test ./cmd/bondstone -run 'TestScripts/req-fxt-|TestFixturesOfTheLibrary'`: all pass; then `go test ./...`, where only `TestThisRepository`, `TestDocumentsOfThisRepository` and `TestPinsOfThisRepository` may wait for T102 and T103 (depends on T100)

**Checkpoint**: Every user story is done; the engine reads, pins, lists, explains and tests adapters.

---

## Phase 12: Polish & Cross-Cutting Concerns

**Purpose**: Before the last tasks, this repository, its example, `scripts/verify.sh` and the Spec Kit companion catch up with what the engine can do from now on: read Spec Kit features through the adapter `speckit`, pin and list adapters, explain an adapter's type, and test adapters by their fixtures.

- [ ] T102 Move what the engine can do from now on from `.bondstone/profile.full.yaml` to `.bondstone/profile.yaml`: the full profile differs only by `adapters: [speckit@^1.0]`, so add that line after `extends`, and delete `.bondstone/profile.full.yaml` (research R11, spec.md *Done When*). Rewrite the comment at the top of `.bondstone/profile.yaml`: it is the only profile; `bondstone check` reads it and checks this repository's configuration, documents, the Spec Kit features in `specs/` through the adapter `speckit`, code tags and the node and existence rules of the components it takes and of the profile; the two rules it raises to errors are diff rules, which run once a check compares with a base; `starter-cli` and `speckit` come from the installed library, pinned by `bondstone update`
- [ ] T103 Ask the user whether `bondstone update` may pin `speckit` for this repository, as AGENTS.md requires: only the user's decision moves a pin. Once they agree, install the engine and the library into a scratch prefix as AGENTS.md says and run `bondstone update` at the root, which writes the entry `kind: adapter`, `name: speckit` in `.bondstone/pins.yaml` and moves no other pin. `example/` does not name an adapter and no component of `library/` changed, so its pins stay (depends on T102)
- [ ] T104 With the prefix of T103, run `bondstone update --restore` and `bondstone check` at the root and in a copy of `example/` (`git init` and `git add -A` there). Every folder of `specs/` is now a feature. Fix what the check reports in the documents, in `specs/*/spec.md` (such as a link to a node that does not exist, or a heading that does not hold the title), `docs/` or `example/docs/`, until both report no error and no warning, but `release-change/change-released` on the features that are implemented and in no release, which the finish step resolves by listing them in the planned release (research R11). Never add a severity, `ignore`, a waiver or a `not-documents` entry to make the check pass: ask the user instead. Then `TestThisRepository`, `TestDocumentsOfThisRepository` and `TestPinsOfThisRepository` pass, but for those warnings (depends on T103)
- [ ] T105 [P] Make `scripts/verify.sh` run every fixture it can run: `"$exe" pack test library/packs/* library/bridges/* library/adapters/* library/presets/*`. Run it, and fix every fixture of `library/` that this build's checks change, such as one whose head holds a file in the place of an adapter's type, in the fixture, never in a manifest or a template, so that no pin moves (REQ-CMP-004 *Other files do not count*). In its header comment, say that `pack test` runs on every pack, bridge, adapter and preset of `library/` and runs every fixture without a base, and list again, by component, the fixtures with `base/` that it skips until a check against a base exists (build `history`), as `pack test` names them; `speckit` has none (depends on T100)
- [ ] T106 [P] Correct this repository's documents that the build has made untrue:
  - `AGENTS.md`: the `pack test` line of *Build and run* names `library/adapters/*`; *Tests* says that the harness command `library` copies the manifests and templates of adapters too, and names `TestDocumentsOfThisRepository` among the Go tests that hold a scenario of this repository; *Tag text* names REQ-ADP-009, tagged on `TestDocumentsOfThisRepository`, beside REQ-FXT-008 as a requirement with no code of its own; and where it speaks of the full profile, it says that `.bondstone/profile.yaml` is the only one.
  - `docs/format.md`, section 5 *Adapters* and the places that list components, kinds and manifests, where the engine reads an adapter, its types (`{id}` once, the keys of `title`, `status` and `links`, the four traits) or its pins differently from what it says.
  - `specs/006-adapter/quickstart.md`, where the counts, messages or outputs differ from what the engine writes.
- [ ] T107 Let the commands in `companion/spec-kit` use the bondstone commands that exist now, which read Spec Kit features through the adapter `speckit`:
  - In `companion/spec-kit/extension/by-hand.md`:
    - The opening says that `bondstone check` also reads the files of another tool through an adapter the profile names, such as Spec Kit features through `speckit`, and checks their id, title, status and links with the rules of the bridges on the role `change`, and nothing else of them; that `bondstone explain <type>` explains an adapter's type such as `feature`; that `bondstone pack test` runs the fixtures of packs, bridges, adapters and presets; and that `bondstone packs` and `bondstone update` list and pin adapters.
    - *Where things are*: a type of an adapter has `path`, `id`, `title`, `status`, `links` and at most the traits `lifecycle`, `derived-status`, `finished` and `indexed`, and no fields, sections or template; its file is found by its place alone, whatever it states.
    - *Steps*: the row *Test a component* names adapters; the row *What a type or a rule asks* says that `bondstone explain feature` says what a feature reads and which links its spec may have.
    - *Check*: where the profile names `speckit`, `bondstone check` checks each feature's spec: the links in its frontmatter, its id from the folder's name, its title from its heading, its status from its files; what it reports about a feature is fixed in the spec with Spec Kit, never with a bondstone command.
  - In `companion/spec-kit/preset/commands/speckit.specify.md`: before writing the spec, `bondstone explain feature` says which links the spec may have where the profile names `speckit`; the first item of *Validate* is checked by `bondstone check`, which reports a link to no node or to a type the link does not allow.
  - In `companion/spec-kit/extension/commands/speckit.bondstone.finish.md`, step *Release*: where the profile names `speckit`, the feature is a node, and `bondstone check` reports a finished feature in no release as `release-change/change-released`; list it then. Step *Tasks*: `bondstone check` derives the feature's status from its `tasks.md`, so an open task leaves it `planned`.
- [ ] T108 Run `scripts/build-v1.sh reinstall`. Check that `.specify/extensions/bondstone/by-hand.md`, the installed commands in `.claude/skills/speckit-bondstone-*/` and `.claude/skills/speckit-specify/` now say what T107 wrote, so that finish uses them when this build ends (depends on T107)
- [ ] T109 Run the install, the scenarios and the tables of `specs/006-adapter/quickstart.md`, then `scripts/verify.sh bondstone-v01`. Both pass, but for the `release-change/change-released` warnings of T104, and the working tree holds no file that the runs wrote (depends on T102–T108)

---

## Phase 13: Documents (always last)

**Purpose**: The living docs say what was built. There is one task per node that the frontmatter of spec.md names. The bondstone finish command runs after the last task and is no task itself; it lists the features in the planned release, and accepts ADR-008 and ADR-040, and the decisions under `decided-by` that are still proposed, once the user agrees.

The implementing tasks above tagged the code of every requirement, and T091 tagged REQ-ADP-009 on `TestDocumentsOfThisRepository`. Statuses move as `.specify/extensions/bondstone/by-hand.md` says: `planned` to `active` for a requirement, `draft` to `active` for a capability. After each activation, `bondstone check` with the prefix of T103 reports no `code.uncovered` for the requirement; if it does, its code is not tagged, and the task that implements it is reopened.

- [ ] T110 Update CAP-adapters in `docs/capabilities/CAP-adapters.md` so that it says what was built: correct in place every requirement and scenario of REQ-ADP-001 to REQ-ADP-009 whose wording the implementation showed to be wrong or unclear, such as a message, a place, a count or an order
- [ ] T111 Update CAP-configuration in `docs/capabilities/CAP-configuration.md` so that it says what was built: REQ-CFG-006, 008, 009, 010, 020, 021, 023, 024, 028, 029, 030 and 031 with adapters, and their scenarios as their scripts now run
- [ ] T112 Update CAP-components in `docs/capabilities/CAP-components.md` so that it says what was built: REQ-CMP-002, 004, 005, 006, 008 and 013 with adapters, and their scenarios as their scripts now run
- [ ] T113 Update CAP-documents in `docs/capabilities/CAP-documents.md` so that it says what was built: REQ-DOC-002, 004, 005, 007, 010 and 011 with the files of other tools
- [ ] T114 Update CAP-fixtures in `docs/capabilities/CAP-fixtures.md` so that it says what was built: REQ-FXT-001, 003 and 008 with adapters, and the refusal of a folder that is no component as the engine writes it
- [ ] T115 Update CAP-rules in `docs/capabilities/CAP-rules.md` so that it says what was built: REQ-RUL-002 with the role an adapter gives, and REQ-RUL-021 with the explanation of an adapter's type as the engine writes it
- [ ] T116 Update the reference `docs/cli/CMD-check.md` to match the code: the files of other tools in the description and what `check` reports about them, as contracts/documents.md lists. CMD-check is `experimental` already and stays so
- [ ] T117 Update the reference `docs/cli/CMD-profile-check.md` to match the code: the counts with `adapters` in text and JSON, and the messages of an adapter and its types as the engine writes them. CMD-profile-check is `experimental` already and stays so
- [ ] T118 Update the reference `docs/cli/CMD-explain.md` to match the code: its example of `explain feature` and the JSON keys `tool`, `title`, `status` and `links` exactly as the engine writes them. CMD-explain is `experimental` already and stays so
- [ ] T119 Update the reference `docs/cli/CMD-pack-test.md` to match the code: adapters among the components, their folder, the refusal and the line of a fixture as the engine writes them. CMD-pack-test is `experimental` already and stays so
- [ ] T120 Update the reference `docs/cli/CMD-packs.md` to match the code: the kind `adapter`, its place in the order, and its example lines as the engine writes them. CMD-packs is `experimental` already and stays so
- [ ] T121 Update the reference `docs/cli/CMD-update.md` to match the code: the lines `pinned adapter`, `moved adapter` and `unpinned adapter`, and the order of the kinds in `.bondstone/pins.yaml`. CMD-update is `experimental` already and stays so
- [ ] T122 Activate REQ-ADP-001 in `docs/capabilities/CAP-adapters.md`, and CAP-adapters with it, from `draft` to `active`; T025 tagged its code
- [ ] T123 Activate REQ-ADP-002 in `docs/capabilities/CAP-adapters.md`; T026 and T027 tagged its code
- [ ] T124 Activate REQ-ADP-003 in `docs/capabilities/CAP-adapters.md`; T061, T062 and T063 tagged its code
- [ ] T125 Activate REQ-ADP-004 in `docs/capabilities/CAP-adapters.md`; T061 and T065 tagged its code
- [ ] T126 Activate REQ-ADP-005 in `docs/capabilities/CAP-adapters.md`; T066 tagged its code
- [ ] T127 Activate REQ-ADP-006 in `docs/capabilities/CAP-adapters.md`; T067 tagged its code
- [ ] T128 Activate REQ-ADP-007 in `docs/capabilities/CAP-adapters.md`; T076 tagged its code
- [ ] T129 Activate REQ-ADP-008 in `docs/capabilities/CAP-adapters.md`; T064 and T068 tagged its code
- [ ] T130 Activate REQ-ADP-009 in `docs/capabilities/CAP-adapters.md`; T091 tagged `TestDocumentsOfThisRepository` for it
- [ ] T131 REQ-CFG-006 in `docs/capabilities/CAP-configuration.md` is active already. Check that the profile's reader in `internal/config/profile.go` carries `bondstone: REQ-CFG-006` and reads `adapters`, and leave its status
- [ ] T132 REQ-CFG-008 in `docs/capabilities/CAP-configuration.md` is active already. Check that `internal/config/refs.go` carries `bondstone: REQ-CFG-008`, and leave its status
- [ ] T133 REQ-CFG-009 in `docs/capabilities/CAP-configuration.md` is active already. Check that `internal/config/copies.go` carries `bondstone: REQ-CFG-009` on the loading of components, and leave its status
- [ ] T134 REQ-CFG-010 in `docs/capabilities/CAP-configuration.md` is active already. Check that `manifest` in `internal/config/component.go` carries `bondstone: REQ-CFG-010`, and leave its status
- [ ] T135 REQ-CFG-020 in `docs/capabilities/CAP-configuration.md` is active already. Check that `resolveRoles` in `internal/config/resolve.go` carries `bondstone: REQ-CFG-020` and the block of T075 its tag, and leave its status
- [ ] T136 REQ-CFG-021 in `docs/capabilities/CAP-configuration.md` is active already. Check that `internal/config/resolve.go` carries `bondstone: REQ-CFG-021`, and leave its status
- [ ] T137 REQ-CFG-023 in `docs/capabilities/CAP-configuration.md` is active already. Check that `internal/config/views.go` carries `bondstone: REQ-CFG-023`, and leave its status
- [ ] T138 REQ-CFG-024 in `docs/capabilities/CAP-configuration.md` is active already. Check that the reader of the title's pattern in `internal/config/adapters.go` carries `bondstone: REQ-CFG-024` (T027), and leave its status
- [ ] T139 REQ-CFG-028 in `docs/capabilities/CAP-configuration.md` is active already. Check that `count()` in `internal/config/load.go` carries `bondstone: REQ-CFG-028`, and leave its status
- [ ] T140 REQ-CFG-029 in `docs/capabilities/CAP-configuration.md` is active already. Check that the function of T082 in `internal/config/refnames.go` carries `bondstone: REQ-CFG-029`, and leave its status
- [ ] T141 REQ-CFG-030 in `docs/capabilities/CAP-configuration.md` is active already. Check that `internal/config/refnames.go` carries `bondstone: REQ-CFG-030`, and leave its status
- [ ] T142 REQ-CFG-031 in `docs/capabilities/CAP-configuration.md` is active already. Check that the preset's reader in `internal/config/component.go` carries `bondstone: REQ-CFG-031`, and leave its status
- [ ] T143 REQ-CMP-002 in `docs/capabilities/CAP-components.md` is active already. Check that the lookup in `internal/config/copies.go` carries `bondstone: REQ-CMP-002`, and leave its status
- [ ] T144 REQ-CMP-004 in `docs/capabilities/CAP-components.md` is active already. Check that `internal/library/fingerprint.go` carries `bondstone: REQ-CMP-004`, and leave its status
- [ ] T145 REQ-CMP-005 in `docs/capabilities/CAP-components.md` is active already. Check that the reader of the pins in `internal/config/pins.go` carries `bondstone: REQ-CMP-005`, and leave its status
- [ ] T146 REQ-CMP-006 in `docs/capabilities/CAP-components.md` is active already. Check that `internal/config/pins.go` carries `bondstone: REQ-CMP-006`, and leave its status
- [ ] T147 REQ-CMP-008 in `docs/capabilities/CAP-components.md` is active already. Check that `internal/pins/` and `internal/cli/update.go` carry `bondstone: REQ-CMP-008`, the sort of T037 included, and leave its status
- [ ] T148 REQ-CMP-013 in `docs/capabilities/CAP-components.md` is active already. Check that `internal/config/catalogue.go` carries `bondstone: REQ-CMP-013`, and leave its status
- [ ] T149 REQ-DOC-002 in `docs/capabilities/CAP-documents.md` is active already. Check that `internal/documents/find.go` carries `bondstone: REQ-DOC-002`, the function of T062 included, and leave its status
- [ ] T150 REQ-DOC-004 in `docs/capabilities/CAP-documents.md` is active already. Check that `internal/documents/read.go` and `tool.go` carry `bondstone: REQ-DOC-004`, and leave its status
- [ ] T151 REQ-DOC-005 in `docs/capabilities/CAP-documents.md` is active already. Check that `internal/documents/read.go` carries `bondstone: REQ-DOC-005`, the branch of T063 included, and leave its status
- [ ] T152 REQ-DOC-007 in `docs/capabilities/CAP-documents.md` is active already. Check that `internal/documents/fields.go`, `tool.go` and `check.go` carry `bondstone: REQ-DOC-007`, and leave its status
- [ ] T153 REQ-DOC-010 in `docs/capabilities/CAP-documents.md` is active already. Check that `internal/documents/sections.go` and `check.go` carry `bondstone: REQ-DOC-010`, and leave its status
- [ ] T154 REQ-DOC-011 in `docs/capabilities/CAP-documents.md` is active already. Check that `internal/documents/links.go` and `tool.go` carry `bondstone: REQ-DOC-011`, and leave its status
- [ ] T155 REQ-FXT-001 in `docs/capabilities/CAP-fixtures.md` is active already. Check that `internal/fixtures/find.go` carries `bondstone: REQ-FXT-001`, and leave its status
- [ ] T156 REQ-FXT-003 in `docs/capabilities/CAP-fixtures.md` is active already. Check that `internal/config/copies.go` and `internal/fixtures/repo.go` carry `bondstone: REQ-FXT-003`, and leave its status
- [ ] T157 REQ-FXT-008 in `docs/capabilities/CAP-fixtures.md` is active already. Check that `TestFixturesOfTheLibrary` carries `bondstone: REQ-FXT-008`, and leave its status
- [ ] T158 REQ-RUL-002 in `docs/capabilities/CAP-rules.md` is active already. Check that `internal/rules/select.go` and the block of T075 carry `bondstone: REQ-RUL-002`, and leave its status
- [ ] T159 REQ-RUL-021 in `docs/capabilities/CAP-rules.md` is active already. Check that `internal/cli/explain.go` carries `bondstone: REQ-RUL-021`, the function of T095 included, and leave its status

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: No dependencies; its three tasks run in parallel.
- **Foundational (Phase 2)**: Depends on Setup; blocks every user story.
- **User Stories (Phases 3–11)**: In priority order. US1 comes first, since every other story needs an adapter loaded. US2 comes next in practice, since most scripts of US3, US4, US5, US7, US8 and US9 name the library's `speckit`; the code of US3 to US9 can be written before it, and their scripts with `tracker` pass without it.
- **Polish (Phase 12)**: Depends on every user story. T102 → T103 (the user's agreement) → T104; T105 and T106 in parallel; T107 → T108; T109 last.
- **Documents (Phase 13)**: Depends on Polish. The updates of capabilities and references come before the activations, which run in order.

### User Story Dependencies

- **US1 (P1)**: After Foundational. No dependency on another story; its `speckit` scripts wait for US2.
- **US2 (P2)**: After US1 (an adapter must load before it is found in the library).
- **US3 (P3)**: After US1; its `speckit` scripts after US2.
- **US4 (P4)**: After US3 (T076 extends `tool.go`); its `speckit` scripts after US2.
- **US5 (P5)**: After US1; *A view of an adapter* after US2.
- **US6 (P6)**: After US1.
- **US7 (P7)**: After US2, US3 and US4: a feature's status, title and links, and the role `change`.
- **US8 (P8)**: After US2.
- **US9 (P9)**: After US2; *An adapter beside the bridge under test* after US4.

### Within Each User Story

- Tests are written first and fail before the implementation.
- In `internal/config/`: `manifest` before `readAdapterType`, before the title's reader.
- In `internal/documents/`: `Match` before `find` and the branch in `read`, before `readTool`, before its id, title, status and links.
- The run of a story's scripts closes it.

### Parallel Opportunities

- Setup: T001, T002 and T003.
- Every test task marked [P] within a story: each is a file of its own.
- Across stories, once US1 and US2 are done: US5, US6, US8 and US9 touch different files (`resolve.go` and `refnames.go`, `component.go`, `explain.go`, `internal/fixtures/`).
- Polish: T105 and T106.

---

## Parallel Example: User Story 1

```bash
# Write the scripts of User Story 1 together:
Task: "Write testdata/scripts/req-adp-001-an-adapter-of-the-repository.txtar"
Task: "Write testdata/scripts/req-adp-001-what-an-adapter-must-have.txtar"
Task: "Write testdata/scripts/req-adp-002-titles-that-do-not-fit.txtar"
Task: "Add 0 adapters to the scripts that hold the counts of profile check"

# Then the implementation, in order, since it shares internal/config/component.go and adapters.go:
Task: "Read adapters in the profile in internal/config/profile.go"
Task: "Load the adapters in internal/config/copies.go"
Task: "readAdapter in internal/config/component.go"
Task: "readAdapterType in internal/config/adapters.go"
```

## Parallel Example: User Story 3

```bash
# The scripts and unit tests of User Story 3 together:
Task: "Write testdata/scripts/req-adp-003-only-the-files-in-the-place.txtar"
Task: "Write testdata/scripts/req-adp-004-the-folders-name.txtar"
Task: "Write testdata/scripts/req-adp-005-from-a-heading.txtar"
Task: "Write testdata/scripts/req-adp-008-left-as-they-are.txtar"
Task: "Add unit tests of PathPattern.Match to internal/config/paths_test.go"
Task: "Add a table test of the title from a heading to internal/documents/tool_test.go"
```

---

## Implementation Strategy

### MVP First (User Story 1 Only)

1. Complete Phase 1: Setup.
2. Complete Phase 2: Foundational.
3. Complete Phase 3: User Story 1.
4. **Stop and validate**: an adapter written in `.bondstone/adapters/` loads, is counted and is refused where it must be.

### Incremental Delivery

1. Setup and Foundational: adapters can be looked up.
2. US1: an adapter of the repository loads (MVP).
3. US2: the library's `speckit` loads, pins and lists.
4. US3 and US4: a tool's files are nodes, linked and given a role.
5. US5 and US6: names, views and presets.
6. US7: Spec Kit features are changes.
7. US8 and US9: explain and pack test.
8. Polish: this repository moves onto `speckit`, `verify.sh` runs the adapter's fixtures, the companion catches up.
9. Documents: everything active, then `/speckit-bondstone-finish`.

---

## Notes

- [P] tasks touch different files and depend on no incomplete task.
- [Story] maps a task to its user story for traceability.
- Never weaken the configuration to make a check pass, by a severity or a waiver; never run `bondstone update` without the user (T103 asks).
- Tag text stays in fixture files under `testdata/` or `fixtures/`, but the two Go tests of this repository named in *Code tags*.
- bondstone runs only git commands that git 2.25 has; this build adds none.
- Commit after each task or logical group.
