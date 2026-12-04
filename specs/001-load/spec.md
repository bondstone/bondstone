---
modifies: [CAP-configuration, CAP-output]
delivers: [REQ-CFG-001, REQ-CFG-002, REQ-CFG-003, REQ-CFG-004, REQ-CFG-005, REQ-CFG-006, REQ-CFG-007, REQ-CFG-008, REQ-CFG-009, REQ-CFG-010, REQ-CFG-011, REQ-CFG-012, REQ-CFG-013, REQ-CFG-014, REQ-CFG-015, REQ-CFG-016, REQ-CFG-017, REQ-CFG-018, REQ-CFG-019, REQ-CFG-020, REQ-CFG-021, REQ-CFG-022, REQ-CFG-023, REQ-CFG-024, REQ-CFG-025, REQ-CFG-026, REQ-CFG-027, REQ-CFG-028, REQ-OUT-001, REQ-OUT-002, REQ-OUT-003, REQ-OUT-004, REQ-OUT-005]
delivers-commands: [CMD-profile-check]
decided-by: [ADR-001, ADR-010, ADR-011, ADR-012, ADR-013, ADR-014, ADR-015, ADR-016, ADR-017, ADR-018, ADR-019, ADR-020, ADR-021, ADR-022, ADR-023, ADR-024, ADR-025, ADR-026, ADR-027, ADR-028, ADR-029, ADR-030]
---

# Feature Specification: Load

**Feature Branch**: `build/load`

**Created**: 2026-12-04

**Input**: User description: "Build "load": the requirements designed for it that are still planned, and the active ones this build changes. Scope in docs/design.md: Read the profile and the local packs and bridges into one model, and report everything wrong with it: sections 4.1, 4.2, 4.5 and 4.7, and the row Configuration of section 8; Output and Outcome of section 11. Read every pack and bridge in the full format of the format reference, rules, views and templates included, and report what does not fit it; what rules, views, code tags and history do comes in later builds. Not yet: documents, presets, adapters, severities of the profile, and the output for code hosts (SARIF)."

## Why

Every later check depends on the model of a repository's rules. A check against a wrong model would be wrong too. This first build of the engine reads the profile and the packs and bridges it names into that model. It reports every problem in them in one run, so the owner of the rules can fix them all at once. It also ends with an outcome that CI and agents can act on. From this build on, bondstone checks its own configuration with `profile check`, until `check` exists.

## User Stories *(mandatory)*

### User Story 1 - Check the profile and say how it ended (Priority: P1)

**Delivers**: REQ-CFG-001, REQ-CFG-004, REQ-CFG-005, REQ-CFG-006, REQ-CFG-007 (CAP-configuration); REQ-OUT-001, REQ-OUT-003, REQ-OUT-004, REQ-OUT-005 (CAP-output)

**Why this priority**: This is the smallest slice that runs from end to end. A profile without packs is found, read and reported on, one line per problem, with an exit status that tells the four outcomes apart. Every later story adds problems to the same report.

**Independent Test**: The scenarios of the requirements it delivers.

---

### User Story 2 - Give programs the result as data (Priority: P2)

**Delivers**: REQ-OUT-002 (CAP-output)

**Why this priority**: CI and agents read structured output, not text. It comes right after the text output so that every later story reports in both forms from the start.

**Independent Test**: The scenarios of the requirements it delivers.

---

### User Story 3 - Read configuration files alike on every machine (Priority: P3)

**Delivers**: REQ-CFG-002, REQ-CFG-003 (CAP-configuration)

**Why this priority**: The same files must give the same model and the same places on every platform, whatever their line endings and byte-order mark, and as git sees them. Every file that later stories read goes through this.

**Independent Test**: The scenarios of the requirements it delivers.

---

### User Story 4 - Load the packs and bridges the profile names (Priority: P4)

**Delivers**: REQ-CFG-008, REQ-CFG-009, REQ-CFG-010, REQ-CFG-011 (CAP-configuration)

