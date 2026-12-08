---
id: CAP-configuration
type: capability
title: Configuration
status: active
owner: Adam Dworzyński
code: CFG
depends-on: [CAP-output]
constrained-by: [ADR-001, ADR-010, ADR-011, ADR-012, ADR-013, ADR-014, ADR-015, ADR-016, ADR-017, ADR-018, ADR-019, ADR-020, ADR-021, ADR-022, ADR-023, ADR-026, ADR-027, ADR-030, ADR-032]
---

## Purpose

Bondstone reads a repository's rules from its own configuration: the profile, and the packs and bridges the profile names, with their types, links, rules, views and templates. It reads them into one model and reports everything in them that is wrong, each problem with its place and what was expected, so that the owner of the rules can fix them all in one go. The same files give the same model and the same report on every machine, whatever their line endings.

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

The profile SHALL have `engine`, a range of engine versions, and `target`, the name of the target branch, and MAY have `packs` and `bridges` (references to components), `managed` (folders), `not-documents` (globs), `code` with `include` and `exclude` (globs) and `comments` (a list of entries with `files`, a glob, and `marks`, a list of comment marks that are not empty), `roles` (a map from a role to types), `rules` and `views`; any other key is a configuration error.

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

- GIVEN a profile with `extends: [starter@^1.0]`
- WHEN `bondstone profile check` runs
- THEN it reports `extends` as an unknown key of the profile, and the exit status is 2

#### Scenario: Comment marks

- GIVEN a profile whose `code.comments` holds `{files: "**/*.sql", marks: ["--"]}`, an entry without `marks`, and an entry with `marks: [""]`
- WHEN `bondstone profile check` runs
- THEN it reports the second and the third entry only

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

Bondstone SHALL read each entry of the profile's `packs` and `bridges`, and of a bridge's `requires.packs` and `requires.bridges`, as `name@range`, where a range is one or more comparators separated by commas: `^X.Y` (at least X.Y.0 and below the next major version, or below the next minor version when X is 0), `~X.Y` (at least X.Y.0 and below the next minor version), `=X.Y.Z`, `>`, `>=`, `<`, `<=`, and `*` for any version, with missing parts of a version read as 0; an entry without a range, with a range that cannot be read, or naming a component that the same list names already is a configuration error.

#### Scenario: No range

- GIVEN a profile with `packs: [adr]`
- WHEN `bondstone profile check` runs
- THEN it reports that `adr@<range>` was expected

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

Bondstone SHALL load each pack and bridge that the profile names from `.bondstone/packs/<name>/pack.yaml` and `.bondstone/bridges/<name>/bridge.yaml`, SHALL report at the entry that names it a component whose manifest is missing or whose version its range does not accept, and SHALL read no component that the profile does not name; the result does not depend on the order of the profile's lists, except for the place of an entry in them.

#### Scenario: A missing component

- GIVEN a profile with `packs: [discovery@^1.0]` and no folder `.bondstone/packs/discovery/`
- WHEN `bondstone profile check` runs
- THEN it reports `config.invalid` at that entry, naming `.bondstone/packs/discovery/pack.yaml`, and the exit status is 2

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

- GIVEN two copies of a repository whose profiles name the same packs and bridges in different orders, with problems in those packs and bridges and none at an entry of the profile
- WHEN `bondstone profile check --format json` runs in each
- THEN both outputs are identical

### REQ-CFG-010: Require version, engine and description in every manifest

status: active

Every pack and bridge manifest SHALL have `version`, a semantic version `MAJOR.MINOR.PATCH`, `engine`, a range that accepts the running engine, and `description`, text that is not empty; a pack may also have `types`, `links`, `rules` and `views`, and a bridge `requires`, `roles`, `links`, `rules` and `views`, and nothing else.

#### Scenario: A version that is not semantic

- GIVEN a pack with `version: 1.0`
- WHEN `bondstone profile check` runs
- THEN it reports that a semantic version such as `1.0.0` was expected

#### Scenario: A component made for another engine

- GIVEN a pack with `engine: ">=99.0"`
- WHEN `bondstone profile check` runs
- THEN it reports `config.invalid` at that pack's `engine`, naming the running version, and the exit status is 2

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

Bondstone SHALL accept as the name of a component, type, field, status, link, inverse, role, rule or view only lowercase ASCII letters, digits and `-`, starting with a letter, and SHALL refuse `profile` and `bondstone` as names of components.

#### Scenario: Names that are not well-formed

- GIVEN a pack with a type `Decision`, a status `in_progress` and a field `2fa`
- WHEN `bondstone profile check` runs
- THEN it reports three errors, one at each name, each saying what a name may hold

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

A bridge SHALL be used only together with the packs and bridges it lists under `requires`, in versions their ranges accept, and only where some type has each role it lists there; its `roles` SHALL map a role to types of the packs it requires; and the role assignments of all bridges and of the profile add up.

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

