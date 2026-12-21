---
modifies: [CAP-graph, CAP-output, CAP-configuration, CAP-rules, CAP-agents]
delivers: [REQ-GRA-001, REQ-GRA-002, REQ-GRA-003, REQ-GRA-004, REQ-GRA-005, REQ-GRA-006, REQ-GRA-007, REQ-GRA-008, REQ-GRA-009, REQ-OUT-005, REQ-CFG-022, REQ-RUL-018, REQ-RUL-020, REQ-AGT-011]
delivers-commands: [CMD-graph, CMD-explain]
decided-by: [ADR-025, ADR-035, ADR-072, ADR-073]
---

# Feature Specification: Graph

**Feature Branch**: `build/graph`

**Created**: 2026-12-15

**Input**: User description: "Build "graph": the requirements designed for it that are still planned, and the active ones this build changes. Scope in docs/design.md: The export of the graph: section 11."

## Why

bondstone reads a repository's documents and code into one graph, but only `check` and `context` look at it, and only to judge or to guide an edit. A portal, a report across repositories or a later version of bondstone that links repositories needs that model without parsing documents itself, and a person needs to see what lies around a capability, a decision or a feature. This build adds `bondstone graph`, which exports the nodes, links, roles and code regions as the check reads them, broken links included, as an outline, as versioned data or as a Mermaid flowchart, and fails on nothing that the graph holds (ADR-072, ADR-073).

## User Stories *(mandatory)*

### User Story 1 - Export the whole graph as an outline (Priority: P1)

**Delivers**: REQ-GRA-001, REQ-GRA-002, REQ-GRA-003, REQ-GRA-005, REQ-GRA-008 (CAP-graph); REQ-OUT-005 (CAP-output)

**Why this priority**: The base of every other story: `bondstone graph` checks the configuration, reads documents, files of other tools and code tags as the check does, and writes every node, link and code region in a fixed order, as text that a person reads. It stops on a wrong configuration, fails on nothing else the graph holds, writes nothing and runs no rule, and each problem it reports has a hint.

**Independent Test**: The scenarios of the requirements it delivers.

---

### User Story 2 - Give programs the graph as versioned data (Priority: P2)

**Delivers**: REQ-GRA-006 (CAP-graph)

**Why this priority**: What a portal or a report across repositories builds on: the same graph as one JSON object of a versioned shape, which agrees with the text, so that no program parses documents itself.

**Independent Test**: The scenarios of the requirements it delivers.

---

### User Story 3 - Export only the part around given nodes (Priority: P3)

**Delivers**: REQ-GRA-004 (CAP-graph)

**Why this priority**: The whole graph of a real repository is rarely readable; given ids and a depth, the export keeps the nodes within reach of them, the links among them and the tags that name them, and refuses an id that names no node.

**Independent Test**: The scenarios of the requirements it delivers.

---

### User Story 4 - Draw the graph as a Mermaid flowchart (Priority: P4)

**Delivers**: REQ-GRA-007 (CAP-graph)

**Why this priority**: A diagram that a code host renders in a pull request or a Markdown file, most useful with story 3: nodes, broken targets and code files as shapes, links, items and tags as edges, with the characters of Mermaid escaped in labels.

**Independent Test**: The scenarios of the requirements it delivers.

---

### User Story 5 - Write the same bytes on every platform (Priority: P5)

**Delivers**: REQ-GRA-009 (CAP-graph)

**Why this priority**: Keeps an export comparable across machines and commits: CRLF line endings and a byte-order mark in documents, configuration or code change nothing in any format, and output is UTF-8 with LF and `/` in paths on every platform.

**Independent Test**: The scenarios of the requirements it delivers.

---

### User Story 6 - Offer `graph` where it was a command that comes later (Priority: P6)

**Delivers**: REQ-CFG-022, REQ-RUL-018, REQ-RUL-020 (CAP-configuration, CAP-rules); REQ-AGT-011 (CAP-agents)

**Why this priority**: Once `graph` exists, a rule's fix `bondstone graph` is offered like any other, so the scenarios about a fix for a command this engine does not have take `init` instead, as does the example of `explain`; and the skill may name `graph`, since only `init` still comes later.

**Independent Test**: The scenarios of the requirements it delivers.

---

## Out of Scope

- **Links between repositories**, and gathering the exports of several repositories: after v1, founded on this export (ADR-072); a broken link is exported as written so that such a program can resolve it elsewhere.
- **Problems of documents and code in the export**: `graph` reports only those of the configuration; judging the graph is `bondstone check`'s.
- **Views of the graph**, such as a diagram that `bondstone gen` writes and commits: `graph` writes no file, and no view of the library draws one.
- **Other formats of diagram**, such as DOT or PlantUML, and layout or styling of the flowchart beyond the dashed stroke of a broken target (ADR-073).
- **The graph at a base or across commits**: `graph` reads the working tree only, and takes no `--base`.
- **Filtering by type, status or link**: only by ids and depth.
- **`init` and setting up a repository without a profile**: another build; the skill still names `init` as a command that comes later.

## Done When

- Every requirement under `delivers` is active and tagged in code, or removed, and its capability says what was built; `CAP-graph` is active.
- Every command under `delivers-commands` is experimental or later, and its reference matches the code, its examples included; `CMD-graph` is experimental.
- Every decision under `decided-by` is accepted; ADR-072 and ADR-073 only with the user's agreement.
- The export is tested with CRLF line endings and a byte-order mark in documents, configuration and code, and code in another encoding; paths with `\` are tested on Windows; CI runs the tests on Linux, macOS and Windows, and on Linux with git 2.25.
- The scripts of CAP-graph are in `hintedScripts`, so that *Every diagnostic has a hint* holds for them in `TestScripts`.
- The skill, its copy in `.claude/skills/bondstone/`, and the companion's `by-hand.md` and its commands say that `graph` exists, and the skill's test counts only `init` as a command that comes later.
- `bondstone check --base` reports no error and no warning on this repository, checked against its target branch, and on its example. A violation is fixed in the documents, by an offered fix or by running `bondstone gen`, never by a severity, a waiver, a known violation or a trailer that the user has not agreed to.
- `bondstone pack test` passes on every folder of `library/`. A component of `library/` that must change is pinned again only with the user's agreement.
- `scripts/verify.sh` passes.
