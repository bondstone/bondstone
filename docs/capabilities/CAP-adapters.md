---
id: CAP-adapters
type: capability
title: Files of other tools
status: active
owner: Adam Dworzyński
code: ADP
depends-on: [CAP-configuration, CAP-documents]
constrained-by: [ADR-007, ADR-008, ADR-011, ADR-013, ADR-014, ADR-023, ADR-031, ADR-040]
---

## Purpose

Teams plan their changes with tools of their own, such as Spec Kit, or with none. An adapter lets bondstone read the files of one such tool as documents of a type that takes a role, usually *change*, so that the links and rules that bridges declare on that role, such as that a finished change built what it names, hold for that tool's change records as they hold for bugs. Bondstone recognises a tool's files by their place alone, reads their id, title, status and links and nothing else, and never changes them: the tool owns them. The library's adapter reads the features of Spec Kit. The same files give the same result on every machine, whatever their line endings.

## Requirements

### REQ-ADP-001: Read adapters

status: active

An adapter SHALL be a component whose manifest is `adapter.yaml`, found and loaded as packs, bridges and presets are, with `version`, `engine` and `description` as every manifest has them; `tool`, with `name`, text that is not empty, and `tested`, a list that is not empty of ranges of the tool's versions, each written as the range of a reference; and `types`, a map that is not empty from a type name to an adapter type (REQ-ADP-002); it MAY have `roles`, a map from a role to types of its own, and `views`, as a pack has them; any other key is a configuration error, and `links` and `rules` are reported as keys that an adapter has none of.

Links and rules about a tool's files are declared by bridges on the role that the adapter gives, so that the same bridges work with every tool, and no component but the adapter names the tool. Nothing checks which version of the tool a repository uses: `tested` tells the reader which versions the adapter was tried with.

The scenarios use the adapter `tracker`, in `.bondstone/adapters/tracker/adapter.yaml`, at version 1.0.0 with `engine: ^1.0`, `tool: {name: tracker, tested: ["^2.0"]}`, `roles: {change: [story]}`, and one type `story` with `path: stories/{id}.md`, `id: "ST-{n}"`, `title: {key: name}`, `status: {key: state}`, `links: {key: refs}` and the traits `lifecycle: {statuses: [open, done]}` and `finished: [done]`.

#### Scenario: An adapter of the repository

- GIVEN a profile with `engine: ^1.0`, `target: main` and `adapters: [tracker@^1.0]`, and the adapter `tracker`
- WHEN `bondstone profile check` runs
- THEN the output is the two lines `Configuration is valid: 0 presets, 0 packs, 0 bridges, 1 adapter, 1 type, 0 links, 0 rules, 0 views.` and `0 errors, 0 warnings`, and the exit status is 0

#### Scenario: The Spec Kit adapter of the library

- GIVEN a profile with `engine: ^1.0`, `target: main` and `adapters: [speckit@^1.0]`, the library of this repository installed, and pins that `bondstone update` wrote
- WHEN `bondstone profile check` runs
- THEN the output is the two lines `Configuration is valid: 0 presets, 0 packs, 0 bridges, 1 adapter, 1 type, 0 links, 0 rules, 1 view.` and `0 errors, 0 warnings`, and the exit status is 0

#### Scenario: What an adapter does not have

- GIVEN the repository of *An adapter of the repository*, with the keys `links` and `rules` added to the adapter `tracker`
- WHEN `bondstone profile check` runs
- THEN it reports two `config.invalid` errors, at `links` and at `rules`, each saying that an adapter has none, and the exit status is 2

#### Scenario: What an adapter must have

- GIVEN four adapters in use: one without `tool`, one with `tool: {name: tracker}`, one with `tool: {name: tracker, tested: [2.x]}`, and one with `types: {}`
- WHEN `bondstone profile check` runs
- THEN it reports four `config.invalid` errors: that `tool` is required, that `tested` is required, the range `2.x`, and that `types` holds no type

#### Scenario: Roles of its own types only

- GIVEN the repository of *An adapter of the repository*, with the pack `bug` in use too, and the adapter's `roles` changed to `{change: [story, bug]}`
- WHEN `bondstone profile check` runs
- THEN it reports `config.invalid` at `bug`, saying that an adapter gives roles only to its own types, which are `story`

#### Scenario: CRLF and a byte-order mark

