---
modifies: [CAP-agents, CAP-rules, CAP-output, CAP-configuration]
delivers: [REQ-AGT-001, REQ-AGT-002, REQ-AGT-003, REQ-AGT-004, REQ-AGT-005, REQ-AGT-006, REQ-AGT-007, REQ-AGT-008, REQ-AGT-009, REQ-AGT-010, REQ-AGT-011, REQ-AGT-012, REQ-AGT-013, REQ-AGT-014, REQ-RUL-035, REQ-RUL-018, REQ-RUL-020, REQ-CFG-022, REQ-OUT-005]
delivers-commands: [CMD-context, CMD-explain]
decided-by: [ADR-024, ADR-025, ADR-030, ADR-035, ADR-041, ADR-042, ADR-044, ADR-047, ADR-061, ADR-062, ADR-063]
---

# Feature Specification: Agents

**Feature Branch**: `build/agents`

**Created**: 2026-12-14

**Input**: User description: "Build "agents": the requirements designed for it that are still planned, and the active ones this build changes. Scope in docs/design.md: Context, Explain for types, and the general skill: sections 11 and 12; the machine output of context and explain, such as the id of the next item, which the agent of scenario 4 reads."

## Why

The check says what is wrong once a change is written, and the editing commands write documents without adding errors, but before an edit nobody is told what the files at hand concern: which requirements their tags name, which decisions may no longer be edited, which id the next requirement takes, and which documents the diff rules will ask to change. An agent works that out by hand, invents ids and learns from a failed check what it should have updated. This build adds `bondstone context`, which answers those questions from the configuration that the check uses, judging the diff rules as if each file at hand changed throughout (ADR-062); has `bondstone explain <type>` say how a node of the type is written; and ships one general skill that tells an agent in which order to use the commands and names no method or rule of any repository (ADR-061).

## User Stories *(mandatory)*

### User Story 1 - List what to read before editing files (Priority: P1)

**Delivers**: REQ-AGT-001, REQ-AGT-002, REQ-AGT-003, REQ-AGT-008, REQ-AGT-009, REQ-AGT-010 (CAP-agents); REQ-OUT-005 (CAP-output)

**Why this priority**: The command itself, without which nothing else of this build can be shown: `bondstone context <file>...` takes the files at hand, reads them as the check does whatever their line endings, byte-order mark or encoding, and lists the documents among them, the nodes their tags name, the documents of those items and everything one link away, each once with every reason, in text and in JSON. It changes nothing, stops where the configuration is wrong or the check could not run, and fails nothing because of what the documents hold. Its scripts join those whose every diagnostic must have a hint.

**Independent Test**: The scenarios of the requirements it delivers.

---

### User Story 2 - Warn about immutable documents and give the next id of an item (Priority: P2)

**Delivers**: REQ-AGT-004, REQ-AGT-005 (CAP-agents)

**Why this priority**: The two answers that keep an agent from the most common errors before it writes: that a listed decision may no longer be edited and is replaced with `bondstone supersede`, and the id and heading of the next item in every listed document that holds items, counting removed items, so that no id is invented or used again.

**Independent Test**: The scenarios of the requirements it delivers.

---

### User Story 3 - Say what each diff rule will ask of the change (Priority: P3)

**Delivers**: REQ-AGT-006 (CAP-agents)

**Why this priority**: Turns the diff rules from a failure at the end into a list at the start: for each rule that a change of the files at hand sets off, the documents it will ask to change, each with the rule's hint, judged deterministically from the files alone, leaving out what a waiver would drop and reading no trailer.

**Independent Test**: The scenarios of the requirements it delivers.

---

### User Story 4 - Give the context of a change since a base (Priority: P4)

**Delivers**: REQ-AGT-007 (CAP-agents)

**Why this priority**: The same answer in the middle of a change: with `--base` and no files, the files at hand are those the change touched since the base, found and read as `check --base` does; each node says whether it changed already, and immutability and the next id are judged against the base.

