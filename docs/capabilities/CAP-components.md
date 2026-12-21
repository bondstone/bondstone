---
id: CAP-components
type: capability
title: Components from outside the repository
status: active
owner: Adam Dworzyński
code: CMP
depends-on: [CAP-configuration, CAP-output]
constrained-by: [ADR-010, ADR-012, ADR-029, ADR-033, ADR-034, ADR-068, ADR-069, ADR-070, ADR-071]
---

## Purpose

A repository takes packs, bridges, adapters and presets from its own folders, from git repositories that the profile and its presets list as sources, and from the library installed beside the engine. Bondstone finds each component in the first place that holds a copy in a version the repository accepts, pins every git source at a commit and every component from outside the repository with its version and a fingerprint of its content, and verifies those pins offline before every check, so that the same commit is judged the same way on every machine. `bondstone update` is the only command that uses the network: it fetches the git sources, writes and moves the pins, and, for CI, fetches what is pinned and verifies it; `bondstone packs` lists what is available and what is in use. Line endings and byte-order marks never change a fingerprint or a pin, and the user name or password that a URL carries is never shown or stored.

## Requirements

### REQ-CMP-001: Find the installed library

status: active

Bondstone SHALL look for an installed library only in the folder `<prefix>/share/bondstone/library/`, where `<prefix>` is the parent of the folder that holds the running executable, first with the executable's path as it was started and then with its symbolic links resolved, and SHALL use the first of these two folders that exists; it SHALL read no environment variable and no other folder to find it, and when neither folder exists, no library is installed.

Package managers such as Homebrew start the engine through a symbolic link in a shared `bin/` folder, next to a shared `share/` folder, so the path as started comes first.

#### Scenario: Next to the engine

- GIVEN the engine at `<tmp>/bin/bondstone`, the library of this repository installed from its sources in `library/` at `<tmp>/share/bondstone/library/`, and a repository whose profile names `adr@^1.0`, which has no folder `.bondstone/packs/adr/`, and whose pins `bondstone update` wrote
- WHEN `bondstone profile check` runs there
- THEN it reports nothing, and the exit status is 0

#### Scenario: Started through a symbolic link

- GIVEN the same, with no folder `<other>/share/`, and the engine started as `<other>/bin/bondstone`, a symbolic link to `<tmp>/bin/bondstone`
- WHEN `bondstone profile check` runs there
- THEN it reports nothing, and the exit status is 0

#### Scenario: The path as started comes first

- GIVEN an installed library at `<tmp>/share/bondstone/library/` with the pack `adr` at version 1.0.0, another at `<other>/share/bondstone/library/` with the pack `adr` at version 1.1.0, and the engine started as `<other>/bin/bondstone`, a symbolic link to `<tmp>/bin/bondstone`
- WHEN `bondstone packs --format json` runs
- THEN `library` is `<other>/share/bondstone/library`, and the pack `adr` is listed at version 1.1.0 only

#### Scenario: No library

- GIVEN the engine at `<tmp>/bin/bondstone` with no folder `<tmp>/share/`, and a profile that names `adr@^1.0` and has no folder `.bondstone/packs/adr/`
- WHEN `bondstone profile check` runs
- THEN it reports `config.invalid` at the entry `adr@^1.0`, naming `.bondstone/packs/adr/pack.yaml` and saying that no library is installed, and the exit status is 2

### REQ-CMP-002: Take each component from the first place whose copy fits

status: active

Bondstone SHALL look for each pack, bridge, adapter and preset that the profile or a preset it extends names, first in the repository's folder `.bondstone/<kind>s/<name>/`, then in the folder `<kind>s/<name>/` of each git source, below the source's `path`, at the commit that pins the source (REQ-CMP-016), and then in the installed library's folder `<kind>s/<name>/`, and SHALL take the first copy whose version is accepted by every range that the profile and those presets give for it; it SHALL search the git sources in one order for every component: those that the profile lists under `sources`, in its order, then those that each preset that it takes lists, in the order in which the presets are applied (REQ-CFG-032), each source once (REQ-CMP-014). When no copy fits, it SHALL report a `config.invalid` error at each entry that names the component, listing each copy it found with its version and its place.

A repository can so replace any component of a git source or of the library with its own copy, and a component that a preset brings by listing a source of its own. A preset finds the components that lie beside it in its own source, since a source is listed before anything is taken from it. The ranges under a bridge's `requires` do not choose a copy; they are checked against the copy that was chosen.

#### Scenario: The repository's copy comes first

- GIVEN a profile that names `adr@^1.0`, the pack `adr` at version 1.0.0 in `.bondstone/packs/adr/`, the library of this repository installed, and no `.bondstone/pins.yaml`
- WHEN `bondstone profile check` runs
- THEN it reports nothing, and the exit status is 0; `bondstone packs` lists the repository's copy as in use and the library's as available

#### Scenario: An adapter of the repository comes first

- GIVEN a profile with `adapters: [speckit@^1.0]`, a copy of the library's adapter `speckit` at version 1.0.0 in `.bondstone/adapters/speckit/`, the library of this repository installed, and no `.bondstone/pins.yaml`
- WHEN `bondstone profile check` runs
- THEN it reports nothing, and the exit status is 0; `bondstone packs` lists the repository's copy of `speckit` as in use and the library's as available

#### Scenario: A copy that does not fit is passed over

- GIVEN a profile that names `adr@^1.2`, the pack `adr` at version 1.0.0 in `.bondstone/packs/adr/`, an installed library with the pack `adr` at version 1.2.0, and pins that `bondstone update` wrote
- WHEN `bondstone packs` runs
- THEN it lists the library's copy as in use and pinned, and the repository's as available

#### Scenario: Every range counts

- GIVEN a profile with `extends: [team@^1.0]` and `packs: [adr@^1.0]`, the preset `team` in `.bondstone/presets/team/` with `packs: [adr@^1.1]`, the pack `adr` at version 1.0.0 in `.bondstone/packs/adr/`, an installed library with the pack `adr` at version 1.1.0, and pins that `bondstone update` wrote
- WHEN `bondstone profile check` runs
- THEN it reports nothing, the exit status is 0, and `bondstone packs` lists the library's copy of `adr` as in use

#### Scenario: No copy fits

- GIVEN a profile that names `adr@^2.0`, the pack `adr` at version 1.0.0 in `.bondstone/packs/adr/`, and an installed library with the pack `adr` at version 1.1.0
- WHEN `bondstone profile check` runs
- THEN it reports `config.invalid` at the entry `adr@^2.0`, listing 1.0.0 in `.bondstone/packs/adr/` and 1.1.0 in `<library>/packs/adr/`, and the exit status is 2

#### Scenario: A git source comes before the library

- GIVEN a git repository `<tmp>/team.git` whose branch `main` holds the pack `adr` at version 1.1.0 in `packs/adr/`, a profile with `sources: [{git: "file://<tmp>/team.git", ref: main}]` and `packs: [adr@^1.0]`, the library of this repository installed, which holds `adr` at version 1.0.0, and pins that `bondstone update` wrote
- WHEN `bondstone packs` runs
- THEN it lists the copy of `adr` 1.1.0 from `file://<tmp>/team.git@main` as in use and pinned, and the library's copy as available; and the exit status is 0

#### Scenario: The repository comes before a git source

- GIVEN the repository of *A git source comes before the library*, with the pack `adr` at version 1.0.0 added in `.bondstone/packs/adr/`, and its pins written again by `bondstone update`
- WHEN `bondstone packs` runs
- THEN it lists the repository's copy of `adr` as in use, and the copies of `file://<tmp>/team.git@main` and of the library as available

#### Scenario: The profile's sources come before a preset's

