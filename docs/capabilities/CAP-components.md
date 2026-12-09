---
id: CAP-components
type: capability
title: Components from outside the repository
status: active
owner: Adam Dworzyński
code: CMP
depends-on: [CAP-configuration, CAP-output]
constrained-by: [ADR-010, ADR-012, ADR-029, ADR-033, ADR-034]
---

## Purpose

A repository takes packs, bridges, adapters and presets from its own folders and from the library installed beside the engine. Bondstone finds each component in the first place that holds a copy in a version the repository accepts, pins every component from outside the repository with its version and a fingerprint of its content, and verifies that pin offline before every check, so that the same commit is judged the same way on every machine. `bondstone update` writes and moves the pins, and verifies them for CI; `bondstone packs` lists what is available and what is in use. Line endings and byte-order marks never change a fingerprint or a pin.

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

Bondstone SHALL look for each pack, bridge, adapter and preset that the profile or a preset it extends names, first in the repository's folder `.bondstone/<kind>s/<name>/` and then in the installed library's folder `<kind>s/<name>/`, and SHALL take the first copy whose version is accepted by every range that the profile and those presets give for it; when no copy fits, it SHALL report a `config.invalid` error at each entry that names the component, listing each copy it found with its version and its place.

A repository can so replace any component of the library with its own copy. The ranges under a bridge's `requires` do not choose a copy; they are checked against the copy that was chosen.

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

Bondstone SHALL read the pins from `.bondstone/pins.yaml`, a file that holds only `pins`, a list of entries, each with exactly the keys `kind` (`pack`, `bridge`, `adapter` or `preset`), `name`, `version` (a semantic version), `source` (`library`) and `fingerprint` (`sha256:` followed by 64 lowercase hexadecimal digits); it SHALL read the file as it reads the rest of the configuration, so that CRLF line endings and a byte-order mark count for nothing, and SHALL report as a `config.invalid` error any other key or value, and a second entry with the same kind and name. Without the file there are no pins.

Only `bondstone update` writes the file. Its hint for a file that cannot be read says to delete it and run `bondstone update`, as after a merge conflict in it.

#### Scenario: CRLF and a byte-order mark read alike

- GIVEN two copies of a repository whose profile extends `starter@^1.0` from the library of this repository, one with `.bondstone/pins.yaml` as `bondstone update` wrote it, the other with the same file with CRLF line endings and a byte-order mark
- WHEN `bondstone profile check --format json` runs in each
- THEN both outputs are identical, and both exit statuses are 0

#### Scenario: Entries that do not fit

- GIVEN a `.bondstone/pins.yaml` with an entry with `kind: plugin`, one with `fingerprint: md5:0cc175b9`, and two entries for the pack `adr`
- WHEN `bondstone profile check` runs
- THEN it reports three `config.invalid` errors in `.bondstone/pins.yaml`: at `plugin`, at `md5:0cc175b9`, and at the second entry for `adr`; and the exit status is 2

#### Scenario: A merge conflict

- GIVEN a `.bondstone/pins.yaml` that holds the lines `<<<<<<< HEAD`, `=======` and `>>>>>>> other` of a merge conflict
- WHEN `bondstone profile check` runs
- THEN it reports `config.invalid` at `.bondstone/pins.yaml`, with a hint that says to delete the file and run `bondstone update`, and the exit status is 2

### REQ-CMP-006: Require a pin for every component from outside the repository

status: active

Every component that bondstone takes from the installed library SHALL have a pin of its kind and name whose version every range that names the component accepts; otherwise bondstone SHALL report a `config.invalid` error at each entry that names the component, saying that the component is not pinned, or that it is pinned at a version that the entry does not accept, and that `bondstone update` pins it; the diagnostic offers no fix, since what the repository takes from outside is for its user to decide. A pin of a component that bondstone does not take from the library is not reported.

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

- GIVEN a valid repository whose `.bondstone/pins.yaml` also pins a pack `old` that nothing names, and the pack `adr`, which the repository holds in `.bondstone/packs/adr/`
- WHEN `bondstone profile check` runs
- THEN it reports nothing about the pins, and the exit status is 0

### REQ-CMP-007: Verify pinned components offline

status: active

