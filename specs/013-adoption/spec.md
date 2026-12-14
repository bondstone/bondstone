---
modifies: [CAP-adoption, CAP-report, CAP-output, CAP-configuration, CAP-rules, CAP-history, CAP-exemptions, CAP-editing, CAP-fixtures, CAP-agents]
delivers: [REQ-ADO-001, REQ-ADO-002, REQ-ADO-003, REQ-ADO-004, REQ-ADO-005, REQ-ADO-006, REQ-ADO-007, REQ-ADO-008, REQ-ADO-009, REQ-ADO-010, REQ-ADO-011, REQ-ADO-012, REQ-ADO-013, REQ-ADO-014, REQ-ADO-015, REQ-FXT-009, REQ-OUT-007, REQ-REP-001, REQ-REP-002, REQ-REP-003, REQ-REP-004, REQ-REP-005, REQ-OUT-001, REQ-OUT-002, REQ-OUT-005, REQ-CFG-006, REQ-CFG-022, REQ-CFG-035, REQ-EDT-017, REQ-EXM-001, REQ-HIS-001, REQ-RUL-019, REQ-RUL-020, REQ-RUL-022, REQ-AGT-011]
delivers-commands: [CMD-baseline, CMD-report, CMD-check, CMD-profile-check, CMD-rules, CMD-explain, CMD-waive, CMD-pack-test]
decided-by: [ADR-017, ADR-025, ADR-028, ADR-041, ADR-044, ADR-049, ADR-064, ADR-065, ADR-066, ADR-067]
---

# Feature Specification: Adoption

**Feature Branch**: `build/adoption`

**Created**: 2026-12-14

**Input**: User description: "Build "adoption": the requirements designed for it that are still planned, and the active ones this build changes. Scope in docs/design.md: The adoption commit, known violations and the report: section 13, and how known violations read the configuration of the base in section 9; the row Known violations and the adoption commit of section 8; the configuration error of section 4.7 for a rule that opts in to the trailer kept for known violations; report of section 11; the output for code hosts (SARIF) of section 11, with known and exempted violations shown as suppressed; known violations in every other output of section 11."

## Why

A repository that has lived without bondstone cannot adopt it today without fixing every old document first: its first check reports every old problem as an error, lowering a severity takes the gate away from new work too, and a check against a base takes every old document for a new one. This build lets a repository adopt bondstone, or a stricter rule, in one change: the problems that exist then are recorded once as known violations, listed as info in every run, and the list may only shrink, except for what a change newly adopts (ADR-064); the change that adopts bondstone, and branches older than it, are compared fairly. It also adds `bondstone report`, which shows what is put off and when it comes due, and `check --format sarif`, so that a code host shows every result, known and exempted ones as suppressed with their reason, and follows each by a fingerprint that holds when lines move (ADR-065).

## User Stories *(mandatory)*

### User Story 1 - Record known violations and list them as info (Priority: P1)

**Delivers**: REQ-ADO-005, REQ-ADO-006, REQ-ADO-007, REQ-ADO-008 (CAP-adoption); REQ-OUT-001, REQ-OUT-002, REQ-OUT-005 (CAP-output)

**Why this priority**: The heart of adoption, without which no other story can be shown: `bondstone baseline` records the errors and warnings of a check once in `.bondstone/known.yaml`, identified by rule, node or file and detail, never by line; every command that reads the configuration reads and checks that list; and a violation that an entry matches is listed as info, marked as known with the place of its entry, in text and in JSON, so that only new problems fail. The engine's list of built-in checks gains the checks on known violations and on the adoption commit, and the scripts of CAP-adoption and CAP-report join those whose every diagnostic must have a hint.

**Independent Test**: The scenarios of the requirements it delivers.

---

### User Story 2 - Never know what must always be seen (Priority: P2)

**Delivers**: REQ-ADO-009 (CAP-adoption); REQ-RUL-019, REQ-RUL-020, REQ-RUL-022 (CAP-rules)

**Why this priority**: Keeps the list from hiding what must fail every time: diff rules, the checks on the configuration, history, exemptions, views, waivers and the list itself, and rules that refuse known violations where they are declared or where a preset locks them, are never recorded and never matched. `bondstone rules` and `bondstone explain` say which rules and checks are never known, and why, in text and in JSON.

**Independent Test**: The scenarios of the requirements it delivers.

---

### User Story 3 - Report and prune the entries that match nothing (Priority: P3)

**Delivers**: REQ-ADO-010, REQ-ADO-011 (CAP-adoption); REQ-AGT-011 (CAP-agents)

**Why this priority**: Lets the list shrink as problems are fixed: an entry that matches nothing is a warning that says why, with the fix `bondstone baseline --prune`, which removes only those entries and keeps every other byte. Now that `baseline` exists, the skill tells an agent that pruning is the one change of the list it may make.

**Independent Test**: The scenarios of the requirements it delivers.

---

### User Story 4 - Let the list not grow since the base (Priority: P4)

**Delivers**: REQ-ADO-012, REQ-ADO-013, REQ-ADO-014 (CAP-adoption); REQ-EXM-001 (CAP-exemptions); REQ-CFG-035 (CAP-configuration); REQ-EDT-017 (CAP-editing)

**Why this priority**: The gate on new work: against a base, an entry that the list at the base does not hold is an error, unless the change newly adopts its rule on a node or file that the base has, judged by reading the configuration of the base for this alone, or a commit says why it resets the list with a trailer of its own, which no trailer for a refactoring replaces. No waiver, in the profile or from `bondstone waive`, covers the checks on known violations.