- GIVEN two copies of the repository of *An adapter of the repository*, one with `adapter.yaml` in LF line endings and no byte-order mark, the other with CRLF line endings and a byte-order mark, and in each an unknown key at line 9, column 3 of `adapter.yaml`
- WHEN `bondstone profile check --format json` runs in each
- THEN both outputs are identical, and both report the key at line 9, column 3

### REQ-ADP-002: Read the types of an adapter

status: active

Each type of an adapter SHALL have a `description` that is not empty and a `path`, a path pattern as REQ-CFG-014 says that holds `{id}` exactly once, and MAY have `id`, an id pattern as REQ-CFG-013 says, which holds no placeholder but `{n}`, `{n:K}` and `{slug}`, since an adapter's type has no fields; `title`, either `{key: <key>}` or `{heading: <level>, pattern: <pattern>}`, with a level from 1 to 6 and a pattern as REQ-CFG-024 says that has at least one group; `status`, `{key: <key>}`; `links`, either `frontmatter` or `{key: <key>}`; and `traits`, of which only `lifecycle`, with nothing but `statuses`, `derived-status`, `finished` and `indexed`, read as REQ-CFG-017 and REQ-CFG-018 say. A `<key>` is text that is not empty. A type with `status` SHALL have a `lifecycle`, and a type with a `lifecycle` SHALL have `status`; any other key of a type, such as `fields`, `sections` or `item-of`, and any other trait, is a configuration error.

The id of a tool's file comes from its place, so the place must hold it. A `lifecycle` here only lists the statuses a tool writes: the tool, not bondstone, moves a status, so an adapter's type has no steps, no statuses for new files and no default.

#### Scenario: The place holds the id

- GIVEN an adapter with a type whose `path` is `stories/story.md`, and another whose `path` is `stories/{id}/{id}.md`
- WHEN `bondstone profile check` runs
- THEN it reports one `config.invalid` error at each `path`, saying that the place of an adapter's type holds `{id}` once, and the exit status is 2

#### Scenario: An id without fields

- GIVEN an adapter type with `id: "ST-{number}"`
- WHEN `bondstone profile check` runs
- THEN it reports `config.invalid` at that id, saying that `{number}` names no required field of the type

#### Scenario: Titles that do not fit

- GIVEN four adapter types, with `title: {heading: 7, pattern: "^(.+)$"}`, `title: {heading: 1, pattern: "^Story"}`, `title: {heading: 1, pattern: "^(?=S)(.+)$"}` and `title: {name: x}`
- WHEN `bondstone profile check` runs
- THEN it reports four `config.invalid` errors: the level 7, saying that a level is from 1 to 6; the pattern without a group; the lookaround; and `name`, saying that `key` or `heading` was expected

#### Scenario: Status and lifecycle

- GIVEN three adapter types: one with `status: {key: state}` and no lifecycle, one with `status: {key: state}` and `lifecycle: {statuses: [open, done], steps: {open: [done]}}`, and one with `lifecycle: {statuses: [open, done]}` and no `status`
- WHEN `bondstone profile check` runs
- THEN it reports three `config.invalid` errors: the missing lifecycle, `steps`, and the missing `status`

#### Scenario: What a type of an adapter does not have

- GIVEN an adapter type with `fields: {area: {}}`, `sections: [Summary]`, the trait `owned: true` and `links: header`
- WHEN `bondstone profile check` runs
- THEN it reports four `config.invalid` errors, at `fields`, `sections`, `owned` and `header`, the last saying that `frontmatter` or `{key: <key>}` was expected

### REQ-ADP-003: Find the files of a tool by their place alone

status: active

Bondstone SHALL read as a document of an adapter's type every file that it sees as REQ-DOC-002 says and whose path fits the type's `path`, where `{id}` stands for one or more characters other than `/` and `{slug}` for a slug, whether or not the file has frontmatter and whatever type its frontmatter states; it SHALL read no other file as a document of that type; such a file SHALL be a document of no pack's type, also when it lies in a managed folder or in the place of a pack's type; and a file whose path fits the places of more than one adapter's type SHALL be reported as `document.ambiguous-type`, naming those types, and not loaded.

The place of an adapter's type is its pattern alone, unlike that of a pack's type, which is every folder its pattern allows: another file of the tool, such as a plan next to a spec, is no document of the type. The tool decides what its files hold and may use a key such as `type` for itself.

#### Scenario: Only the files in the place

