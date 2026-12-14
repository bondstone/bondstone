---
modifies: [CAP-components, CAP-configuration, CAP-fixtures, CAP-adoption]
delivers: [REQ-CMP-014, REQ-CMP-015, REQ-CMP-016, REQ-CMP-017, REQ-CMP-002, REQ-CMP-005, REQ-CMP-006, REQ-CMP-007, REQ-CMP-008, REQ-CMP-009, REQ-CMP-010, REQ-CMP-011, REQ-CMP-012, REQ-CMP-013, REQ-CFG-006, REQ-CFG-009, REQ-CFG-031, REQ-FXT-002, REQ-ADO-013]
delivers-commands: [CMD-update, CMD-packs, CMD-profile-check, CMD-check, CMD-gen, CMD-context, CMD-new, CMD-status, CMD-supersede, CMD-waive, CMD-baseline, CMD-report, CMD-rules, CMD-explain, CMD-pack-test]
decided-by: [ADR-010, ADR-012, ADR-033, ADR-068, ADR-069, ADR-070, ADR-071]
---

# Feature Specification: Sources

**Feature Branch**: `build/sources`

**Created**: 2026-12-14

**Input**: User description: "Build "sources": the requirements designed for it that are still planned, and the active ones this build changes. Scope in docs/design.md: Git sources, which update now fetches and pins too: section 4.8."

## Why

Today a repository takes components only from its own folders and from the library installed beside the engine, so a team that wants to share its own packs or a preset across repositories must copy them into each one, or package a library of its own. This build lets the profile and a preset name git repositories as sources, at a tag, a branch or a commit: `bondstone update` is the only command that reaches the network, fetching them into the clone's git folder and pinning each source by its commit and each of its components by version and fingerprint (ADR-068, ADR-069); every other command reads them offline from the pinned objects and verifies them, so that a commit is judged the same way on every machine. Sources are searched after the repository and before the library, in the order of the profile, then its presets (ADR-070), and no credential is ever asked for or shown.

## User Stories *(mandatory)*

### User Story 1 - Name git sources and fetch and pin them with update (Priority: P1)

**Delivers**: REQ-CMP-014, REQ-CMP-015, REQ-CMP-005, REQ-CMP-008, REQ-CMP-012 (CAP-components); REQ-CFG-006, REQ-CFG-031 (CAP-configuration)

**Why this priority**: The base of every other story: the profile and a preset may list `sources`, which are checked for what a source must be; `bondstone update` fetches each one into a bare repository of the common git folder, and writes and moves the pins of sources and of their components in `.bondstone/pins.yaml`, which keeps its line endings and is read back whatever they are. A failed fetch or a ref that names nothing stops the update and changes no pin.

**Independent Test**: The scenarios of the requirements it delivers.

---

### User Story 2 - Take components from a source at its pinned commit (Priority: P2)

**Delivers**: REQ-CMP-016, REQ-CMP-002 (CAP-components); REQ-CFG-009 (CAP-configuration); REQ-ADO-013 (CAP-adoption)

**Why this priority**: Makes a source useful: every command finds a component in the repository first, then in the git sources in the order of the profile and its presets, then in the library, and reads a source's component from the objects of its pinned commit, never from a checkout, below its `path` only, with the same fingerprint as the same files in the library, and names its files in output by the source's URL without user info and its ref.

**Independent Test**: The scenarios of the requirements it delivers.

---

### User Story 3 - Require a pin for every source, and verify it offline (Priority: P3)

**Delivers**: REQ-CMP-006, REQ-CMP-007 (CAP-components)

**Why this priority**: Keeps a check offline and the same on every machine: a source, or a component of one, that is not pinned, or is pinned from another place, is a configuration error that says `bondstone update` pins it; a pinned commit that is not fetched, or a component of a source that differs from its pin, is an environment error before anything else is reported.

**Independent Test**: The scenarios of the requirements it delivers.

---

### User Story 4 - Restore what is pinned in a new clone, and update only named components (Priority: P4)

**Delivers**: REQ-CMP-010, REQ-CMP-009, REQ-CMP-011 (CAP-components)

