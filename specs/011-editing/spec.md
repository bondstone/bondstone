---
modifies: [CAP-editing, CAP-documents, CAP-output, CAP-rules, CAP-configuration]
delivers: [REQ-EDT-001, REQ-EDT-002, REQ-EDT-003, REQ-EDT-004, REQ-EDT-005, REQ-EDT-006, REQ-EDT-007, REQ-EDT-008, REQ-EDT-009, REQ-EDT-010, REQ-EDT-011, REQ-EDT-012, REQ-EDT-013, REQ-EDT-014, REQ-EDT-015, REQ-EDT-016, REQ-EDT-017, REQ-EDT-018, REQ-EDT-019, REQ-EDT-020, REQ-EDT-021, REQ-DOC-012, REQ-OUT-005, REQ-RUL-018, REQ-RUL-020, REQ-CFG-022]
delivers-commands: [CMD-new, CMD-status, CMD-supersede, CMD-waive, CMD-check, CMD-explain]
decided-by: [ADR-004, ADR-009, ADR-010, ADR-013, ADR-014, ADR-015, ADR-016, ADR-028, ADR-037, ADR-057, ADR-058, ADR-059, ADR-060]
---

# Feature Specification: Editing

**Feature Branch**: `build/editing`

**Created**: 2026-12-11

**Input**: User description: "Build "editing": the requirements designed for it that are still planned, and the active ones this build changes. Scope in docs/design.md: Editing commands: section 11, and that a file they edit keeps its line endings and its byte-order mark (principle 5 of section 2); the fixes in the output that these commands make possible; their machine output, such as the id and the path of the document that new wrote, which the agent of scenario 4 reads."

## Why

The check already says what is wrong and names the command that would fix it, but the commands that change a document do not exist: a person or an agent still picks an id, a place, a status and an owner by hand, moves statuses by editing frontmatter, and replaces a decision by editing several files, each a chance to add the error that the check then reports. This build adds `bondstone new`, `bondstone status`, `bondstone supersede` and `bondstone waive`. Each changes only the bytes it must, so a file keeps its comments, order, line endings and byte-order mark (ADR-028); each checks the result before writing and refuses, changing nothing, when the edit would add an error (ADR-057); and each says in text and JSON what it did, so that an agent reads the id and the place of what it created instead of guessing them. With `status` in the engine, the fixes that the library's rules name are offered and can be run as they are (ADR-037).

## User Stories *(mandatory)*

### User Story 1 - Move a status one step, keeping every other byte (Priority: P1)

**Delivers**: REQ-EDT-001, REQ-EDT-005, REQ-EDT-012, REQ-EDT-013 (CAP-editing)

**Why this priority**: The smallest command that edits, and the one the library's fixes name: `bondstone status` gives a document or an item the next status of its lifecycle, in its frontmatter or its field block, replacing only that value or inserting only whole lines, whatever the file's line endings, byte-order mark or last line; and it reports what it changed in text and JSON. Every other command builds on the same edit by place and the same report.

**Independent Test**: The scenarios of the requirements it delivers.

---

### User Story 2 - Refuse an edit that would add an error, and keep the views current (Priority: P2)

**Delivers**: REQ-EDT-003, REQ-EDT-004 (CAP-editing)

**Why this priority**: What makes an editing command safe to run without reading the result: it checks the repository as it would be after the edit, as `check` does without a base, and refuses when that adds an error, such as a capability that becomes active without requirements; errors that were there before do not stop it. It writes again every view that was current and that the edit made stale, as `gen` would, so that the next check does not report a stale view.

**Independent Test**: The scenarios of the requirements it delivers.

---

### User Story 3 - Offer the fixes that status makes possible (Priority: P3)

**Delivers**: REQ-DOC-012 (CAP-documents); REQ-RUL-018, REQ-RUL-020 (CAP-rules); REQ-CFG-022 (CAP-configuration); REQ-EDT-020 (CAP-editing)

**Why this priority**: The payoff of story 1 for the check: a replaced decision whose status may still step offers `bondstone status <id> superseded`, the rules of the library whose fix is `bondstone status` now offer it in `check` and in `explain`, and a fix whose command the engine still lacks, such as `context`, is shown and not offered. Scenario 13 of section 17 shows the whole: after a build that adds only tagged code and a finished feature, the commands that the check names, the offered fix among them, and the release listed by hand, leave a check that passes.

**Independent Test**: The scenarios of the requirements it delivers.

---

### User Story 4 - Scaffold a document and say where it is (Priority: P4)

