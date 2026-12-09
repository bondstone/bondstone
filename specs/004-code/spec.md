---
modifies: [CAP-code, CAP-documents, CAP-output]
delivers: [REQ-TAG-001, REQ-TAG-002, REQ-TAG-003, REQ-TAG-004, REQ-TAG-005, REQ-TAG-006, REQ-TAG-007, REQ-DOC-001, REQ-OUT-005]
delivers-commands: [CMD-check]
decided-by: [ADR-005, ADR-020, ADR-030, ADR-032, ADR-035]
---

# Feature Specification: Code

**Feature Branch**: `build/code`

**Created**: 2026-12-09

**Input**: User description: "Build "code": the requirements designed for it that are still planned, and the active ones this build changes. Scope in docs/design.md: Code tags, regions and coverage: section 6; the row Code of section 8."

## Why

So far `bondstone check` reads only documents. Nothing confirms that the code tags name real nodes, or that a requirement marked active has any code. This build reads the code tags in the files the profile names as code. It finds the block of code each tag covers and reports tags that name nothing, name the wrong kind of node or cover no code. It also reports every node whose status needs code that no tag covers, so a spec can be written before its code and still be held to it once it is active. One reading of lines and indentation serves every language, line ending and encoding that writes ASCII as ASCII, so the same commit gives the same result on every machine.

## User Stories *(mandatory)*

### User Story 1 - Check the nodes that code tags name (Priority: P1)

**Delivers**: REQ-TAG-001, REQ-TAG-002, REQ-TAG-005 (CAP-code); REQ-DOC-001 (CAP-documents)

**Why this priority**: This is the smallest slice that runs from end to end. `bondstone check` finds the files the profile calls code and reads the tags in them. It reports each id that names no node, a node that code may not be tagged for, or a retired node. A typo in a tag is caught at once, and every later story builds on the tags read here.

**Independent Test**: The scenarios of the requirements it delivers. Those that need a region, such as a tag that holds only when it covers code, pass once stories 3 and 4 are done.

---

### User Story 2 - Read code in any encoding and with any line ending (Priority: P2)

**Delivers**: REQ-TAG-003 (CAP-code)

**Why this priority**: The same commit must give the same result on every machine (principle 5). A checkout with CRLF line endings, a byte-order mark or a Latin-1 file must not change which tags are found or where they are reported. A file in an encoding such as UTF-16 must yield no tag rather than a wrong one. This comes right after reading tags because every later story relies on lines and places being the same everywhere.

**Independent Test**: The scenarios of the requirements it delivers. Those about regions pass once story 3 is done.

---

### User Story 3 - Find the region of each tag (Priority: P3)

**Delivers**: REQ-TAG-004 (CAP-code)

**Why this priority**: A tag counts for a node only through the code it covers, its region. Regions are found from lines and indentation alone (ADR-035): a block, tags directly under each other, a tag inside a block, a neighbour, a line at the margin, and a tag that covers the whole file. Stories 4 and 5 depend on regions, and later builds use them to trace a change to the nodes it touches.

**Independent Test**: The scenarios of the requirements it delivers.

---

### User Story 4 - Report tags that cover no code (Priority: P4)

**Delivers**: REQ-TAG-006 (CAP-code)

**Why this priority**: A tag with a blank line below it, or at the end of a file, looks like coverage but covers nothing. It is reported, and it counts for no node, so it cannot hide a node that has no code.

**Independent Test**: The scenarios of the requirements it delivers.

---

### User Story 5 - Report nodes that need code and have no tag (Priority: P5)

**Delivers**: REQ-TAG-007 (CAP-code)

**Why this priority**: This is the goal of the build. A node whose status needs code, such as an active requirement or an experimental command, and that no tag covering code names, is reported. It is reported at the severity its type gives, unless a preset or the profile sets one (ADR-005). A planned requirement passes without code. It needs the tags, regions and empty regions of the stories before it.

**Independent Test**: The scenarios of the requirements it delivers.

---

### User Story 6 - Explain every check of code (Priority: P6)

**Delivers**: REQ-OUT-005 (CAP-output)

**Why this priority**: The tool itself must explain each of the five new checks, `code.uncovered` with its severity taken from the type. Every diagnostic in the scenarios of CAP-code must also have a hint. It comes last because it covers the checks and scenarios of all the other stories.

**Independent Test**: The scenarios of the requirements it delivers.

---

## Out of Scope

- **Tracing a change to the nodes it touches**: which nodes the changed lines of a diff fall into. This includes the rule `references-updated` and `require: {traced: …}`, and the reminder when a change delivers a planned requirement that is already tagged. Builds `rules`, `diff-rules` and `history`. This build only finds the regions they will use.
- **Running the rules of packs, bridges, presets and the profile**, such as the rule `planned-untagged` of the `cli` pack. Build `rules`.
- **`check --base`** and status steps against a base. Build `history`.
- **`bondstone context <files>`**, which lists the nodes the tags of some files name and what is one link away. A later build.
- **Coverage in views and in `bondstone report`**. The builds that bring `gen` and `report`.
- **Reading the profile's `code` section**, with `include`, `exclude` and `comments`. Build `configuration` delivered it; this build only uses it.
- **Languages**: no parser for any language, and no comment marks other than the built-in ones and those the profile adds. A tag inside a string over several lines still counts, as REQ-TAG-002 says.

## Done When

- Every requirement under `delivers` is active and tagged in code, or removed, and its capability says what was built.
- Every command under `delivers-commands` is experimental or later, and its reference matches the code.
- CAP-code is active, and every decision under `decided-by` is accepted.
- `bondstone check` reads the code tags of this repository and of its example, and reports no error and no warning on either, but the warning that the example's waiver of a rule of a bridge earns while rules of packs and bridges do not run in `check` yet (REQ-CFG-037). Every active requirement and every experimental command of this repository is tagged where it is implemented. Tag text in tests sits only in files that the profile excludes from code.
- The tests run in CI on Linux, macOS and Windows, and on Linux with git 2.25, and they pass.