**Why this priority**: Makes CI and a new clone work: `bondstone update --restore` fetches exactly the pinned commits that are missing, moves no pin, and then verifies; `bondstone update <name>` moves a source as a whole when it names one of its components; an update that meets an invalid configuration, in a component of a source too, changes no pin.

**Independent Test**: The scenarios of the requirements it delivers.

---

### User Story 5 - Never prompt, and never show a URL's user info (Priority: P5)

**Delivers**: REQ-CMP-017 (CAP-components)

**Why this priority**: Keeps credentials out of reach of bondstone: git runs for a source without a terminal or an askpass program, using only what git already has, and a user name or password in a source's URL is written to no output, hint, message of git or file, `pins.yaml` included.

**Independent Test**: The scenarios of the requirements it delivers.

---

### User Story 6 - List the components of git sources (Priority: P6)

**Delivers**: REQ-CMP-013 (CAP-components)

**Why this priority**: Shows where each copy comes from: `bondstone packs` lists the copies in each git source at its pinned commit beside those of the repository and the library, with their pin state, and says which source is not fetched.

**Independent Test**: The scenarios of the requirements it delivers.

---

### User Story 7 - Keep fixtures from fetching (Priority: P7)

**Delivers**: REQ-FXT-002 (CAP-fixtures)

**Why this priority**: Keeps `bondstone pack test` offline and repeatable: a fixture whose head profile lists a git source cannot run, since its new repository has nothing fetched, and is reported as such without reaching the source.

**Independent Test**: The scenarios of the requirements it delivers.

---

## Out of Scope

- **Installing a library**: an installed library is still installed by its own package manager; bondstone only verifies it, as before.
- **Credentials of bondstone's own**: no token, user name or password is read from the profile, the environment or a prompt; access is git's, through its credential helpers and ssh agent.
- **Removing what was fetched**: nothing is pruned from the folder of fetched sources; it goes away with the clone.
- **Transports other than `https`, `http`, `ssh`, `git` and `file`**, and local paths as sources: refused, so that no transport runs a command and no source depends on where the repository lies.
- **Sources in fixtures**: a fixture never fetches, so a component's fixtures cannot take components from a git source (story 7 reports it).
- **Checking that a component's version follows semantic versioning**: removing a type or tightening a rule is a major change by convention, and nothing checks it.
- **Other kinds of sources**, such as archives or package registries, and signed commits or tags.

## Done When

- Every requirement under `delivers` is active and tagged in code, or removed, and its capability says what was built.
- Every command under `delivers-commands` is experimental or later, and its reference matches the code, the examples of `update`, `packs` and `profile check` included.
- Every decision under `decided-by` is accepted; ADR-068 to ADR-071 only with the user's agreement.
- An acceptance test holds scenario 9 of section 17: with pinned git sources, every command but an update works without network, and content that differs from its pin is detected, in a git source and in an installed library.
- Sources are tested only with `file://` repositories that the test writes, never the network; with a ref that is a tag, a branch and a commit, a tag and a branch of the same name, a source listed in a preset, and two worktrees that pin different commits.
- The profile, presets, `pins.yaml` and the content of a source are tested with CRLF line endings and a byte-order mark, and a source's content with `core.autocrlf` and a `.gitattributes` that would convert it in a checkout; paths with `\` are tested on Windows; CI runs the tests on Linux, macOS and Windows, and on Linux with git 2.25, fetching and reading sources with git commands that git 2.25 has.
- `AGENTS.md` lists the git commands that fetching and reading sources run.
- The scripts of the requirements this build delivers hold *Every diagnostic has a hint* in `TestScripts`.
- `bondstone check --base` reports no error and no warning on this repository, checked against its target branch, and on its example. A violation is fixed in the documents, by an offered fix or by running `bondstone gen`, never by a severity, a waiver, a known violation or a trailer that the user has not agreed to.
- `bondstone pack test` passes on every folder of `library/`. A component of `library/` that must change is pinned again only with the user's agreement.
- `scripts/verify.sh` passes.