**Independent Test**: The scenarios of the requirements it delivers.

---

### User Story 5 - Adopt bondstone in one change, and compare older branches with the adoption commit (Priority: P5)

**Delivers**: REQ-ADO-001, REQ-ADO-002, REQ-ADO-003, REQ-ADO-004 (CAP-adoption); REQ-CFG-006 (CAP-configuration); REQ-HIS-001 (CAP-history)

**Why this priority**: Makes the checks of history fair at adoption: the change whose base has no profile is not held to the steps and immutability of documents that only look new; `bondstone baseline --adopted=<rev>` records the adoption commit in the profile's `adopted` once the change is merged; a branch older than that commit compares a document that its base lacks with its version at adoption; and an adoption commit the repository lacks is reported, the check going on as if none were recorded.

**Independent Test**: The scenarios of the requirements it delivers.

---

### User Story 6 - Adopt a rule with known violations, without editing a document (Priority: P6)

**Delivers**: REQ-ADO-015 (CAP-adoption)

**Why this priority**: Scenario 8 of section 17 as a whole, and the proof that stories 1 to 5 fit together: a repository that raises a rule its documents break passes, with and without a base, after one run of `bondstone baseline` and no edit of a document; a new violation fails, and so does adding it to the list.

**Independent Test**: The scenarios of the requirements it delivers.

---

### User Story 7 - Test known violations in a fixture (Priority: P7)

**Delivers**: REQ-FXT-009 (CAP-fixtures)

**Why this priority**: Lets a component show that its rule accepts known violations, or refuses them, with `bondstone pack test`: a fixture may hold a list at its head and at its base, and expects a known violation as an info suppressed as known.

**Independent Test**: The scenarios of the requirements it delivers.

---

### User Story 8 - Write the result of a check in SARIF for code hosts (Priority: P8)

**Delivers**: REQ-OUT-007 (CAP-output)

**Why this priority**: Brings the result of a check to where reviews happen: `check --format sarif` writes a SARIF 2.1.0 log whose results a code host follows by a fingerprint of rule, node or file and detail, showing known and exempted violations as suppressed with their reason, with the same exit status as the check and the same bytes whatever the line endings.

**Independent Test**: The scenarios of the requirements it delivers.

---

### User Story 9 - Report how a repository stands (Priority: P9)

**Delivers**: REQ-REP-001, REQ-REP-002, REQ-REP-003, REQ-REP-004, REQ-REP-005 (CAP-report); REQ-CFG-022 (CAP-configuration)

**Why this priority**: Shows whoever owns the rules what is put off and when it comes due, without failing: nodes by type and status, code coverage, waivers by state with those that expire soon, known violations left, and, against a base, the exemptions a change uses. Now that `report` exists, a rule may offer it as a fix, and the scenario about fixes whose command the engine lacks names only commands that still come later.

**Independent Test**: The scenarios of the requirements it delivers.

---

## Out of Scope

- **The configuration error for a rule that opts in to `Known-Violations-Reset`** (section 4.7): already built and active under REQ-CFG-022, whose only change in this build is the scenario about fixes for commands that come later.
- **Rules that refuse known violations, in their declaration or in a preset's lock**: reading `known: false` and `{known: false}` is already built; this build only gives them effect (story 2).
- **Recording known violations of a single rule, node or file, or adding an entry by hand**: `baseline` records the whole run, and the list is never edited but by `baseline` and `baseline --prune`; an agent never creates or extends it.
- **SARIF from any command but `check`**, uploading a log to a code host, and a code host's own settings: what a host does with the log is the host's.
- **Exemptions in `context`**: it reads no trailer and lists no known violation; `check --base` stays the judge.
- **`graph`, `init` and setting up a repository without a profile**: other builds; the skill still names no command that comes later.
- **Report over time**, such as trends across commits or a history of the list: `report` counts the working tree and, with a base, the change.

## Done When

- Every requirement under `delivers` is active and tagged in code, or removed, and its capability says what was built; `CAP-adoption` and `CAP-report` are active.
- Every command under `delivers-commands` is experimental or later, and its reference matches the code; `CMD-baseline` and `CMD-report` are experimental.
- Every decision under `decided-by` is accepted; ADR-064 and ADR-065 only with the user's agreement.
- An acceptance test holds scenario 8 of section 17.
- Known violations, the list, SARIF and the report are tested with CRLF line endings and a byte-order mark, and a reset trailer in a message with both; paths with `\` are tested on Windows; CI runs the tests on Linux, macOS and Windows, and on Linux with git 2.25, reading the base's configuration with git commands that git 2.25 has.
- The scripts of CAP-adoption and CAP-report are in `hintedScripts`, so that *Every diagnostic has a hint* holds for them in `TestScripts`.
- The skill, its copy in `.claude/skills/bondstone/`, and the companion's `by-hand.md` and its commands say that `baseline` and `report` exist, that pruning is the only change of the list allowed without the user, and that a known violation is never added.
- `bondstone check --base` reports no error and no warning on this repository, checked against its target branch, and on its example. A violation is fixed in the documents, by an offered fix or by running `bondstone gen`, never by a severity, a waiver, a known violation or a trailer that the user has not agreed to.
- `bondstone pack test` passes on every folder of `library/`. A component of `library/` that must change is pinned again only with the user's agreement.
- `scripts/verify.sh` passes.
