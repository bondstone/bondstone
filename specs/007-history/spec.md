---
modifies: [CAP-history, CAP-configuration, CAP-documents, CAP-fixtures, CAP-output]
delivers: [REQ-HIS-001, REQ-HIS-002, REQ-HIS-003, REQ-HIS-004, REQ-HIS-005, REQ-HIS-006, REQ-HIS-007, REQ-HIS-008, REQ-HIS-009, REQ-HIS-010, REQ-HIS-011, REQ-HIS-012, REQ-HIS-013, REQ-CFG-037, REQ-DOC-001, REQ-FXT-001, REQ-FXT-002, REQ-FXT-003, REQ-FXT-004, REQ-FXT-005, REQ-FXT-007, REQ-FXT-008, REQ-OUT-004, REQ-OUT-005]
delivers-commands: [CMD-check, CMD-pack-test, CMD-rules]
decided-by: [ADR-009, ADR-018, ADR-025, ADR-030, ADR-041, ADR-042, ADR-043, ADR-044]
---

# Feature Specification: History

**Feature Branch**: `build/history`

**Created**: 2026-12-10

**Input**: User description: "Build "history": the requirements designed for it that are still planned, and the active ones this build changes. Scope in docs/design.md: Checks against a base commit: the base and the configuration it is read with, lifecycles, immutability and renames of section 9; the row History of section 8 without the adoption commit; Companions of section 5 and Fixtures of section 11 with a base."

## Why

Today `bondstone check` judges a repository only as it stands, so an accepted decision can be rewritten instead of superseded, a new command can appear as stable, a status can skip the steps of its lifecycle, and a decision can be deleted before it is retired, and every check still passes. This build lets the check compare the repository with a base commit, read with the configuration of the change (ADR-041) and matched by id so that documents can move (ADR-042), and so judge how the repository got where it is. The fixtures with a base that the library's packs already hold, which no tool has run, run with it.

## User Stories *(mandatory)*

### User Story 1 - Check against a base (Priority: P1)

**Delivers**: REQ-HIS-001, REQ-HIS-002, REQ-HIS-003 (CAP-history); REQ-DOC-001 (CAP-documents); REQ-OUT-004 (CAP-output)

**Why this priority**: Nothing else works until `check` takes `--base`, finds the base commit the same way on every machine from git history alone (ADR-030), names it in its output, and stops with an environment error when there is none (ADR-025). It is the smallest slice that runs from end to end: a check against a base that reports what a check without one reports.

**Independent Test**: The scenarios of the requirements it delivers.

---

### User Story 2 - Read the base as the change reads it (Priority: P2)

**Delivers**: REQ-HIS-004, REQ-HIS-005, REQ-HIS-006 (CAP-history)

**Why this priority**: Every check of history compares a node with its base version, so the base must be read with the configuration of the working tree, as git stores it whatever the line endings, and each node matched with its base version by its id rather than by git's guesses about renames. Without this, a change to the configuration or a moved document would be judged wrongly.

**Independent Test**: The scenarios of the requirements it delivers. They observe the base through the checks of stories 3 and 4, and pass once those are done.

---

### User Story 3 - Keep statuses on their lifecycle (Priority: P3)

**Delivers**: REQ-HIS-007, REQ-HIS-008, REQ-HIS-009 (CAP-history)

**Why this priority**: A lifecycle is what a reviewer trusts a status for. A new node starts only where its type lets new ones start (ADR-009, ADR-043), a status moves only along the steps of its lifecycle, and a node deleted before its lifecycle ends is pointed out, so that a command cannot appear as stable nor a decision as superseded.

**Independent Test**: The scenarios of the requirements it delivers.

---

### User Story 4 - Keep immutable documents unchanged (Priority: P4)

**Delivers**: REQ-HIS-010 (CAP-history)

**Why this priority**: A decision once accepted is history that others rest on. Rewriting, renumbering or deleting it instead of superseding it is the mistake this check exists to catch, and the one an agent makes most easily.

