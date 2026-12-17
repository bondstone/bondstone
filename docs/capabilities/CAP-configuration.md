---
id: CAP-configuration
type: capability
title: Configuration
status: active
owner: Adam Dworzyński
code: CFG
depends-on: [CAP-output]
constrained-by: [ADR-001, ADR-002, ADR-003, ADR-010, ADR-011, ADR-012, ADR-013, ADR-014, ADR-015, ADR-016, ADR-017, ADR-018, ADR-019, ADR-020, ADR-021, ADR-022, ADR-023, ADR-026, ADR-027, ADR-030, ADR-032, ADR-037, ADR-049]
---

## Purpose

Bondstone reads a repository's rules from its own configuration: the profile, the presets it extends, and the packs, bridges and adapters they name, with their types, links, rules, views and templates. It reads them into one model and reports everything in them that is wrong, each problem with its place and what was expected, so that the owner of the rules can fix them all in one go. Presets share standards across repositories; severities in layers and locks say how strict each rule is, and waivers drop the violations of one rule for a while, with a reason and an expiry date. The same files give the same model and the same report on every machine, whatever their line endings.

## Requirements

### REQ-CFG-001: Find the profile

status: active

Bondstone SHALL read its configuration from `.bondstone/profile.yaml` at the root of the git working tree that holds the folder it runs in, or the folder that `-C` names, and from no other profile; outside a git working tree, or without that file, it cannot run.

A folder inside the repository that holds a profile of its own, such as an example or a fixture, is another repository, and is never read as part of this one.

#### Scenario: Run from a subfolder

- GIVEN a git repository with a valid profile and a folder `src/app`
- WHEN `bondstone profile check` runs in `src/app`
- THEN it reports on the profile at the root of the repository, and the exit status is 0

#### Scenario: Run with -C

- GIVEN the same repository
- WHEN `bondstone profile check -C <repository>/src/app` runs in a folder outside it
- THEN the output is the same as when it runs in `src/app`

#### Scenario: No profile

- GIVEN a git repository without `.bondstone/profile.yaml`
- WHEN `bondstone profile check` runs
- THEN it says that `.bondstone/profile.yaml` is missing at the root of the repository, and the exit status is 3

#### Scenario: Outside a git working tree

- GIVEN a folder that holds `.bondstone/profile.yaml` and lies in no git working tree
- WHEN `bondstone profile check` runs there
- THEN it says that it runs outside a git working tree, and the exit status is 3

#### Scenario: A nested profile is another repository

- GIVEN a repository with a valid profile, and `example/.bondstone/profile.yaml` that names a pack which does not exist
- WHEN `bondstone profile check` runs in `example/`
- THEN it reports nothing about `example/`, and the exit status is 0

### REQ-CFG-002: Read configuration as UTF-8 text with any line ending

status: active

Bondstone SHALL read the profile, every manifest and every template as UTF-8, ignore a byte-order mark at the start of a file, and read every line ending as LF, so that a file with CRLF line endings or a byte-order mark gives the same model, the same diagnostics and the same places as its copy with LF line endings and none; a file that is not valid UTF-8 is a configuration error.

A byte-order mark is not counted as a column, and CR is never part of a value, also not inside a value that spans lines.

#### Scenario: CRLF and a byte-order mark read alike

- GIVEN two repositories with the same profile, packs, bridges and templates, one with LF line endings and no byte-order mark, the other with CRLF line endings and a byte-order mark in every one of these files
- WHEN `bondstone profile check --format json` runs in each
- THEN both outputs are identical, and both exit statuses are 0

#### Scenario: Places do not move

- GIVEN the same two repositories, each with an unknown key at line 9, column 3 of the manifest of a pack
- WHEN `bondstone profile check` runs in each
- THEN both report the key at line 9, column 3, with the same message

#### Scenario: Mixed line endings in a value that spans lines

- GIVEN a pack manifest whose lines end alternately in LF and CRLF, with a folded `description` over four lines, and its copy with LF only
- WHEN `bondstone profile check --format json` runs on each
- THEN both outputs are identical, and both exit statuses are 0

#### Scenario: Not UTF-8

- GIVEN a pack manifest whose `description` holds the byte 0xE9, an é in Latin-1
- WHEN `bondstone profile check` runs
- THEN it reports `config.invalid` at that manifest, saying that the file is not UTF-8, and the exit status is 2

#### Scenario: UTF-16 with a byte-order mark

- GIVEN a profile saved in UTF-16LE with its byte-order mark
- WHEN `bondstone profile check` runs
- THEN it reports `config.invalid` at `.bondstone/profile.yaml`, saying that the file is not UTF-8, and the exit status is 2

### REQ-CFG-003: See configuration files as git does

status: active

Bondstone SHALL treat a configuration file or folder that the repository's own `.gitignore` files ignore and git does not track as absent, and SHALL ignore nothing because of a user's global excludes file or `.git/info/exclude`; it SHALL match the folders and files of components by their paths exactly as git records them, case included, SHALL match the patterns of `.gitignore` files case included too, whatever git's `core.ignorecase` says, and SHALL never follow a symbolic link, which counts as a file that holds a path.

#### Scenario: Ignored and not tracked

- GIVEN a profile that names `adr@^1.0`, a `.gitignore` that holds `.bondstone/packs/adr/`, and that folder present but not tracked
- WHEN `bondstone profile check` runs
- THEN it reports `config.invalid` at the profile's entry `adr@^1.0`, saying that `.bondstone/packs/adr/pack.yaml` is missing, and the exit status is 2

#### Scenario: Tracked although ignored

- GIVEN the same repository after `git add -f .bondstone/packs/adr`
- WHEN `bondstone profile check` runs
- THEN the exit status is 0

#### Scenario: Other excludes do not count

- GIVEN a profile that names `adr@^1.0`, the pack's folder not tracked, and both `.git/info/exclude` and the file that `core.excludesFile` names listing `.bondstone/packs/adr/`
- WHEN `bondstone profile check` runs
- THEN the exit status is 0

#### Scenario: Case counts

- GIVEN a profile that names `adr@^1.0` and the pack in the folder `.bondstone/packs/Adr/`
- WHEN `bondstone profile check` runs, also on a file system that ignores case
- THEN it reports that `.bondstone/packs/adr/pack.yaml` is missing, and the exit status is 2

#### Scenario: Ignore patterns match case exactly

- GIVEN a profile that names `adr@^1.0`, the pack's folder `.bondstone/packs/adr/` not tracked, a `.gitignore` that holds `.bondstone/packs/ADR/`, and git's `core.ignorecase` set to `true`, as git sets it on a file system that ignores case
- WHEN `bondstone profile check` runs
- THEN the exit status is 0

#### Scenario: A component folder that is a symbolic link

- GIVEN a profile that names `adr@^1.0`, and `.bondstone/packs/adr` a symbolic link to a folder that holds a valid pack
- WHEN `bondstone profile check` runs
- THEN it reports that `.bondstone/packs/adr` is a symbolic link, which bondstone does not follow, and the exit status is 2

#### Scenario: A manifest that is a symbolic link

- GIVEN `.bondstone/packs/adr/pack.yaml` a symbolic link to a valid manifest elsewhere in the repository
- WHEN `bondstone profile check` runs
- THEN it reports `config.invalid` at `.bondstone/packs/adr/pack.yaml`, saying that it is a symbolic link, and the exit status is 2

### REQ-CFG-004: Report every problem of the configuration in one run

status: active

Bondstone SHALL report every problem of the configuration that it finds in one run, each as a `config.invalid` error that names its place and says what was found and what was expected, SHALL go on with the other files after a file that cannot be read or parsed, and SHALL NOT report a problem that follows only from another one it reports.

#### Scenario: Problems in several files

- GIVEN a pack whose manifest is not valid YAML, another pack with an unknown key, and a bridge with a link that has no `inverse`
- WHEN `bondstone profile check` runs
- THEN it reports three `config.invalid` errors, one in each file, and the exit status is 2

#### Scenario: Several problems in one file

- GIVEN a pack with an unknown key in each of two of its types
- WHEN `bondstone profile check` runs
- THEN it reports two `config.invalid` errors, one at each key

#### Scenario: What was expected

- GIVEN a type whose line 12 is `statuses: draft` inside its `lifecycle`
- WHEN `bondstone profile check` runs
- THEN the error at line 12 says that a list of statuses was expected and text was found

#### Scenario: No problem that follows from another

- GIVEN a pack `adr` whose manifest is not valid YAML, and a bridge that requires `adr@^1.0` and links to its type `adr`
- WHEN `bondstone profile check` runs
- THEN it reports only the manifest of `adr`, and nothing about the bridge

### REQ-CFG-005: Read YAML as each key expects

status: active

Bondstone SHALL read each configuration file as one YAML 1.2 document and take each value as its key expects: text exactly as written, a boolean only as `true` or `false`, a number only as a decimal integer, a date as `YYYY-MM-DD` with or without quotes, and a version as a semantic version; it SHALL report as a configuration error an unknown key, a duplicate key, an anchor, an alias, a merge key (`<<`), a tag, a second document in the file, and a value that is not what its key expects.

#### Scenario: Text stays as written

- GIVEN a text field with `values: [1.0, on, 2026-12-31]` and `default: on`
- WHEN `bondstone profile check` runs
- THEN it reports nothing about the field

#### Scenario: Booleans are true or false

- GIVEN a field with `required: yes`
- WHEN `bondstone profile check` runs
- THEN it reports that `true` or `false` was expected

#### Scenario: Numbers are decimal integers

- GIVEN a link with `min: 0x10` and `max: 1.5`
- WHEN `bondstone profile check` runs
- THEN it reports two errors, each saying that a decimal integer was expected

#### Scenario: Dates

- GIVEN two date fields with `default: 2026-12-31` and `default: "2026-12-31"`, and a third with `default: 31.12.2026`
- WHEN `bondstone profile check` runs
- THEN it reports only the third, saying that a date `YYYY-MM-DD` was expected

#### Scenario: An unknown key

- GIVEN a type with the key `descripton`
- WHEN `bondstone profile check` runs
- THEN the error names `descripton` and lists the keys that a type may have

#### Scenario: A duplicate key

- GIVEN a pack manifest with `types:` on line 5 and again on line 40
- WHEN `bondstone profile check` runs
- THEN it reports a duplicate key at line 40

#### Scenario: Anchors, aliases, merge keys and tags

- GIVEN four pack manifests, one with an anchor `&base`, one with an alias `*base`, one with a merge key `<<`, and one with a tag `!text`
- WHEN `bondstone profile check` runs
- THEN it reports one error in each, naming what it found