- GIVEN git repositories `<tmp>/team.git`, `<tmp>/org.git` and `<tmp>/tools.git`, each with a branch `main`; `org.git` holds the preset `org` at version 1.0.0, which has `sources: [{git: "file://<tmp>/tools.git", ref: main}]` and `packs: [adr@^1.0]`; `team.git` and `tools.git` each hold the pack `adr` at version 1.0.0; a profile whose `sources` lists `team.git` and then `org.git`, both at `main`, with `extends: [org@^1.0]`; no library installed; and pins that `bondstone update` wrote
- WHEN `bondstone packs --format json` runs
- THEN the copy of `adr` from `team.git` has `used` `true`, the copy from `tools.git` has `used` `false`, and the exit status is 0

#### Scenario: A preset finds what lies beside it

- GIVEN a git repository `<tmp>/team.git` whose branch `main` holds the preset `team` at version 1.0.0 with `packs: [notes@^1.0]` and no `sources`, and the pack `notes` at version 1.0.0; a profile with `sources: [{git: "file://<tmp>/team.git", ref: main}]` and `extends: [team@^1.0]`; no library installed; and pins that `bondstone update` wrote
- WHEN `bondstone profile check` runs
- THEN it reports nothing, and the exit status is 0

#### Scenario: No copy fits in a git source

- GIVEN the repository of *A git source comes before the library*, with the profile's entry changed to `adr@^2.0`
- WHEN `bondstone profile check` runs
- THEN it reports `config.invalid` at the entry `adr@^2.0`, listing 1.1.0 in `<file://<tmp>/team.git@main>/packs/adr/` and 1.0.0 in `<library>/packs/adr/`, and the exit status is 2

### REQ-CMP-003: Read the installed library as it lies on disk

status: active

Bondstone SHALL read the files of the installed library from the file system, whatever git or a `.gitignore` file says about them; SHALL match the folders of its components by their names exactly, case included; SHALL follow no symbolic link inside the library's folder, so that a component cannot reach files outside its own source; and SHALL name a file of the library in its output as `<library>/` followed by the file's path inside the library, with `/` between folders, so that the output does not depend on where the library is installed.

The path to the library's folder itself may pass through symbolic links, as package managers install it that way.

#### Scenario: A problem in a component of the library

- GIVEN an installed library whose pack `adr` has the unknown key `descripton` on line 14, column 5 of its manifest, and a repository whose profile names `adr@^1.0`
- WHEN `bondstone profile check` runs
- THEN it reports `<library>/packs/adr/pack.yaml:14:5: error config.invalid: `, followed by a message that names `descripton`, and the exit status is 2; it reports that `adr` is not pinned too, since `bondstone update` pins nothing while the configuration is wrong (REQ-CMP-011)

#### Scenario: The same output wherever the library is

- GIVEN the same library and repository, once with the engine and the library installed in `<tmp>/a/` and once in `<tmp>/b/`
- WHEN `bondstone profile check --format json` runs with each
- THEN both outputs are identical

#### Scenario: Case counts

- GIVEN an installed library that holds the pack `adr` in the folder `packs/Adr/`, and a profile that names `adr@^1.0` and has no folder `.bondstone/packs/adr/`
- WHEN `bondstone profile check` runs, also on a file system that ignores case
- THEN it reports `config.invalid` at the entry `adr@^1.0`, saying that neither the repository nor the installed library holds the pack `adr`, and the exit status is 2

#### Scenario: A symbolic link inside the library

- GIVEN an installed library whose `packs/adr/templates/adr.md` is a symbolic link to a valid template outside the library, and a profile that names `adr@^1.0`
- WHEN `bondstone profile check` runs
- THEN it reports `config.invalid` at `<library>/packs/adr/templates/adr.md`, saying that it is a symbolic link, which bondstone does not follow, and the exit status is 2

#### Scenario: The library reached through a symbolic link

- GIVEN the engine at `<tmp>/bin/bondstone`, `<tmp>/share/bondstone` a symbolic link to a folder that holds the library of this repository as `library/`, and a repository whose profile names `adr@^1.0` and whose pins `bondstone update` wrote
- WHEN `bondstone profile check` runs
- THEN it reports nothing, and the exit status is 0

### REQ-CMP-004: Fingerprint a component

status: active

The fingerprint of a component SHALL be `sha256:` followed by the SHA-256, in lowercase hexadecimal, of its manifest and of every file below its folder `templates/`, taken in the byte order of their paths relative to the component's folder, with `/` between folders, where each file adds its path, a NUL byte, the length in bytes of its text in decimal, a NUL byte, and its text; the text of a file is its content without a byte-order mark at its start and with every CRLF and every lone CR replaced by LF. No other file of the component counts.

So a fingerprint is the same on every platform, whatever line endings git checks out, and caches, READMEs, editor files and fixtures never change it.

#### Scenario: The same on every platform

- GIVEN an installed library with the pack `notes`, whose `pack.yaml` is the eight lines `version: 1.0.0`, `engine: ^1.0`, `description: Notes.`, `types:`, `  note:`, `    description: A note.`, `    id: NOTE-{n}` and `    path: notes/{id}.md`, and whose `templates/note.md` is the line `{{ What the note says. }}`, each line ending in LF, and a profile that names `notes@^1.0`
- WHEN `bondstone update` runs, on Linux, macOS and Windows
- THEN `.bondstone/pins.yaml` gives the pack `notes` the fingerprint `sha256:c0df3923d3b9fed0a631299bede99631a102a9f7125b625021f7d05a2611a89c` on each

#### Scenario: CRLF and a byte-order mark count for nothing

- GIVEN the repository of *The same on every platform* with its pins, and the pack `notes` installed again with CRLF line endings and a byte-order mark in both of its files, and once more with lone CRs as line endings
- WHEN `bondstone update --restore` runs with each
- THEN each reports that every pinned component is installed as pinned, and the exit status is 0

#### Scenario: Other files do not count

- GIVEN the same repository, and the pack `notes` installed again with a `README.md`, a folder `fixtures/` and a file `.DS_Store` added to its folder
- WHEN `bondstone update --restore` runs
- THEN the exit status is 0

#### Scenario: An adapter

- GIVEN a repository whose profile names `speckit@^1.0` from the library of this repository, with the pins that `bondstone update` wrote, and the adapter `speckit` installed again once with CRLF line endings and a byte-order mark in its `adapter.yaml`, and once with a word changed in a spec of its fixtures
- WHEN `bondstone update --restore` runs with each
- THEN each reports that every pinned component is installed as pinned, and the exit status is 0

#### Scenario: What counts changes it

- GIVEN the same repository, and the pack `notes` installed again once with `Notes.` changed to `Note.` in its manifest, and once with `says` changed to `said` in its template
- WHEN `bondstone update --restore` runs with each
- THEN each says that the pack `notes` differs from its pin, and the exit status is 3

### REQ-CMP-005: Read the pins

status: active

Bondstone SHALL read the pins from `.bondstone/pins.yaml`, a file that holds `pins`, a list of the pins of components, `sources`, a list of the pins of git sources, or both, and nothing else. Each entry of `pins` SHALL have exactly the keys `kind` (`pack`, `bridge`, `adapter` or `preset`), `name`, `version` (a semantic version), `source` (`library` or `git`) and `fingerprint` (`sha256:` followed by 64 lowercase hexadecimal digits), and, with `source: git`, also `git`, `ref` and, when its source has one, `path`, which name the source it was taken from. Each entry of `sources` SHALL have exactly the keys `git`, `ref`, `commit` (the full id of a commit, 40 or 64 lowercase hexadecimal digits) and, when the source has one, `path`, with the values that REQ-CMP-014 allows, and a URL without user info. It SHALL read the file as it reads the rest of the configuration, so that CRLF line endings and a byte-order mark count for nothing, and SHALL report as a `config.invalid` error any other key or value, a second entry with the same kind and name, a second entry of the same source, a URL that carries a user name or a password, and an entry of `pins` whose source no entry of `sources` pins. Without the file there are no pins.

