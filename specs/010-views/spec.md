---
modifies: [CAP-views, CAP-configuration, CAP-documents, CAP-fixtures, CAP-output, CAP-adapters, CAP-rules]
delivers: [REQ-VEW-001, REQ-VEW-002, REQ-VEW-003, REQ-VEW-004, REQ-VEW-005, REQ-VEW-006, REQ-VEW-007, REQ-VEW-008, REQ-VEW-009, REQ-VEW-010, REQ-VEW-011, REQ-VEW-012, REQ-VEW-013, REQ-VEW-014, REQ-CFG-030, REQ-CFG-041, REQ-DOC-001, REQ-DOC-002, REQ-FXT-003, REQ-OUT-005]
delivers-commands: [CMD-gen, CMD-check, CMD-pack-test, CMD-profile-check, CMD-rules]
decided-by: [ADR-006, ADR-030, ADR-031, ADR-037, ADR-054, ADR-055, ADR-056]
---

# Feature Specification: Views

**Feature Branch**: `build/views`

**Created**: 2026-12-11

**Input**: User description: "Build "views": the requirements designed for it that are still planned, and the active ones this build changes. Scope in docs/design.md: Tables, trees and matrices: section 10, and the configuration errors of section 4.7 for views; the row Views of section 8; the offered fix for a stale view; views written with LF line endings on every platform (principle 5 of section 2)."

## Why

The packs, bridges and adapters of the library already declare twelve views, and `profile check` reads them, but nothing writes them: a reader still needs the tool, or has to open every document, to see which decisions a capability rests on, which requirements exist, or what a release includes. This build adds `bondstone gen`, which writes tables, trees and matrices of the nodes as committed Markdown, the same bytes on every machine whatever its line endings (ADR-054, ADR-055); has `check` report a view that is missing, stale, left over or blocked, and offer `gen` as the fix (ADR-037); and makes the changelog of `starter-cli` a view, so that a release passes with it.

## User Stories *(mandatory)*

### User Story 1 - Write a table of the documents (Priority: P1)

**Delivers**: REQ-VEW-001, REQ-VEW-002, REQ-VEW-003, REQ-VEW-006, REQ-VEW-007, REQ-VEW-011 (CAP-views); REQ-DOC-002 (CAP-documents)

**Why this priority**: The smallest slice a reader can use: `bondstone gen` writes the decision log and the other tables of the library, each id a link to its document or item, in natural order, with LF line endings, and running it twice changes nothing. Everything else builds on it: the first line that tells a generated file, the one text of a view, and the reading of documents that skips generated files.

**Independent Test**: The scenarios of the requirements it delivers.

---

### User Story 2 - Write trees and matrices (Priority: P2)

**Delivers**: REQ-VEW-004, REQ-VEW-005 (CAP-views)

**Why this priority**: The two layouts that follow links rather than list fields: the changelog, a tree of releases and what they include, and the matrix of the commands and the capabilities they implement (ADR-006). They reuse the text, the links and the order of story 1, and add only how links are followed, level by level or along a path.

**Independent Test**: The scenarios of the requirements it delivers.

---

### User Story 3 - Tell a missing, stale or left-over view in a check (Priority: P3)

**Delivers**: REQ-VEW-008, REQ-VEW-009 (CAP-views); REQ-DOC-001 (CAP-documents); REQ-OUT-005 (CAP-output)

**Why this priority**: A view that is committed is only worth reading when a check fails while it lags behind the documents. `check` makes every view as `gen` would and compares the whole text, never the line endings, a byte-order mark or the last LF (ADR-054), reports `view.missing`, `view.stale` and `view.orphan`, and offers `bondstone gen` as their fix; the new checks are explained by `explain` and listed by `rules`.

**Independent Test**: The scenarios of the requirements it delivers.

---

### User Story 4 - Never write over a file written by hand (Priority: P4)

**Delivers**: REQ-VEW-010 (CAP-views)

**Why this priority**: A view may be written anywhere in the repository, so a README written by hand, a symbolic link, a folder or another repository's folder may stand at its place. `check` and `gen` report `view.blocked` there and leave the path as it is, with no fix to offer.

