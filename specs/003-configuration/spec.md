---
modifies: [CAP-components, CAP-configuration, CAP-documents, CAP-output]
delivers: [REQ-CFG-006, REQ-CFG-008, REQ-CFG-009, REQ-CFG-010, REQ-CFG-011, REQ-CFG-021, REQ-CFG-022, REQ-CFG-025, REQ-CFG-027, REQ-CFG-028, REQ-CFG-029, REQ-CFG-031, REQ-CFG-032, REQ-CFG-033, REQ-CFG-034, REQ-CFG-035, REQ-CFG-036, REQ-CFG-037, REQ-CFG-038, REQ-CMP-001, REQ-CMP-002, REQ-CMP-003, REQ-CMP-004, REQ-CMP-005, REQ-CMP-006, REQ-CMP-007, REQ-CMP-008, REQ-CMP-009, REQ-CMP-010, REQ-CMP-011, REQ-CMP-012, REQ-CMP-013, REQ-DOC-001, REQ-OUT-004, REQ-OUT-005, REQ-OUT-006]
delivers-commands: [CMD-check, CMD-packs, CMD-profile-check, CMD-update]
decided-by: [ADR-002, ADR-003, ADR-010, ADR-011, ADR-012, ADR-019, ADR-020, ADR-025, ADR-029, ADR-033, ADR-034]
---

# Feature Specification: Configuration

**Feature Branch**: `build/configuration`

**Created**: 2026-12-08

**Input**: User description: "Build "configuration": the requirements designed for it that are still planned, and the active ones this build changes. Scope in docs/design.md: Presets, severities, locks, waivers, and where components come from, with pins of installed libraries and the update that writes them and restores what is pinned: sections 4.4, 4.6, 4.7 and 4.8 without git sources; the row Waivers of section 8; the date a run can be given, which decides whether a waiver has expired (principle 5 of section 2). Tests install the library from its sources in this repository, as the plan of load settled, so that the example and the test repositories of later builds take its components as an installed library, pinned as section 4.8 says, and pin them again when one changes."

## Why

So far a repository must copy every pack and bridge it uses into its own folders, and every check runs at its default severity. This build lets a repository take a shared standard from the library installed beside the engine, as a preset. It can then tighten or loosen each check in layers, lock what a standard must keep, and waive a known problem for a while, with a reason and an expiry date. Each component from the library is pinned by version and fingerprint and verified offline before every run, so the same commit is judged the same way on every machine. From this build on, this repository and its example take their packs, bridges and presets from the installed library instead of copies, and their tests install that library from `library/` as users do.

## User Stories *(mandatory)*

### User Story 1 - Extend presets of the repository (Priority: P1)

**Delivers**: REQ-CFG-006, REQ-CFG-008, REQ-CFG-009, REQ-CFG-010, REQ-CFG-028, REQ-CFG-031, REQ-CFG-032 (CAP-configuration)

**Why this priority**: This is the smallest slice that runs from end to end. A profile extends presets from the repository's own folders. They are read, applied in order and counted, and what they name is loaded. Severities, locks and the library's presets all build on it.

**Independent Test**: The scenarios of the requirements it delivers. The scenarios that need the installed library or its pins pass once stories 3 to 5 are done.

---

### User Story 2 - Check what presets declare (Priority: P2)

**Delivers**: REQ-CFG-021, REQ-CFG-022, REQ-CFG-027, REQ-CFG-029 (CAP-configuration)

**Why this priority**: A preset's rules are checked like the profile's, under their own names. A rule's fix can never waive, move a pin or record known violations. The packs that presets bring in count when packs are grouped. A standard that is wrong is then caught where it is declared.

**Independent Test**: The scenarios of the requirements it delivers. The scenario about this repository passes once the repository takes the library (Done When).

---

### User Story 3 - Take components from the installed library (Priority: P3)

**Delivers**: REQ-CMP-001, REQ-CMP-002, REQ-CMP-003 (CAP-components)

**Why this priority**: Without the library, every repository must copy the components it uses. The engine finds the library in one fixed place and takes each component from the first place whose copy fits. It reads the library the same way wherever the library lies. A repository can still replace any component with its own copy. Pins depend on this story.

**Independent Test**: The scenarios of the requirements it delivers. A scenario whose library component needs a pin passes once stories 4 and 5 are done.

---

### User Story 4 - Pin components from outside and verify them offline (Priority: P4)

**Delivers**: REQ-CMP-004, REQ-CMP-005, REQ-CMP-006, REQ-CMP-007 (CAP-components); REQ-OUT-004 (CAP-output)

**Why this priority**: A library that changes under a repository would change its result without a commit. A fingerprint that line endings do not change, a pin for every component from outside, and an offline check before every run keep the gate deterministic. A component installed differently from its pin is an environment error.

**Independent Test**: The scenarios of the requirements it delivers, with pins written by hand in the test repository until story 5 writes them.

---

### User Story 5 - Write the pins, and verify them for CI (Priority: P5)

**Delivers**: REQ-CMP-008, REQ-CMP-009, REQ-CMP-010, REQ-CMP-011, REQ-CMP-012 (CAP-components)

**Why this priority**: Only `bondstone update` moves a pin. It does so as a change the user reviews and commits, either for every component or for named ones, and never over a configuration that is wrong. `--restore` verifies the pins in CI. With this story, this repository and its example can take the library.