**Independent Test**: The scenarios of the requirements it delivers.

---

### User Story 5 - Count companions as part of their document (Priority: P5)

**Delivers**: REQ-HIS-011 (CAP-history)

**Why this priority**: A document with a derived status, such as a Spec Kit feature, gets its status from other files. Its status at the base comes from those files as they were there, and changing one of them changes the document, so that a finished, immutable document cannot be reopened through its task list.

**Independent Test**: The scenarios of the requirements it delivers.

---

### User Story 6 - List the nodes whose base cannot be read (Priority: P6)

**Delivers**: REQ-HIS-012 (CAP-history)

**Why this priority**: When a change renames a status or a type, the current configuration cannot read some base versions. Those nodes are not checked, and the check lists them as information, so that such a change passes and a reviewer still sees what was not compared.

**Independent Test**: The scenarios of the requirements it delivers.

---

### User Story 7 - Explain and waive the checks of history (Priority: P7)

**Delivers**: REQ-OUT-005 (CAP-output); REQ-CFG-037 (CAP-configuration)

**Why this priority**: The new checks join the engine's list of built-in checks, so `bondstone explain` and `bondstone rules` show them, each saying that only a check against a base runs it. A waiver of one is not reported as unused in a run that cannot use it.

**Independent Test**: The scenarios of the requirements it delivers.

---

### User Story 8 - Run fixtures with a base (Priority: P8)

**Delivers**: REQ-FXT-001, REQ-FXT-002, REQ-FXT-003, REQ-FXT-004, REQ-FXT-005, REQ-FXT-007, REQ-FXT-008 (CAP-fixtures)

**Why this priority**: Whoever writes a component shows what it asks of a change with a fixture that has a base (ADR-018). The library's pack `adr` has five such fixtures that have only been skipped; now they run and must pass, and only those that need diff rules are still skipped.

**Independent Test**: The scenarios of the requirements it delivers.

---

### User Story 9 - Check within seconds (Priority: P9)

**Delivers**: REQ-HIS-013 (CAP-history)

**Why this priority**: A check against a base runs in commit hooks and agents' stop hooks, on every change. It is worth little if it is too slow to run there.

**Independent Test**: The scenarios of the requirements it delivers.

---

## Out of Scope

- **Diff rules and tracing**, such as the two rules this repository's profile raises to errors, and which edits touch which nodes: build `diff-rules`. Fixtures that need diff rules stay skipped.
- **Exemptions by commit trailers**: build `exemptions`.
- **The adoption commit and known violations**, and reading the base's own configuration for them: build `adoption`.
- **`context` with a base**, which warns before an edit that a document is immutable: build `agents`.
- **Editing commands**, such as `status` and `supersede`, which take the steps that this check judges: build `editing`.
- **Fetching the target branch**: a check against a base reads only what git history already holds and never uses the network.

## Done When

- Every requirement under `delivers` is active and tagged in code, or removed, and its capability says what was built.
- Every command under `delivers-commands` is experimental or later, and its reference matches the code.
- CAP-history is active, and every decision under `decided-by` is accepted.
- An acceptance test on a repository of its own shows that, checked against its base, a new command cannot appear as stable nor a new decision as superseded; and an acceptance test on a generated repository of 1,000 documents and 10,000 code files, with the full profile of `starter-cli`, holds the times of REQ-HIS-013.
- `scripts/verify.sh` checks this repository against the base branch it is given, and CI checks a pull request against the branch it goes to; a pull request from the target branch into another branch is checked without a base.
- `bondstone check --base` reports no error and no warning on this repository, every feature of `specs/` included, and on its example. A violation is fixed in the documents, never by a severity or a waiver.
- `bondstone pack test` passes on every folder of `library/`, and `scripts/verify.sh` passes.
- The tests run in CI on Linux, macOS and Windows, and on Linux with git 2.25, and they pass.
