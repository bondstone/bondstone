---
modifies: [CAP-setup, CAP-adapters, CAP-configuration, CAP-fixtures, CAP-rules, CAP-agents, CAP-output, CAP-components]
delivers: [REQ-SET-001, REQ-SET-002, REQ-SET-003, REQ-SET-004, REQ-SET-005, REQ-SET-006, REQ-SET-007, REQ-SET-008, REQ-SET-009, REQ-SET-010, REQ-SET-011, REQ-SET-012, REQ-SET-013, REQ-SET-014, REQ-SET-015, REQ-SET-016, REQ-ADP-010, REQ-CFG-042, REQ-FXT-010, REQ-CFG-022, REQ-RUL-018, REQ-RUL-020, REQ-AGT-011, REQ-CMP-013]
delivers-commands: [CMD-init, CMD-check, CMD-profile-check, CMD-explain, CMD-packs]
decided-by: [ADR-025, ADR-026, ADR-029, ADR-033, ADR-034, ADR-037, ADR-061, ADR-074, ADR-075, ADR-076, ADR-077]
---

# Feature Specification: Library

**Feature Branch**: `build/library`

**Created**: 2026-12-17

**Input**: User description: "Build "library": the requirements designed for it that are still planned, and the active ones this build changes. Scope in docs/design.md: The engine and the library as two packages, and how they are published, which I start; the setup of a new repository, README and integration: section 15, init of section 11, section 14, and the part of the general skill of section 12 that helps to set up a repository, now that init and baseline exist. Fixtures of all components pass, and the format reference docs/format.md matches what the engine reads and writes."

## Why

Today nobody can use bondstone without building it from source and copying the library beside it by hand. Setting a repository up then means writing a profile by hand and running `update` and `gen` until the check passes. This build makes the engine and the library two packages, built byte for byte from one commit and published only when the user pushes a tag (ADR-074). Each package installs with one command or with Homebrew. `bondstone init` sets a repository up in one run and leaves what already exists to `baseline` (ADR-075). A README and the general skill say how to do all of this. Last, the build shows that the library is complete and documented: it works with Spec Kit or without it, every rule has a fixture, and the format reference agrees with the engine.

## User Stories *(mandatory)*

### User Story 1 - Set a repository up with init (Priority: P1)

**Delivers**: REQ-SET-008, REQ-SET-009, REQ-SET-010, REQ-SET-011, REQ-SET-012 (CAP-setup)

**Why this priority**: This is what a new user runs first. With an installed engine and library, one command writes the whole starting profile and pins it. It also writes the views and counts what the check finds. It never writes over a profile and writes nothing when the profile would be wrong. The other stories build on it: the README, the skill and the installation test all end with `init`.

**Independent Test**: The scenarios of the requirements it delivers.

---

### User Story 2 - Try init first, and give programs what it did (Priority: P2)

**Delivers**: REQ-SET-013, REQ-SET-014 (CAP-setup)

**Why this priority**: An agent sets a repository up from the skill. It needs to show the user what `init` would write before anything is written, and to read the result as data, without prompts.

**Independent Test**: The scenarios of the requirements it delivers.

---

### User Story 3 - Offer the fix of init like any other (Priority: P3)

**Delivers**: REQ-CFG-022, REQ-RUL-018, REQ-RUL-020 (CAP-configuration, CAP-rules)

**Why this priority**: Once `init` exists, the engine has every command that a fix can name. A rule's fix is then always offered. The scenarios about a fix for a command that does not exist yet go away, and so does `explain`'s `fix-offered`.

**Independent Test**: The scenarios of the requirements it delivers.

---

### User Story 4 - Build the two packages from one commit (Priority: P4)

**Delivers**: REQ-SET-001, REQ-SET-002, REQ-SET-003, REQ-SET-004 (CAP-setup)

**Why this priority**: Everything that installs bondstone starts here. The engine's archives come for six platforms and carry the skill. The library's archives carry every component and the Spec Kit companion. Both are packed from the git objects of a commit, so line endings in the checkout change nothing, and two builds give the same bytes. A checksum file lists every archive.

**Independent Test**: The scenarios of the requirements it delivers.

---

### User Story 5 - Install with one command, or with Homebrew (Priority: P5)

**Delivers**: REQ-SET-005, REQ-SET-006, REQ-SET-016 (CAP-setup)

**Why this priority**: The install scripts for sh and PowerShell put each package into one prefix, where the engine finds the library (ADR-029). They verify each archive before they change anything, and a newer library leaves no older component behind. The Homebrew formulae do the same on macOS and Linux. The installation test proves the whole path on Linux, macOS and Windows, from the built packages to a passing check in a new repository: install the engine, the library, the skill and the companion, then run `init`.

**Independent Test**: The scenarios of the requirements it delivers.

---

### User Story 6 - Publish a package when the user pushes its tag (Priority: P6)

**Delivers**: REQ-SET-007 (CAP-setup)

**Why this priority**: Publishing is the one step that cannot be taken back, so it comes after the packages install correctly. The workflow runs only on a tag that the user pushes. It refuses a tag whose version is not the engine's own, and it installs before it creates the release. It writes the tap's formula only for a version without a pre-release part.