#### Scenario: A second document

- GIVEN a pack manifest with a line `---` followed by a second YAML document
- WHEN `bondstone profile check` runs
- THEN it reports that a file holds one document only

### REQ-CFG-006: Read the profile

status: active

The profile SHALL have `engine`, a range of engine versions, and `target`, the name of the target branch, and MAY have `extends` (references to presets, in the order they are applied), `packs`, `bridges` and `adapters` (references to components), `sources` (git sources, REQ-CMP-014), `managed` (folders), `not-documents` (globs), `code` with `include` and `exclude` (globs) and `comments` (a list of entries with `files`, a glob, and `marks`, a list of comment marks that are not empty), `roles` (a map from a role to types), `rules`, `views`, `severities` (REQ-CFG-033), `waivers` (REQ-CFG-035) and `adopted`, the full id of a commit, 40 or 64 lowercase hexadecimal digits (REQ-ADO-001); any other key is a configuration error.

The profile's own rules and views are named `profile/<name>`.

#### Scenario: The smallest profile

- GIVEN a profile with only an `engine` range that accepts the running engine and `target: main`
- WHEN `bondstone profile check` runs
- THEN the exit status is 0

#### Scenario: No target

- GIVEN a profile without `target`
- WHEN `bondstone profile check` runs
- THEN it reports that `target` is required, and the exit status is 2

#### Scenario: A key this engine does not read

- GIVEN a profile with `plugins: [team]`
- WHEN `bondstone profile check` runs
- THEN it reports `plugins` as an unknown key of the profile, and the exit status is 2

#### Scenario: Adapters

- GIVEN a profile with `adapters: [tracker@^1.0]`, and a valid adapter in `.bondstone/adapters/tracker/`
- WHEN `bondstone profile check` runs
- THEN it reports nothing, and the exit status is 0

#### Scenario: Comment marks

- GIVEN a profile whose `code.comments` holds `{files: "**/*.sql", marks: ["--"]}`, an entry without `marks`, and an entry with `marks: [""]`
- WHEN `bondstone profile check` runs
- THEN it reports the second and the third entry only

#### Scenario: The adoption commit

- GIVEN a profile with `adopted: 3f9c2d4e7a1b0c5d6e8f9a0b1c2d3e4f5a6b7c8d`, and a copy with `adopted: 3f9c2d4`
- WHEN `bondstone profile check` runs in each
- THEN the first reports nothing; the second reports `config.invalid` at `3f9c2d4`, saying that `adopted` takes the full id of a commit, and the exit status is 2

### REQ-CFG-007: Run only on an engine that the profile accepts

status: active

When the profile's `engine` range does not accept the running engine's version, bondstone SHALL stop with an environment error that names the range and the running version, and report nothing else; a range that cannot be read is a configuration error.

#### Scenario: An engine that is not accepted

- GIVEN a profile with `engine: ">=99.0"`
- WHEN `bondstone profile check` runs
- THEN it says that the profile accepts `>=99.0` and names the running version, and the exit status is 3

#### Scenario: A range that cannot be read

- GIVEN a profile with `engine: one`
- WHEN `bondstone profile check` runs
- THEN it reports `config.invalid` at `engine`, and the exit status is 2

### REQ-CFG-008: Read references to components

status: active

Bondstone SHALL read each entry of the `extends`, `packs`, `bridges` and `adapters` of the profile and of a preset, and of a bridge's `requires.packs` and `requires.bridges`, as `name@range`, where a range is one or more comparators separated by commas: `^X.Y` (at least X.Y.0 and below the next major version, or below the next minor version when X is 0), `~X.Y` (at least X.Y.0 and below the next minor version), `=X.Y.Z`, `>`, `>=`, `<`, `<=`, and `*` for any version, with missing parts of a version read as 0; an entry without a range, with a range that cannot be read, or naming a component that the same list names already is a configuration error.

#### Scenario: No range

- GIVEN a profile with `packs: [adr]` and `adapters: [speckit]`
- WHEN `bondstone profile check` runs
- THEN it reports that `adr@<range>` and `speckit@<range>` were expected

#### Scenario: A range that cannot be read

- GIVEN a profile with `packs: [adr@1.x]`
- WHEN `bondstone profile check` runs
- THEN it reports the range `1.x`

#### Scenario: Named twice

- GIVEN a profile with `packs: [adr@^1.0, adr@^1.1]`
- WHEN `bondstone profile check` runs
- THEN it reports the second entry as naming `adr` again

#### Scenario: Comparators combine

- GIVEN a profile with `packs: ["adr@>=1.0, <1.5"]`
- WHEN `bondstone profile check` runs with the pack at version 1.4.2, and again at version 1.5.0
- THEN the first run reports nothing, and the second reports that 1.5.0 is not accepted by `>=1.0, <1.5`

#### Scenario: Caret below 1.0

- GIVEN a profile with `packs: [notes@^0.3]`
- WHEN `bondstone profile check` runs with the pack at version 0.3.9, and again at 0.4.0
- THEN the first run reports nothing, and the second reports that 0.4.0 is not accepted

### REQ-CFG-009: Load the components that the profile names

status: active

Bondstone SHALL load each pack, bridge, adapter and preset that the profile or a preset it extends names, with its manifest `pack.yaml`, `bridge.yaml`, `adapter.yaml` or `preset.yaml`, from the repository's `.bondstone/packs/<name>/`, `.bondstone/bridges/<name>/`, `.bondstone/adapters/<name>/` or `.bondstone/presets/<name>/`, from a git source, or from the installed library, as REQ-CMP-002 says; SHALL report at the entry that names it a component whose manifest none of these places holds, or whose version its range does not accept; and SHALL read no component that neither the profile nor a preset it extends names. The result does not depend on the order of the lists `packs`, `bridges` and `adapters`, except for the place of an entry in them.

#### Scenario: A missing component

- GIVEN a profile with `packs: [discovery@^1.0]` and no folder `.bondstone/packs/discovery/`
- WHEN `bondstone profile check` runs
- THEN it reports `config.invalid` at that entry, naming `.bondstone/packs/discovery/pack.yaml` and saying that neither the repository nor the installed library holds the pack `discovery`, or that no library is installed, and the exit status is 2

#### Scenario: A missing adapter

- GIVEN a profile with `adapters: [jira@^1.0]` and no folder `.bondstone/adapters/jira/`
- WHEN `bondstone profile check` runs
- THEN it reports `config.invalid` at that entry, naming `.bondstone/adapters/jira/adapter.yaml`, and the exit status is 2

#### Scenario: A folder without its manifest

- GIVEN a profile that names `adr@^1.0`, and `.bondstone/packs/adr/` with a template and a `bridge.yaml` but no `pack.yaml`
- WHEN `bondstone profile check` runs
- THEN it reports that `.bondstone/packs/adr/pack.yaml` is missing

#### Scenario: A version that is not accepted

- GIVEN a profile that names `adr@^1.0`, and the pack `adr` at version 2.0.0
- WHEN `bondstone profile check` runs
- THEN it reports at that entry that 2.0.0 is not accepted by `^1.0`

#### Scenario: Components that are not named are not read

- GIVEN a valid profile, and `.bondstone/packs/broken/pack.yaml`, which is not valid YAML and which the profile does not name
- WHEN `bondstone profile check` runs
- THEN it reports nothing about `broken`, and the exit status is 0

#### Scenario: Order does not matter

- GIVEN two copies of a repository whose profiles name the same packs, bridges and adapters in different orders, with problems in those components and none at an entry of the profile
- WHEN `bondstone profile check --format json` runs in each
- THEN both outputs are identical

### REQ-CFG-010: Require version, engine and description in every manifest

status: active

Every pack, bridge, adapter and preset manifest SHALL have `version`, a semantic version `MAJOR.MINOR.PATCH`, `engine`, a range that accepts the running engine, and `description`, text that is not empty; a pack may also have `types`, `links`, `rules` and `views`, a bridge `requires`, `roles`, `links`, `rules` and `views`, an adapter the keys of REQ-ADP-001, and a preset `extends`, `packs`, `bridges`, `adapters`, `rules`, `severities` and `locks`, and nothing else.

#### Scenario: A version that is not semantic

- GIVEN a pack with `version: 1.0`
- WHEN `bondstone profile check` runs
- THEN it reports that a semantic version such as `1.0.0` was expected

#### Scenario: A component made for another engine

- GIVEN a pack with `engine: ">=99.0"`, and an adapter with the same
- WHEN `bondstone profile check` runs
- THEN it reports `config.invalid` at the `engine` of each, naming the running version, and the exit status is 2

#### Scenario: No description

- GIVEN a bridge without `description`
- WHEN `bondstone profile check` runs
- THEN it reports that `description` is required

#### Scenario: A bridge defines no types

- GIVEN a bridge with a key `types`
- WHEN `bondstone profile check` runs
- THEN it reports `types` as a key that a bridge does not have

### REQ-CFG-011: Accept only well-formed names

status: active

Bondstone SHALL accept as the name of a component, type, field, status, link, inverse, role, rule or view only lowercase ASCII letters, digits and `-`, starting with a letter, SHALL refuse a name that YAML 1.1 or YAML 1.2 can read as a boolean or a null, which are `y`, `n`, `yes`, `no`, `true`, `false`, `on`, `off` and `null`, and SHALL refuse `profile` and `bondstone` as names of components.

A name means the same to every YAML parser, whichever version of YAML it follows, so a status `no` never reaches a tool as `false`.

#### Scenario: Names that are not well-formed

- GIVEN a pack with a type `Decision`, a status `in_progress` and a field `2fa`
- WHEN `bondstone profile check` runs
- THEN it reports three errors, one at each name, each saying what a name may hold

#### Scenario: Names that YAML can read as something else

- GIVEN a pack `adr` with a lifecycle whose `statuses` are `[open, yes, no]`, a field `on`, a link `null` and a rule `off`, and a profile with `packs: [adr@^1.0, "true@^1.0"]` and a valid pack in `.bondstone/packs/true/`
- WHEN `bondstone profile check` runs
- THEN it reports six errors, at `yes`, `no`, `on`, `null`, `off` and `true@^1.0`, each saying that YAML can read the name as a boolean or a null, and the exit status is 2

#### Scenario: A reserved component name

- GIVEN a profile with `packs: [profile@^1.0]` and a valid pack in `.bondstone/packs/profile/`
- WHEN `bondstone profile check` runs
- THEN it reports that `profile` is reserved