#### Scenario: A role for a type the bridge does not require

- GIVEN a bridge that requires only `adr` and has `roles: {living-spec: [capability]}`
- WHEN `bondstone profile check` runs, with the pack `capability` in use
- THEN it reports `capability` as a type of a pack the bridge does not require

### REQ-CFG-021: Name types, links, rules and views by component where they are ambiguous

status: active

Where a short name of a type, link, rule or view is declared by more than one of the components in use that it may refer to, bondstone SHALL require it to be written as `<component>/<name>`, and SHALL report a short name that is ambiguous and a qualified name whose component is not in use or does not declare it; two components may declare the same name. Roles are never qualified.

A type named in a pack may refer only to that pack's own types, one named in a bridge only to the types of the packs it requires, and one named in the profile to the types of every pack in use.

#### Scenario: The same type in two packs

- GIVEN the packs `a` and `b` in use, each with a type `note`
- WHEN `bondstone profile check` runs
- THEN it reports nothing about them

#### Scenario: An ambiguous short name

- GIVEN the same packs and a profile with `roles: {change: [note]}`
- WHEN `bondstone profile check` runs
- THEN it reports that `note` is ambiguous and names `a/note` and `b/note`

#### Scenario: A qualified name

- GIVEN the same packs and a profile with `roles: {change: [a/note]}`, and another copy with `roles: {change: [c/note]}`
- WHEN `bondstone profile check` runs in each
- THEN the first reports nothing, and the second reports that no component `c` is in use

### REQ-CFG-022: Read the parts of every rule

status: active

Every rule of a pack, a bridge or the profile SHALL have a `description` and only the keys of its kind, each written as that kind allows: `kind` is `node` (the default), `exists` or `diff`; `severity` is `error` (the default), `warn`, `info` or `ignore`; `lock` and `known` are booleans; a node rule has `select` and `require`, an existence rule `files` and `require`, and a diff rule `on` and `require` and MAY have `exempt`, a trailer key of letters, digits and `-` that starts with a letter; `hint` and `fix` hold no placeholders but `{node}`, `{document}`, `{file}`, `{target}`, `{link}`, `{field}`, `{section}` and `{status}`; and `fix` starts with `bondstone` and a command.

`require` is one requirement or a list of them. Each is a map with exactly one key that says what it asks, from those of its rule's kind, and no settings but that key's:

- node rules: `link` with `all`, or with `where`, `min` and `max`; `field`; `section`; `text` with `section`; `items` with `where`, `min` and `max`; `document`; `tagged`; `file` with `key` and either `field` or `value`; `any`, a list of requirements;
- existence rules: `document`, a path, with `type`;
- diff rules: `changed` with `min` and `max`; `traced` with `min`; `exists` with `min` and `max`; `linked` with `select` and `link`; `any`, a list of requirements.

A diff rule's `on` is one trigger or a list: `{code: true}`, `{paths: [<glob>, …]}` or `{nodes: <selector>}`, each with an optional `changes`, a list of `added`, `modified` and `deleted`. A selector has no keys but `type`, `role`, `trait` and `status` (a name or a list of names), `finished` and `tagged` (booleans), `fields` (a map from a field to a value or a list of values), `all` and `any` (lists of selectors), `not` (a selector), and, in a diff rule only, `base` (a selector).

#### Scenario: The rules of this repository

- GIVEN this repository's own profile and the packs and bridges it names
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

#### Scenario: Requirements that do not fit

- GIVEN node rules with `require: {field: date, tagged: true}`, `require: {link: delivers, section: Highlights}` and `require: {changed: {type: adr}}`
- WHEN `bondstone profile check` runs
- THEN it reports that the first asks two things, that `section` is no setting of `link`, and that `changed` belongs to diff rules

#### Scenario: Selectors

- GIVEN a node rule with `select: {type: adr, colour: red}`, another with `select: {base: {status: accepted}}`, and a diff rule with `on: {nodes: {type: adr, not: {base: {status: accepted}}}}`
- WHEN `bondstone profile check` runs
- THEN it reports `colour` and the `base` of the node rule, and nothing about the diff rule

#### Scenario: Hints and fixes

- GIVEN a rule whose `hint` holds `{owner}`, and another with `fix: git commit -m done`
- WHEN `bondstone profile check` runs
- THEN it reports the unknown placeholder `{owner}`, and that a fix is a bondstone command

### REQ-CFG-023: Read the parts of every view

status: active

Every view of a pack, a bridge or the profile SHALL have `file`, the path of a Markdown file, and `layout`, one of `table`, `tree` and `matrix`, and MAY have `title` and `reverse`, a boolean; a table SHALL have `select`, a selector, and `columns`, a list of names; a tree `select` and `follow`, a list of link or inverse names that is not empty; a matrix `rows` and `columns`, both selectors, and `path`, a list of link or inverse names that is not empty; any other key is a configuration error.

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