Only `bondstone update` writes the file. Its hint for a file that cannot be read says to delete it and run `bondstone update`, as after a merge conflict in it.

#### Scenario: CRLF and a byte-order mark read alike

- GIVEN two copies of a repository whose profile extends `starter@^1.0` from the library of this repository, one with `.bondstone/pins.yaml` as `bondstone update` wrote it, the other with the same file with CRLF line endings and a byte-order mark
- WHEN `bondstone profile check --format json` runs in each
- THEN both outputs are identical, and both exit statuses are 0

#### Scenario: Entries that do not fit

- GIVEN a `.bondstone/pins.yaml` with an entry with `kind: plugin`, one with `fingerprint: md5:0cc175b9`, and two entries for the pack `adr`
- WHEN `bondstone profile check` runs
- THEN it reports three `config.invalid` errors in `.bondstone/pins.yaml`: at `plugin`, at `md5:0cc175b9`, and at the second entry for `adr`; and the exit status is 2

#### Scenario: Sources that do not fit

- GIVEN a `.bondstone/pins.yaml` whose `sources` holds an entry with `commit: abc123` and an entry with `git: https://sam@example.com/team.git`, and whose `pins` holds an entry with `source: git`, `git: https://example.com/other.git` and `ref: v1`, which no entry of `sources` pins
- WHEN `bondstone profile check` runs
- THEN it reports three `config.invalid` errors in `.bondstone/pins.yaml`: at `abc123`, at the URL, saying that pins hold no user name or password without repeating it, and at the entry that names `https://example.com/other.git`; and the exit status is 2

#### Scenario: Pins of sources with CRLF and a byte-order mark

- GIVEN two copies of the repository of *The first pins from a git source* of REQ-CMP-008 after its update, one with `.bondstone/pins.yaml` as `bondstone update` wrote it, the other with the same file with CRLF line endings and a byte-order mark
- WHEN `bondstone profile check --format json` runs in each
- THEN both outputs are identical, and both exit statuses are 0

#### Scenario: A merge conflict

- GIVEN a `.bondstone/pins.yaml` that holds the lines `<<<<<<< HEAD`, `=======` and `>>>>>>> other` of a merge conflict
- WHEN `bondstone profile check` runs
- THEN it reports `config.invalid` at `.bondstone/pins.yaml`, with a hint that says to delete the file and run `bondstone update`, and the exit status is 2

### REQ-CMP-006: Require a pin for every component from outside the repository

status: active

Every git source that the profile or a preset it takes lists SHALL have a pin in `sources`, and every component that bondstone takes from the installed library or from a git source SHALL have a pin of its kind and name, from that same place, whose version every range that names the component accepts; otherwise bondstone SHALL report a `config.invalid` error at each entry that names the source or the component, saying that it is not pinned, that it is pinned from another place, naming both, or that it is pinned at a version that the entry does not accept, and that `bondstone update` pins it; the diagnostic offers no fix, since what the repository takes from outside is for its user to decide. A git source without a pin cannot be read, so bondstone SHALL report no component as missing that such a source might hold. A pin of a component that bondstone does not take from outside, and a pin of a source that nothing lists, is not reported.

#### Scenario: Not pinned

- GIVEN a profile with `extends: [starter@^1.0]`, the library of this repository installed, and no `.bondstone/pins.yaml`
- WHEN `bondstone profile check --format json` runs
- THEN it reports `config.invalid` at the profile's entry `starter@^1.0` and at the entries of `<library>/presets/starter/preset.yaml` that name `adr`, `capability` and `adr-capability`, each saying that the component is not pinned and naming `bondstone update`, each with `fix` `null`, and the exit status is 2

#### Scenario: An adapter that is not pinned

- GIVEN a profile with `adapters: [speckit@^1.0]`, the library of this repository installed, and no `.bondstone/pins.yaml`
- WHEN `bondstone profile check` runs
- THEN it reports `config.invalid` at the entry `speckit@^1.0`, saying that the adapter `speckit` is not pinned and naming `bondstone update`, and the exit status is 2

#### Scenario: Pinned at a version that is not accepted

- GIVEN a profile that names `adr@^2.0`, an installed library with the pack `adr` at version 2.0.0, and a pin of the pack `adr` at version 1.0.0
- WHEN `bondstone profile check` runs
- THEN it reports `config.invalid` at the entry `adr@^2.0`, saying that `adr` is pinned at 1.0.0, which `^2.0` does not accept, and the exit status is 2

#### Scenario: Pins that nothing uses

- GIVEN a valid repository whose `.bondstone/pins.yaml` also pins a pack `old` that nothing names, the pack `adr`, which the repository holds in `.bondstone/packs/adr/`, and a git source that the profile does not list
- WHEN `bondstone profile check` runs
- THEN it reports nothing about the pins, and the exit status is 0

#### Scenario: A source that is not pinned

- GIVEN a git repository `<tmp>/team.git` whose tag `v1` holds the preset `team`, a profile with `sources: [{git: "file://<tmp>/team.git", ref: v1}]` and `extends: [team@^1.0]`, no library installed, and no `.bondstone/pins.yaml`
- WHEN `bondstone profile check` runs
- THEN it reports one `config.invalid` error, at the entry of `sources`, saying that the source `file://<tmp>/team.git@v1` is not pinned and naming `bondstone update`, reports nothing about `team@^1.0`, and the exit status is 2

#### Scenario: Another ref in the profile

- GIVEN the repository of *A source that is not pinned* with the pins that `bondstone update` wrote, after which the profile's `ref` was changed to `v2`
- WHEN `bondstone profile check` runs
- THEN it reports `config.invalid` at the entry of `sources`, saying that the source `file://<tmp>/team.git@v2` is not pinned and naming `bondstone update`, reports nothing about the pin of `v1`, and the exit status is 2

#### Scenario: Pinned from another place

- GIVEN a profile with `packs: [adr@^1.0]`, the library of this repository installed, and the pins that `bondstone update` wrote, after which the profile got `sources: [{git: "file://<tmp>/team.git", ref: main}]`, a git repository whose branch `main` holds the pack `adr` at version 1.0.0, `bondstone update` had fetched it, and then the pin of that source alone was added to the pins of before
- WHEN `bondstone profile check` runs
- THEN it reports `config.invalid` at the entry `adr@^1.0`, saying that `adr` is pinned from the library and taken from `file://<tmp>/team.git@main`, and naming `bondstone update`; and the exit status is 2

### REQ-CMP-007: Verify pinned components offline

status: active

Every command but `bondstone update` SHALL compare each component that it takes from the installed library or from a git source with its pin before it reports anything about the configuration, and SHALL stop with an environment error when the library does not hold a pinned component, or holds it at another version or with another fingerprint, when the commit that pins a git source is not in the folder of fetched sources (REQ-CMP-015), and when a git source at that commit does not hold a component pinned from it, or holds it at another version or with another fingerprint; the error names each such component or source with what is pinned and what is there, and nothing else is reported. For the library it says to install a library that holds the pinned versions or, if the user agrees to move the pins, to run `bondstone update`; for a git source it says to run `bondstone update --restore`, which fetches what is pinned and moves no pin, or, if the user agrees to move the pins, `bondstone update`. It uses no network.

#### Scenario: Content that differs

- GIVEN a repository whose pins `bondstone update` wrote for the pack `adr` of the installed library, after which a word of `<library>/packs/adr/templates/adr.md` changed
- WHEN `bondstone profile check --format json` runs
- THEN `outcome` is `"environment"`, `diagnostics` is empty, `error.message` says that the pack `adr` 1.0.0 differs from its pin, and `error.hint` names `bondstone update`; the exit status is 3

#### Scenario: Another version installed

- GIVEN a pin of the pack `adr` at version 1.0.0, a profile that names `adr@^1.0`, and an installed library with the pack `adr` at version 1.1.0
- WHEN `bondstone profile check` runs
- THEN it says that the pack `adr` is pinned at 1.0.0 and installed at 1.1.0, and the exit status is 3