### REQ-CFG-012: Read the types of a pack

status: active

Each type of a pack SHALL have a `description` that is not empty and an `id` pattern, and either a `path`, which makes it a document type, or `item-of`, `section` and `heading`, which make it an item type; a document type MAY have `fields`, `sections` (a list of distinct heading texts) and `traits`, and any other key is a configuration error.

#### Scenario: Neither path nor item-of

- GIVEN a type with `description` and `id` only
- WHEN `bondstone profile check` runs
- THEN it reports that `path` or `item-of` was expected

#### Scenario: Both path and item-of

- GIVEN a type with both `path` and `item-of`
- WHEN `bondstone profile check` runs
- THEN it reports that a type has one of them only

#### Scenario: A section twice

- GIVEN a type with `sections: [Context, Context]`
- WHEN `bondstone profile check` runs
- THEN it reports the second `Context`

### REQ-CFG-013: Read id patterns

status: active

An id pattern SHALL be literal text with no placeholders but `{n}` or `{n:K}` (a number with at least K digits, K being 1 or more), `{slug}`, `{<field>}` for a required field of the type, and, in an item type only, `{document.<field>}` for a required field of its document type; any other placeholder, and a brace that opens no placeholder or closes none, is a configuration error.

#### Scenario: Valid patterns

- GIVEN types with the ids `ADR-{n:3}`, `CAP-{slug}`, `"{version}"` with a required field `version`, and an item type with `REQ-{document.code}-{n:3}` whose document type has a required field `code`
- WHEN `bondstone profile check` runs
- THEN it reports nothing about them

#### Scenario: A field that is not required

- GIVEN a type with the id `NOTE-{date}` and a field `date` that is not required
- WHEN `bondstone profile check` runs
- THEN it reports that `{date}` needs a required field

#### Scenario: Placeholders that do not fit

- GIVEN a document type with the id `X-{document.code}`, one with `X-{n:0}`, one with `X-{author}`, and one with `X-{n`
- WHEN `bondstone profile check` runs
- THEN it reports one error at each id

### REQ-CFG-014: Read path patterns

status: active

A path pattern SHALL be relative to the root of the repository, use `/` between folders, end in `.md`, and hold no placeholders but `{id}` and `{slug}`.

#### Scenario: A valid path

- GIVEN a type with `path: docs/adr/{id}-{slug}.md`
- WHEN `bondstone profile check` runs
- THEN it reports nothing about the path

#### Scenario: Paths that do not fit

- GIVEN types with the paths `docs/adr/{id}.txt`, `docs\adr\{id}.md` and `docs/{date}/{id}.md`
- WHEN `bondstone profile check` runs
- THEN it reports one error at each path, saying what was expected

### REQ-CFG-015: Read fields

status: active

A field SHALL have no keys but `type` (`text`, the default, `date`, `integer`, `boolean` or `version`), `required` and `many` (booleans), `values` (a list of values of its type), `pattern` (for text only), `default` (a value of its type, among its `values` when it has them, or `today` for a date) and `description`; a type SHALL NOT declare the reserved fields `id`, `type`, `title`, `status` and `owner`, and no name SHALL be both a field and a link, or a link and an inverse, of the same type.

Two components may each declare a link of the same name from the same type; documents say which one they mean.

#### Scenario: An unknown field type

- GIVEN a field with `type: number`
- WHEN `bondstone profile check` runs
- THEN it reports that `text`, `date`, `integer`, `boolean` or `version` was expected

#### Scenario: A reserved field

- GIVEN a type that declares a field `status`
- WHEN `bondstone profile check` runs
- THEN it reports that `status` is reserved

#### Scenario: Defaults and values

- GIVEN a field with `values: [low, high]` and `default: medium`, a text field with `default: today`, an integer field with `values: [1, two]`, and an integer field with a `pattern`
- WHEN `bondstone profile check` runs
- THEN it reports four errors, at `medium`, `today`, `two` and `pattern`

#### Scenario: A field and a link of the same name

- GIVEN the pack `capability` with a field `constrained-by` on its type `capability`, and the bridge `adr-capability`, whose link `constrained-by` goes from `capability`
- WHEN `bondstone profile check` runs
- THEN it reports the clash at the bridge's link `constrained-by`

#### Scenario: A field named like an inverse

- GIVEN the pack `adr` with a field `constrains` on its type `adr`, and the bridge `adr-capability`, whose link to `adr` has the inverse `constrains`
- WHEN `bondstone profile check` runs
- THEN it reports the clash at the bridge's `inverse`

#### Scenario: Two links of the same name

- GIVEN two bridges in use that each declare a link `implements` from the type `command`
- WHEN `bondstone profile check` runs
- THEN it reports nothing about them

### REQ-CFG-016: Read item types

status: active

An item type SHALL name under `item-of` a document type of the same pack, under `section` the text of the level-2 heading that holds its items, and under `heading` a pattern that starts with 2 to 6 `#` and a space and holds `{id}` and `{title}` once each and no other placeholder; it SHALL have no `path` and no `sections`, and of the traits only `lifecycle`, `finished`, `code-traceable` and `indexed`.

#### Scenario: item-of names no document type

- GIVEN an item type whose `item-of` names a type the pack does not have, and another whose `item-of` names an item type
- WHEN `bondstone profile check` runs
- THEN it reports both

#### Scenario: Headings that do not fit

- GIVEN item types with the headings `"# {id}: {title}"`, `"### {id}"` and `"####### {id}: {title}"`
- WHEN `bondstone profile check` runs
- THEN it reports one error at each heading

#### Scenario: A trait that items do not have

- GIVEN an item type with `owned: true`
- WHEN `bondstone profile check` runs
- THEN it reports that an item type has no trait `owned`

### REQ-CFG-017: Read lifecycles and derived statuses

status: active

A `lifecycle` SHALL have `statuses`, a list of distinct status names that is not empty, and MAY have `new` and `steps`, whose keys and targets are statuses of that list, and, in an item type only, `default`, one of those statuses; a `derived-status` SHALL be a list of entries with `status` and `when`, where `when` is `exists: <file>` or `tasks-done: <file>`, and SHALL NOT be used together with `lifecycle`. Wherever a type's own declaration names a status that the type does not have, that is a configuration error.

#### Scenario: A status that the lifecycle does not have

- GIVEN a lifecycle with `statuses: [proposed, accepted]`, `new: [approved]` and `steps: {proposed: [done]}`
- WHEN `bondstone profile check` runs
- THEN it reports `approved` and `done`, each with the statuses of the lifecycle

#### Scenario: No statuses, or one twice

- GIVEN one lifecycle with `statuses: []` and another with `statuses: [open, open]`
- WHEN `bondstone profile check` runs
- THEN it reports both

#### Scenario: A default status on a document type

- GIVEN a document type whose lifecycle has `default: draft`
- WHEN `bondstone profile check` runs
- THEN it reports that only an item type has a default status

#### Scenario: Derived status

- GIVEN a type with `derived-status: [{status: done, when: {tasks-done: tasks.md}}, {status: ready, when: {done: plan.md}}]`, and another type with both `lifecycle` and `derived-status`
- WHEN `bondstone profile check` runs
- THEN it reports `done:` as expecting `exists` or `tasks-done`, and the second type as having both

### REQ-CFG-018: Read the other traits

status: active

Bondstone SHALL accept no traits but `lifecycle`, `derived-status`, `finished`, `owned`, `immutable`, `supersedable`, `code-traceable` and `indexed`, where `finished` lists statuses of the type, which has a lifecycle or a derived status; `owned` and `indexed` are `true`; `immutable` MAY have `statuses` of the type and `fields` that the type has; `supersedable` has `link`, a link of the same pack from the type to the type, and `status`, a status of the type; and `code-traceable` MAY have `needs-code` and `retired`, statuses of the type that do not overlap, and `severity`, one of `error`, `warn`, `info` and `ignore`.

The fields a type has are those it declares, `title`, `status` when it has a lifecycle, and `owner` when it is owned.

#### Scenario: An unknown trait

- GIVEN a type with the trait `versioned`
- WHEN `bondstone profile check` runs
- THEN it reports `versioned` and lists the traits

#### Scenario: Finished without statuses

- GIVEN a type with `finished: [done]` and neither a lifecycle nor a derived status
- WHEN `bondstone profile check` runs
- THEN it reports that `finished` needs statuses

#### Scenario: Settings that do not fit

- GIVEN a type with `owned: false`, `immutable: {fields: [reviewer]}` without a field `reviewer`, `supersedable` whose `link` goes to another type, and `code-traceable: {needs-code: [active], retired: [active], severity: fatal}`
- WHEN `bondstone profile check` runs
- THEN it reports one error at each of `false`, `reviewer`, the `link`, the overlapping `active` and `fatal`

### REQ-CFG-019: Read links

status: active

A link SHALL have `description`, `from`, `to` and `inverse`, a name, and MAY have `min` and `max`, integers of 0 or more with `min` not above `max`; `from` and `to` SHALL each be a type, `{role: <role>}`, or a list of these, where a pack names only its own types, a bridge only types of the packs it requires, and a role is one that some type has.

#### Scenario: No inverse

- GIVEN a link without `inverse`
- WHEN `bondstone profile check` runs
- THEN it reports that `inverse` is required

#### Scenario: min above max

- GIVEN a link with `min: 2` and `max: 1`
- WHEN `bondstone profile check` runs
- THEN it reports that `min` is above `max`

#### Scenario: A type that the component cannot name

- GIVEN the pack `cli` with a link to the type `capability`, and a bridge that requires only `cli` with a link to `capability`
- WHEN `bondstone profile check` runs, with the pack `capability` in use
- THEN it reports both links, each saying which types it may name

#### Scenario: A role that no type has

- GIVEN a bridge with a link `from: {role: change}`, and no bridge and no profile that gives the role `change` to a type
- WHEN `bondstone profile check` runs
- THEN it reports that no type has the role `change`

### REQ-CFG-020: Read bridges

status: active

A bridge SHALL be used only together with the packs and bridges it lists under `requires`, in versions their ranges accept, and only where some type has each role it lists there; its `roles` SHALL map a role to types of the packs it requires; and the role assignments of all bridges, adapters and the profile add up.

#### Scenario: A required pack that is not used

- GIVEN a profile that names the bridge `adr-capability@^1.0` but not the pack `adr`
- WHEN `bondstone profile check` runs
- THEN it reports at the bridge's `requires` entry `adr@^1.0` that the profile does not use `adr`

#### Scenario: A required pack in another version