Every command but `bondstone update` SHALL compare each component that it takes from the installed library with its pin before it reports anything about the configuration, and SHALL stop with an environment error when the library does not hold a pinned component, or holds it at another version or with another fingerprint; the error names each such component with its pinned version and what is installed, says to install a library that holds the pinned versions or, if the user agrees to move the pins, to run `bondstone update`, and nothing else is reported. It uses no network.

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

### REQ-CMP-008: Pin what the repository takes from the library

status: active

`bondstone update` SHALL pin every component that the configuration takes from the installed library, at the version and with the fingerprint that is installed; move each pin whose component is installed at another version or with another fingerprint; remove each pin of a component that it no longer takes from the library; write one line for each pin it changes and a last line that counts the pins it pinned, moved, removed and left unchanged; and write `.bondstone/pins.yaml` only when a pin changed, deleting the file when no pin is left. It uses no network.

The file starts with the line `# Written by bondstone update. Do not edit: run bondstone update.`, then `pins:`, then one entry per pin, sorted by kind, packs, then bridges, then adapters, then presets, and then by name, each entry with the keys `kind`, `name`, `version`, `source` and `fingerprint` in this order, one per line.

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

### REQ-CMP-009: Limit an update to named components

status: active

`bondstone update <name>...` SHALL change only the pins of the components with those names, of any kind, and leave every other pin as it is; when a name is neither that of a component that the configuration takes from the installed library nor that of a pin, it SHALL refuse, say so, change no file, and end with exit status 1.

#### Scenario: Only what is named

- GIVEN the repository of *The first pins* of REQ-CMP-008 after its update, and the library installed again with a word changed in the templates of both the pack `adr` and the pack `capability`
- WHEN `bondstone update adr` runs
- THEN it writes `moved pack adr 1.0.0, content changed` and `Pins: 0 pinned, 1 moved, 0 unpinned, 3 unchanged.`, leaves the pin of `capability` as it was, and the exit status is 0; `bondstone profile check` then says that the pack `capability` differs from its pin, and its exit status is 3

#### Scenario: A name that nothing has

- GIVEN the same repository
- WHEN `bondstone update adrr` runs
- THEN it says that no component from the installed library and no pin is named `adrr`, leaves `.bondstone/pins.yaml` as it was, and the exit status is 1

### REQ-CMP-010: Verify the pins without moving them

status: active

`bondstone update --restore` SHALL verify that every component that the configuration takes from the installed library is installed as it is pinned, as other commands do before they run, change no file, and end with exit status 0 when it is, saying how many components it verified; it takes no names.

It is meant for CI, before the check: an installed library is installed by its own package manager, and bondstone only verifies it.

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

### REQ-CMP-011: Leave the pins alone when the configuration is wrong

status: active

`bondstone update` SHALL first check the configuration as `bondstone profile check` does, apart from the problems that it resolves itself: a component from the library that is not pinned, a pin at a version that is not accepted, and a pinned component that is not installed or differs from its pin; when anything else is wrong, it SHALL report the errors as `bondstone profile check` does, change no file, and end with exit status 2.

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

#### Scenario: A new file

- GIVEN a repository without `.bondstone/pins.yaml` whose profile extends `starter@^1.0` from the library of this repository
- WHEN `bondstone update` runs
- THEN `.bondstone/pins.yaml` has no byte-order mark and no CR

### REQ-CMP-013: List the components

status: active

`bondstone packs` SHALL list every pack, bridge, adapter and preset that it finds in the repository's own folders and in the installed library, one line per copy, with its kind, its name, its version, where it lies, and its state: in use, available, or pinned but not installed; for a copy in use from the library also whether it is pinned, not pinned, or differs from its pin. It SHALL first say which library it read, or that none is installed and where it looked. It changes no file, reports no problem of the configuration, and ends with exit status 0 unless it cannot run.

A copy is in use when the profile or a preset it extends names it and it is the copy that is taken, as far as the profile and the presets can be read.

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

#### Scenario: A configuration with errors

- GIVEN the library of this repository installed, and a profile with `packs: [adr@^1.0]` and an unknown key
- WHEN `bondstone packs` runs
- THEN it lists the library's `adr` as in use and not pinned, reports no diagnostic, and the exit status is 0