#### Scenario: Not installed

- GIVEN a pin of the pack `adr` at version 1.0.0, a profile that names `adr@^1.0`, no folder `.bondstone/packs/adr/`, and an installed library without the pack `adr`, and again with no library installed
- WHEN `bondstone profile check` runs in each case
- THEN it says that the pack `adr` 1.0.0 is pinned but not installed, and the exit status is 3

#### Scenario: The check reads no document

- GIVEN the repository of *Content that differs*, with a decision that has no frontmatter
- WHEN `bondstone check` runs
- THEN it says that the pack `adr` differs from its pin, reports nothing about the decision, and the exit status is 3

#### Scenario: The environment wins

- GIVEN the repository of *Content that differs*, with a pack of its own that has an unknown key
- WHEN `bondstone profile check` runs
- THEN it says that the pack `adr` differs from its pin, reports nothing about the unknown key, and the exit status is 3

#### Scenario: A source that is not fetched

- GIVEN the repository of *The first pins from a git source* of REQ-CMP-008 after its update, committed, and a clone of it made with `git clone`, whose git folder holds no fetched source
- WHEN `bondstone profile check --format json` runs in the clone
- THEN `outcome` is `"environment"`, `diagnostics` is empty, `error.message` says that the source `file://<tmp>/team.git@v1` is pinned at the first 12 digits of its commit and not fetched, and `error.hint` names `bondstone update --restore`; the exit status is 3

#### Scenario: Content that differs from the pin of a git source

- GIVEN the repository of *The first pins from a git source* of REQ-CMP-008 after its update, whose `.bondstone/pins.yaml` then got, for the preset `team`, the fingerprint of the preset at another commit, as after a merge conflict resolved by hand
- WHEN `bondstone check` runs
- THEN it says that the preset `team` 1.0.0 of `file://<tmp>/team.git@v1` differs from its pin, reports nothing else, and the exit status is 3

### REQ-CMP-008: Pin what the repository takes from the library

status: active

`bondstone update` SHALL pin every git source that the configuration lists at the commit that it fetched (REQ-CMP-015), and every component that the configuration takes from the installed library or from a git source, at the version and with the fingerprint found there; move each pin of a source whose ref now names another commit, and each pin of a component that is found at another version, with another fingerprint or in another place; remove each pin of a component that it no longer takes from outside the repository, and of a source that nothing lists any more; write one line for each pin of a source that it changes, then one line for each pin of a component that it changes, then a line that counts the pins of components that it pinned, moved, removed and left unchanged, and, when the configuration lists a git source or the file pinned one, a last line that counts the pins of sources in the same way; and write `.bondstone/pins.yaml` only when a pin changed, deleting the file when no pin is left. It uses the network only to fetch the git sources.

The file starts with the line `# Written by bondstone update. Do not edit: run bondstone update.`; then, when it pins a component, `pins:` and one entry per pin, sorted by kind, packs, then bridges, then adapters, then presets, and then by name, each entry with the keys `kind`, `name`, `version`, `source`, for a git source `git`, `ref` and, when the source has one, `path`, and `fingerprint`, in this order, one per line; then, when it pins a source, `sources:` and one entry per source, sorted by `git`, then `ref`, then `path`, byte by byte, each with the keys `git`, `ref`, `path` when the source has one, and `commit`, in this order. A source is named in the output as its URL without user info, `@` and its ref, followed by `:` and its path when it has one; a commit by its first 12 digits. The lines are `pinned source <source> at <commit>`, `moved source <source> <commit> -> <commit>` and `unpinned source <source>`; a component whose place changed is moved, and its line ends in `, now from <source>` or `, now from the library`.

#### Scenario: The first pins

- GIVEN a profile with `extends: [starter@^1.0]`, the library of this repository installed, and no `.bondstone/pins.yaml`
- WHEN `bondstone update` runs
- THEN the output is the lines `pinned pack adr 1.0.0`, `pinned pack capability 1.0.0`, `pinned bridge adr-capability 1.0.0`, `pinned preset starter 1.0.0` and `Pins: 4 pinned, 0 moved, 0 unpinned, 0 unchanged.`, and the exit status is 0; after it, `bondstone profile check` reports nothing and its exit status is 0

#### Scenario: The file

- GIVEN the repository of *The same on every platform* of REQ-CMP-004, without pins
- WHEN `bondstone update` runs
- THEN `.bondstone/pins.yaml` is exactly the lines `# Written by bondstone update. Do not edit: run bondstone update.`, `pins:`, `  - kind: pack`, `    name: notes`, `    version: 1.0.0`, `    source: library` and `    fingerprint: sha256:c0df3923d3b9fed0a631299bede99631a102a9f7125b625021f7d05a2611a89c`, each ending in LF

#### Scenario: An adapter

- GIVEN a profile with `extends: [starter@^1.0]` and `adapters: [speckit@^1.0]`, the library of this repository installed, and no `.bondstone/pins.yaml`
- WHEN `bondstone update` runs
- THEN the output is the lines `pinned pack adr 1.0.0`, `pinned pack capability 1.0.0`, `pinned bridge adr-capability 1.0.0`, `pinned adapter speckit 1.0.0`, `pinned preset starter 1.0.0` and `Pins: 5 pinned, 0 moved, 0 unpinned, 0 unchanged.`; in `.bondstone/pins.yaml` the entry with `kind: adapter` and `name: speckit` stands between that of the bridge and that of the preset; and the exit status is 0

#### Scenario: Nothing changed

- GIVEN the repository of *The first pins* after its update
- WHEN `bondstone update` runs again
- THEN the output is the line `Pins: 0 pinned, 0 moved, 0 unpinned, 4 unchanged.`, `.bondstone/pins.yaml` is not written, so its bytes and its time of modification stay as they were, and the exit status is 0

#### Scenario: Moved

- GIVEN the repository of *The first pins* after its update, and the library installed again with the pack `adr` at version 1.1.0, and once more with the pack `adr` at version 1.0.0 with a word of its template changed
- WHEN `bondstone update` runs with each
- THEN the first writes `moved pack adr 1.0.0 -> 1.1.0`, the second `moved pack adr 1.0.0, content changed`, each then `Pins: 0 pinned, 1 moved, 0 unpinned, 3 unchanged.`, and the exit status is 0

#### Scenario: Unpinned

- GIVEN the repository of *The file* after its update, once with a copy of the pack `notes` at version 1.0.0 added in `.bondstone/packs/notes/`, and once with `notes@^1.0` removed from the profile
- WHEN `bondstone update` runs in each
- THEN each writes `unpinned pack notes 1.0.0` and `Pins: 0 pinned, 0 moved, 1 unpinned, 0 unchanged.`, deletes `.bondstone/pins.yaml`, and the exit status is 0

#### Scenario: The first pins from a git source

- GIVEN a git repository `<tmp>/team.git` whose tag `v1` holds the preset `team` at version 1.0.0 with `packs: [notes@^1.0]`, and the pack `notes` of *The same on every platform* of REQ-CMP-004; a profile with `sources: [{git: "file://<tmp>/team.git", ref: v1}]` and `extends: [team@^1.0]`; no library installed; and no `.bondstone/pins.yaml`
- WHEN `bondstone update` runs
- THEN the output is the lines `pinned source file://<tmp>/team.git@v1 at <commit>`, with the first 12 digits of the commit of `v1`, `pinned pack notes 1.0.0`, `pinned preset team 1.0.0`, `Pins: 2 pinned, 0 moved, 0 unpinned, 0 unchanged.` and `Sources: 1 pinned, 0 moved, 0 unpinned, 0 unchanged.`, and the exit status is 0; after it, `bondstone profile check` reports nothing and its exit status is 0

#### Scenario: The file with a source

