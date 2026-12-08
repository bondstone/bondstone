---
modifies: [CAP-documents, CAP-output]
delivers: [REQ-DOC-001, REQ-DOC-002, REQ-DOC-003, REQ-DOC-004, REQ-DOC-005, REQ-DOC-006, REQ-DOC-007, REQ-DOC-008, REQ-DOC-009, REQ-DOC-010, REQ-DOC-011, REQ-DOC-012, REQ-DOC-013, REQ-DOC-014, REQ-OUT-002, REQ-OUT-004, REQ-OUT-005]
delivers-commands: [CMD-check, CMD-profile-check]
decided-by: [ADR-004, ADR-007, ADR-010, ADR-013, ADR-014, ADR-015, ADR-016, ADR-020, ADR-024, ADR-025, ADR-030, ADR-031, ADR-032]
---

# Feature Specification: Check

**Feature Branch**: `build/check`

**Created**: 2026-12-08

**Input**: User description: "Build "check": the requirements designed for it that are still planned, and the active ones this build changes. Scope in docs/design.md: Read the documents into a graph and check it against that model: section 5, with how principle 5 of section 2 reads text, what the traits of section 4.1 ask of a document, derived status included, though only the adapter of the library uses it, and the rows Documents, Ids, Fields and sections, Links and Supersession of section 8. Not yet: what traits do with code or a base."

## Why

The configuration says what the documents should look like, but nothing checks the documents yet. Build `load` reads the model. This build reads every document into a graph of nodes and links and checks the graph against that model. Authors then find a misplaced file, a wrong id, a missing field or section, a broken link or a broken chain of replacements in one run, each reported where it lies. Rules, code tags and history all work on this graph. From this build on, bondstone checks its own documents with `check`, not only its configuration.

## User Stories *(mandatory)*

### User Story 1 - Find the documents, tell their types and say how the check ended (Priority: P1)

**Delivers**: REQ-DOC-001, REQ-DOC-002, REQ-DOC-004, REQ-DOC-005 (CAP-documents); REQ-OUT-004 (CAP-output)

**Why this priority**: This is the smallest slice that runs from end to end. `check` first checks the configuration, then finds the documents as git sees them and reads their frontmatter. It loads each document as its type, or reports why it cannot. It ends with the count of what it checked and an exit status that tells violations apart. Every later story adds problems to the same report.

**Independent Test**: The scenarios of the requirements it delivers. The scenarios of REQ-DOC-001 that need a missing section, a placeholder, items or this repository's documents pass once stories 5, 6 and 9 are done.

---

### User Story 2 - Read text alike on every machine (Priority: P2)

**Delivers**: REQ-DOC-003 (CAP-documents)

**Why this priority**: The same documents must give the same graph, diagnostics and places whatever their line endings and byte-order mark, and a file that is not UTF-8 must be reported, not misread. Every later story reads through this. It comes early so that each later check is tested on such files from the start.

**Independent Test**: The scenarios of the requirements it delivers.

---

### User Story 3 - Report each problem on its node, as text and as data (Priority: P3)

**Delivers**: REQ-DOC-014 (CAP-documents); REQ-OUT-002 (CAP-output)

**Why this priority**: A problem of a document points to the key, value, heading or placeholder it concerns. Programs also get the node and the detail of each problem. A problem that only follows from another one is not reported. Every later check reports through this.

**Independent Test**: The scenarios of the requirements it delivers.

---

### User Story 4 - Check ids and where documents live (Priority: P4)

**Delivers**: REQ-DOC-006 (CAP-documents)

**Why this priority**: Ids are how nodes are found and linked. A wrong, misplaced or duplicate id breaks every link to it. Links and supersession depend on this story.

**Independent Test**: The scenarios of the requirements it delivers.

---

### User Story 5 - Check fields, sections and placeholders (Priority: P5)

**Delivers**: REQ-DOC-007, REQ-DOC-008, REQ-DOC-010 (CAP-documents)

**Why this priority**: These are what a type asks of each of its documents. Unknown fields are errors because they are usually mistyped links. Placeholders left from scaffolding show a document that is not done yet.

**Independent Test**: The scenarios of the requirements it delivers.

---

### User Story 6 - Read items (Priority: P6)

**Delivers**: REQ-DOC-009 (CAP-documents)

**Why this priority**: Items, such as requirements, are nodes embedded in a document. They need ids, fields and statuses like documents do. A malformed item heading would leave an item unchecked, so it is reported.

**Independent Test**: The scenarios of the requirements it delivers.

---

### User Story 7 - Check links (Priority: P7)

**Delivers**: REQ-DOC-011 (CAP-documents)

**Why this priority**: Links join the nodes into one graph. They need the ids of documents and items first. Rules, views and code traceability in later builds all follow them.

**Independent Test**: The scenarios of the requirements it delivers.

---

### User Story 8 - Check supersession, with statuses derived from files (Priority: P8)

**Delivers**: REQ-DOC-012, REQ-DOC-013 (CAP-documents)

**Why this priority**: Replacements must form single chains with the right statuses, which needs links first. A derived status is a status like any other to these checks, so its scenarios are seen through supersession. Only the adapter of the library uses a derived status. Here it is tested with a type of a test pack.

**Independent Test**: The scenarios of the requirements it delivers.

---

### User Story 9 - Explain every check of documents (Priority: P9)

**Delivers**: REQ-OUT-005 (CAP-output)

**Why this priority**: Every check that the earlier stories add must be explained by the tool itself. Every diagnostic in their scenarios must also have a hint. It comes last because it covers the checks and scenarios of all the other stories.

**Independent Test**: The scenarios of the requirements it delivers.

---

## Out of Scope

- **What traits do with code**: code tags, regions and coverage, and the trait `code-traceable`. Build `code`.
- **What traits do with a base**: the statuses that `new` allows, the steps of a lifecycle, immutability, deletions, companions of a derived status, and `check --base`. Build `history`.
- **Rules of packs, bridges and the profile**, and with them the traits `finished` and `indexed`, which only rules and views read. Build `rules`, then build `diff-rules`. The fixes that such rules offer come with build `editing`.
- **Adapters**: another tool's files, which need no frontmatter, the place of an adapter's type, and the Spec Kit adapter that reads a feature's derived status. Build `adapter`. This build tests a derived status only on a type of a pack.
- **The profile's severities, overrides and waivers, presets, and components from installed libraries.** Build `configuration`. Every check here runs at its default severity.
- **Views**: missing, stale or left-over views. Build `views`. A generated file is only skipped here.
- **Exemptions, known violations and the output for code hosts (SARIF).** Builds `exemptions` and `adoption`.
- **Every command but `check` and `profile check`**, such as `new`, `status`, `supersede` and `explain`.

## Done When

- Every requirement under `delivers` is active and tagged in code, or removed, and its capability says what was built.
- Every command under `delivers-commands` is experimental or later, and its reference matches the code.
- CAP-documents is active, and every decision under `decided-by` is accepted.
- This repository's active profile reads everything this build can check, and `bondstone check` reports no error and no warning on this repository.
- The tests run in CI on Linux, macOS and Windows, and on Linux with git 2.25, and they pass.
- `scripts/verify.sh` runs the tests and `bondstone check` on this repository, and fails when either fails.
