---
modifies: [CAP-rules, CAP-fixtures, CAP-configuration, CAP-documents, CAP-output]
delivers: [REQ-RUL-001, REQ-RUL-002, REQ-RUL-003, REQ-RUL-004, REQ-RUL-005, REQ-RUL-006, REQ-RUL-007, REQ-RUL-008, REQ-RUL-009, REQ-RUL-010, REQ-RUL-011, REQ-RUL-012, REQ-RUL-013, REQ-RUL-014, REQ-RUL-015, REQ-RUL-016, REQ-RUL-017, REQ-RUL-018, REQ-RUL-019, REQ-RUL-020, REQ-RUL-021, REQ-RUL-022, REQ-RUL-023, REQ-FXT-001, REQ-FXT-002, REQ-FXT-003, REQ-FXT-004, REQ-FXT-005, REQ-FXT-006, REQ-FXT-007, REQ-FXT-008, REQ-CFG-022, REQ-CFG-033, REQ-CFG-037, REQ-CFG-039, REQ-CFG-040, REQ-DOC-001, REQ-OUT-001, REQ-OUT-002, REQ-OUT-005]
delivers-commands: [CMD-check, CMD-profile-check, CMD-rules, CMD-explain, CMD-pack-test]
decided-by: [ADR-005, ADR-018, ADR-020, ADR-021, ADR-023, ADR-024, ADR-025, ADR-030, ADR-031, ADR-032, ADR-033, ADR-035, ADR-036, ADR-037, ADR-038, ADR-039]
---

# Feature Specification: Rules

**Feature Branch**: `build/rules`

**Created**: 2026-12-09

**Input**: User description: "Build "rules": the requirements designed for it that are still planned, and the active ones this build changes. Scope in docs/design.md: Selectors, node rules and existence rules, their explanation, and fixtures without a base: section 7 without diff rules, and the configuration errors of section 4.7 for such rules; Explain (for rules and built-in checks) and Fixtures of section 11. A fix may name any command of section 11, built or not; output offers it once that command exists."

## Why

Bondstone reads the rules of packs, bridges, presets and the profile, but `bondstone check` does not run them yet. Rules such as "an accepted decision records its alternatives" or "every package has a README" are what a team adds on top of the engine, and so far they hold only by hand. This build runs node rules and existence rules in every check, with a hint for each violation and, where one bondstone command resolves it, that command as a fix. It lets people and agents list the rules in force and ask the tool what a rule, a type or a built-in check wants before they write. It also lets whoever writes a component prove what the component does with fixtures. Diff rules need a base and come in a later build.

## User Stories *(mandatory)*

### User Story 1 - Run node rules in every check (Priority: P1)

**Delivers**: REQ-RUL-001, REQ-RUL-002, REQ-RUL-010 (CAP-rules); REQ-DOC-001 (CAP-documents); REQ-CFG-033, REQ-CFG-037 (CAP-configuration)

**Why this priority**: This is the smallest slice that runs from end to end. `bondstone check` runs the node rules of the components in use and of the profile, on the nodes that a type, a role or a trait selects, and reports a missing section, as the library's `adr/alternatives` asks. Each violation is reported under the rule's full name, at its effective severity, and a waiver of it now drops it. Every later story adds a selector, a requirement, a kind of rule or a way to read rules to what runs here.

**Independent Test**: The scenarios of the requirements it delivers. Those that show a rule's hint filled in pass once story 2 is done; those whose rules ask something other than a section pass once the story that delivers that requirement is done.

---

### User Story 2 - Say how to fix each violation (Priority: P2)

**Delivers**: REQ-RUL-018 (CAP-rules); REQ-CFG-022, REQ-CFG-039 (CAP-configuration); REQ-OUT-001, REQ-OUT-002 (CAP-output)

**Why this priority**: A violation is only useful when it says what to do. A rule's hint is filled in with the values of the violation, and a rule without a hint still points to its explanation. A fix is offered as one command, in text and as a list of arguments for programs, once the running engine has that command (ADR-036, ADR-037). A fix may name a command that comes later, and the configuration accepts it. A hint or a fix that uses a value its requirement cannot give is refused where the rule is written, so that no violation ever shows a placeholder.

**Independent Test**: The scenarios of the requirements it delivers. Those whose placeholders come from a link, a field or a text requirement pass once stories 4 and 5 are done.

---

### User Story 3 - Select nodes by status, code, fields and combinations (Priority: P3)

**Delivers**: REQ-RUL-003, REQ-RUL-004, REQ-RUL-005, REQ-RUL-006 (CAP-rules)

**Why this priority**: Most rules apply only in some states, such as an accepted decision, a finished change or an active requirement with no code. Selecting by status, by whether a node is finished, by whether code is tagged for it, by the values of its fields, and by `all`, `any` and `not` lets a rule say exactly which nodes it concerns. Selecting by code reuses the regions of build `code`.

**Independent Test**: The scenarios of the requirements it delivers.

---

### User Story 4 - Require links (Priority: P4)

**Delivers**: REQ-RUL-007, REQ-RUL-008 (CAP-rules)

**Why this priority**: Most of the rules of the library's bridges ask something of links: a capability is constrained only by decisions that are proposed or accepted, and a change rests only on decisions that were accepted. These rules make the graph between documents hold, which the built-in checks of links do not ask.

**Independent Test**: The scenarios of the requirements it delivers.

---

### User Story 5 - Require what a node holds (Priority: P5)

**Delivers**: REQ-RUL-009, REQ-RUL-011, REQ-RUL-012, REQ-RUL-013, REQ-RUL-014 (CAP-rules)

**Why this priority**: Beyond links, rules ask for a field, text that matches a pattern, a number of items, an item's document in a given state, and whether code is tagged for a node. These cover the remaining rules of the library's packs, such as `planned-untagged` of the `cli` pack.