**Why this priority**: The profile names components by `name@range`. They are found in the repository's own folders, they need valid manifests and names, and only they are read. The stories that read what components declare depend on this one.

**Independent Test**: The scenarios of the requirements it delivers.

---

### User Story 5 - Read the types of every pack and their templates (Priority: P5)

**Delivers**: REQ-CFG-012, REQ-CFG-013, REQ-CFG-014, REQ-CFG-015, REQ-CFG-016, REQ-CFG-017, REQ-CFG-018, REQ-CFG-026 (CAP-configuration)

**Why this priority**: Types are the core of a pack: ids, places, fields, items and traits, each with one template. Links, rules and views all name types.

**Independent Test**: The scenarios of the requirements it delivers.

---

### User Story 6 - Read links and bridges, and see how packs connect (Priority: P6)

**Delivers**: REQ-CFG-019, REQ-CFG-020, REQ-CFG-021, REQ-CFG-027 (CAP-configuration)

**Why this priority**: Links and bridges join packs into one model. They need types first, and rules and views use their names.

**Independent Test**: The scenarios of the requirements it delivers.

---

### User Story 7 - Read the parts of every rule and view (Priority: P7)

**Delivers**: REQ-CFG-022, REQ-CFG-023 (CAP-configuration)

**Why this priority**: Rules and views are read in the full format now, so a mistake in them is reported before later builds make them do something.

**Independent Test**: The scenarios of the requirements it delivers.

---

### User Story 8 - Read this repository's whole configuration (Priority: P8)

**Delivers**: REQ-CFG-024, REQ-CFG-025, REQ-CFG-028 (CAP-configuration)

**Why this priority**: Patterns must work the same in every implementation, and paths must stay inside the repository. The command then says what it loaded, which is the result this repository's own configuration must reach.

**Independent Test**: The scenarios of the requirements it delivers.

---

## Out of Scope

- **Documents, ids, fields, sections, links between documents and supersession** (section 5 and those rows of section 8). Build `check`.
- **Presets, the profile's `severities`, locks, waivers, and components from installed libraries with their pins** (sections 4.4, 4.6 and 4.8). Build `configuration`. That build also rejects names that YAML can read as a boolean, a null or a number, such as a status `no` (ADR-002), and the lowering of a locked rule. Components here come only from the repository's own folders.
- **Adapters** (section 4.3). Build `adapter`.
- **Code tags, regions and coverage** (section 6). Build `code`.
- **What rules ask, and the §4.7 errors where a rule's parts do not fit together**: a selector or requirement that names an unknown type, link, status, field, section or item type; a hint placeholder that the rule's requirements do not provide; a fix that adds a waiver or a known violation, or moves a pin. `explain` and `pack test` come with these. Build `rules` covers node and existence rules, and build `diff-rules` covers diff rules. This build reads only the keys and the shape of every rule (REQ-CFG-022).
- **A diff rule that opts in to the trailer kept for known violations.** Builds `exemptions` and `adoption`.
- **Writing views, and the §4.7 errors for views**, such as an unknown name in a column and two views that write the same file. Build `views`. This build reads only the keys and the shape of every view (REQ-CFG-023).
- **Checks against a base commit** (section 9). Build `history`.
- **The output for code hosts (SARIF), and known and exempted violations in the output.** Build `adoption`.
- **Every command but `profile check`**, and git sources (build `sources`).

## Done When

- Every requirement under `delivers` is active and tagged in code, or removed, and its capability says what was built.
- Every command under `delivers-commands` is experimental or later, and its reference matches the code.
- CAP-configuration and CAP-output are active, and every decision under `decided-by` is accepted.
- The tests run in CI on Linux, macOS and Windows, and on Linux with git 2.25, and they pass.
- `scripts/verify.sh` runs the tests and `bondstone profile check` on this repository, and fails when either fails.