**Independent Test**: The scenarios of the requirements it delivers.

---

### User Story 6 - Set how strict each check is (Priority: P6)

**Delivers**: REQ-CFG-033 (CAP-configuration); REQ-OUT-006 (CAP-output)

**Why this priority**: Each team decides how strict each rule and built-in check is. The default severity is changed by each preset and then by the profile. A warning can fail a gate when asked, so CI can be stricter than a run on a laptop.

**Independent Test**: The scenarios of the requirements it delivers.

---

### User Story 7 - Lock rules (Priority: P7)

**Delivers**: REQ-CFG-034 (CAP-configuration)

**Why this priority**: A shared standard must hold where a repository cannot quietly loosen it. A lock needs severities in layers first, and waivers refuse locked rules.

**Independent Test**: The scenarios of the requirements it delivers.

---

### User Story 8 - Waive violations until a date (Priority: P8)

**Delivers**: REQ-CFG-025, REQ-CFG-035, REQ-CFG-036, REQ-CFG-038 (CAP-configuration); REQ-DOC-001 (CAP-documents)

**Why this priority**: A known problem that cannot be fixed now must not block every other check. A waiver drops the violations of one rule on one node, in one file or everywhere, with a reason, up to its expiry date. The date of a run decides expiry, and a run can be given that date, so a test gives the same result on any day.

**Independent Test**: The scenarios of the requirements it delivers. The scenario of REQ-DOC-001 about this repository passes once the repository takes the library (Done When).

---

### User Story 9 - Report waivers that expired or hide nothing (Priority: P9)

**Delivers**: REQ-CFG-037 (CAP-configuration)

**Why this priority**: An expired waiver must end. A waiver that hides nothing would hide the next problem of its rule. Both are reported so that they are removed. This needs waivers and the date of a run.

**Independent Test**: The scenarios of the requirements it delivers.

---

### User Story 10 - List the components (Priority: P10)

**Delivers**: REQ-CMP-013 (CAP-components)

**Why this priority**: Before a user extends a preset or names a pack, they need to see what is available, which copy is in use, and whether its pin holds. `bondstone packs` shows this and changes nothing, even when the configuration has errors.

**Independent Test**: The scenarios of the requirements it delivers.

---

### User Story 11 - Accept only names that every YAML reads as text (Priority: P11)

**Delivers**: REQ-CFG-011 (CAP-configuration)

**Why this priority**: Components now travel between repositories and tools. A status or name that one YAML parser reads as a boolean or a null would mean something else to that tool. This check stands alone, so it comes after the slices that open new ground.

**Independent Test**: The scenarios of the requirements it delivers.

---

### User Story 12 - Explain every new check (Priority: P12)

**Delivers**: REQ-OUT-005 (CAP-output)

**Why this priority**: The tool itself must explain every check that the earlier stories add, such as those on waivers. Every diagnostic in their scenarios, those of CAP-components included, must also have a hint. It comes last because it covers the checks and scenarios of all the other stories.

**Independent Test**: The scenarios of the requirements it delivers.

---

## Out of Scope

- **Git sources**: taking components from a git repository at a tag, branch or commit, pinning its commit, fetching it on update or restore, and the network and credentials that this needs. Section 4.8 designs them; no requirement covers them yet (ADR-033).
- **Adapters**, in the profile and in presets, and the Spec Kit adapter of the library. Build `adapter`. `bondstone packs` lists no adapter until then, and the active profile of this repository keeps no `adapters`.
- **Running the rules of packs, bridges, presets and the profile.** Build `rules`, then build `diff-rules`. Their severities, locks and waivers are read and checked now. Until those builds, a waiver of such a rule that is not a diff rule is reported as unused.
- **Saying which layer set a severity**, and explaining rules, presets and types (`bondstone explain`). A later build.
- **Exemptions and known violations**, which come after waivers in the order of a result. Builds `exemptions` and `adoption`.
- **What traits do with code or a base**, and `check --base`. Builds `code` and `history`.
- **Waivers in `bondstone report`**, by state and by days to expiry. The build that brings `report`.
- **Packaging and release of the engine and the library**: the archives, Homebrew and the install scripts. Tests and `scripts/verify.sh` install the library from `library/` beside the binary they build, as users would.

## Done When

- Every requirement under `delivers` is active and tagged in code, or removed, and its capability says what was built.
- Every command under `delivers-commands` is experimental or later, and its reference matches the code.
- CAP-components is active, and every decision under `decided-by` is accepted.
- This repository and its example take their library components as an installed library. Their profiles name them through `extends` or by name. `bondstone update` has pinned them in `.bondstone/pins.yaml`. The copies of library components in this repository's `.bondstone/packs` and `.bondstone/bridges` are deleted.
- This repository's active profile takes `extends` and `severities` from the full profile, and the full profile then keeps only what build `adapter` moves.
- Scenario scripts, the Go tests about this repository, `scripts/verify.sh` and CI install the library from `library/` beside the binary they run. A change to a library component fails the tests until this repository and its example are pinned again.
- `bondstone check` reports no error and no warning on this repository.
- The tests run in CI on Linux, macOS and Windows, and on Linux with git 2.25, and they pass.
