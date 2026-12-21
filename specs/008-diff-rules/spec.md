---
modifies: [CAP-rules, CAP-configuration, CAP-documents, CAP-fixtures, CAP-output]
delivers: [REQ-RUL-024, REQ-RUL-025, REQ-RUL-026, REQ-RUL-027, REQ-RUL-028, REQ-RUL-029, REQ-RUL-030, REQ-RUL-031, REQ-RUL-032, REQ-RUL-033, REQ-RUL-034, REQ-RUL-018, REQ-RUL-020, REQ-RUL-021, REQ-CFG-036, REQ-CFG-039, REQ-CFG-040, REQ-DOC-001, REQ-FXT-005, REQ-FXT-007, REQ-FXT-008, REQ-OUT-001, REQ-OUT-002]
delivers-commands: [CMD-check, CMD-explain, CMD-pack-test]
decided-by: [ADR-035, ADR-041, ADR-042, ADR-045, ADR-046, ADR-047, ADR-048]
---

# Feature Specification: Diff rules

**Feature Branch**: `build/diff-rules`

**Created**: 2026-12-10

**Input**: User description: "Build "diff-rules": the requirements designed for it that are still planned, and the active ones this build changes. Scope in docs/design.md: Diff rules and tracing: the diff rules of section 7, and the configuration errors of section 4.7 and the waivers of section 4.6 for them; Tracing of section 9."

## Why

`bondstone check --base` now judges how documents changed, but not what a change asks of them: code can change while the capability that describes it stays as it was, a fix can leave the requirement it restores untouched, and a change can go without any record. The library's presets and bridges already declare the diff rules that ask for this, and this repository raises two of them to errors, yet no tool runs them. This build runs diff rules on the change from the base to the working tree, traces changed code to the documents its tags name with bondstone's own diff (ADR-047), and verifies that the change was folded into those living documents without ever merging anything into them (ADR-045).

## User Stories *(mandatory)*

### User Story 1 - Run a diff rule on a change (Priority: P1)

**Delivers**: REQ-RUL-024, REQ-RUL-025, REQ-RUL-026, REQ-RUL-028 (CAP-rules); REQ-DOC-001 (CAP-documents); REQ-OUT-001, REQ-OUT-002 (CAP-output); REQ-CFG-036 (CAP-configuration)

**Why this priority**: Nothing else works until a check against a base tells what the change added, modified, deleted and moved, whatever the line endings, sets a rule off by code, paths or nodes, and reports a violation. `changed` is the simplest requirement, and the one `starter-cli/change-recorded` asks: no change record, one violation on the change as a whole, shown at no file with the files that set it off (ADR-046), and dropped only by a waiver for all.

**Independent Test**: The scenarios of the requirements it delivers.

---

### User Story 2 - Trace changed code to its living specs (Priority: P2)

**Delivers**: REQ-RUL-029, REQ-RUL-030 (CAP-rules)

**Why this priority**: The rule that keeps living docs current is `starter/living-specs-updated`: every capability whose tagged code changed must change too. It is what this tool exists for, and it needs the lines that changed in each code file and the tag regions around them in both versions (ADR-035), matched with the base by id (ADR-042).

**Independent Test**: The scenarios of the requirements it delivers.

---

### User Story 3 - Ask about the base, what exists and what is named (Priority: P3)

**Delivers**: REQ-RUL-027, REQ-RUL-031, REQ-RUL-032, REQ-RUL-033, REQ-RUL-018 (CAP-rules)

**Why this priority**: The remaining selector and requirements of diff rules: `base` tells a bug that this change fixed from one fixed before, read with the current configuration (ADR-041); `exists`, `linked` and `any` let the bridges ask that a fixed bug's requirement changed and that a change is recorded one way or another; and a hint of a `linked` violation names its link.

**Independent Test**: The scenarios of the requirements it delivers.

---

### User Story 4 - Reject diff rules that nothing could satisfy (Priority: P4)

**Delivers**: REQ-CFG-039, REQ-CFG-040 (CAP-configuration)

**Why this priority**: A diff rule whose hint names a placeholder that its violation cannot give, or whose requirement no change could satisfy, is wrong before any change is read, so it is reported where it is written.

**Independent Test**: The scenarios of the requirements it delivers.

---

### User Story 5 - Explain diff rules (Priority: P5)

**Delivers**: REQ-RUL-020, REQ-RUL-021 (CAP-rules)

**Why this priority**: People and agents ask the tool what a rule wants before they write. For a diff rule that is what sets it off and the trailer it would accept, and a type's explanation lists the diff rules that concern it.

**Independent Test**: The scenarios of the requirements it delivers.

---

### User Story 6 - Run the library's fixtures with their diff rules (Priority: P6)

**Delivers**: REQ-FXT-005, REQ-FXT-007, REQ-FXT-008 (CAP-fixtures)

**Why this priority**: The fixtures with a base of the bridges `bug-capability` and `change-capability` and of the presets `starter` and `starter-cli` have only been skipped. Now they run and must pass, and only a fixture whose commit message holds a trailer that a diff rule opts in to is still skipped.

**Independent Test**: The scenarios of the requirements it delivers.

---

### User Story 7 - Pass a design and its build on starter-cli (Priority: P7)

**Delivers**: REQ-RUL-034 (CAP-rules)

**Why this priority**: With every rule of `starter-cli` running, each step that the hints lead to must pass: a design, a build once its decisions are accepted, both as one change or two. It is the test that diff rules and node rules together leave no dead end.

**Independent Test**: The scenarios of the requirements it delivers.

---

## Out of Scope

- **Exemptions by commit trailers**: a diff rule's `exempt` is read and explained, but no trailer exempts a change yet, and fixtures whose message holds such a trailer stay skipped: build `exemptions`.
- **The adoption commit and known violations**: build `adoption`. No violation of a diff rule is ever a known one.
- **`context` and the agent's scenarios**, which say before an edit which specs it traces to: build `agents`.
- **Merging changes into living documents**, or judging whether an edit of a spec is right: bondstone sees only that the document changed (ADR-045).
- **Git's diff and rename detection**: lines and moves are found by bondstone alone, so that every machine and version of git agrees (ADR-047).
- **Diff rules without a base**: they run only in a check against a base.

## Done When

- Every requirement under `delivers` is active and tagged in code, or removed, and its capability says what was built.
- Every command under `delivers-commands` is experimental or later, and its reference matches the code.
- Every decision under `decided-by` is accepted.
- Acceptance tests hold scenarios 5, 7, 12 and the diff rules of 18 of section 17 of `docs/design.md`, each on the repository that section 17 gives it: on the example, a change to the reminder code without its spec is told which capability to update, and passes once that is updated; a change to bondstone's source without a change record fails; a design and its build pass `starter-cli` as one change and as two; and each trigger, selector and requirement of a diff rule has a test. Scenarios 3 and 13 belong to the builds `views` and `editing`.
- `TestCheckWithinSeconds` still holds the times of REQ-HIS-013, now with the diff rules of `starter-cli` running against a base with 100 changed files.
- `bondstone check --base` reports no error and no warning on this repository, with `starter-cli/change-recorded` and `starter-cli/references-updated` raised to errors as its profile has them and this build's own change checked against its target branch, and on its example. A violation is fixed in the documents, never by a severity, a waiver or a trailer.
- `bondstone pack test` passes on every folder of `library/`, skipping only the fixtures `exempted`. A component of `library/` that must change for its fixtures to pass is pinned again only with the user's agreement.
- `scripts/verify.sh` passes, and the tests run in CI on Linux, macOS and Windows, and on Linux with git 2.25, and pass.