Every regular expression in the configuration, the `pattern` of a field and the `text` of a rule, SHALL be written in the syntax that RE2, Go and Rust share, without lookaround and without backreferences; a pattern that one of them refuses is a configuration error at its place.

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

Every path and glob in the configuration, in `managed`, `not-documents`, `code`, the `path` of a type, the files of a derived status, the paths, globs and files of rules, and the `file` of a view, SHALL be relative, use `/` between folders, and have no `..` part, no backslash and no drive letter, so that it cannot reach outside the repository.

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

When the profile's packs form more than one group, bondstone SHALL report one `config.unconnected` warning at the profile's `packs` that names the packs of each group; a bridge joins the packs it requires, the packs of the types it gives a role to, and the packs of the types that have a role it requires or names in a link.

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

### REQ-CFG-028: Say what was loaded

status: active

When the configuration has no error, `bondstone profile check` SHALL say so and count the packs, bridges, types, links, rules and views it loaded, the profile's own rules and views included; with `--format json` these counts are the object `loaded`, with the keys `packs`, `bridges`, `types`, `links`, `rules` and `views`.

#### Scenario: One pack

- GIVEN a profile that names only a pack with one type, one link, one rule and one view
- WHEN `bondstone profile check` runs
- THEN the output is the two lines `Configuration is valid: 1 pack, 0 bridges, 1 type, 1 link, 1 rule, 1 view.` and `0 errors, 0 warnings`, and the exit status is 0

#### Scenario: Counts as data

- GIVEN the same repository
- WHEN `bondstone profile check --format json` runs
- THEN `loaded` is `{"packs": 1, "bridges": 0, "types": 1, "links": 1, "rules": 1, "views": 1}`

#### Scenario: This repository

- GIVEN this repository's own profile and the packs and bridges it names
- WHEN `bondstone profile check` runs
- THEN it reports no error and no warning, and the exit status is 0

### REQ-CFG-029: Resolve the names in every rule and view

status: active

Every name that a rule or a view of a pack, a bridge or the profile refers to SHALL be one that the configuration declares, and that the rule's or view's component may name, else bondstone SHALL report a `config.invalid` error at that name that says what it may be:

- a `type` in a selector, and the `type` of an existence rule's requirement: a type, as REQ-CFG-021 says, and for an existence rule a document type;
- an `items` requirement: an item type;
- a `role` in a selector: a role that some type has;
- a `trait` in a selector: one of `lifecycle`, `derived-status`, `finished`, `owned`, `immutable`, `supersedable`, `code-traceable` and `indexed`;
- a `status` in a selector: a status of one of the types that the same selector names under `type`, or of some type in use when it names none;
- a key of a selector's `fields`: a field of one of the types that the same selector names under `type`, or of some type in use when it names none, or one of `id`, `type`, `title`, `status` and `owner`; a `field` requirement likewise, with the types that the rule's `select` names under `type`;
- a `link` requirement, the `link` of a `linked` requirement, a name in a tree's `follow` or a matrix's `path`, and a table column that is no field: a link or an inverse that the component may name, which is its own, those of the packs and bridges a bridge requires, and every one in use for the profile;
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

- GIVEN the same pack and rules with `require: {field: title}`, `require: {link: superseded-by}`, `require: {section: Alternatives}`, `require: {file: '{dir}/plan.md', key: [colour], value: red}` and `select: {type: adr, fields: {owner: someone}}`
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

#### Scenario: Names in views

- GIVEN the same pack `adr`, a table with `columns: [id, title, owner, document, date, supersedes, superseded-by, colour]`, a tree with `follow: [replaces]`, and a matrix with `rows: {type: adr}`, `columns: {type: decision}` and `path: [supersedes]`
- WHEN `bondstone profile check` runs
- THEN it reports three `config.invalid` errors, at `colour`, `replaces` and `decision`

### REQ-CFG-030: Let no two views write the same file

status: active

No two views of the packs, bridges and the profile SHALL have the same `file`, also when the two paths differ only in case, since such files cannot both exist where the file system ignores case; bondstone SHALL report a `config.invalid` error at the `file` of each such view that names the other views by their qualified names.

#### Scenario: Two views, one file

- GIVEN the pack `adr` with a view `decision-log` whose `file` is `docs/adr/README.md`, and a profile with a view `log` whose `file` is the same
- WHEN `bondstone profile check` runs
- THEN it reports two `config.invalid` errors: at the `file` of `adr/decision-log`, naming `profile/log`, and at the `file` of `profile/log`, naming `adr/decision-log`

#### Scenario: Files that differ only in case

- GIVEN the same pack, and a profile view whose `file` is `docs/adr/readme.md`
- WHEN `bondstone profile check` runs
- THEN it reports the two views as in the scenario before