- GIVEN a bridge that requires `adr@^2.0`, and the pack `adr` in use at version 1.0.0
- WHEN `bondstone profile check` runs
- THEN it reports that 1.0.0 is not accepted by `^2.0`

#### Scenario: A required bridge that is not used

- GIVEN a profile that names `bug-capability@^1.0`, which requires the bridge `change-capability`, but not `change-capability`
- WHEN `bondstone profile check` runs
- THEN it reports that the profile does not use `change-capability`

#### Scenario: A required role that no type has

- GIVEN a profile that names `release-change@^1.0`, which requires the role `change`, and nothing that gives that role to a type
- WHEN `bondstone profile check` runs
- THEN it reports that no type has the role `change`

#### Scenario: The profile gives the role

- GIVEN the same profile with `roles: {change: [incident]}`, where `incident` is a type of a pack in use
- WHEN `bondstone profile check` runs
- THEN it reports nothing about the role

#### Scenario: An adapter gives the role

- GIVEN the profile of *A required role that no type has* with `adapters: [speckit@^1.0]`, whose type `feature` takes the role `change`
- WHEN `bondstone profile check` runs
- THEN it reports nothing about the role

#### Scenario: A role for a type the bridge does not require

- GIVEN a bridge that requires only `adr` and has `roles: {living-spec: [capability]}`
- WHEN `bondstone profile check` runs, with the pack `capability` in use
- THEN it reports `capability` as a type of a pack the bridge does not require

### REQ-CFG-021: Name types, links, rules and views by component where they are ambiguous

status: active

Where a short name of a type, link, rule or view is declared by more than one of the components in use that it may refer to, bondstone SHALL require it to be written as `<component>/<name>`, and SHALL report a short name that is ambiguous and a qualified name whose component is not in use or does not declare it; two components may declare the same name. Roles are never qualified.

A type named in a pack or an adapter may refer only to that component's own types, one named in a bridge only to the types of the packs it requires, and one named in a preset or the profile to the types of every pack and adapter in use. The rules of a preset are named `<preset>/<rule>`.

#### Scenario: The same type in two packs

- GIVEN the packs `a` and `b` in use, each with a type `note`
- WHEN `bondstone profile check` runs
- THEN it reports nothing about them

#### Scenario: An ambiguous short name

- GIVEN the same packs and a profile with `roles: {change: [note]}`
- WHEN `bondstone profile check` runs
- THEN it reports that `note` is ambiguous and names `a/note` and `b/note`

#### Scenario: A type of a pack and of an adapter

- GIVEN the pack `a` with a type `feature`, and the adapter `speckit` in use, whose type is `feature` too, and a profile with `roles: {living-spec: [feature]}`
- WHEN `bondstone profile check` runs
- THEN it reports that `feature` is ambiguous and names `a/feature` and `speckit/feature`

#### Scenario: A qualified name

- GIVEN the same packs and a profile with `roles: {change: [a/note]}`, and another copy with `roles: {change: [c/note]}`
- WHEN `bondstone profile check` runs in each
- THEN the first reports nothing, and the second reports that no component `c` is in use

### REQ-CFG-022: Read the parts of every rule

status: active

Every rule of a pack, a bridge, a preset or the profile SHALL have a `description` and only the keys of its kind, each written as that kind allows: `kind` is `node` (the default), `exists` or `diff`; `severity` is `error` (the default), `warn`, `info` or `ignore`; `lock` and `known` are booleans; a node rule has `select` and `require`, an existence rule `files` and `require`, and a diff rule `on` and `require` and MAY have `exempt`, a trailer key of letters, digits and `-` that starts with a letter, other than `Known-Violations-Reset` in any case, the key kept for resetting known violations, so that no trailer for a refactoring ever resets them; `hint` and `fix` hold no placeholders but `{node}`, `{document}`, `{file}`, `{target}`, `{link}`, `{field}`, `{section}` and `{status}`; and `fix` starts with `bondstone` and one of the commands `check`, `gen`, `profile check`, `init`, `new`, `status`, `supersede`, `context`, `rules`, `explain`, `graph`, `packs`, `pack test` and `report`, every one of which this engine has, and never `waive`, `update` or `baseline`, since a fix never adds a waiver, moves a pin or records known violations: agents run it without asking.

`require` is one requirement or a list of them. Each is a map with exactly one key that says what it asks, from those of its rule's kind, and no settings but that key's:

- node rules: `link` with `all`, or with `where`, `min` and `max`; `field`; `section`; `text` with `section`; `items` with `where`, `min` and `max`; `document`; `tagged`; `file` with `key` and either `field` or `value`; `any`, a list of requirements;
- existence rules: `document`, a path, with `type`;
- diff rules: `changed` with `min` and `max`; `traced` with `min`; `exists` with `min` and `max`; `linked` with `select` and `link`; `any`, a list of requirements.

A diff rule's `on` is one trigger or a list: `{code: true}`, `{paths: [<glob>, …]}` or `{nodes: <selector>}`, each with an optional `changes`, a list of `added`, `modified` and `deleted`. A selector has no keys but `type`, `role`, `trait` and `status` (a name or a list of names), `finished` and `tagged` (booleans), `fields` (a map from a field to a value or a list of values), `all` and `any` (lists of selectors), `not` (a selector), and, in a diff rule only, `base` (a selector).

#### Scenario: The rules of this repository

- GIVEN this repository's own profile and the presets, packs and bridges it takes, with the library installed from its sources in `library/`
- WHEN `bondstone profile check` runs
- THEN it reports nothing about any rule

#### Scenario: Kind and severity

- GIVEN a rule with `kind: trigger` and another with `severity: off`
- WHEN `bondstone profile check` runs
- THEN it reports both, each with the values allowed

#### Scenario: Keys of another kind

- GIVEN a node rule with `on`, an existence rule with `select`, a node rule with `exempt`, and a node rule without `require`
- WHEN `bondstone profile check` runs
- THEN it reports one error for each

#### Scenario: The key kept for known violations

- GIVEN diff rules with `exempt: Known-Violations-Reset`, `exempt: known-violations-reset` and `exempt: Spec-Impact`
- WHEN `bondstone profile check` runs
- THEN it reports two `config.invalid` errors, at the first two values of `exempt`, each saying that the key is kept for resetting known violations, and nothing about the third; and the exit status is 2

#### Scenario: Requirements that do not fit

- GIVEN node rules with `require: {field: date, tagged: true}`, `require: {link: delivers, section: Highlights}` and `require: {changed: {type: adr}}`
- WHEN `bondstone profile check` runs
- THEN it reports that the first asks two things, that `section` is no setting of `link`, and that `changed` belongs to diff rules

#### Scenario: Selectors

- GIVEN a node rule with `select: {type: adr, colour: red}`, another with `select: {base: {status: accepted}}`, and a diff rule with `on: {nodes: {type: adr, not: {base: {status: accepted}}}}`
- WHEN `bondstone profile check` runs
- THEN it reports `colour` and the `base` of the node rule, and nothing about the diff rule

#### Scenario: Hints and fixes

- GIVEN a rule whose `hint` holds `{owner}`, another with `fix: git commit -m done`, another with `fix: bondstone frobnicate {node}`, and three more with `fix: bondstone waive {node}`, `fix: bondstone update` and `fix: bondstone baseline`
- WHEN `bondstone profile check` runs
- THEN it reports the unknown placeholder `{owner}`, that the second and the third fix name no bondstone command, each with the commands a fix may name, and each of the last three, saying that a fix never adds a waiver, moves a pin or records known violations

#### Scenario: A fix for each command

- GIVEN fourteen rules, each with a fix that names one of the commands `check`, `gen`, `profile check`, `init`, `new`, `status`, `supersede`, `context`, `rules`, `explain`, `graph`, `packs`, `pack test` and `report`
- WHEN `bondstone profile check` runs
- THEN it reports nothing about them

### REQ-CFG-023: Read the parts of every view

status: active

Every view of a pack, a bridge, an adapter or the profile SHALL have `file`, the path of a Markdown file, and `layout`, one of `table`, `tree` and `matrix`, and MAY have `title` and `reverse`, a boolean; a table SHALL have `select`, a selector, and `columns`, a list of names; a tree `select` and `follow`, a list of link or inverse names that is not empty; a matrix `rows` and `columns`, both selectors, and `path`, a list of link or inverse names that is not empty; any other key is a configuration error.

#### Scenario: Layouts

- GIVEN a view with `layout: chart`, and one without `layout`
- WHEN `bondstone profile check` runs
- THEN it reports both, each with the layouts allowed

#### Scenario: Keys of another layout

- GIVEN a table with `follow`, a tree without `follow`, and a matrix whose `columns` is a list of names
- WHEN `bondstone profile check` runs
- THEN it reports one error for each

#### Scenario: The file

- GIVEN a view without `file`, and one with `file: docs/index.txt`
- WHEN `bondstone profile check` runs
- THEN it reports both, saying that the path of a Markdown file was expected

### REQ-CFG-024: Accept only patterns that every implementation reads alike

status: active

Every regular expression in the configuration, the `pattern` of a field, the `pattern` of the title of an adapter's type and the `text` of a rule, SHALL be written in the syntax that RE2, Go and Rust share, without lookaround and without backreferences; a pattern that one of them refuses is a configuration error at its place.

#### Scenario: A valid pattern

- GIVEN a field with `pattern: '^[A-Z][A-Z0-9]{1,5}$'`
- WHEN `bondstone profile check` runs
- THEN it reports nothing about it

#### Scenario: Patterns that not every implementation reads

- GIVEN a field with `pattern: '^(?=A)'`, a rule with `text: '(a)\1'`, and a field with `pattern: '['`
- WHEN `bondstone profile check` runs
- THEN it reports one error at each, naming lookaround, a backreference and the syntax error

### REQ-CFG-025: Keep every path and glob inside the repository

status: active

Every path and glob in the configuration, in `managed`, `not-documents`, `code`, the `path` of a type, the files of a derived status, the paths, globs and files of rules, the `file` of a view and the `file` of a waiver, SHALL be relative, use `/` between folders, and have no `..` part, no backslash and no drive letter, so that it cannot reach outside the repository.

#### Scenario: Paths that leave the repository

- GIVEN a profile with `managed: [../docs]`, a view with `file: /tmp/x.md`, a type with `path: C:/docs/{id}.md`, and a derived status with `exists: ../plan.md`
- WHEN `bondstone profile check` runs
- THEN it reports one error at each, saying that the path leaves the repository

#### Scenario: A backslash

