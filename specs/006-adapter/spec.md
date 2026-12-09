---
modifies: [CAP-adapters, CAP-configuration, CAP-components, CAP-documents, CAP-fixtures, CAP-rules]
delivers: [REQ-ADP-001, REQ-ADP-002, REQ-ADP-003, REQ-ADP-004, REQ-ADP-005, REQ-ADP-006, REQ-ADP-007, REQ-ADP-008, REQ-ADP-009, REQ-CFG-006, REQ-CFG-008, REQ-CFG-009, REQ-CFG-010, REQ-CFG-020, REQ-CFG-021, REQ-CFG-023, REQ-CFG-024, REQ-CFG-028, REQ-CFG-029, REQ-CFG-030, REQ-CFG-031, REQ-CMP-002, REQ-CMP-004, REQ-CMP-005, REQ-CMP-006, REQ-CMP-008, REQ-CMP-013, REQ-DOC-002, REQ-DOC-004, REQ-DOC-005, REQ-DOC-007, REQ-DOC-010, REQ-DOC-011, REQ-FXT-001, REQ-FXT-003, REQ-FXT-008, REQ-RUL-002, REQ-RUL-021]
delivers-commands: [CMD-check, CMD-profile-check, CMD-explain, CMD-pack-test, CMD-packs, CMD-update]
decided-by: [ADR-003, ADR-007, ADR-008, ADR-011, ADR-012, ADR-013, ADR-014, ADR-018, ADR-019, ADR-023, ADR-024, ADR-031, ADR-033, ADR-040]
---

# Feature Specification: Adapter

**Feature Branch**: `build/adapter`

**Created**: 2026-12-09

**Input**: User description: "Build "adapter": the requirements designed for it that are still planned, and the active ones this build changes. Scope in docs/design.md: Adapters and the Spec Kit adapter: section 4.3 and the Spec Kit part of section 14. Also what earlier builds left out for adapters: a profile or a preset that names one (sections 4.4 and 4.5); adapters from an installed library, pinned and listed by packs (section 4.8); the place of the type of an adapter (section 5); and pack test for adapters."

## Why

Bondstone checks living specs, decisions and code, but the change records that teams plan their work with, such as Spec Kit features, are invisible to it: a finished feature that never built what it names, or that rests on an open decision, passes every check. This build lets an adapter read one other tool's files as documents of a type that takes the role *change*, by their place alone and without touching them (ADR-008, ADR-040), so that the rules the library's bridges already declare on changes hold for that tool too. The library's first adapter reads Spec Kit features, and this repository, which is built with Spec Kit, starts checking its own features with it.

## User Stories *(mandatory)*

### User Story 1 - Load an adapter of the repository (Priority: P1)

**Delivers**: REQ-ADP-001, REQ-ADP-002 (CAP-adapters); REQ-CFG-006, REQ-CFG-008, REQ-CFG-009, REQ-CFG-010, REQ-CFG-024, REQ-CFG-028 (CAP-configuration)

**Why this priority**: Nothing else works until the profile may name an adapter and the engine reads its manifest and types, refuses what an adapter may not have, and counts what it loaded. It is the smallest slice that runs from end to end, with an adapter written in the repository's own `.bondstone/adapters/`.

**Independent Test**: The scenarios of the requirements it delivers. Those that use the library's adapter `speckit` pass once story 2 is done.

---

### User Story 2 - Take adapters from the installed library, pinned and listed (Priority: P2)

**Delivers**: REQ-CMP-002, REQ-CMP-004, REQ-CMP-005, REQ-CMP-006, REQ-CMP-008, REQ-CMP-013 (CAP-components)

**Why this priority**: The Spec Kit adapter lives in the library, as most adapters will. An adapter is found, fingerprinted, pinned, verified and listed by `bondstone packs` as every other component is (ADR-012, ADR-033), so that the same commit is judged alike on every machine, and a copy in the repository wins over the library's.

**Independent Test**: The scenarios of the requirements it delivers.

---

### User Story 3 - Read a tool's files as documents (Priority: P3)

**Delivers**: REQ-ADP-003, REQ-ADP-004, REQ-ADP-005, REQ-ADP-006, REQ-ADP-008 (CAP-adapters); REQ-DOC-002, REQ-DOC-004, REQ-DOC-005, REQ-DOC-007, REQ-DOC-010 (CAP-documents)

**Why this priority**: This makes a tool's files nodes of the graph: found by their place alone, whatever type they state (ADR-007), with their id, title and status read as the adapter says, and nothing else of them checked or changed, since the tool owns them. The checks of documents of a pack's types, such as frontmatter, fields and placeholders, stop applying to them.