- GIVEN the repository of *The first pins from a git source*, except that `team.git` holds the preset and the pack in its folder `bondstone/` and the profile's source has `path: bondstone`
- WHEN `bondstone update` runs
- THEN `.bondstone/pins.yaml` is exactly the line `# Written by bondstone update. Do not edit: run bondstone update.`; `pins:`; for `notes` the lines `  - kind: pack`, `    name: notes`, `    version: 1.0.0`, `    source: git`, `    git: file://<tmp>/team.git`, `    ref: v1`, `    path: bondstone` and `    fingerprint: sha256:c0df3923d3b9fed0a631299bede99631a102a9f7125b625021f7d05a2611a89c`; then the same keys for the preset `team`, with its own kind, name and fingerprint; `sources:`; and `  - git: file://<tmp>/team.git`, `    ref: v1`, `    path: bondstone` and `    commit: ` with the full id of the commit of `v1`; each ending in LF

#### Scenario: Nothing changed in a git source

- GIVEN the repository of *The first pins from a git source* after its update
- WHEN `bondstone update` runs again
- THEN the output is the lines `Pins: 0 pinned, 0 moved, 0 unpinned, 2 unchanged.` and `Sources: 0 pinned, 0 moved, 0 unpinned, 1 unchanged.`, `.bondstone/pins.yaml` is not written, and the exit status is 0

#### Scenario: A branch that moved on

- GIVEN the repository of *The first pins from a git source* with `ref: main` instead of `ref: v1`, after its update, and then a new commit on the branch `main` of `team.git` that changes a word of the template of `notes`
- WHEN `bondstone check` runs, and then `bondstone update`
- THEN the check reads `notes` as it was pinned and its exit status is 0; the update writes `moved source file://<tmp>/team.git@main <old> -> <new>`, with the first 12 digits of both commits, `moved pack notes 1.0.0, content changed`, `Pins: 0 pinned, 1 moved, 0 unpinned, 1 unchanged.` and `Sources: 0 pinned, 1 moved, 0 unpinned, 0 unchanged.`, and its exit status is 0

#### Scenario: From the library to a git source

- GIVEN a profile with `packs: [adr@^1.0]`, the library of this repository installed, and the pins that `bondstone update` wrote; then `sources: [{git: "file://<tmp>/team.git", ref: main}]` added to the profile, with a git repository whose branch `main` holds a copy of the library's pack `adr`, byte for byte, in `packs/adr/`
- WHEN `bondstone update` runs
- THEN it writes `pinned source file://<tmp>/team.git@main at <commit>`, `moved pack adr 1.0.0, now from file://<tmp>/team.git@main`, `Pins: 0 pinned, 1 moved, 0 unpinned, 0 unchanged.` and `Sources: 1 pinned, 0 moved, 0 unpinned, 0 unchanged.`, and the exit status is 0

#### Scenario: A source that nothing lists any more

- GIVEN the repository of *The first pins from a git source* after its update, with `sources` and `extends` removed from the profile
- WHEN `bondstone update` runs
- THEN it writes `unpinned source file://<tmp>/team.git@v1`, `unpinned pack notes 1.0.0`, `unpinned preset team 1.0.0`, `Pins: 0 pinned, 0 moved, 2 unpinned, 0 unchanged.` and `Sources: 0 pinned, 0 moved, 1 unpinned, 0 unchanged.`, deletes `.bondstone/pins.yaml`, and the exit status is 0

### REQ-CMP-009: Limit an update to named components

status: active

`bondstone update <name>...` SHALL change only the pins of the components with those names, of any kind, and leave every other pin as it is, except that a git source moves as a whole: a name of a component taken from a git source fetches that source and moves its pin and the pins of every component taken from it; a source that no name concerns is fetched only when its pinned commit is not fetched yet, as `bondstone update --restore` does, and keeps its pin. When a name is neither that of a component that the configuration takes from outside the repository nor that of a pin, it SHALL refuse, say so, change no file, and end with exit status 1.

#### Scenario: Only what is named

- GIVEN the repository of *The first pins* of REQ-CMP-008 after its update, and the library installed again with a word changed in the templates of both the pack `adr` and the pack `capability`
- WHEN `bondstone update adr` runs
- THEN it writes `moved pack adr 1.0.0, content changed` and `Pins: 0 pinned, 1 moved, 0 unpinned, 3 unchanged.`, leaves the pin of `capability` as it was, and the exit status is 0; `bondstone profile check` then says that the pack `capability` differs from its pin, and its exit status is 3

#### Scenario: A name that nothing has

- GIVEN the same repository
- WHEN `bondstone update adrr` runs
- THEN it says that no component from outside the repository and no pin is named `adrr`, leaves `.bondstone/pins.yaml` as it was, and the exit status is 1

#### Scenario: A component of a git source

- GIVEN the repository of *A branch that moved on* of REQ-CMP-008 before its update, with a word of the preset `team` changed in the same new commit as the template of `notes`
- WHEN `bondstone update notes` runs
- THEN it writes `moved source file://<tmp>/team.git@main <old> -> <new>`, `moved pack notes 1.0.0, content changed`, `moved preset team 1.0.0, content changed`, `Pins: 0 pinned, 2 moved, 0 unpinned, 0 unchanged.` and `Sources: 0 pinned, 1 moved, 0 unpinned, 0 unchanged.`, and the exit status is 0

### REQ-CMP-010: Verify the pins without moving them

status: active

`bondstone update --restore` SHALL fetch, for each git source whose pinned commit is not in the folder of fetched sources, that commit from the source's URL, even when the source's ref names another commit by now, writing one line `fetched <source> <commit>` for each, named as REQ-CMP-008 says; it SHALL then verify that every component that the configuration takes from the installed library or a git source is there as it is pinned, as other commands do before they run, move no pin, change no file of the working tree, and end with exit status 0 when it is, saying how many components it verified; it takes no names. When a pinned commit cannot be fetched, it SHALL stop with an environment error that names the source and the commit and says that only the user can agree to move the pin with `bondstone update`, and end with exit status 3.

It is meant for CI and for a new clone, before the check: it fetches exactly what is pinned, and fetches nothing when everything pinned is there. An installed library is installed by its own package manager, and bondstone only verifies it.

#### Scenario: Installed as pinned

- GIVEN the repository of *The first pins* of REQ-CMP-008 after its update
- WHEN `bondstone update --restore` runs
- THEN the output is the line `Every pinned component is installed as pinned: 4 components.`, `.bondstone/pins.yaml` is not written, and the exit status is 0

#### Scenario: Not installed as pinned

- GIVEN the same repository, and the library installed again with the pack `adr` at version 1.1.0
- WHEN `bondstone update --restore` runs
- THEN it says that the pack `adr` is pinned at 1.0.0 and installed at 1.1.0, leaves `.bondstone/pins.yaml` as it was, and the exit status is 3

#### Scenario: Not pinned

- GIVEN a profile with `extends: [starter@^1.0]`, the library of this repository installed, and no `.bondstone/pins.yaml`
- WHEN `bondstone update --restore` runs
- THEN it reports `config.invalid` at the entry `starter@^1.0`, saying that `starter` is not pinned, writes no file, and the exit status is 2

#### Scenario: No names

- GIVEN any repository
- WHEN `bondstone update --restore adr` runs
- THEN standard error says that `--restore` takes no names, and the exit status is 3

#### Scenario: This repository and its example

- GIVEN this repository and its example in `example/`, with the library installed from its sources in `library/`
- WHEN `bondstone update --restore` runs in each
- THEN each exit status is 0, so that a change to a component of the library fails this test until both repositories are pinned again with `bondstone update`

#### Scenario: A new clone

- GIVEN the repository of *A branch that moved on* of REQ-CMP-008 after its first update, committed, a clone of it made with `git clone`, and then a new commit on the branch `main` of `team.git`
- WHEN `bondstone update --restore` runs in the clone
- THEN the output is the lines `fetched file://<tmp>/team.git@main <commit>`, with the first 12 digits of the pinned commit, and `Every pinned component is installed as pinned: 2 components.`; `.bondstone/pins.yaml` is not written; the exit status is 0; and `bondstone check` in the clone then reads `notes` as it was pinned and its exit status is 0