**Independent Test**: The scenarios of the requirements it delivers.

---

### User Story 5 - Explain how a node of a type is written (Priority: P5)

**Delivers**: REQ-RUL-035, REQ-RUL-018, REQ-RUL-020 (CAP-rules); REQ-CFG-022 (CAP-configuration)

**Why this priority**: `bondstone explain <type>` says whether a node is scaffolded with `bondstone new` and which keys it must be given, added by hand as a heading with the id that `context` gives and which keys its field block holds, or written by another tool, in text and under `written` in JSON. Now that `context` exists, the scenarios about a fix whose command the engine lacks name commands that still come later instead.

**Independent Test**: The scenarios of the requirements it delivers.

---

### User Story 6 - Ship one general skill (Priority: P6)

**Delivers**: REQ-AGT-011, REQ-AGT-012, REQ-AGT-013 (CAP-agents)

**Why this priority**: Tells an agent in which order to run the commands of stories 1 to 5 and the editing commands, and what never to do without the user, in one skill that names no component, type, link, rule, built-in check or id, so that it fits every profile; this repository's own sessions use the same text.

**Independent Test**: The scenarios of the requirements it delivers.

---

### User Story 7 - An agent adds a feature to the example (Priority: P7)

**Delivers**: REQ-AGT-014 (CAP-agents)

**Why this priority**: Scenario 4 of section 17 as a whole, and the proof that stories 1 to 6 and the editing commands fit together: an agent that reads only machine output, runs only the fixes offered and invents no id adds "snooze a reminder" to the example in a change that passes the check against its base.

**Independent Test**: The scenarios of the requirements it delivers.

---

## Out of Scope

- **Setting up a repository without a profile**, which the skill will help with once `init` exists: build `adoption` or the build that adds `init`. The skill names no command that comes later.
- **`graph`, `report`, `init` and `baseline`**: other builds; `context` lists nodes and links but exports no graph.
- **Judging violations or reading trailers in `context`**: it fails nothing and reads no commit message; `check --base` remains the judge, and what a trailer would exempt is for the user to agree to.
- **Line ranges of an edit**: `context` takes files only, and every tag of a code file at hand counts (ADR-062).
- **Instructions generated from the configuration, a skill per pack or guidance tied to a process** (ADR-061): what a type, link or rule asks stays in its description, template and hint.
- **Editing anything**: `context` changes no file and writes no view; items are still added by hand with the id it gives.
- **Installing the skill from a built package** (scenario 19 of section 17): the build that packages the engine and the library.

## Done When

- Every requirement under `delivers` is active and tagged in code, or removed, and its capability says what was built; `CAP-agents` is active.
- Every command under `delivers-commands` is experimental or later, and its reference matches the code; `CMD-context` is experimental.
- Every decision under `decided-by` is accepted; ADR-061 and ADR-062 only with the user's agreement.
- An acceptance test holds scenario 4 of section 17, playing an agent that reads only machine output.
- `context` is tested on files with CRLF line endings and a byte-order mark, and on code in Latin-1; paths with `\` are tested on Windows; CI runs the tests on Linux, macOS and Windows, and on Linux with git 2.25.
- The scripts of CAP-agents are in `hintedScripts`, so that *Every diagnostic has a hint* holds for them in `TestScripts`.
- The companion's `by-hand.md` and its commands say that `context` exists and is run instead of the step by hand, and that the id of a new item is read from its output.
- `bondstone check --base` reports no error and no warning on this repository, checked against its target branch, and on its example. A violation is fixed in the documents, by an offered fix or by running `bondstone gen`, never by a severity, a waiver or a trailer that the user has not agreed to.
- `bondstone pack test` passes on every folder of `library/`. A component of `library/` that must change is pinned again only with the user's agreement.
- `scripts/verify.sh` passes.