**Independent Test**: The scenarios of the requirements it delivers.

---

### User Story 4 - Link a tool's files and give them a role (Priority: P4)

**Delivers**: REQ-ADP-007 (CAP-adapters); REQ-DOC-011 (CAP-documents); REQ-CFG-020 (CAP-configuration); REQ-RUL-002 (CAP-rules)

**Why this priority**: The value of an adapter is that the links and rules bridges declare on a role hold for the tool's files. Links are read where the adapter says (ADR-014), a role an adapter gives satisfies a bridge that needs it, and a rule selects the tool's files by that role.

**Independent Test**: The scenarios of the requirements it delivers. Those that read Spec Kit features pass once story 7 is done.

---

### User Story 5 - Resolve names and views of an adapter (Priority: P5)

**Delivers**: REQ-CFG-021, REQ-CFG-023, REQ-CFG-029, REQ-CFG-030 (CAP-configuration)

**Why this priority**: An adapter's types share the namespace of every type in use, and its views share the files views write. A short name that both a pack and an adapter declare is ambiguous, a view of an adapter names only what the adapter may name, and two views may not write one file. Without these, an adapter could make a configuration mean something its author did not intend.

**Independent Test**: The scenarios of the requirements it delivers.

---

### User Story 6 - Name an adapter in a preset (Priority: P6)

**Delivers**: REQ-CFG-031 (CAP-configuration)

**Why this priority**: A team shares its standard through a preset (ADR-003), and the tool it plans changes with is part of that standard. A preset names adapters as it names packs and bridges.

**Independent Test**: The scenarios of the requirements it delivers.

---

### User Story 7 - Read Spec Kit features as changes (Priority: P7)

**Delivers**: REQ-ADP-009 (CAP-adapters)

**Why this priority**: This is the first adapter and the reason for the build. A Spec Kit feature becomes a change whose status follows from its spec, plan and task list, so that the library's bridges report a finished feature that did not build what it delivers or is in no release. It needs every story before it, and it moves this repository's own profile onto the adapter.

**Independent Test**: The scenarios of the requirements it delivers.

---

### User Story 8 - Explain a type of an adapter (Priority: P8)

**Delivers**: REQ-RUL-021 (CAP-rules)

**Why this priority**: An agent about to write a feature's spec asks the tool what the feature type reads, which links it may have and which rules concern it (ADR-024), instead of reading the adapter and the bridges by hand.

**Independent Test**: The scenarios of the requirements it delivers.

---

### User Story 9 - Test an adapter by its fixtures (Priority: P9)

**Delivers**: REQ-FXT-001, REQ-FXT-003, REQ-FXT-008 (CAP-fixtures)

**Why this priority**: Whoever writes an adapter shows what it reads with fixtures (ADR-018), as for every other component, and a bridge's fixture may use an adapter beside it. The library's adapter `speckit` already has a fixture that no tool has run.

**Independent Test**: The scenarios of the requirements it delivers.

---

## Out of Scope

- **Adapters for other tools**, such as OpenSpec and BMAD: later, not part of v1.
- **The companion of an adapter**: the Spec Kit extension and preset of bondstone are installed by Spec Kit, and the engine does not know them. This build changes no behaviour of theirs; it only lets their text name the bondstone commands that now read Spec Kit features, as each build does for the commands it adds.
- **Writing a view**, the adapter's `features` among them: views are read and checked, and written once `gen` exists.
- **Creating or changing a tool's files** with `new`, `status` or `supersede`: never, since the tool owns them; a duplicate id is renamed by hand.
- **Comparing a tool's files with a base**, where a change to a plan or a task list counts as a change to its feature: build `history` and `diff-rules`.
- **Components from git sources**: pins of git sources and fetching them are a later build; adapters come from the repository and the installed library only.
- **Checking which version of the tool a repository uses**: `tested` only tells the reader.

## Done When

- Every requirement under `delivers` is active and tagged in code, or removed, and its capability says what was built.
- Every command under `delivers-commands` is experimental or later, and its reference matches the code.
- CAP-adapters is active, and every decision under `decided-by` is accepted.
- This repository's profile names `speckit@^1.0` and `.bondstone/profile.full.yaml` is gone; the adapter's pin is written by `bondstone update` only once the user agrees; and `bondstone check` reports no error and no warning on this repository, every feature of `specs/` included, and on its example. A violation is fixed in the documents, never by a severity or a waiver.
- `bondstone pack test` passes on every folder of `library/`, `library/adapters/` included, and `scripts/verify.sh` passes.
- The tests run in CI on Linux, macOS and Windows, and on Linux with git 2.25, and they pass.