#### Scenario: A pinned commit that is gone

- GIVEN the repository and the clone of *A new clone*, before the restore, after which the branch `main` of `team.git` was reset to a commit before the pinned one and the pinned commit was pruned from `team.git`
- WHEN `bondstone update --restore` runs in the clone
- THEN it says that the commit of `file://<tmp>/team.git@main` that is pinned cannot be fetched, naming its first 12 digits, and that the pin moves only with `bondstone update` when the user agrees; `.bondstone/pins.yaml` is not written; and the exit status is 3

### REQ-CMP-011: Leave the pins alone when the configuration is wrong

status: active

`bondstone update` SHALL first fetch the git sources (REQ-CMP-015) and check the configuration as `bondstone profile check` does, apart from the problems that it resolves itself: a git source, or a component from the library or a git source, that is not pinned or is pinned from another place, a pin at a version that is not accepted, a pinned source that is not fetched, and a pinned component that is not installed or differs from its pin; when anything else is wrong, also in a component of a git source, it SHALL report the errors as `bondstone profile check` does, change no pin and no other file of the working tree, and end with exit status 2.

#### Scenario: A problem of the configuration

- GIVEN a profile with `extends: [starter@^1.0]`, the library of this repository installed, no `.bondstone/pins.yaml`, and a pack of the repository's own with an unknown key
- WHEN `bondstone update` runs
- THEN it reports `config.invalid` at the unknown key and nothing about pins, writes no `.bondstone/pins.yaml`, and the exit status is 2

#### Scenario: Pins stay

- GIVEN the repository of *The first pins* of REQ-CMP-008 after its update, the library installed again with the pack `adr` at version 1.1.0, and the profile's `target` removed
- WHEN `bondstone update` runs
- THEN it reports that `target` is required, `.bondstone/pins.yaml` is unchanged, and the exit status is 2

### REQ-CMP-012: Keep the line endings of the pins

status: active

When `bondstone update` writes `.bondstone/pins.yaml` over an existing file, it SHALL end every line with CRLF when the first line of that file ends with CRLF, and with LF otherwise, and SHALL start the file with a byte-order mark when that file started with one; a new file has LF line endings and no byte-order mark.

#### Scenario: CRLF and a byte-order mark stay

- GIVEN the repository of *The first pins* of REQ-CMP-008 after its update, with `.bondstone/pins.yaml` converted to CRLF line endings and a byte-order mark, and the library installed again with the pack `adr` at version 1.1.0
- WHEN `bondstone update` runs
- THEN `.bondstone/pins.yaml` starts with a byte-order mark, every line ends in CRLF, and without them it is the file that the same update writes in a copy with LF line endings

#### Scenario: CRLF and a byte-order mark stay with sources

- GIVEN the repository of *A branch that moved on* of REQ-CMP-008 after its first update, with `.bondstone/pins.yaml` converted to CRLF line endings and a byte-order mark, and then a new commit on the branch `main` of `team.git`
- WHEN `bondstone update` runs
- THEN `.bondstone/pins.yaml` starts with a byte-order mark, every line ends in CRLF, its entry of `sources` holds the new commit, and without them it is the file that the same update writes in a copy with LF line endings

#### Scenario: A new file

- GIVEN a repository without `.bondstone/pins.yaml` whose profile extends `starter@^1.0` from the library of this repository
- WHEN `bondstone update` runs
- THEN `.bondstone/pins.yaml` has no byte-order mark and no CR

### REQ-CMP-013: List the components

status: active

`bondstone packs` SHALL list every pack, bridge, adapter and preset that it finds in the repository's own folders, in each git source at the commit that pins it, and in the installed library, one line per copy, with its kind, its name, its version, where it lies (`repository`, the source named as REQ-CMP-008 says, or `library`), and its state: in use, available, or pinned but not installed; for a copy in use from the library or a git source also whether it is pinned, not pinned, or differs from its pin. It SHALL first say which library it read, or that none is installed and where it looked, and then, for each git source that the configuration lists, in the order in which REQ-CMP-002 searches them, and then for each that only the pins name, whether it is pinned at a commit, pinned but not fetched, or not pinned; a source that is not pinned or not fetched lists no components. It uses no network, changes no file, reports no problem of the configuration, and ends with exit status 0 unless it cannot run. It needs no profile: in a repository without `.bondstone/profile.yaml` it lists the same, with every copy available, so that a preset or an adapter can be chosen before bondstone is set up.

A copy is in use when the profile or a preset it extends names it and it is the copy that is taken, as far as the profile and the presets can be read. A component that is pinned from a listed source that cannot be read, such as one that is not fetched, is taken from that source, so no copy of it in the library or another source is listed as in use.

#### Scenario: In use and available

- GIVEN the library of this repository installed, a repository whose profile has `packs: [adr@^1.0, discovery@^1.0]`, the pack `discovery` at version 1.0.0 in `.bondstone/packs/discovery/`, and pins that `bondstone update` wrote
- WHEN `bondstone packs` runs
- THEN the first line names the library's folder; the list shows `pack adr 1.0.0 library in use, pinned`, `pack discovery 1.0.0 repository in use`, and every other pack, bridge, adapter and preset of the library as available; and the exit status is 0

#### Scenario: Who names a component

- GIVEN a profile with `extends: [starter-cli@^1.0]`, the library of this repository installed, and pins that `bondstone update` wrote
- WHEN `bondstone packs --format json` runs
- THEN the pack `adr` has `used` `true`, `pin` `"pinned"` and `named-by` `["starter"]`, the preset `starter` has `named-by` `["starter-cli"]`, and the preset `starter-cli` has `named-by` `["profile"]`

#### Scenario: An adapter in use

- GIVEN a profile with `extends: [starter-cli@^1.0]` and `adapters: [speckit@^1.0]`, the library of this repository installed, and pins that `bondstone update` wrote
- WHEN `bondstone packs --format json` runs
- THEN the adapter `speckit` has `kind` `"adapter"`, `used` `true`, `pin` `"pinned"` and `named-by` `["profile"]`, and stands after the last bridge and before the first preset; and in text its line is `adapter speckit 1.0.0 library in use, pinned`

#### Scenario: Pins that do not hold

- GIVEN the library of this repository installed without the pack `release`, a profile that names `adr@^1.0`, `capability@^1.0` and `release@^1.0`, a pin of `adr` whose fingerprint differs from the installed pack, no pin of `capability`, and a pin of `release` at version 1.0.0
- WHEN `bondstone packs` runs
- THEN it lists `adr` as in use and differing from its pin, `capability` as in use and not pinned, and `release` 1.0.0 as pinned but not installed, and the exit status is 0

#### Scenario: No library

- GIVEN the engine at `<tmp>/bin/bondstone` with no folder `<tmp>/share/`, and a repository with the pack `adr` in `.bondstone/packs/adr/`
- WHEN `bondstone packs` runs
- THEN the first line says that no library is installed and names `<tmp>/share/bondstone/library` as the folder it looked in, the list holds only the pack `adr` of the repository, and the exit status is 0

#### Scenario: No profile yet

- GIVEN the library of this repository installed, and a git repository without `.bondstone/profile.yaml` that holds the pack `note` at version 1.0.0 in `.bondstone/packs/note/`
- WHEN `bondstone packs` runs, and again with `--format json`
- THEN it lists `pack note 1.0.0 repository available` and every pack, bridge, adapter and preset of the library as available, none as in use, writes no file, and the exit status is 0

#### Scenario: A configuration with errors

- GIVEN the library of this repository installed, and a profile with `packs: [adr@^1.0]` and an unknown key
- WHEN `bondstone packs` runs
- THEN it lists the library's `adr` as in use and not pinned, reports no diagnostic, and the exit status is 0