- GIVEN a profile with `adapters: [speckit@^1.0]`, the library of this repository installed, pins that `bondstone update` wrote, `specs/001-a/spec.md` without frontmatter, and next to it `plan.md`, `tasks.md`, `research.md` and `checklists/requirements.md`, and `specs/notes.md`, none of them with frontmatter, and the view of the adapter as `bondstone gen` wrote it
- WHEN `bondstone check` runs
- THEN the output is the two lines `Checked 1 document and 0 items.` and `0 errors, 0 warnings`, and the exit status is 0

#### Scenario: A type it states counts for nothing

- GIVEN a profile with `packs: [adr@^1.0]` and `adapters: [tracker@^1.0]`, the adapter `tracker` of REQ-ADP-001, and `stories/ST-1.md` whose frontmatter is `type: adr`, `id: ADR-001` and `name: Export stories`
- WHEN `bondstone check` runs
- THEN it reports nothing about `stories/ST-1.md`, writes `Checked 1 document and 0 items.`, and the exit status is 0

#### Scenario: In a managed folder

- GIVEN a profile with `managed: [docs]` and an adapter whose type has `path: docs/specs/{id}/spec.md`, and the files `docs/specs/001-a/spec.md` and `docs/specs/001-a/plan.md`, neither with frontmatter
- WHEN `bondstone check` runs
- THEN it reports nothing about `docs/specs/001-a/spec.md`, and `document.no-frontmatter` at `docs/specs/001-a/plan.md`, since the plan lies in a managed folder and in no type's place

#### Scenario: Two adapters, one place

- GIVEN the adapters `a` and `b` in use, each with a type `change` whose `path` is `changes/{id}.md`, and the file `changes/C-1.md`
- WHEN `bondstone check` runs
- THEN it reports `document.ambiguous-type` at `changes/C-1.md`, naming `a/change` and `b/change`, writes `Checked 0 documents and 0 items.`, and the exit status is 1

#### Scenario: A symbolic link

- GIVEN the repository of *Only the files in the place*, with `specs/002-b/spec.md`, a symbolic link to `specs/001-a/spec.md`
- WHEN `bondstone check` runs
- THEN it reports `document.unreadable` at `specs/002-b/spec.md`, saying that it is a symbolic link, which bondstone does not follow, and writes `Checked 1 document and 0 items.`

### REQ-ADP-004: Take the id of a tool's file from its place

status: active

The id of a document of an adapter's type SHALL be the text that `{id}` stands for in its path, whatever its frontmatter says; when the type has an `id` pattern that this text does not fit, bondstone SHALL report `id.format` at the file, with the pattern, and load the document with that id all the same; and the id SHALL be unique in the repository, as REQ-DOC-006 says.

#### Scenario: The folder's name

- GIVEN a profile with `adapters: [speckit@^1.0]` and a rule `seen` with `select: {type: feature}` and `require: {section: Seen}`, the library of this repository installed, pins that `bondstone update` wrote, and `specs/003-snooze-reminder/spec.md`, whose frontmatter holds `id: 007-other`
- WHEN `bondstone check --format json` runs
- THEN it reports one diagnostic, `profile/seen` with `node` `"003-snooze-reminder"`

#### Scenario: A name that does not fit

- GIVEN the same repository, with the folder renamed to `specs/snooze-reminder/`
- WHEN `bondstone check --format json` runs
- THEN it reports `id.format` at `specs/snooze-reminder/spec.md`, naming the pattern `{n:3}-{slug}`, and `profile/seen` with `node` `"snooze-reminder"`

#### Scenario: Used twice

- GIVEN an adapter with the types `story`, with `path: stories/{id}.md`, and `epic`, with `path: epics/{id}.md`, and the files `stories/X-1.md` and `epics/X-1.md`
- WHEN `bondstone check` runs
- THEN it reports two `id.duplicate` errors, one at each file, each naming the other

### REQ-ADP-005: Read the title of a tool's file

status: active

Bondstone SHALL take the title of a document of an adapter's type from where the type's `title` says: with `{key: <key>}`, the text of that top-level key of its frontmatter; with `{heading: <level>, pattern: <pattern>}`, the text of the first group of the pattern in the first heading of that level in the body whose text the pattern matches, where the text of a heading is the heading as written without its opening and closing marks and the spaces around them, and headings in code blocks, block quotes and lists do not count. A document in which no title is found, or whose type has no `title`, has none, which is not reported.

Bondstone reads a title from a heading only in a file it does not own, whose tool decides where the title is.