**Independent Test**: The scenarios of the requirements it delivers. Tests cover every rule of the workflow without credentials. Then the user pushes the real tags to a scratch copy of this repository under their own account, with its own scratch tap: `v1.0.0`, `library-v1.0.0`, a pre-release, and a tag whose version is wrong. Those runs show the scenarios of REQ-SET-007 and the `brew install` of REQ-SET-006 end to end, and nothing is published under `bondstone/`. The workflow reads which repository to release into and which tap to write from settings, by default this repository and `bondstone/homebrew-tap`. The user deletes the scratch repositories afterwards.

---

### User Story 7 - Say how to install, set up and integrate (Priority: P7)

**Delivers**: REQ-SET-015 (CAP-setup); REQ-AGT-011 (CAP-agents); REQ-CMP-013 (CAP-components)

**Why this priority**: People and agents need to find all of this. The README says how to install bondstone and set a repository up, and how to adopt it in a repository that already has documents. It shows the hooks and the CI of section 14, and tests prove that each command and example works. The general skill, in a repository without a profile, sets bondstone up only when the user asks. It then goes through `packs`, `init --dry-run`, `init`, `baseline` and `baseline --adopted`, in that order.

**Independent Test**: The scenarios of the requirements it delivers.

---

### User Story 8 - Show that the library works with any tool, or none (Priority: P8)

**Delivers**: REQ-ADP-010 (CAP-adapters); REQ-FXT-010 (CAP-fixtures)

**Why this priority**: This is the promise of section 15. A repository on `starter-cli` passes its check with bugs as its change records and no adapter, and also with Spec Kit through `speckit`. Only that adapter names Spec Kit. Every pack and bridge has a passing fixture and a breaking fixture for each of its rules. Every preset and adapter has a passing fixture.

**Independent Test**: The scenarios of the requirements it delivers.

---

### User Story 9 - Make the format reference match the engine (Priority: P9)

**Delivers**: REQ-CFG-042 (CAP-configuration)

**Why this priority**: The README points people who write their own packs, bridges, adapters and presets to `docs/format.md`. A test now keeps its tables, keys, traits and placeholders the same as what the engine reads and writes.

**Independent Test**: The scenarios of the requirements it delivers.

---

## Out of Scope

- **Publishing under `bondstone/`**: the user pushes the real tags at the release step. No workflow writes a tag. This build publishes nothing to `bondstone/bondstone` or `bondstone/homebrew-tap`, not even a pre-release, and needs neither the tap nor its token yet (ADR-074).
- **Other channels**: Homebrew core, a tap inside this repository, formulae attached to the release (ADR-074), other package managers such as Scoop, winget or apt, and signing the archives beyond `SHA256SUMS`.
- **Installing hooks**: bondstone installs none. The README only shows a pre-commit hook, a pre-push hook, an agent stop hook and CI, as section 14 says.
- **More from init**: questions at the terminal, rules, severities, waivers or git sources in the profile it writes, and recording known violations (ADR-075). Changing an existing profile is also out: `init` refuses (REQ-SET-009).
- **Adapters for other tools that plan changes**, such as OpenSpec or BMAD: section 14 only names what such a tool must fit.
- **Changes to the Spec Kit companion's commands** beyond saying that `init` exists. The package carries the companion as `companion/spec-kit/` holds it.

## Done When

- Every requirement under `delivers` is active and tagged in code, or removed, and its capability says what was built. `CAP-setup` is active.
- Every command under `delivers-commands` is experimental or later, and its reference matches the code, its examples included. `CMD-init` is experimental.
- Every decision under `decided-by` is accepted. ADR-074 and ADR-075 are accepted only when the user agrees.
- `init` is tested with CRLF line endings and a byte-order mark in documents and in a preset of the repository, and with a profile that already exists. CI runs the tests on Linux, macOS and Windows, and on Linux with git 2.25.
- The scripts of CAP-setup are in `hintedScripts`, so that *Every diagnostic has a hint* holds for them. `init` counts as an editing command, which the harness never runs a second time.
- The workflow has published `v1.0.0`, `library-v1.0.0` and a pre-release in the user's scratch repository and scratch tap, as User Story 6 says. It has refused a tag of the wrong version there, and `brew install` has installed both formulae from that tap.
- The packages are built and installed from one commit in a clean environment on Linux, macOS and Windows, and `bondstone pack test` passes there on every folder of the installed library.
- The skill and its copy in `.claude/skills/bondstone/` say that `init` exists, and so do the companion's `by-hand.md`, its commands and `AGENTS.md`. The skill's test counts no command as one that comes later.
- `bondstone check --base` reports no error and no warning on this repository, checked against its target branch, and on its example. A violation is fixed in the documents, by an offered fix or by running `bondstone gen`. It is never fixed by a severity, a waiver, a known violation or a trailer that the user has not agreed to.
- `bondstone pack test` passes on every folder of `library/`. A component of `library/` that must change is pinned again only when the user agrees.
- `scripts/verify.sh` passes.