**Independent Test**: The scenarios of the requirements it delivers.

---

### User Story 6 - Require a value in a structured file (Priority: P6)

**Delivers**: REQ-RUL-015 (CAP-rules)

**Why this priority**: A document often states a value that another file of the repository also holds, such as a module's version in its `package.json`. Comparing the two by their text (ADR-038) keeps them in step without a parser per format deciding what counts as equal. It is the only requirement that reads a file other than a document, so it stands on its own.

**Independent Test**: The scenarios of the requirements it delivers.

---

### User Story 7 - Require one of several conditions (Priority: P7)

**Delivers**: REQ-RUL-016 (CAP-rules)

**Why this priority**: Some rules hold when either of two things is true, such as a finished change that modifies or delivers at least one node. It combines the requirements of stories 4 to 6, so it comes after them.

**Independent Test**: The scenarios of the requirements it delivers.

---

### User Story 8 - Require a document beside a file (Priority: P8)

**Delivers**: REQ-RUL-017 (CAP-rules)

**Why this priority**: Existence rules ask something of files rather than nodes, such as every package having a README. They take the files that git has, as the rest of bondstone does (ADR-030, ADR-032), and report a violation on the file that matched.

**Independent Test**: The scenarios of the requirements it delivers.

---

### User Story 9 - Report a rule that no node or file can satisfy (Priority: P9)

**Delivers**: REQ-CFG-040 (CAP-configuration)

**Why this priority**: A requirement whose parts do not fit together, such as `min` above `max` or a file that cannot be compared, would break on every node or on none. It is reported once, where the rule is written, and nothing is checked until it is fixed. It needs every kind of requirement of stories 4 to 8.

**Independent Test**: The scenarios of the requirements it delivers.

---

### User Story 10 - List every rule in force (Priority: P10)

**Delivers**: REQ-RUL-019 (CAP-rules)

**Why this priority**: With several presets, a profile and a dozen components, nobody can tell by reading which severity a rule ends up with. `bondstone rules` lists every rule and built-in check with its effective severity, the layer that set it and its lock, so that a team can see what a check will ask before it runs.

**Independent Test**: The scenarios of the requirements it delivers.

---

### User Story 11 - Explain a rule, a type or a built-in check (Priority: P11)

**Delivers**: REQ-RUL-020, REQ-RUL-021, REQ-RUL-022, REQ-RUL-023 (CAP-rules)

**Why this priority**: An agent or a person about to write a document asks the tool what a rule, a type or a check wants, for the configuration and the engine that will judge it (ADR-024), instead of reading manifests by hand. A rule's fix that this engine cannot run yet is shown with the reason. A name that names nothing, or more than one thing, is refused with the closest names.

**Independent Test**: The scenarios of the requirements it delivers.

---

### User Story 12 - Test a component by its fixtures (Priority: P12)

**Delivers**: REQ-FXT-001, REQ-FXT-002, REQ-FXT-003, REQ-FXT-004, REQ-FXT-005, REQ-FXT-006, REQ-FXT-007 (CAP-fixtures)

**Why this priority**: Whoever writes a pack, a bridge or a preset shows what it does with small repositories and the violations each must produce (ADR-018). `bondstone pack test` runs each fixture as a repository of its own, apart from the user's git settings, and compares what it expects with what the check reports. A fixture with a base is skipped, since this engine has no check against a base yet. It needs the rules of every story before it to run.

**Independent Test**: The scenarios of the requirements it delivers.

---

### User Story 13 - Pass the fixtures of the library (Priority: P13)

**Delivers**: REQ-FXT-008 (CAP-fixtures)

**Why this priority**: The library's packs, bridges and presets already have fixtures that no tool has run. Running them shows that the library does what its components promise, and that the engine runs their rules as they were written.

**Independent Test**: The scenarios of the requirements it delivers.

---

### User Story 14 - Give every diagnostic a hint (Priority: P14)

**Delivers**: REQ-OUT-005 (CAP-output)

**Why this priority**: Every diagnostic of the new requirements, rules and fixtures alike, carries a hint. It comes last because it covers the scenarios of every other story.

**Independent Test**: The scenarios of the requirements it delivers.

---

## Out of Scope

- **Diff rules**: running them, what sets them off, `changed` and `traced`, the trailer that exempts them, selecting a node by its status at the base, and checking the placeholders of their hints and fixes. They need a base. Build `diff-rules`; `check --base` comes with build `history`.
- **Fixtures with a base**: they are skipped, as REQ-FXT-005 says, until a check against a base exists.
- **The commands a fix may name but that are not built yet**, such as `new`, `status`, `supersede`, `gen` or `report`. A rule may name them now, and output offers the fix once the command exists. This build adds only `rules`, `explain` and `pack test`.
- **`context`**, which says which rules matter for given files. A later build.
- **Known violations, `baseline` and `waive`**: rules may not refuse known violations yet, and waivers are still written by hand.
- **SARIF and other formats for code hosts**. Output stays text and JSON.

## Done When

- Every requirement under `delivers` is active and tagged in code, or removed, and its capability says what was built.
- Every command under `delivers-commands` is experimental or later, and its reference matches the code.
- CAP-rules and CAP-fixtures are active, and every decision under `decided-by` is accepted.
- `bondstone check` runs the node and existence rules of the library on this repository and on its example, and reports no error and no warning on either. The example's waiver of `discovery-capability/realised` now drops a violation and is no longer reported as unused. A violation is fixed in the documents, never by a severity or a waiver, and no pin moves unless the user agrees.
- The tests run in CI on Linux, macOS and Windows, and on Linux with git 2.25, and they pass.