#### Scenario: From a heading

- GIVEN a profile with `adapters: [speckit@^1.0]` and a rule `snooze` with `select: {fields: {title: Snooze a reminder}}` and `require: {section: Never}`, the library of this repository installed, pins that `bondstone update` wrote, `specs/003-snooze-reminder/spec.md`, which starts with frontmatter followed by the line `# Feature Specification: Snooze a reminder`, and `specs/004-export/spec.md`, whose first line is `# Feature Specification: Export habits`
- WHEN `bondstone check --format json` runs
- THEN it reports one diagnostic, `profile/snooze` on `003-snooze-reminder`

#### Scenario: The first heading that matches

- GIVEN the same repository, where the body of `specs/003-snooze-reminder/spec.md` holds, before its heading, a fenced code block with the line `# Feature Specification: Example`, the block quote `> # Feature Specification: Quoted`, the list item `- # Feature Specification: Listed`, and the heading `# Overview`
- WHEN `bondstone check --format json` runs
- THEN it reports `profile/snooze` on `003-snooze-reminder`, as before

#### Scenario: No title

- GIVEN the repository of *From a heading*, with a rule `titled` with `select: {type: feature}` and `require: {field: title}` in place of `snooze`, and `specs/005-a/spec.md`, whose only heading is `# Snooze`
- WHEN `bondstone check --format json` runs
- THEN it reports one diagnostic, `profile/titled` on `005-a`, since the other two features have titles

#### Scenario: From a key

- GIVEN a profile with `adapters: [tracker@^1.0]` and a rule `export` with `select: {fields: {title: Export stories}}` and `require: {section: Never}`, the adapter `tracker` of REQ-ADP-001, `stories/ST-1.md` with `name: Export stories`, and `stories/ST-2.md` with `name: Import stories`
- WHEN `bondstone check --format json` runs
- THEN it reports one diagnostic, `profile/export` on `ST-1`

#### Scenario: CRLF and a byte-order mark

- GIVEN two copies of the repository of *From a heading*, one with LF line endings and no byte-order mark, the other with CRLF line endings and a byte-order mark in both specs
- WHEN `bondstone check --format json` runs in each
- THEN both outputs are identical, and each reports `profile/snooze` on `003-snooze-reminder`, so that no CR is part of the title

### REQ-ADP-006: Read the status of a tool's file

status: active

For an adapter's type with `status: {key: <key>}`, bondstone SHALL take the status of a document from that top-level key of its frontmatter, as text, and SHALL report a value that is none of the statuses of the type's lifecycle as `field.invalid` at the value, naming the statuses; the document then has no status, as it has none when the key is missing, which is not reported. For an adapter's type with a derived status, the status follows from files as REQ-DOC-013 says. A status that the type lists under `finished` counts as finished, as for every type.

#### Scenario: From a key

- GIVEN a profile with `adapters: [tracker@^1.0]` and a rule `done` with `select: {type: story, finished: true}` and `require: {section: Never}`, the adapter `tracker` of REQ-ADP-001, and the stories `ST-1` with `state: done`, `ST-2` with `state: open`, and `ST-3` without `state`
- WHEN `bondstone check --format json` runs
- THEN it reports one diagnostic, `profile/done` on `ST-1`

#### Scenario: A status the lifecycle does not have

- GIVEN the same repository, with the story `ST-4` with `state: closed`
- WHEN `bondstone check` runs
- THEN it reports `field.invalid` at `closed` in `stories/ST-4.md`, naming `open` and `done`, and `profile/done` on `ST-1` only

#### Scenario: CRLF and a byte-order mark

- GIVEN two copies of the repository of *From a key*, one with LF line endings and no byte-order mark, the other with CRLF line endings and a byte-order mark in every story
- WHEN `bondstone check --format json` runs in each
- THEN both outputs are identical, each with `profile/done` on `ST-1` only

### REQ-ADP-007: Read the links of a tool's file

status: active

Bondstone SHALL read the links of a document of an adapter's type where the type's `links` says, and check them as REQ-DOC-011 checks the links of every node: with `frontmatter`, each top-level key of its frontmatter that names a link from the type, by its short name or as `<component>/<link>`, and no other key; with `{key: <key>}`, each key of the map under that top-level key of its frontmatter, where a key that names no link from the type is `field.unknown` and a value that is not a map is `field.invalid`. A document without frontmatter, or whose type has no `links`, has no links.