**Independent Test**: The scenarios of the requirements it delivers.

---

### User Story 5 - Give programs the result of gen (Priority: P5)

**Delivers**: REQ-VEW-012 (CAP-views)

**Why this priority**: An agent or a hook reads `gen --format json` to know which files changed and which view was not written, as it reads `check`.

**Independent Test**: The scenarios of the requirements it delivers.

---

### User Story 6 - Reject views that could never show anything (Priority: P6)

**Delivers**: REQ-CFG-030, REQ-CFG-041 (CAP-configuration)

**Why this priority**: A column that no selected type has, a tree whose links do not join, a matrix whose path cannot reach its columns, a view written into `.bondstone/` or a folder `.git`, or a view whose file lies below another view's file would make a view that is always empty, a file in the configuration, a file that git never tracks, or two views that can never both be written. `profile check` reports each where the view is declared, and the views of the library pass.

**Independent Test**: The scenarios of the requirements it delivers.

---

### User Story 7 - Generate the views of a fixture before it is checked (Priority: P7)

**Delivers**: REQ-FXT-003 (CAP-fixtures)

**Why this priority**: Once `check` reports missing views, every fixture of the library with a view would fail. `pack test` writes the views of each state before committing it, so a base already holds them, and a fixture with `gen: false` can show the checks of views.

**Independent Test**: The scenarios of the requirements it delivers.

---

### User Story 8 - Keep this repository, its example and a release current (Priority: P8)

**Delivers**: REQ-VEW-013, REQ-VEW-014 (CAP-views)

**Why this priority**: The proof that the whole works on real configurations: this repository and its example hold their views as `gen` writes them and pass; the broken and changed example report its stale opportunity tree; a repository on `starter-cli` with the Spec Kit adapter passes a release, and its changelog lists each version with its features and bugs.

**Independent Test**: The scenarios of the requirements it delivers.

---

## Out of Scope

- **Merging the text of a view**: two branches that changed a view conflict, and the conflict is resolved by running `gen`; bondstone adds no merge driver.
- **Other layouts and other Markdown**: only tables, trees and matrices, in GitHub's Markdown and its anchors (ADR-055); a host that names headings otherwise still opens the document.
- **Views of a base**: with `--base`, `check` still makes and compares the views of the working tree only; it does not tell whether a view was current at the base.
- **`context`, `new`, `status` and the agent's scenarios**, including scenario 4 of section 17 and the scaffolded document of scenario 10: builds `agents` and `editing`.
- **Known violations**: build `adoption`.

## Done When

- Every requirement under `delivers` is active and tagged in code, or removed, and its capability says what was built; `CAP-views` is active.
- Every command under `delivers-commands` is experimental or later, and its reference matches the code; `CMD-gen` is experimental.
- Every decision under `decided-by` is accepted.
- Acceptance tests hold scenarios 1, 2, 3, 10 (its views) and 16 of section 17 of `docs/design.md`.
- `gen` writes the same bytes on Linux, macOS and Windows, whatever git's settings for line endings; CI runs its tests on all three, and on Linux with git 2.25.
- `TestCheckWithinSeconds` still holds the times of REQ-HIS-013, now with the views made and compared on its 1,000 documents.
- `TestEveryCheckIsExplained` and `TestEveryDiagnosticHasAHint` cover the four checks of views.
- The companion's `by-hand.md` and its commands no longer say that views come later, and say to run `bondstone gen` instead of writing a view by hand.
- This repository and its example hold their views, written by `bondstone gen` and committed, and `bondstone gen` changes nothing in either.
- `bondstone check --base` reports no error and no warning on this repository, checked against its target branch, and on its example. A violation is fixed in the documents or by running `bondstone gen`, never by a severity, a waiver or a trailer that the user has not agreed to.
- `bondstone pack test` passes on every folder of `library/`. A component of `library/` that must change for its fixtures or views to pass is pinned again only with the user's agreement.
- `scripts/verify.sh` passes.