#### Scenario: A git source

- GIVEN the repository of *A git source comes before the library* of REQ-CMP-002
- WHEN `bondstone packs` runs
- THEN after the line of the library it writes `Source: file://<tmp>/team.git@main, pinned at <commit>`, with the first 12 digits of the pinned commit; the list shows `pack adr 1.1.0 file://<tmp>/team.git@main in use, pinned` before `pack adr 1.0.0 library available`; and the exit status is 0

#### Scenario: A source that is not fetched

- GIVEN a clone, made with `git clone`, of the repository of *A git source comes before the library* of REQ-CMP-002, committed after its update
- WHEN `bondstone packs --format json` runs in the clone
- THEN `sources` holds one entry with `git` `"file://<tmp>/team.git"`, `ref` `"main"`, `path` `null`, the pinned `commit` and `fetched` `false`; no component has `source` `"git"`; the library's `adr` has `used` `false`; and the exit status is 0

### REQ-CMP-014: Read git sources

status: active

The profile and a preset MAY have `sources`, a list of git sources, each a map with `git`, the URL of a git repository, `ref`, the tag, branch or commit that the source is taken at, and optionally `path`, the folder of that repository that holds its `packs/`, `bridges/`, `adapters/` and `presets/`, by default its root. `git` SHALL be a URL with the scheme `https`, `http`, `ssh`, `git` or `file`, or of the form `[<user>@]<host>:<path>` that git reads as ssh, with a host of more than one character; `ref` SHALL be the full id of a commit, 40 or 64 lowercase hexadecimal digits, or the name of a tag or a branch as git allows it, `refs/` included; `path` SHALL be relative, with `/` between folders and no part `.` or `..`. Bondstone SHALL report as a `config.invalid` error any other key, a missing `git` or `ref`, a value that starts with `-`, a URL of any other form, a `ref` or a `path` that does not fit, and a second entry of the same source in one list; two entries are the same source when their URLs without user info, their refs and their paths are equal.

Only those schemes, so that no transport that runs a command, such as `ext::`, and no local path that depends on where the repository lies, is ever used; and no value that git could read as an option. A tag and a branch are named as `git fetch` resolves them, a tag before a branch of the same name.

#### Scenario: A source in the profile

- GIVEN a git repository `<tmp>/team.git` whose tag `v1` holds the preset `team` at version 1.0.0 in `bondstone/presets/team/`, a profile with `sources: [{git: "file://<tmp>/team.git", ref: v1, path: bondstone}]` and `extends: [team@^1.0]`, no library installed, and pins that `bondstone update` wrote
- WHEN `bondstone profile check` runs
- THEN it reports nothing, and the exit status is 0

#### Scenario: A source in a preset

- GIVEN the same git repository, the preset `local` at version 1.0.0 in `.bondstone/presets/local/` with `sources: [{git: "file://<tmp>/team.git", ref: v1, path: bondstone}]` and `extends: [team@^1.0]`, a profile with `extends: [local@^1.0]` and no `sources`, no library installed, and pins that `bondstone update` wrote
- WHEN `bondstone profile check` runs
- THEN it reports nothing, and the exit status is 0

#### Scenario: What a source must be

- GIVEN a profile whose `sources` holds `{git: "https://example.com/team.git"}`, `{git: "https://example.com/a.git", ref: v1, branch: main}`, `{git: ../team, ref: v1}`, `{git: "ext::sh -c touch% x", ref: v1}`, `{git: "https://example.com/b.git", ref: "--upload-pack=x"}` and `{git: "https://example.com/c.git", ref: v1, path: ../x}`
- WHEN `bondstone profile check` runs
- THEN it reports six `config.invalid` errors: that the first entry has no `ref`, at `branch`, at `../team`, at `ext::sh -c touch% x`, at `--upload-pack=x` and at `../x`; it runs no git command for any of them, and the exit status is 2

#### Scenario: The same source twice

- GIVEN a profile with `sources: [{git: "https://sam@example.com/team.git", ref: v1}, {git: "https://example.com/team.git", ref: v1}]`
- WHEN `bondstone profile check` runs
- THEN it reports `config.invalid` at the second entry, saying that it lists the source `https://example.com/team.git@v1` again; no output holds `sam`; and the exit status is 2

#### Scenario: CRLF and a byte-order mark

- GIVEN two copies of a repository whose profile lists a source with the unknown key `refs` at line 8, column 7, one with the profile in LF line endings and no byte-order mark, the other with CRLF line endings and a byte-order mark
- WHEN `bondstone profile check --format json` runs in each
- THEN both outputs are identical, and both report `refs` at line 8, column 7

### REQ-CMP-015: Fetch git sources only in update

status: active

`bondstone update` SHALL fetch the ref of every git source that the profile or a preset it takes lists, with git, into one bare git repository for each URL without user info in the folder `bondstone/sources/` of the repository's common git folder, the one that every worktree of the clone shares, and take the commit that the ref names, or the commit itself when the ref is a commit id, as the commit of the source, which it pins (REQ-CMP-008); it SHALL fetch a source that a preset lists once that preset is found. No other command SHALL use the network, start a fetch or reach the URL of a source, and `bondstone update --restore` only to fetch a pinned commit that is not fetched yet (REQ-CMP-010). When a fetch fails, or a ref names no tag, branch or commit of its source, `bondstone update` SHALL stop with an environment error that names the source and says what git reported, change no pin and no file of the working tree, and end with exit status 3.

A commit that is the ref is found among those that the branches and tags of its source hold, which is all that git can fetch from any server. What is fetched lies in the git folder, so git never lists it as a file of the repository and it goes away with the clone; a branch or worktree that pins another commit finds it there without the network. Nothing is removed from the folder.

#### Scenario: Fetched outside the working tree

- GIVEN the repository of *The first pins from a git source* of REQ-CMP-008, with its profile committed
- WHEN `bondstone update` runs
- THEN the exit status is 0, `git status --porcelain` lists `.bondstone/pins.yaml` and nothing else, and the folder `bondstone/sources/` of the folder that `git rev-parse --git-common-dir` names holds what was fetched

#### Scenario: Offline after the update

- GIVEN the repository of *The first pins from a git source* of REQ-CMP-008 after its update, committed, with a note `notes/NOTE-1.md` of its own, after which `<tmp>/team.git` was moved away, so that its URL reaches nothing
- WHEN `bondstone check`, `bondstone check --base=HEAD`, `bondstone gen`, `bondstone profile check`, `bondstone packs`, `bondstone rules`, `bondstone explain note`, `bondstone context notes/NOTE-1.md`, `bondstone report`, `bondstone graph`, `bondstone new note Offline --dry-run` and `bondstone update --restore` run
- THEN each writes what it wrote before `team.git` was moved, reports nothing about the source, and exits with the status it had then; `bondstone update` alone stops with an environment error that names `file://<tmp>/team.git@v1`, leaves `.bondstone/pins.yaml` as it was, and its exit status is 3

#### Scenario: Every worktree shares what was fetched

- GIVEN the repository of *Offline after the update*, with a worktree added by `git worktree add` on a new branch, after `team.git` was moved away
- WHEN `bondstone check` runs in the worktree
- THEN it reads the source as it was pinned, and the exit status is the one in the main working tree

#### Scenario: A commit as the ref

- GIVEN the repository of *The first pins from a git source* of REQ-CMP-008, with `ref` the full id of a commit that a branch of `team.git` holds, that is the tip of no branch and no tag, and holds the preset `team` and the pack `notes`
- WHEN `bondstone update` runs
- THEN `.bondstone/pins.yaml` pins the source at that commit, and the exit status is 0

#### Scenario: A tag before a branch