The links from an adapter's type are those that bridges declare from a role it has. With `frontmatter`, the tool's own keys cannot be told from mistyped links, so bondstone reads only the keys that name links.

#### Scenario: Links in the frontmatter

- GIVEN a profile with `packs: [capability@^1.0]`, `bridges: [change-capability@^1.0]` and `adapters: [speckit@^1.0]`, the library of this repository installed, pins that `bondstone update` wrote, a draft capability `CAP-habits` with the planned requirement `REQ-HAB-001`, and `specs/001-a/spec.md` whose frontmatter holds `modifies: [CAP-habits]`, `delivers: [REQ-HAB-001, REQ-HAB-009]` on line 3, `owner: sam` and `type: story`
- WHEN `bondstone check` runs
- THEN it reports one diagnostic, `link.broken` for `REQ-HAB-009` at line 3, column 25 of `specs/001-a/spec.md`, and nothing about `owner` and `type`

#### Scenario: Links under a key

- GIVEN a profile with `packs: [capability@^1.0]`, `bridges: [change-capability@^1.0]` and `adapters: [tracker@^1.0]`, the adapter `tracker` of REQ-ADP-001, the capability of *Links in the frontmatter*, and the stories `ST-1` with `refs: {delivers: [REQ-HAB-001], deliver: [REQ-HAB-001]}`, `ST-2` with `refs: REQ-HAB-001`, and `ST-3` with `delivers: [REQ-HAB-009]` at the top level
- WHEN `bondstone check` runs
- THEN it reports `field.unknown` for `deliver` in `ST-1`, `field.invalid` for `refs` in `ST-2`, and nothing about `ST-3`

#### Scenario: CRLF and a byte-order mark

- GIVEN two copies of the repository of *Links in the frontmatter*, one with LF line endings and no byte-order mark, the other with CRLF line endings and a byte-order mark in `specs/001-a/spec.md`
- WHEN `bondstone check --format json` runs in each
- THEN both outputs are identical, each with `link.broken` for `REQ-HAB-009` at line 3, column 25

### REQ-ADP-008: Check nothing else of a tool's file, and change none

status: active

About a document of an adapter's type, bondstone SHALL report nothing but what REQ-ADP-003 to REQ-ADP-007 say and that the file cannot be read: a file that is not UTF-8, or that starts with a line `---` whose frontmatter is not closed or cannot be read as REQ-DOC-004 says, is `document.unreadable` and is not loaded. It SHALL NOT report about such a file a missing frontmatter, a type it states or does not state, a key that is no link, a section, a placeholder or a heading; and no command of bondstone SHALL create, change or delete a file in the place of an adapter's type.

The tool owns its files: it decides what they hold and how they are written, and creates and changes them with its own commands.

#### Scenario: Nothing else

- GIVEN a profile with `adapters: [speckit@^1.0]`, the library of this repository installed, pins that `bondstone update` wrote, and `specs/001-a/spec.md` without frontmatter and without headings, whose text holds `{{ to do }}` and `[NEEDS CLARIFICATION: when?]`
- WHEN `bondstone check` runs
- THEN the output is the two lines `Checked 1 document and 0 items.` and `0 errors, 0 warnings`, and the exit status is 0

#### Scenario: A file that cannot be read

- GIVEN the same profile, `specs/001-a/spec.md` whose first line is `---` and that has no second line `---`, and `specs/002-b/spec.md` in Latin-1 whose heading holds the byte 0xE9
- WHEN `bondstone check` runs
- THEN it reports `document.unreadable` at each, the first saying that the frontmatter that starts on line 1 is not closed and the second that the file is not UTF-8, writes `Checked 0 documents and 0 items.`, and the exit status is 1

#### Scenario: Left as they are

- GIVEN the repository of *Nothing else*, with `specs/001-a/spec.md` in CRLF line endings and with a byte-order mark
- WHEN `bondstone check`, `bondstone update` and `bondstone packs` run
- THEN `specs/001-a/spec.md` holds the same bytes as before and was not written

### REQ-ADP-009: Read Spec Kit features as changes

status: active

The library SHALL hold the adapter `speckit`, whose type `feature` reads each Spec Kit feature as one document with the role `change`, the `spec.md` of its folder in `specs/`: its id is the folder's name, a number of at least three digits, `-` and a slug, such as `001-snooze-reminder`; its title is what follows `Feature Specification: ` in the first level-1 heading that holds it; its status is `implemented` when the `tasks.md` next to it has tasks and every one is ticked, else `planned` when a `plan.md` lies next to it, else `specified`, and `implemented` counts as finished; and its links are top-level keys of the spec's frontmatter. It reads nothing else of a feature.