**Delivers**: REQ-EDT-002, REQ-EDT-006, REQ-EDT-007, REQ-EDT-008, REQ-EDT-009, REQ-EDT-010, REQ-EDT-011 (CAP-editing)

**Why this priority**: `bondstone new` creates a document of any document type of a pack in use, with the next id, its place, its first status or one allowed for new ones, its owner, the fields and links given with `--set` (ADR-059), each value written so that it reads back as given, and the pack's template, in UTF-8 with LF line endings whatever the template's; `--dry-run` shows the same without writing. Its JSON gives the id and the path of the new document, which an agent reads instead of inventing either; and every type of the library scaffolds a document that a check reports nothing about but its placeholders, as scenario 10 of section 17 asks.

**Independent Test**: The scenarios of the requirements it delivers.

---

### User Story 5 - Replace a document by a successor (Priority: P5)

**Delivers**: REQ-EDT-014, REQ-EDT-015, REQ-EDT-016, REQ-EDT-019, REQ-EDT-021 (CAP-editing); REQ-OUT-005 (CAP-output)

**Why this priority**: Combines stories 1, 2 and 4 into the change an immutable document needs: `bondstone supersede` creates the successor as `new` would, marks the replaced document as `status` would, and moves the links that say what holds today to the successor, keeping those that are history, in finished nodes, immutable documents and files of other tools (ADR-058), and lists both. The explanations of `supersession.status` and `history.immutable` name the commands that resolve them. Scenarios 6 and 17 of section 17 show it on the example and on a repository whose finished feature rests on the replaced decision.

**Independent Test**: The scenarios of the requirements it delivers.

---

### User Story 6 - Add a waiver to the profile (Priority: P6)

**Delivers**: REQ-EDT-017, REQ-EDT-018 (CAP-editing)

**Why this priority**: The last edit that is mechanical: `bondstone waive` adds an entry to the profile's waivers, in a block list, a flow list or a new key, keeping the profile's comments and bytes, refuses a waiver that would be invalid, and says how many violations it drops on the date of the run. It comes last because a waiver is a decision of the user, never a fix that a check offers.

**Independent Test**: The scenarios of the requirements it delivers.

---

## Out of Scope

- **Adding an item**, such as a requirement: items are headings in their document, added by hand; `new` refuses an item type and says so.
- **Files of other tools**, such as a Spec Kit spec: `new` and `status` refuse an adapter's type, and `supersede` keeps the links in them as history.
- **Asking for what is missing**: `new` refuses and names the field, link or owner it lacks; it never prompts.
- **Reformatting**: no editing command rewrites YAML or Markdown it does not change, sorts keys, or normalises the line endings of a file it edits.
- **A fix that `waive` offers**: no check offers a waiver as a fix, and the companion adds one only when the user agrees.
- **`context`, `graph` and `init`**, and scenario 4 of section 17 as a whole, which reads `context`: build `agents`. This build gives that agent the machine output of `new` and `status`.
- **Known violations**: build `adoption`.

## Done When

- Every requirement under `delivers` is active and tagged in code, or removed, and its capability says what was built; `CAP-editing` is active.
- Every command under `delivers-commands` is experimental or later, and its reference matches the code; `CMD-new`, `CMD-status`, `CMD-supersede` and `CMD-waive` are experimental.
- Every decision under `decided-by` is accepted.
- Acceptance tests hold scenarios 6, 10 (its scaffolded document), 13 and 17 of section 17 of `docs/design.md`.
- Each kind of edit is tested on a file with LF, one with CRLF and a byte-order mark, and one whose last line has no line ending (ADR-028); CI runs the tests on Linux, macOS and Windows, and on Linux with git 2.25.
- `TestEveryCheckIsExplained` holds the explanations of `supersession.status` and `history.immutable` that name the new commands, and *Every diagnostic has a hint* still holds, now in `TestScripts`.
- The companion's `by-hand.md` and its commands say that `new`, `status` and `supersede` exist and are run instead of the steps by hand, and that `waive` is run only when the user agrees to the waiver.
- `bondstone check --base` reports no error and no warning on this repository, checked against its target branch, and on its example. A violation is fixed in the documents, by an offered fix or by running `bondstone gen`, never by a severity, a waiver or a trailer that the user has not agreed to.
- `bondstone pack test` passes on every folder of `library/`, now that the fixes of `change-capability`, `change-cli` and `cli` are offered. A component of `library/` that must change for its fixtures to pass is pinned again only with the user's agreement.
- `scripts/verify.sh` passes.