- GIVEN a profile with `not-documents: ['docs\README.md']`
- WHEN `bondstone profile check` runs
- THEN it reports that folders are separated by `/`

### REQ-CFG-026: Read a template for each document type

status: active

A pack SHALL have the file `templates/<type>.md` for each of its document types and no other file in `templates/`, and a template SHALL NOT start with frontmatter, a first line `---` after a byte-order mark, if there is one.

#### Scenario: A missing template

- GIVEN the pack `adr` without `templates/adr.md`
- WHEN `bondstone profile check` runs
- THEN it reports at the declaration of the type `adr` that `.bondstone/packs/adr/templates/adr.md` is missing

#### Scenario: A template for no document type

- GIVEN the pack `capability` with `templates/requirement.md`, for its item type, and `templates/notes.md`
- WHEN `bondstone profile check` runs
- THEN it reports both files

#### Scenario: A template with frontmatter

- GIVEN `templates/adr.md` starting with the lines `---`, `id: x` and `---`, and a copy with CRLF line endings and a byte-order mark
- WHEN `bondstone profile check` runs on each
- THEN both report that a template holds no frontmatter, at line 1

### REQ-CFG-027: Warn about packs that no bridge connects

status: active

When the packs in use, those that the profile and the presets it extends name, form more than one group, bondstone SHALL report one `config.unconnected` warning that names the packs of each group, at the profile's `packs`, or at its `extends` when it names no packs itself; a bridge joins the packs it requires, the packs of the types it gives a role to, and the packs of the types that have a role it requires or names in a link.

#### Scenario: Two packs without a bridge

- GIVEN a profile with `packs: [adr@^1.0, cli@^1.0]` and no bridges
- WHEN `bondstone profile check` runs
- THEN it reports one `config.unconnected` warning that names the groups `adr` and `cli`, and the exit status is 0

#### Scenario: Packs joined by bridges

- GIVEN a profile with the packs `adr`, `capability` and `cli`, and the bridges `adr-capability` and `cli-capability`
- WHEN `bondstone profile check` runs
- THEN it reports no warning

#### Scenario: Packs joined through a role

- GIVEN a profile with the packs `capability`, `bug` and `release`, and the bridges `change-capability`, `bug-capability` and `release-change`, which requires the role `change` that `bug-capability` gives the type `bug`
- WHEN `bondstone profile check` runs
- THEN it reports no warning

#### Scenario: One pack

- GIVEN a profile with one pack and no bridges
- WHEN `bondstone profile check` runs
- THEN it reports no warning

#### Scenario: Packs of a preset

- GIVEN a profile with `extends: [team@^1.0]` and no packs, and the preset `team` with `packs: [adr@^1.0, cli@^1.0]` and no bridges
- WHEN `bondstone profile check` runs
- THEN it reports one `config.unconnected` warning at the profile's `extends` that names the groups `adr` and `cli`, and the exit status is 0

### REQ-CFG-028: Say what was loaded

status: active

When the configuration has no error, `bondstone profile check` SHALL say so and count the presets, packs, bridges, adapters, types, links, rules and views it loaded, the types and views of adapters, the rules of presets and the profile's own rules and views included; with `--format json` these counts are the object `loaded`, with the keys `presets`, `packs`, `bridges`, `adapters`, `types`, `links`, `rules` and `views`.

#### Scenario: One pack

- GIVEN a profile that names only a pack with one type, one link, one rule and one view
- WHEN `bondstone profile check` runs
- THEN the output is the two lines `Configuration is valid: 0 presets, 1 pack, 0 bridges, 0 adapters, 1 type, 1 link, 1 rule, 1 view.` and `0 errors, 0 warnings`, and the exit status is 0

#### Scenario: Counts as data

- GIVEN the same repository
- WHEN `bondstone profile check --format json` runs
- THEN `loaded` is `{"presets": 0, "packs": 1, "bridges": 0, "adapters": 0, "types": 1, "links": 1, "rules": 1, "views": 1}`

#### Scenario: An adapter

- GIVEN the same repository, with `adapters: [speckit@^1.0]` added to its profile, the library of this repository installed, and pins that `bondstone update` wrote
- WHEN `bondstone profile check` runs
- THEN the output is the two lines `Configuration is valid: 0 presets, 1 pack, 0 bridges, 1 adapter, 2 types, 1 link, 1 rule, 2 views.` and `0 errors, 0 warnings`

#### Scenario: This repository

- GIVEN this repository's own profile and the presets, packs, bridges and adapters it takes, with the library installed from its sources in `library/`
- WHEN `bondstone profile check` runs
- THEN it reports no error and no warning, and the exit status is 0

### REQ-CFG-029: Resolve the names in every rule and view

status: active

Every name that a rule or a view of a pack, a bridge, an adapter, a preset or the profile refers to SHALL be one that the configuration declares, and that the rule's or view's component may name, else bondstone SHALL report a `config.invalid` error at that name that says what it may be:

- a `type` in a selector, and the `type` of an existence rule's requirement: a type, as REQ-CFG-021 says, and for an existence rule a document type;
- an `items` requirement: an item type;
- a `role` in a selector: a role that some type has;
- a `trait` in a selector: one of `lifecycle`, `derived-status`, `finished`, `owned`, `immutable`, `supersedable`, `code-traceable` and `indexed`;
- a `status` in a selector: a status of one of the types that the same selector names under `type`, or of some type in use when it names none;
- a key of a selector's `fields`: a field of one of the types that the same selector names under `type`, or of some type in use when it names none, or one of `id`, `type`, `title`, `status` and `owner`; a `field` requirement likewise, with the types that the rule's `select` names under `type`;
- a `link` requirement, the `link` of a `linked` requirement, a name in a tree's `follow` or a matrix's `path`, and a table column that is no field: a link or an inverse that the component may name, which is its own, those of the packs and bridges a bridge requires, none for an adapter, and every one in use for a preset and the profile;
- a table column: `id`, `type`, `title`, `status`, `owner`, `document`, a field of a type in use, or a link or an inverse as above.

Sections and the keys of a `file` requirement are not names of the configuration, since documents may hold sections and files keys that no type declares, and are not checked. Selectors are checked wherever they are: in `select`, `rows` and `columns` of a view, in `select`, `on` and the requirements of a rule, and inside `all`, `any`, `not`, `base`, `where` and `document`.

#### Scenario: Names in selectors

- GIVEN a pack `adr` with the type `adr`, whose statuses are `proposed` and `accepted` and whose field is `date`, and rules with `select: {type: decision}`, `select: {role: owner}`, `select: {trait: owned-by}`, `select: {type: adr, fields: {colour: red}}` and `select: {not: {type: adr, status: draft}}`
- WHEN `bondstone profile check` runs
- THEN it reports five `config.invalid` errors, one at each of `decision`, `owner`, `owned-by`, `colour` and `draft`, each with what the name may be, and the exit status is 2

#### Scenario: Names in requirements

- GIVEN the same pack, whose link is `supersedes` with the inverse `superseded-by`, and rules with `require: {link: replaces}`, `require: {field: author}`, `require: {items: requirement}`, an existence rule with `require: {document: docs/index.md, type: memo}`, and a diff rule with `require: {linked: {select: {type: adr}, link: replaces}}`
- WHEN `bondstone profile check` runs
- THEN it reports five `config.invalid` errors, one at each of `replaces`, `author`, `requirement`, `memo` and the second `replaces`

#### Scenario: What every node has, and what is not checked

- GIVEN the same pack and rules with `require: {field: title}`, `require: {link: superseded-by}`, `require: {section: Alternatives}`, `require: {file: '{dir}/plan.yaml', key: [colour], value: red}` and `select: {type: adr, fields: {owner: someone}}`
- WHEN `bondstone profile check` runs
- THEN it reports nothing about them

#### Scenario: A status that only another type has

- GIVEN the packs `adr` and `capability` in use, where only `capability` has the status `active`, a profile rule with `select: {type: adr, status: active}` and another with `select: {status: active}`
- WHEN `bondstone profile check` runs
- THEN it reports the first rule's `active` only, saying that the statuses of `adr` are `proposed` and `accepted`

#### Scenario: A link that the component may not name

- GIVEN the packs `adr` and `capability`, a rule of `capability` with `require: {link: supersedes}`, and a rule of the bridge `adr-capability`, which requires `adr`, with the same requirement
- WHEN `bondstone profile check` runs
- THEN it reports the rule of `capability` only, saying that a pack names only its own links

#### Scenario: Names in the view of an adapter

- GIVEN the adapter `tracker`, whose only type is `story`, with a table whose `select` is `{type: feature}` and whose `columns` are `[id, title, status, delivers]`, and the bridge `change-capability` in use, whose link `delivers` goes from the role `change` that `story` takes
- WHEN `bondstone profile check` runs
- THEN it reports two `config.invalid` errors, at `feature`, saying that the adapter names only its own type `story`, and at `delivers`, saying that an adapter names no link

#### Scenario: Names in views

- GIVEN the same pack `adr`, a table with `columns: [id, title, owner, document, date, supersedes, superseded-by, colour]`, a tree with `follow: [replaces]`, and a matrix with `rows: {type: adr}`, `columns: {type: decision}` and `path: [supersedes]`
- WHEN `bondstone profile check` runs
- THEN it reports `config.invalid` errors at `colour`, `replaces` and `decision`, for names that the configuration does not declare; and, as REQ-CFG-041 says, at `owner` and `document`, since the type `adr` is not owned and is no item type

### REQ-CFG-030: Let no two views write the same file

status: active

No two views of the packs, bridges, adapters and the profile SHALL have the same `file`, also when the two paths differ only in case, since such files cannot both exist where the file system ignores case; nor SHALL the `file` of one view lie below the `file` of another, as if that were a folder, compared in the same way, since one path cannot be a file and a folder at once; bondstone SHALL report a `config.invalid` error at the `file` of each such view that names the other views by their qualified names.

#### Scenario: Two views, one file

- GIVEN the pack `adr` with a view `decision-log` whose `file` is `docs/adr/README.md`, and a profile with a view `log` whose `file` is the same
- WHEN `bondstone profile check` runs
- THEN it reports two `config.invalid` errors: at the `file` of `adr/decision-log`, naming `profile/log`, and at the `file` of `profile/log`, naming `adr/decision-log`

#### Scenario: Files that differ only in case

- GIVEN the same pack, and a profile view whose `file` is `docs/adr/readme.md`
- WHEN `bondstone profile check` runs
- THEN it reports the two views as in the scenario before

#### Scenario: A file below another view's file