A feature so names, under its links, the requirements it builds, changes or removes, and the capabilities it edits, and never repeats them: a requirement is written only in its capability. The adapter works whether or not the Spec Kit extension and preset of bondstone are installed; they only write the links for the author.

#### Scenario: Statuses from files

- GIVEN a profile with `adapters: [speckit@^1.0]` and the rules `is-implemented`, `is-planned` and `is-specified`, each with `select: {type: feature, status: <its status>}` and `require: {section: Never}`, the library of this repository installed, pins that `bondstone update` wrote, and the features `001-a` with a spec, a plan and a task list whose every task is ticked, `002-b` with a spec, a plan and a task list with one open task, `003-c` with a spec only, and `004-d` with a spec and a task list whose every task is ticked
- WHEN `bondstone check --format json` runs
- THEN it reports `profile/is-implemented` on `001-a` and `004-d`, `profile/is-planned` on `002-b`, and `profile/is-specified` on `003-c`, and nothing else

#### Scenario: A finished feature is a change

- GIVEN a profile with `extends: [starter-cli@^1.0]`, `adapters: [speckit@^1.0]` and `code: {include: ["src/**"]}`, the library of this repository installed, pins that `bondstone update` wrote, an active capability `CAP-habits` with the active requirement `REQ-HAB-001`, tagged in `src/habits.py`, and the planned requirement `REQ-HAB-002`, and the feature `001-a`, whose every task is ticked and whose spec has `modifies: [CAP-habits]` and `delivers: [REQ-HAB-001, REQ-HAB-002]`
- WHEN `bondstone check --format json` runs
- THEN it reports `change-capability/delivered-built` on `001-a` for `REQ-HAB-002`, as an error, and `release-change/change-released` on `001-a`, as a warning, and nothing else; and the exit status is 1

#### Scenario: CRLF and a byte-order mark

- GIVEN two copies of the repository of *Statuses from files*, one with LF line endings and no byte-order mark, the other with CRLF line endings and a byte-order mark in every file of `specs/`
- WHEN `bondstone check --format json` runs in each
- THEN both outputs are identical

#### Scenario: This repository

- GIVEN this repository's own profile, which names `speckit@^1.0`, with the library installed from its sources in `library/`
- WHEN `bondstone check` runs
- THEN it reads each folder of `specs/` that holds a `spec.md` as a feature, reports no error and no warning, and the exit status is 0

### REQ-ADP-010: Work with any tool that plans changes, or none

status: planned

A repository on the preset `starter-cli` SHALL pass its check without an adapter, with bugs as its change records, and with the adapter `speckit` and Spec Kit features in it; and no component of the library but the adapter `speckit`, and no code of the engine but its tests, SHALL name Spec Kit, so that another tool needs an adapter of its own and nothing else.

#### Scenario: Without an adapter

- GIVEN a repository with `extends: [starter-cli@^1.0]`, no adapter, `code: {include: ["src/**"]}`, the library of this repository installed and its pins, committed on `main` with an active capability whose active requirement is tagged in `src/`, a command, a planned release and the views; and a branch `work` that changes the tagged code and the requirement, records the change as a fixed bug that delivers the requirement and says its cause, and lists the bug in the planned release
- WHEN `bondstone check --base=main` runs
- THEN it reports nothing, and the exit status is 0

#### Scenario: With Spec Kit

- GIVEN the repository of *Without an adapter*, with `adapters: [speckit@^1.0]` and its pin, and a branch `work` whose change is the feature `001-snooze` in `specs/001-snooze/`, with a spec that names the capability under `modifies` and the requirement under `delivers`, a plan and a task list whose every task is ticked, listed in the planned release, in place of the bug
- WHEN `bondstone check --base=main` runs
- THEN it reports nothing, and the exit status is 0

#### Scenario: Only the adapter names Spec Kit

- GIVEN this repository at HEAD
- WHEN a test reads the manifests and templates of every component of `library/` but the adapter `speckit`, and every Go file of `internal/` and `cmd/` whose name does not end in `_test.go`, looking for `Spec Kit`, `speckit` and `spec-kit` in any case
- THEN it finds none
