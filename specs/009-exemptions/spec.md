---
modifies: [CAP-exemptions, CAP-configuration, CAP-output, CAP-fixtures]
delivers: [REQ-EXM-001, REQ-EXM-002, REQ-EXM-003, REQ-EXM-004, REQ-EXM-005, REQ-EXM-006, REQ-EXM-007, REQ-CFG-022, REQ-CFG-035, REQ-OUT-001, REQ-OUT-002, REQ-OUT-005, REQ-FXT-005, REQ-FXT-007, REQ-FXT-008]
delivers-commands: [CMD-check, CMD-pack-test, CMD-rules]
decided-by: [ADR-017, ADR-049, ADR-050, ADR-051, ADR-052, ADR-053]
---

# Feature Specification: Exemptions

**Feature Branch**: `build/exemptions`

**Created**: 2026-12-10

**Input**: User description: "Build "exemptions": the requirements designed for it that are still planned, and the active ones this build changes. Scope in docs/design.md: Exemptions: Exemptions of section 9, the configuration errors of section 4.7 for rules that opt in to a trailer, the row Exemptions of section 8; exempted violations in every output of section 11."

## Why

`bondstone check --base` now runs diff rules, and `starter/living-specs-updated` fires on every edit of tagged code, also on a rename, a move or a reformat that changes no behaviour; a bug fix whose spec was right has no way to pass but an empty edit of that spec. The library's rules already name `exempt: Spec-Impact`, and its fixtures `exempted` are skipped, but no trailer exempts anything. This build reads the trailers of the commits of a change from git objects alone, so local and CI runs agree (ADR-049), exempts only what the commits that carry them changed or the nodes they name (ADR-017), keeps every exempted violation visible as info, and makes a bug fix pass `starter-cli` with one trailer when its spec was right (ADR-050).

## User Stories *(mandatory)*

### User Story 1 - Exempt a change that only commits with a trailer made (Priority: P1)

**Delivers**: REQ-EXM-001, REQ-EXM-004, REQ-EXM-005 (CAP-exemptions); REQ-OUT-001, REQ-OUT-002 (CAP-output)

**Why this priority**: The smallest exemption that is useful: a rename committed with `Spec-Impact: none (…)` passes, and the output shows what was exempted, by which commit and why. It needs everything the other stories build on: the commits of the change and their messages read without git's settings or replace refs, each commit compared with its parent and traced on its own so that a trailer never covers what another commit changed, the order of severity, waiver and exemption, and the new place of an exempted violation in text and JSON.

**Independent Test**: The scenarios of the requirements it delivers.

---

### User Story 2 - Exempt the nodes that a trailer names (Priority: P2)

**Delivers**: REQ-EXM-003 (CAP-exemptions)

**Why this priority**: A trailer with ids in brackets exempts those nodes for the whole change, whichever commit changed them, so a branch with many commits needs only one trailer, and a document named covers its items. It reuses the reading of story 1, and adds only the match of a violation's node with the ids.

**Independent Test**: The scenarios of the requirements it delivers.

---

### User Story 3 - Make a wrong trailer loud (Priority: P3)

**Delivers**: REQ-EXM-002 (CAP-exemptions); REQ-CFG-035 (CAP-configuration); REQ-OUT-005 (CAP-output)

**Why this priority**: A typo in a trailer must neither exempt a change nor fail to exempt it silently. `exemption.malformed` is a new built-in check, explained by the tool and listed by `bondstone rules`, and no waiver may cover it.

**Independent Test**: The scenarios of the requirements it delivers.

---

### User Story 4 - Keep the key of known violations apart (Priority: P4)

**Delivers**: REQ-CFG-022 (CAP-configuration)

**Why this priority**: A diff rule that opted in to `Known-Violations-Reset` would let a trailer for a refactoring reset the known violations of a repository. `bondstone profile check` rejects that key before any change is read.

**Independent Test**: The scenarios of the requirements it delivers.

---

### User Story 5 - Give the trailer of the next commit, or ignore exemptions (Priority: P5)

**Delivers**: REQ-EXM-006 (CAP-exemptions)

**Why this priority**: A commit hook runs before its commit exists, so it gives the trailer of the message being written; an audit runs without any exemption to see what fails. Both are options of `check --base`, and their misuse is a command line that cannot be parsed.

**Independent Test**: The scenarios of the requirements it delivers.

---

### User Story 6 - Run the library's exempted fixtures (Priority: P6)

**Delivers**: REQ-FXT-005, REQ-FXT-007, REQ-FXT-008 (CAP-fixtures)

**Why this priority**: The fixtures `exempted` of the bridge `bug-capability` and of the presets `starter` and `starter-cli` are the last ones skipped. Their messages now exempt what they cover, they expect the exempted violation as info, and every fixture of the library runs.

**Independent Test**: The scenarios of the requirements it delivers.

---

### User Story 7 - Pass a bug fix with starter-cli (Priority: P7)

**Delivers**: REQ-EXM-007 (CAP-exemptions)

**Why this priority**: The test that the rules of `starter-cli`, with this repository's two raised to errors, and exemptions together leave a bug fix no dead end: a record, a cause and a sharper spec pass, and when the spec was right, one trailer, given with the user's agreement, exempts every rule that asks for a changed spec.

**Independent Test**: The scenarios of the requirements it delivers.

---

## Out of Scope

- **Known violations and their reset**: build `adoption`. This build only keeps their trailer key from any diff rule.
- **Exempting anything but a diff rule**: node and existence rules, built-in checks and checks of history have waivers only; a trailer exempts only a rule that names its key under `exempt`.
- **Writing or rewording commit messages**: bondstone reads trailers and never adds one; only the user agrees to a trailer, and a malformed one is corrected with git.
- **Exemptions without a base**: trailers are read only in a check against a base.
- **Several commits, merges and `--trailer` in fixtures**: a fixture holds one commit; these are covered by the engine's own tests.
- **`context` and the agent's scenarios**, which would tell an agent before an edit that a trailer may apply: build `agents`. The commands `new` and `status`, which would record a bug: build `editing`.

## Done When

- Every requirement under `delivers` is active and tagged in code, or removed, and its capability says what was built; `CAP-exemptions` is active.
- Every command under `delivers-commands` is experimental or later, and its reference matches the code.
- Every decision under `decided-by` is accepted.
- Acceptance tests hold scenario 14 of section 17 of `docs/design.md` on the repository that section 17 gives it: with the two rules of `starter-cli` raised to errors, a fix without a record, a cause or a changed spec fails, a fix with all three passes, one trailer exempts every rule that asks for a changed spec when the spec was right, and a trailer on one commit that names no node does not exempt what another commit changed.
- Reading trailers uses only git commands and options that git 2.25 has, each with `--no-replace-objects`.
- `TestCheckWithinSeconds` still holds the times of REQ-HIS-013, now with trailers read from the commits of a change against a base with 100 changed files.
- The companion's `by-hand.md` and its commands, and the comment of this repository's profile, no longer say that trailers come later.
- `bondstone check --base` reports no error and no warning on this repository, checked against its target branch, and on its example. A violation is fixed in the documents, never by a severity, a waiver or a trailer that the user has not agreed to.
- `bondstone pack test` passes on every folder of `library/`. A component of `library/` that must change for its fixtures to pass is pinned again only with the user's agreement.
- `scripts/verify.sh` passes, and the tests run in CI on Linux, macOS and Windows, and on Linux with git 2.25, and pass.