- GIVEN the same pack, and a profile view `log` whose `file` is `docs/adr/README.md/log.md`, and one `notes` whose `file` is `docs/ADR/readme.md/notes.md`
- WHEN `bondstone profile check` runs
- THEN it reports three `config.invalid` errors: at the `file` of `adr/decision-log`, naming `profile/log` and `profile/notes`, and at the `file` of each of `profile/log` and `profile/notes`, naming `adr/decision-log`

#### Scenario: A view of an adapter

- GIVEN a profile with `adapters: [speckit@^1.0]`, whose view `features` writes `specs/README.md`, and a view `list` with the same `file`
- WHEN `bondstone profile check` runs
- THEN it reports two `config.invalid` errors, at the `file` of `speckit/features`, naming `profile/list`, and at the `file` of `profile/list`, naming `speckit/features`

### REQ-CFG-031: Read presets

status: active

A preset SHALL be a component whose manifest is `preset.yaml`, found as packs and bridges are, that MAY name under `extends` the presets it extends, under `packs`, `bridges` and `adapters` the components it uses, under `sources` the git sources it takes components from (REQ-CMP-014), and MAY have `rules`, `severities` (REQ-CFG-033) and `locks` (REQ-CFG-034); it SHALL have no types, links, roles and views, and a key `types`, `links`, `roles` or `views` is a configuration error that says so. The rules of a preset are named `<preset>/<rule>` and name types, links and roles as the profile's own rules do.

A preset shares a standard across repositories: a repository extends it instead of copying its packs, bridges, rules and severities.

#### Scenario: A preset of the repository

- GIVEN `.bondstone/presets/team/preset.yaml` at version 1.0.0 with `packs: [adr@^1.0]` and one rule `early-alternatives`, the pack `adr` with one type, one link and one rule, and a profile with `extends: [team@^1.0]` and no `packs`
- WHEN `bondstone profile check` runs
- THEN the output is the two lines `Configuration is valid: 1 preset, 1 pack, 0 bridges, 0 adapters, 1 type, 1 link, 2 rules, 0 views.` and `0 errors, 0 warnings`, and the exit status is 0

#### Scenario: A preset that names an adapter

- GIVEN the same repository, with `adapters: [tracker@^1.0]` added to the preset `team` and a valid adapter `tracker` with one type in `.bondstone/adapters/tracker/`
- WHEN `bondstone profile check` runs
- THEN the output is the two lines `Configuration is valid: 1 preset, 1 pack, 0 bridges, 1 adapter, 2 types, 1 link, 2 rules, 0 views.` and `0 errors, 0 warnings`, and the exit status is 0

#### Scenario: What a preset does not have

- GIVEN a preset with the keys `types` and `views`
- WHEN `bondstone profile check` runs
- THEN it reports two `config.invalid` errors, at `types` and at `views`, each saying that a preset has none, and the exit status is 2

#### Scenario: The presets of the library

- GIVEN a profile with `extends: [starter-cli@^1.0]` and nothing else to load, the library of this repository installed, and pins that `bondstone update` wrote
- WHEN `bondstone profile check` runs
- THEN it writes `Configuration is valid: 2 presets, 5 packs, 7 bridges, 0 adapters,` followed by the counts of types, links, rules and views, and the exit status is 0

#### Scenario: CRLF and a byte-order mark

- GIVEN two copies of the repository of *A preset of the repository*, one with `preset.yaml` in LF line endings and no byte-order mark, the other with CRLF line endings and a byte-order mark, and in each an unknown key at line 7, column 3 of `preset.yaml`
- WHEN `bondstone profile check --format json` runs in each
- THEN both outputs are identical, and both report the key at line 7, column 3

### REQ-CFG-032: Apply presets in order

status: active

Bondstone SHALL apply the presets in the order the profile names them under `extends`, each after the presets it extends itself, in the order it names them, and each preset only once, at the first place where it comes in that order; the profile comes last. A preset that extends itself, directly or through other presets, is a `config.invalid` error at the entry that closes the circle, which names the presets in the circle.

#### Scenario: Each preset once, in order

- GIVEN a profile with `extends: [a@^1.0, b@^1.0]`, the preset `a` with `extends: [c@^1.0]` and `severities: {link.broken: warn}`, the preset `b` with `extends: [c@^1.0]` and nothing else, the preset `c` with `severities: {link.broken: info}`, and a document with a broken link
- WHEN `bondstone check` runs
- THEN it reports the broken link as a warning, since `c` comes once, before `a`, and the exit status is 0

#### Scenario: A circle

- GIVEN a profile with `extends: [a@^1.0]`, the preset `a` with `extends: [b@^1.0]`, and the preset `b` with `extends: [a@^1.0]`
- WHEN `bondstone profile check` runs
- THEN it reports one `config.invalid` error, at the entry `a@^1.0` of the preset `b`, naming `a` and `b`, and the exit status is 2

#### Scenario: A preset that extends itself

- GIVEN the preset `a` with `extends: [a@^1.0]`
- WHEN `bondstone profile check` runs
- THEN it reports that `a` extends itself, and the exit status is 2

### REQ-CFG-033: Set severities in layers

status: active

Every rule and every built-in check SHALL have an effective severity: its default severity, as declared, changed by the `severities` of each preset in the order the presets are applied, and then by those of the profile, a later layer winning; bondstone SHALL report each diagnostic at the effective severity of its rule or check, report nothing for one that is `ignore`, and list one that is `info` without letting it fail the run. `severities` SHALL map the full name of a rule in use or of a built-in check, such as `adr/alternatives`, `profile/specs-updated`, `starter/living-specs-updated` or `link.broken`, to `error`, `warn`, `info` or `ignore`; a name that is no such rule or check, a short name, `config.invalid`, and any other severity are configuration errors.

A severity of a built-in check whose default depends on the node, such as `document.placeholder`, replaces that default for every node. Rules of packs, bridges, presets and the profile take their severities too: node and existence rules report at them in `bondstone check` (REQ-RUL-001), and diff rules once a check compares with a base.

#### Scenario: A built-in check lowered

- GIVEN a profile with `severities: {link.broken: warn}`, and a decision whose link names a decision that does not exist
- WHEN `bondstone check` runs
- THEN it reports `link.broken` as a warning, ends with `0 errors, 1 warning`, and the exit status is 0

#### Scenario: Info and ignore

- GIVEN a profile with `severities: {link.broken: info, section.missing: ignore}`, a decision with a broken link, and a decision without the section Consequences
- WHEN `bondstone check --format json` runs
- THEN `diagnostics` holds only `link.broken`, with `severity` `"info"`; `summary` is `{"errors": 0, "warnings": 0, "infos": 1}`; and the exit status is 0

#### Scenario: A built-in check raised

- GIVEN a profile with `severities: {document.placeholder: error}`, and a proposed decision with a placeholder left in it
- WHEN `bondstone check` runs
- THEN it reports `document.placeholder` as an error, and the exit status is 1

#### Scenario: The profile comes last

- GIVEN a preset with `severities: {link.broken: info}`, a profile that extends it with `severities: {link.broken: error}`, and a decision with a broken link
- WHEN `bondstone check` runs
- THEN it reports `link.broken` as an error, and the exit status is 1

#### Scenario: Names and values

- GIVEN the pack `adr` in use, with its rule `alternatives`, and a profile with `severities: {alternatives: warn, adr/colour: warn, config.invalid: warn, adr/alternatives: off}`
- WHEN `bondstone profile check` runs
- THEN it reports four `config.invalid` errors: that `alternatives` needs its full name `adr/alternatives`, that `adr/colour` is no rule in use, that the severity of `config.invalid` cannot change, and that `off` is none of `error`, `warn`, `info` and `ignore`; and the exit status is 2

#### Scenario: Rules of presets

- GIVEN a profile with `extends: [starter-cli@^1.0]` and `severities: {starter-cli/change-recorded: error, starter-cli/references-updated: error}`, the library of this repository installed, and pins that `bondstone update` wrote
- WHEN `bondstone profile check` runs
- THEN it reports nothing, and the exit status is 0

### REQ-CFG-034: Lock rules

status: active

A rule declared with `lock: true` SHALL be locked at its default severity, and a rule or built-in check that a preset names under `locks` SHALL be locked at its severity once that preset's own `severities` are applied; a preset or the profile applied after a lock SHALL NOT set the rule below the severity it is locked at, in the order `ignore`, `info`, `warn`, `error`, and doing so is a `config.invalid` error at that severity that says where the rule was locked and at which severity. Raising a locked rule is allowed. `locks` SHALL map the full name of a rule in use or of a built-in check to `{}`, or to `{known: false}` when the rule also refuses known violations; any other name or value is a configuration error.

A lock lets a standard hold where a repository cannot quietly loosen it; no waiver covers a locked rule either (REQ-CFG-035).

#### Scenario: Lowering a locked check

- GIVEN a preset `team` with `locks: {link.broken: {}}`, and a profile that extends it with `severities: {link.broken: warn}`
- WHEN `bondstone profile check` runs
- THEN it reports `config.invalid` at the profile's `link.broken: warn`, saying that the preset `team` locks `link.broken` at `error`, and the exit status is 2

#### Scenario: Raising a locked rule

- GIVEN the pack `adr` in use, whose rule `alternatives` is a warning, a preset `team` with `locks: {adr/alternatives: {}}`, and a profile that extends it with `severities: {adr/alternatives: error}`
- WHEN `bondstone profile check` runs
- THEN it reports nothing, and the exit status is 0

#### Scenario: Locked where it is declared

- GIVEN the pack `notes`, whose rule `signed` has `severity: warn` and `lock: true`, and a preset with `severities: {notes/signed: info}` that the profile extends
- WHEN `bondstone profile check` runs
- THEN it reports `config.invalid` at the preset's severity, saying that the rule is locked at `warn` where it is declared

#### Scenario: Locked at the severity in force

- GIVEN a preset `team` with `severities: {adr/alternatives: error}` and `locks: {adr/alternatives: {}}`, and a profile that extends it with `severities: {adr/alternatives: warn}`
- WHEN `bondstone profile check` runs
- THEN it reports that the preset `team` locks `adr/alternatives` at `error`, and the exit status is 2

#### Scenario: Before the lock

- GIVEN a profile with `extends: [a@^1.0, b@^1.0]`, the preset `a` with `severities: {adr/alternatives: info}`, the preset `b` with `locks: {adr/alternatives: {}}`, and the profile's `severities` once `{adr/alternatives: info}` and once `{adr/alternatives: ignore}`
- WHEN `bondstone profile check` runs on each
- THEN the first reports nothing, and the second reports that the preset `b` locks `adr/alternatives` at `info`