- GIVEN the repository of *The first pins from a git source* of REQ-CMP-008, with `team.git` holding a branch `v1` at another commit than the tag `v1`
- WHEN `bondstone update` runs
- THEN `.bondstone/pins.yaml` pins the source at the commit of the tag `v1`, and the exit status is 0

#### Scenario: A ref that names nothing

- GIVEN the repository of *The first pins from a git source* of REQ-CMP-008 without pins, with `ref: v9`, which `team.git` does not have
- WHEN `bondstone update --format json` runs
- THEN `outcome` is `"environment"`, `error.message` names `file://<tmp>/team.git@v9` and says that the source has no tag, branch or commit `v9`, no `.bondstone/pins.yaml` is written, and the exit status is 3

#### Scenario: A source that cannot be reached

- GIVEN a profile with `sources: [{git: "file://<tmp>/missing.git", ref: v1}]` and no folder `<tmp>/missing.git`
- WHEN `bondstone update` runs
- THEN it says that `file://<tmp>/missing.git@v1` could not be fetched, with what git reported, writes no `.bondstone/pins.yaml`, and the exit status is 3

### REQ-CMP-016: Read a git source at its pinned commit

status: active

Bondstone SHALL read the components of a git source from the git objects of the commit that pins it, in the folder of fetched sources, and never from a checkout, so that no git setting and no `.gitattributes` file changes what a file holds; it SHALL read only the files below the source's `path` at that commit, match the folders of components by their names exactly, case included, report a folder `path` that the commit does not have, and a symbolic link or a submodule inside a component, as a `config.invalid` error, and follow nothing out of the source. It SHALL read the text of these files as it reads the rest of the configuration, so that CRLF line endings and a byte-order mark count for nothing and a file that is not UTF-8 is a `config.invalid` error, fingerprint each component as REQ-CMP-004 says, and name a file of a git source in its output as `<`, the source's URL without user info, `@`, its ref, `>/` and the file's path in the source's repository, with `/` between folders, so that the output does not depend on where the fetched sources lie.

#### Scenario: The same fingerprint as from the library

- GIVEN a git repository `<tmp>/team.git` whose branch `main` holds the pack `notes` of *The same on every platform* of REQ-CMP-004 in `packs/notes/`, each line ending in LF, and a profile with `sources: [{git: "file://<tmp>/team.git", ref: main}]` and `packs: [notes@^1.0]`
- WHEN `bondstone update` runs
- THEN `.bondstone/pins.yaml` gives the pack `notes` the fingerprint `sha256:c0df3923d3b9fed0a631299bede99631a102a9f7125b625021f7d05a2611a89c`, and the exit status is 0

#### Scenario: CRLF, a byte-order mark and git's conversions count for nothing

- GIVEN the repository of *The same fingerprint as from the library*, once with both files of `notes` committed in `team.git` with CRLF line endings and a byte-order mark, and once committed with LF line endings, `* text eol=crlf` in the `.gitattributes` of `team.git`, and `core.autocrlf` set to `true` in the user's git configuration
- WHEN `bondstone update` runs in each
- THEN each pins `notes` with the fingerprint `sha256:c0df3923d3b9fed0a631299bede99631a102a9f7125b625021f7d05a2611a89c`, and the exit status is 0

#### Scenario: A problem in a component of a git source

- GIVEN a git repository `<tmp>/team.git` whose branch `main` holds the pack `adr` in `bondstone/packs/adr/`, whose manifest has the unknown key `descripton` at line 14, column 5, once with LF line endings and once with CRLF line endings and a byte-order mark, and a profile with `sources: [{git: "file://<tmp>/team.git", ref: main, path: bondstone}]` and `packs: [adr@^1.0]`
- WHEN `bondstone update` runs in each
- THEN each reports `<file://<tmp>/team.git@main>/bondstone/packs/adr/pack.yaml:14:5: error config.invalid: `, followed by a message that names `descripton`, writes no `.bondstone/pins.yaml`, and the exit status is 2

#### Scenario: A file that is not UTF-8

- GIVEN a git repository `<tmp>/team.git` whose branch `main` holds in `packs/notes/` the pack `notes` of *The same on every platform* of REQ-CMP-004, its manifest committed in Latin-1 with `Notés.` as its description, and a profile with `sources: [{git: "file://<tmp>/team.git", ref: main}]` and `packs: [notes@^1.0]`
- WHEN `bondstone update` runs
- THEN it reports `config.invalid` at `<file://<tmp>/team.git@main>/packs/notes/pack.yaml`, saying that the file is not UTF-8, writes no `.bondstone/pins.yaml`, and the exit status is 2

#### Scenario: A symbolic link in a component

- GIVEN a git repository `<tmp>/team.git` whose branch `main` holds the pack `adr` with `packs/adr/templates/adr.md` committed as a symbolic link to a valid template outside `packs/adr/`, and a profile with `sources: [{git: "file://<tmp>/team.git", ref: main}]` and `packs: [adr@^1.0]`
- WHEN `bondstone update` runs
- THEN it reports `config.invalid` at `<file://<tmp>/team.git@main>/packs/adr/templates/adr.md`, saying that it is a symbolic link, which bondstone does not follow, writes no `.bondstone/pins.yaml`, and the exit status is 2

#### Scenario: Only below the path

- GIVEN a git repository `<tmp>/team.git` whose branch `main` holds the pack `adr` in `packs/adr/` and a folder `bondstone/` that holds only a README, the library of this repository installed, and a profile with `sources: [{git: "file://<tmp>/team.git", ref: main, path: bondstone}]` and `packs: [adr@^1.0]`
- WHEN `bondstone update` runs, and then `bondstone packs`
- THEN the update pins the source and the library's `adr`, and its exit status is 0; `bondstone packs` lists no component from the source

#### Scenario: A path that the commit does not have

- GIVEN the repository of *Only below the path*, with `path: tools`, which `team.git` does not have at the commit of `main`
- WHEN `bondstone update` runs
- THEN it reports `config.invalid` at `tools` in the profile, saying that `file://<tmp>/team.git@main` has no folder `tools` at the first 12 digits of that commit, writes no `.bondstone/pins.yaml`, and the exit status is 2

### REQ-CMP-017: Never prompt, and never show the user info of a URL

status: active

Bondstone SHALL run git for a source without a terminal to read from, with `GIT_TERMINAL_PROMPT` set to `0` and without an askpass program, so that git uses only the credentials it already has, such as those of a credential helper or an ssh agent, and fails instead of asking for any; and it SHALL write the user name and the password that the URL of a source carries to no output, message, hint or file: it names and pins each source by its URL without user info, and removes the user info from every text of git that it shows.

#### Scenario: No prompt

- GIVEN a source `http://127.0.0.1:<port>/team.git`, served by the test with an HTTP server that asks for credentials, `GIT_ASKPASS` and `SSH_ASKPASS` set to a program that records that it ran, and no credential helper
- WHEN `bondstone update` runs
- THEN it stops with an environment error that names the source within seconds, the program never ran, and the exit status is 3

#### Scenario: The user info stays hidden

- GIVEN a profile with `sources: [{git: "https://sam:s3cret@127.0.0.1:1/team.git", ref: v1}]`, whose port refuses every connection
- WHEN `bondstone update` runs, and again with `--format json`
- THEN each stops with an environment error that names `https://127.0.0.1:1/team.git@v1`; neither standard output nor standard error holds `sam` or `s3cret`; and the exit status is 3

#### Scenario: Pins without the user info

- GIVEN a source `http://sam:s3cret@127.0.0.1:<port>/team.git` at `main`, served by the test with an HTTP server that accepts those credentials and serves a repository whose branch `main` holds the pack `notes`, and a profile that names `notes@^1.0`
- WHEN `bondstone update` runs
- THEN `.bondstone/pins.yaml` names the source as `http://127.0.0.1:<port>/team.git`, neither it nor the output holds `sam` or `s3cret`, and the exit status is 0; `bondstone profile check` then reports nothing