#### Scenario: Lock values

- GIVEN a preset with `locks: {adr/alternatives: {known: true}, adr/colour: {}}`
- WHEN `bondstone profile check` runs
- THEN it reports two `config.invalid` errors, at `known: true` and at `adr/colour`

### REQ-CFG-035: Read waivers

status: active

The profile's `waivers` SHALL be a list of entries with no keys but `rule`, the full name of a rule or a built-in check; one of `node`, an id, `file`, a path, and `all`, `true`; `until`, a date; and `reason`, text; and `bondstone check` SHALL report a `waiver.invalid` error at each waiver that lacks a `rule`, an `until` or a `reason` that is not empty; that names not exactly one of a node, a file and `all: true`; whose rule is no rule in use and no built-in check; whose rule is locked; whose rule is `config.invalid`, a check on waivers, `exemption.malformed`, or a check on known violations, `known.unmatched` or `known.added`; whose node is no node of the graph, or whose file is no file of the repository; or that has the same rule and the same node, file or `all` as a waiver before it. An invalid waiver drops nothing.

A key that a waiver does not have, or a value of the wrong kind, such as an `until` that is not a date `YYYY-MM-DD`, is a configuration error, as everywhere in the configuration. Each check on a waiver is reported at the waiver's entry in the profile, on no node, with the waiver's rule as its detail. `bondstone profile check` reports no check on waivers, since it knows no nodes, and applies only the waivers that are valid.

#### Scenario: Incomplete waivers

- GIVEN a profile with three waivers of `section.missing`: one on the node `ADR-001` without `reason`, one with both `node: ADR-001` and `file: docs/adr/ADR-001-x.md`, and one with `all: false`, each with `until: 2027-06-30`
- WHEN `bondstone check --date 2027-01-01` runs
- THEN it reports three `waiver.invalid` errors, one at each entry, and the exit status is 1

#### Scenario: Rules that no waiver covers

- GIVEN the pack `adr` in use, a profile that extends a preset with `locks: {link.broken: {}}`, and waivers for `adr/colour`, `alternatives`, `link.broken`, `waiver.unused` and `exemption.malformed`, each with `all: true`, an `until` and a `reason`
- WHEN `bondstone check` runs
- THEN it reports five `waiver.invalid` errors: an unknown rule, a rule that needs its full name `adr/alternatives`, a locked rule, a check on waivers, and the check on malformed trailers, which a waiver would let exempt a change by a typo

#### Scenario: The checks on known violations

- GIVEN waivers for `known.unmatched` and `known.added`, each with `all: true`, an `until` and a `reason`
- WHEN `bondstone check` runs
- THEN it reports two `waiver.invalid` errors, each saying that no waiver covers a check on known violations, which would let the list grow or keep entries that match nothing

#### Scenario: Nothing to cover

- GIVEN a waiver of `section.missing` on the node `ADR-099`, which no document has, and a waiver of `document.no-frontmatter` on the file `docs/adr/none.md`, which does not exist
- WHEN `bondstone check` runs
- THEN it reports two `waiver.invalid` errors, naming `ADR-099` and `docs/adr/none.md`

#### Scenario: The same waiver twice

- GIVEN two waivers of `section.missing` on the node `ADR-001`, the first until 2027-06-30 and the second until 2027-12-31
- WHEN `bondstone check --date 2027-01-01` runs
- THEN it reports `waiver.invalid` at the second

#### Scenario: Keys and values

- GIVEN a waiver with `until: 31.12.2026`, and another with the key `untill`
- WHEN `bondstone check` runs
- THEN it reports two `config.invalid` errors, reads no document, and the exit status is 2

### REQ-CFG-036: Drop violations by waivers

status: active

Each waiver that is valid and not expired SHALL drop every violation of its rule that lies on its node, that lies in its file, or, with `all: true`, every one, from what `bondstone check` and `bondstone profile check` report, up to and including the date of its `until`; the effective severity of the rule is applied first, and a dropped violation is neither listed nor counted. A violation of a diff rule on the change as a whole lies on no node and in no file, so only a waiver with `all: true` drops it; one on a node lies on that node and in the file of its document.

#### Scenario: On a node

- GIVEN decisions `ADR-001` and `ADR-002`, neither with the section Consequences, and a waiver of `section.missing` on the node `ADR-002` until 2027-06-30
- WHEN `bondstone check --date 2027-06-30` runs
- THEN it reports `section.missing` on `ADR-001` only, ends with `1 error, 0 warnings`, and the exit status is 1

#### Scenario: The day after

- GIVEN the same repository
- WHEN `bondstone check --date 2027-07-01` runs
- THEN it reports `section.missing` on both decisions and `waiver.expired` at the waiver

#### Scenario: In a file, and everywhere

- GIVEN a file `docs/adr/README.md` without frontmatter and a waiver of `document.no-frontmatter` on that file, and two decisions with broken links and a waiver of `link.broken` with `all: true`
- WHEN `bondstone check` runs with a date before both waivers expire
- THEN it reports nothing, and the exit status is 0

#### Scenario: Severity first

- GIVEN a profile with `severities: {link.broken: ignore}`, a decision with a broken link, and a waiver of `link.broken` on that decision
- WHEN `bondstone check` runs with a date before the waiver expires
- THEN it reports only `waiver.unused` at the waiver, since the ignored check left the waiver nothing to drop

#### Scenario: The configuration check

- GIVEN a profile with `packs: [adr@^1.0, cli@^1.0]`, no bridges, and a waiver of `config.unconnected` on the file `.bondstone/profile.yaml`
- WHEN `bondstone profile check` runs with a date before the waiver expires
- THEN it reports nothing, and the exit status is 0

#### Scenario: CRLF and a byte-order mark

- GIVEN the repository of *On a node*, and a copy whose profile has CRLF line endings and a byte-order mark
- WHEN `bondstone check --date 2027-06-30 --format json` runs in each
- THEN both outputs are identical

### REQ-CFG-037: Report expired and unused waivers

status: active

`bondstone check` SHALL report a `waiver.expired` error at each valid waiver whose `until` is before the date of the run, which then drops nothing, and a `waiver.unused` warning at each valid waiver that is not expired and drops no violation, unless its rule is a diff rule or a check of history, `history.*`, which only a check against a base runs and which most changes do not set off; no waiver covers these checks.

A waiver that hides nothing still hides the next problem of its rule, so it is reported to be removed. Node and existence rules run in `bondstone check`, so a waiver of one is used when it drops a violation of that rule, as a waiver of a built-in check is.

#### Scenario: Expired

- GIVEN a decision without the section Consequences, and a waiver of `section.missing` on it until 2026-12-31
- WHEN `bondstone check --date 2027-01-01` runs
- THEN it reports `waiver.expired` at the waiver, with `section.missing` as its detail, and `section.missing` on the decision, and the exit status is 1

#### Scenario: Unused

- GIVEN a complete decision `ADR-001`, and a waiver of `section.missing` on it until 2027-06-30
- WHEN `bondstone check --date 2027-01-01` runs
- THEN it reports one `waiver.unused` warning at the waiver, and the exit status is 0

#### Scenario: A rule of a pack

- GIVEN the pack `adr` in use, accepted decisions `ADR-001` with the section Alternatives and `ADR-002` without it, and waivers of `adr/alternatives` on each, until 2027-06-30
- WHEN `bondstone check --date 2027-01-01` runs
- THEN it reports `waiver.unused` at the waiver on `ADR-001` only, and nothing about `adr/alternatives`

#### Scenario: A diff rule

- GIVEN a profile with a diff rule `specs-updated` and a waiver of `profile/specs-updated` with `all: true` until 2027-06-30
- WHEN `bondstone check --date 2027-01-01` runs
- THEN it reports nothing about the waiver

#### Scenario: A check of history

- GIVEN the pack `adr`, a complete accepted decision `ADR-001` that no change touches, and a waiver of `history.immutable` on `ADR-001` until 2027-06-30
- WHEN `bondstone check --date 2027-01-01` runs, and again with `--base=main`
- THEN neither reports anything about the waiver

### REQ-CFG-038: Take the date of a run

status: active

Bondstone SHALL decide whether a waiver has expired by the date that the option `--date YYYY-MM-DD` gives, and without it by today's date in UTC, whatever the time zone of the machine; a `--date` that is not a valid date is an error of the command line.

The date and the repository decide the result, so a test, or a run that repeats an earlier one, gives the date.

#### Scenario: A given date

- GIVEN a decision without the section Consequences, and a waiver of `section.missing` on it until 2026-12-31
- WHEN `bondstone check --date 2026-12-31` runs, and again with `--date 2027-01-01`
- THEN the first reports nothing, and the second reports `waiver.expired`

#### Scenario: Today in UTC

- GIVEN two decisions without the section Consequences, a waiver of `section.missing` on the first until yesterday's date in UTC, and one on the second until today's date in UTC
- WHEN `bondstone check` runs without `--date`, once with `TZ=Etc/GMT-14` and once with `TZ=Etc/GMT+12`
- THEN each run reports `waiver.expired` at the first waiver and `section.missing` on the first decision only

#### Scenario: A date that is not valid

- GIVEN any repository
- WHEN `bondstone check --date 2026-02-30` runs
- THEN standard error says that `2026-02-30` is not a valid date `YYYY-MM-DD`, standard output is empty, and the exit status is 3

#### Scenario: An update

- GIVEN a profile with `packs: [adr@^1.0, cli@^1.0]` from the library of this repository, no bridges, `severities: {config.unconnected: error}`, a waiver of `config.unconnected` on the file `.bondstone/profile.yaml` until yesterday's date in UTC, and no `.bondstone/pins.yaml`
- WHEN `bondstone update` runs, which takes no `--date`
- THEN it reports `config.unconnected` as an error, since the waiver has expired, writes no `.bondstone/pins.yaml`, and the exit status is 2

### REQ-CFG-039: Let a hint or a fix use only what every requirement of its rule gives

status: active

In every rule, a placeholder in `hint` or `fix` SHALL be one that every requirement of the rule gives, else bondstone SHALL report a `config.invalid` error at the hint or the fix that names the placeholder and the requirement that does not give it, and says which placeholders the rule may use: every requirement of a node rule gives `{node}`, `{document}`, `{file}` and `{status}`; `link` gives `{link}`, and `{target}` too with `all`; `field`, and `file` with `field`, give `{field}`; `section`, and `text` with `section`, give `{section}`; `any` gives no more than every node rule does; and the `document` requirement of an existence rule gives `{file}` only. In a diff rule, `traced` without `min` gives `{node}`, `{document}`, `{file}` and `{status}`, and `linked` gives those and `{link}`, since their violations lie on a node; `changed`, `exists`, `any` and `traced` with `min` give none, since a violation of theirs can lie on the change as a whole.

A violation whose requirement does not give a value would show the placeholder itself, or run a fix with it, so the rule is wrong before any document is read.

#### Scenario: Placeholders that every requirement gives

- GIVEN the library of this repository installed, a profile with `extends: [starter-cli@^1.0]`, and pins that `bondstone update` wrote
- WHEN `bondstone profile check` runs
- THEN it reports nothing about any hint or fix

#### Scenario: A target without all

- GIVEN a rule with `require: {link: implements, min: 1}` and `hint: Remove {target} from {link} in {node}.`
- WHEN `bondstone profile check` runs
- THEN it reports `config.invalid` at the hint, saying that `{target}` is given only by a `link` requirement with `all`, and the exit status is 2

#### Scenario: A list of requirements

- GIVEN a rule with `require: [{field: date}, {section: Alternatives}]` and `fix: bondstone explain {field}`
- WHEN `bondstone profile check` runs
- THEN it reports at the fix that the requirement `section` does not give `{field}`

#### Scenario: Diff rules

- GIVEN diff rules with `require: {changed: {role: change}}` and `hint: Update {node}.`, with `require: {traced: {type: capability}, min: 1}` and `hint: Update {node}.`, with `require: {traced: {type: capability}}` and `fix: bondstone explain {link}`, and with `require: {linked: {select: {type: bug}, link: delivers}}` and `hint: {node} is named under {link}.`
- WHEN `bondstone profile check` runs
- THEN it reports three `config.invalid` errors: at the first hint and the second, each saying that a violation of that requirement can lie on the change as a whole and gives no placeholder, and at the fix, saying that `traced` gives no `{link}`; and nothing about the last rule

#### Scenario: An existence rule

- GIVEN an existence rule with `require: {document: '{dir}/README.md'}` and `hint: Add a README for {node}.`
- WHEN `bondstone profile check` runs
- THEN it reports at the hint that an existence rule gives `{file}` only

### REQ-CFG-040: Let the parts of a requirement fit together

status: active

Bondstone SHALL report as a `config.invalid` error at its place: a `link`, `items`, `changed` or `exists` requirement whose `min`, 1 unless given, is above its `max`; a `traced` requirement whose selector names under its own `type` only item types, since a traced item stands for its document; a `base` inside a `base`; a `file` requirement without `key`, or with an empty `key`, or whose path does not end in `.json`, `.yaml`, `.yml` or `.toml`; a path of a `file` requirement or of an existence rule's `document` that holds a placeholder other than `{dir}` and `{stem}`, or a brace that opens or closes none; an existence rule's `document` with a `type` whose path does not end in `.md`; a `document` requirement in a rule whose `select` does not name under its own `type` only item types; and an `items` requirement whose item type is held by none of the types that the rule's `select` names under its own `type`, when it names any.

Each of these asks something that no node or file could satisfy, or that cannot be read, so it is reported where the rule is written instead of on every node.

#### Scenario: min above max

- GIVEN rules with `require: {link: depends-on, max: 0}` and `require: {items: requirement, min: 3, max: 2}`
- WHEN `bondstone profile check` runs
- THEN it reports both, the first saying that `min` is 1 unless given and that `min: 0` allows none

#### Scenario: Diff requirements that nothing satisfies

- GIVEN the pack `capability`, and diff rules with `require: {changed: {type: capability}, max: 0}`, `require: {exists: {type: capability}, min: 2, max: 1}`, `require: {traced: {type: requirement}}`, `require: {traced: {type: [requirement, capability]}}` and `on: {nodes: {base: {base: {status: active}}}}`
- WHEN `bondstone profile check` runs
- THEN it reports the first, the second, the third, saying that a traced item stands for its document, and the `base` inside a `base`; and nothing about the fourth

#### Scenario: Files that cannot be compared

- GIVEN rules with `require: {file: '{dir}/package.json', field: version}`, `require: {file: '{dir}/package.json', key: [], field: version}` and `require: {file: '{dir}/setup.cfg', key: [version], field: version}`
- WHEN `bondstone profile check` runs
- THEN it reports one error for each, the last naming the extensions allowed

#### Scenario: Placeholders in paths

- GIVEN a `file` requirement with the path `{dir}/{name}.json`, and an existence rule with `require: {document: '{dir}/README.md}'}`
- WHEN `bondstone profile check` runs
- THEN it reports `{name}` and the brace that closes nothing

#### Scenario: A document of a type that is no Markdown

- GIVEN an existence rule with `require: {document: '{dir}/README.txt', type: memo}`
- WHEN `bondstone profile check` runs
- THEN it reports that a document's path ends in `.md`

#### Scenario: The document of something that is no item

- GIVEN the pack `capability`, and rules with `select: {type: requirement}`, `select: {type: [requirement, capability]}` and `select: {status: active}`, each with `require: {document: {status: active}}`
- WHEN `bondstone profile check` runs
- THEN it reports the second and the third, saying that only an item has a document

#### Scenario: Items that a type does not hold

- GIVEN the packs `adr` and `capability`, and rules with `select: {type: adr}` and `select: {}`, each with `require: {items: requirement}`
- WHEN `bondstone profile check` runs
- THEN it reports the first only, saying that requirements are items of `capability`

### REQ-CFG-041: Let the parts of a view fit together

status: active

Bondstone SHALL report as a `config.invalid` error at its place: a view whose `file` lies in `.bondstone/`, which holds configuration only, or in a folder named `.git` in any case, which git never tracks; in a table whose `select` names types under its own `type` or roles under its own `role`, a column that none of those types, nor the types that take those roles, has: a field, a link that goes from it, an inverse of a link that goes to it, `status` where none has a lifecycle or a derived status, `owner` where none is owned, and `document` where none is an item type; in a tree, the first name of `follow` when none of the types that its `select` names so has that link or inverse, and each later name that none of the types reached by the name before has; and in a matrix, the first name of `path` when none of the types that its `rows` names so has it, each later name that none of the types reached by the name before has, and a last name that reaches none of the types that its `columns` names so, when it names any. A link reaches the types it goes to, and its inverse the types it goes from, each a type or the types that take a role; a selector that names neither types nor roles under its own keys is not checked.

Each of these makes a column that is always empty or a path that never leads anywhere, so it is reported where the view is written instead of showing nothing.

#### Scenario: The views of the library

- GIVEN the library of this repository installed, a profile with `extends: [starter-cli@^1.0]` and `adapters: [speckit@^1.0]`, and pins that `bondstone update` wrote
- WHEN `bondstone profile check` runs
- THEN it reports nothing about any view

#### Scenario: A view in the configuration folder

- GIVEN a profile view with `file: .bondstone/README.md`
- WHEN `bondstone profile check` runs
- THEN it reports `config.invalid` at that `file`, saying that `.bondstone/` holds configuration only, and the exit status is 2

#### Scenario: A view in git's folder

- GIVEN profile views with `file: .git/views.md` and `file: docs/.Git/views.md`
- WHEN `bondstone profile check` runs
- THEN it reports `config.invalid` at each `file`, saying that git never tracks a file in a folder `.git`, and the exit status is 2

#### Scenario: Columns that no selected type has

- GIVEN the packs `adr` and `capability` and the bridge `adr-capability`, and a profile table with `select: {type: adr}` and `columns: [id, owner, status, code, depends-on, constrains, constrained-by, document]`
- WHEN `bondstone profile check` runs
- THEN it reports four `config.invalid` errors, at `code`, `depends-on`, `constrained-by` and `document`, each naming the type `adr`; and nothing about `owner`, `status` or `constrains`

#### Scenario: Columns of a role

- GIVEN the packs `capability` and `adr`, the bridges `change-capability` and `adr-capability`, the adapter `speckit`, and profile tables with `select: {role: change}`, one with `columns: [id, delivers]` and one with `columns: [id, supersedes]`
- WHEN `bondstone profile check` runs
- THEN it reports the second table's `supersedes` only, saying that no type with the role `change` has it

#### Scenario: A tree whose links do not join

- GIVEN the packs `adr` and `capability` and the bridge `adr-capability`, and profile trees with `select: {type: adr}`, one with `follow: [constrains, depends-on]`, one with `follow: [constrains, supersedes]` and one with `follow: [constrained-by]`
- WHEN `bondstone profile check` runs
- THEN it reports the second tree's `supersedes`, saying that the capabilities reached by `constrains` have no such link, and the third tree's `constrained-by`; and nothing about the first

#### Scenario: A matrix whose path does not reach its columns

- GIVEN the packs `adr`, `capability` and `cli` and the bridges `adr-capability` and `cli-capability`, and profile matrices with `rows: {type: command}` and `columns: {type: adr}`, one with `path: [implements]` and one with `path: [implements, constrained-by]`
- WHEN `bondstone profile check` runs
- THEN it reports the first matrix's `implements`, saying that it reaches `capability` and the columns are `adr`; and nothing about the second

#### Scenario: Selectors without types

- GIVEN the pack `adr`, and a profile table with `select: {status: accepted}` and `columns: [id, code]`, where no type in use has the field `code`
- WHEN `bondstone profile check` runs
- THEN it reports `code` as REQ-CFG-029 does, as a name that the configuration does not declare, and nothing more about the table

### REQ-CFG-042: Describe in the format reference what the engine reads and writes

status: planned

The format reference `docs/format.md` SHALL list, in its tables, exactly the keys that the engine reads in a pack, a type, a field, a link, a bridge, an adapter, a type of an adapter, a preset, a rule, a view, the profile and a fixture; exactly the traits, selector keys, requirements of each kind of rule and placeholders of hints and fixes that it accepts; exactly the commands that a fix may name; and exactly the built-in checks of the engine, each in its area and with its default severity, so that what an author reads there is what the engine does.

#### Scenario: The tables and the engine agree

- GIVEN this repository's `docs/format.md` and the engine built from the same commit
- WHEN a test compares the first column of each table of keys of sections 3 to 9 and 13 with the keys that the engine's reader of that file accepts, the traits, selectors, requirements, placeholders and commands of a fix that the text lists with those that the engine accepts, and the checks of the table of built-in checks with the engine's own list
- THEN each lists exactly what the engine has, and every check has the default severity that the table gives it
