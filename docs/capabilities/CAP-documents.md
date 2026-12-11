---
id: CAP-documents
type: capability
title: Documents
status: active
owner: Adam Dworzyński
code: DOC
depends-on: [CAP-configuration, CAP-output]
constrained-by: [ADR-004, ADR-007, ADR-010, ADR-013, ADR-014, ADR-015, ADR-016, ADR-020, ADR-030, ADR-031, ADR-032]
---

## Purpose

Bondstone reads a repository's documents, the Markdown files with frontmatter in its managed folders and in the places of its types, and the files of other tools that adapters read, into one graph of nodes and links, and checks that graph against the model its configuration declares: every document has a known type and lives in that type's place, has a valid id that no other node has, the fields and sections its type asks for, and links to nodes that exist and that the link allows, and replacements form single chains. Every problem is reported with its place, on the node it concerns, so that the author can fix them all in one go. The same files give the same graph and the same report on every machine, whatever their line endings.

## Requirements

### REQ-DOC-001: Check the repository

status: active

`bondstone check` SHALL first check the configuration as `bondstone profile check` does, and while that finds an error SHALL report only the problems of the configuration and read no document; otherwise it SHALL read every document into one graph, report every problem that the built-in checks of documents, ids, fields and sections, links and supersession find in it, and those of code tags and coverage find in the code, then the violations that the node rules and existence rules of the packs, bridges, presets and the profile find in the documents and the files, as REQ-RUL-001 says, and the views that are missing, stale or left over, or kept from being written, as REQ-VEW-008 to REQ-VEW-010 say, at their effective severities and without the violations that waivers drop, together with the checks on waivers, and say how many documents and items it checked: in text, the line `Checked <n> documents and <m> items.` before the summary line, and with `--format json`, the object `checked` with the keys `documents` and `items`.

Documents that cannot be loaded are not counted, and neither are code files. With `--base`, the check also compares the repository with a base, as REQ-HIS-001 says, and runs the diff rules on the change, as REQ-RUL-024 says.

#### Scenario: Nothing wrong

- GIVEN a repository with the pack `adr`, whose type `adr` has the sections Context, Decision and Consequences, and two complete decisions `ADR-001` and `ADR-002` in `docs/adr/`, each with whatever the rules of the pack ask, such as a section Alternatives
- WHEN `bondstone check` runs
- THEN the output is the two lines `Checked 2 documents and 0 items.` and `0 errors, 0 warnings`, and the exit status is 0

#### Scenario: A wrong configuration stops the check

- GIVEN a repository whose pack `adr` has the unknown key `descripton`, and a file `docs/adr/ADR-001-x.md` without frontmatter
- WHEN `bondstone check` runs
- THEN it reports one `config.invalid` error and nothing about `docs/adr/ADR-001-x.md`, writes no `Checked` line, and the exit status is 2

#### Scenario: Violations fail

- GIVEN the repository of *Nothing wrong*, with the section Consequences removed from `ADR-002`
- WHEN `bondstone check --format json` runs
- THEN `outcome` is `"violations"`, `diagnostics` holds one `section.missing` error, `checked` is `{"documents": 2, "items": 0}`, and the exit status is 1

#### Scenario: Warnings do not fail

- GIVEN the repository of *Nothing wrong*, with a placeholder `{{ Why }}` left in the Context of `ADR-002`, which is proposed
- WHEN `bondstone check` runs
- THEN it reports one `document.placeholder` warning, ends with `0 errors, 1 warning`, and the exit status is 0

#### Scenario: Items are counted

- GIVEN a repository with the pack `capability` and one capability with three requirements, each planned, so that none needs code, and each with a SHALL and a scenario, as the rules of the pack ask
- WHEN `bondstone check` runs
- THEN it writes `Checked 1 document and 3 items.` and `0 errors, 0 warnings`, and the exit status is 0

#### Scenario: This repository

- GIVEN this repository's own profile, configuration, documents and code, with the library installed from its sources in `library/`
- WHEN `bondstone check` runs
- THEN it reports no error and no warning, and the exit status is 0

### REQ-DOC-002: Find the documents

status: active

Bondstone SHALL read as documents exactly the files whose names end in `.md` that lie in a folder of the profile's `managed`, or below it, or in the place of a document type of a pack, which is every folder its `path` pattern allows, or in the place of an adapter's type, as REQ-ADP-003 says, except files that a glob of `not-documents` matches, generated files, whose first line says that bondstone generated them (REQ-VEW-001), and files that belong to another repository: below a folder that holds a `.bondstone/profile.yaml` of its own, or in a git submodule. It SHALL take the files from git as it does for the configuration, so that a file that the repository's own `.gitignore` files ignore and git does not track does not exist, SHALL match paths and patterns exactly as git records the paths, case and Unicode form included, and SHALL report a document that is a symbolic link as `document.unreadable` without following it.

A glob matches the whole path of a file, relative to the root of the repository with `/` between folders, from its first character to its last: `*` stands for any characters but `/`, `**` for any number of whole folders, none included, `?` for one character but `/`, and every other character for itself. A Markdown file anywhere else, such as a template, a fixture or a README outside managed folders and places, is no document and is not read. A file that is deleted from the working tree does not exist either, also before git records the deletion.

#### Scenario: Managed folders and places

- GIVEN a profile with `managed: [docs]`, the type `adr` with the path `docs/adr/{id}-{slug}.md` and a type `note` with the path `notes/{id}.md`, the documents `docs/adr/ADR-001-x.md` and `notes/NOTE-1.md`, and the files `src/README.md`, `.bondstone/packs/adr/templates/adr.md` and `docs/adr/ADR-002-y.txt`, none of which has frontmatter
- WHEN `bondstone check` runs
- THEN it writes `Checked 2 documents and 0 items.` and reports nothing about the other three files

#### Scenario: Not documents

- GIVEN a repository with the type `adr` and a file `docs/adr/README.md` without frontmatter, once with `not-documents: [docs/adr/README.md]` in the profile and once without
- WHEN `bondstone check` runs in each
- THEN the first reports nothing, and the second reports `document.no-frontmatter` at `docs/adr/README.md`

#### Scenario: Globs

- GIVEN `managed: [docs]`, `not-documents: ["docs/**/README.md", "docs/drafts/**", "docs/notes/*.md", "docs/?.md", "a.md"]`, and the files `docs/README.md`, `docs/adr/README.md`, `docs/drafts/one/two.md`, `docs/notes/a.md`, `docs/notes/old/b.md`, `docs/x.md`, `docs/xy.md` and `docs/adr/a.md`, none of which has frontmatter
- WHEN `bondstone check` runs
- THEN it reports `document.no-frontmatter` at `docs/notes/old/b.md`, `docs/xy.md` and `docs/adr/a.md`, and nothing about the other five

#### Scenario: Generated files

- GIVEN the type `adr` in a pack whose view `decision-log` writes `docs/adr/README.md`, that file as `bondstone gen` writes it, whose first line is `<!-- Generated by bondstone (view adr/decision-log). Do not edit: run bondstone gen. -->` and which has no frontmatter, and a copy of the repository where that file has CRLF line endings and a byte-order mark
- WHEN `bondstone check` runs in each
- THEN neither reports anything about it

#### Scenario: Ignored and not tracked

- GIVEN a file `docs/adr/draft.md` without frontmatter, which `.gitignore` lists and git does not track
- WHEN `bondstone check` runs, and again after `git add -f docs/adr/draft.md`
- THEN the first run reports nothing about it, and the second reports `document.no-frontmatter` at it

#### Scenario: Other excludes do not count

- GIVEN a file `docs/adr/draft.md` without frontmatter, not tracked, and listed in both `.git/info/exclude` and the file that `core.excludesFile` names
- WHEN `bondstone check` runs
- THEN it reports `document.no-frontmatter` at `docs/adr/draft.md`

#### Scenario: Another repository

- GIVEN a profile with `managed: [docs]`, a folder `docs/example/` that holds `.bondstone/profile.yaml` of its own and `docs/example/docs/x.md` without frontmatter, and a git submodule at `docs/vendor/` with `docs/vendor/y.md` without frontmatter
- WHEN `bondstone check` runs
- THEN it reports nothing about `docs/example/` or `docs/vendor/`

#### Scenario: Case counts

- GIVEN the type `adr` with the path `docs/adr/{id}-{slug}.md`, `managed: [docs]`, and a decision `ADR-001` in `docs/ADR/ADR-001-x.md`
- WHEN `bondstone check` runs, also on a file system that ignores case
- THEN it reports `document.misplaced` at `docs/ADR/ADR-001-x.md`

#### Scenario: A symbolic link

- GIVEN a valid decision `docs/adr/ADR-001-x.md`, and `docs/adr/ADR-002-y.md`, a symbolic link to it
- WHEN `bondstone check` runs
- THEN it reports `document.unreadable` at `docs/adr/ADR-002-y.md`, saying that it is a symbolic link, which bondstone does not follow, reports nothing about `ADR-001`, and writes `Checked 1 document and 0 items.`

#### Scenario: Deleted and not staged

- GIVEN a tracked file `docs/adr/draft.md` without frontmatter, which is deleted from the working tree without `git add`
- WHEN `bondstone check` runs
- THEN it reports nothing about it, and the exit status is 0

### REQ-DOC-003: Read documents as UTF-8 text with any line ending

status: active

Bondstone SHALL read every document, and every file that a derived status reads, as UTF-8, ignore a byte-order mark at its start, and read every line ending as LF, so that a file with CRLF line endings or a byte-order mark gives the same graph, the same diagnostics and the same places as its copy with LF line endings and none; a document that is not valid UTF-8 is a `document.unreadable` error and is not loaded.

A byte-order mark is not counted as a column, and CR is never part of an id, a value, a heading, a line of a field block or a placeholder.

#### Scenario: CRLF and a byte-order mark read alike

- GIVEN two repositories with the same configuration and documents, among them a capability with requirements, a field block, links and a placeholder over two lines, and a decision whose section Context holds only blank lines; one with LF line endings and no byte-order mark, the other with CRLF line endings and a byte-order mark in every document
- WHEN `bondstone check --format json` runs in each
- THEN both outputs are identical

#### Scenario: Places do not move

- GIVEN the same two repositories, each with an unknown key at line 6, column 1 of a decision, and a decision whose `id: ADR-1` on line 2 does not fit `ADR-{n:3}`
- WHEN `bondstone check` runs in each
- THEN both report the key at line 6, column 1 and the id at line 2, column 5, with the same messages

#### Scenario: Mixed line endings

- GIVEN a capability whose lines end alternately in LF and CRLF, with a placeholder whose first line ends in CRLF, and its copy with LF only
- WHEN `bondstone check --format json` runs on each
- THEN both outputs are identical

#### Scenario: No CR in values

- GIVEN a decision `docs/adr/ADR-001-x.md` with CRLF line endings and `id: ADR-001`, and a capability with CRLF line endings whose requirement has the field block `status: planned`
- WHEN `bondstone check` runs
- THEN it reports no `id.place` and no `field.invalid`

#### Scenario: Not UTF-8

- GIVEN a decision whose title holds the byte 0xE9, an é in Latin-1
- WHEN `bondstone check` runs
- THEN it reports `document.unreadable` at that file, saying that it is not UTF-8, and the exit status is 1

#### Scenario: UTF-16 with a byte-order mark

- GIVEN a decision saved in UTF-16LE with its byte-order mark
- WHEN `bondstone check` runs
- THEN it reports `document.unreadable` at that file, saying that it is not UTF-8

### REQ-DOC-004: Read the frontmatter

status: active

A document of a pack's type SHALL start with frontmatter: on its first line, after a byte-order mark if there is one, a line that holds only `---`, then one YAML mapping, then a line that holds only `---`. Bondstone SHALL read the frontmatter as it reads configuration, each value as its key expects, and SHALL report a document of a pack's type that does not start so as `document.no-frontmatter`, and any document whose frontmatter is not closed, is not valid YAML, is not a mapping, or holds a duplicate key, an anchor, an alias, a merge key or a tag as `document.unreadable`; neither is loaded.

A file of another tool needs no frontmatter, as REQ-ADP-008 says.

#### Scenario: No frontmatter

- GIVEN `docs/adr/ADR-001-x.md` whose first line is `# Use SQLite`, and `docs/adr/ADR-002-y.md` whose frontmatter starts on line 2, after a blank line
- WHEN `bondstone check` runs
- THEN it reports `document.no-frontmatter` at each, and the exit status is 1

#### Scenario: Not closed

- GIVEN a decision whose first line is `---` and that has no second line `---`
- WHEN `bondstone check` runs
- THEN it reports `document.unreadable`, saying that the frontmatter that starts on line 1 is not closed

#### Scenario: Not valid YAML, or not a mapping

- GIVEN a decision whose frontmatter has `title: [Use SQLite` on line 4, and another whose frontmatter is the list `- id: ADR-002`
- WHEN `bondstone check` runs
- THEN it reports `document.unreadable` at line 4 of the first, and at the second, saying that a mapping was expected

#### Scenario: What YAML may not hold

- GIVEN four decisions, one with `title` twice, one with an anchor `&t`, one with an alias `*t` and one with a tag `!text`
- WHEN `bondstone check` runs
- THEN it reports `document.unreadable` at each, naming what it found

### REQ-DOC-005: Tell each document's type

status: active

Bondstone SHALL take a document's type from its frontmatter key `type`, written as the type's short name or as `<component>/<type>`, and load a document only when that is a document type of a component in use and the document is in its place, or when it states no type and is in the place of exactly one type, which it is then checked as. It SHALL report a document that states no type as `document.no-type`; one whose type no component in use declares, or is an item type, as `document.unknown-type`; one whose short type name more than one component in use declares as `document.ambiguous-type`; one that is not in the place of the type it states as `document.misplaced`; and one in a managed folder that states no type and is in no type's place as `document.untyped`.

Two types may share a folder; the type that a document states tells them apart. A file in the place of an adapter's type is a document of that type whatever it states, as REQ-ADP-003 says, and none of these checks concerns it; a document of a pack that states the type of an adapter is `document.misplaced`, since a tool's files are found by their place alone.

#### Scenario: No type, one place

- GIVEN `docs/adr/ADR-001-x.md` with `id`, `title`, `status` and `owner` but no `type` and no `date`
- WHEN `bondstone check` runs
- THEN it reports `document.no-type`, saying that the place implies the type `adr`, and `field.missing` for `date`

#### Scenario: No type, two places

- GIVEN the types `adr` and `note` of two packs, both with documents in `docs/records/`, and `docs/records/NOTE-001-x.md` without `type`
- WHEN `bondstone check` runs
- THEN it reports `document.no-type` naming `adr` and `note`, and nothing else about that file

#### Scenario: Two types in one folder

- GIVEN the same types, and `docs/records/ADR-001-x.md` with `type: adr` and `docs/records/NOTE-001-y.md` with `type: note`, both complete
- WHEN `bondstone check` runs
- THEN it reports nothing, and writes `Checked 2 documents and 0 items.`

#### Scenario: Unknown type

- GIVEN `docs/adr/ADR-001-x.md` with `type: decision`, and a capability `docs/capabilities/CAP-x.md` with `type: requirement`
- WHEN `bondstone check` runs
- THEN it reports `document.unknown-type` at each: the first naming the document types in use, the second saying that `requirement` is an item type

#### Scenario: Ambiguous type

- GIVEN the packs `a` and `b`, each with a type `note` whose documents live in `docs/notes/`, and two notes there, one with `type: note` and one with `type: a/note`
- WHEN `bondstone check` runs
- THEN it reports `document.ambiguous-type` at the first, naming `a/note` and `b/note`, and nothing about the second

#### Scenario: Misplaced

- GIVEN `docs/capabilities/ADR-002-x.md` with `type: adr`
- WHEN `bondstone check` runs
- THEN it reports `document.misplaced`, naming the place `docs/adr/{id}-{slug}.md`

#### Scenario: A stated type of an adapter

- GIVEN the pack `adr`, the adapter `tracker` of REQ-ADP-001, and `docs/adr/ADR-001-x.md` with `type: story`
- WHEN `bondstone check` runs
- THEN it reports `document.misplaced` at `docs/adr/ADR-001-x.md`, naming the place `stories/{id}.md`

#### Scenario: Untyped

- GIVEN a profile with `managed: [docs]` and `docs/notes.md` with the frontmatter `title: Notes` only, in no type's place
- WHEN `bondstone check` runs
- THEN it reports `document.untyped` at `docs/notes.md`

### REQ-DOC-006: Check ids

status: active

Every node SHALL have an id that fits its type's `id` pattern, where `{n:K}` stands for a decimal number of at least K digits, `{slug}` for lowercase ASCII letters and digits in groups joined by `-`, `{<field>}` for the value of that field of the node, and `{document.<field>}` for that field of an item's document; no two nodes of the repository, documents and items together, SHALL have the same id; and where a type's `path` holds `{id}`, a document's path SHALL fit that pattern with its id filled in and `{slug}` standing for any slug. Bondstone SHALL report a document without an id as `id.missing`, an id that does not fit as `id.format`, a path that does not fit as `id.place`, and every node of an id used more than once as `id.duplicate`, naming the places of the others.

A document without an id is checked further with the id that its place names, if it names one. Ids are compared exactly, case included. The slug in a place is never checked, so a title can change without moving the file.

#### Scenario: Ids that fit

- GIVEN the decisions `ADR-001` and `ADR-1000`, the capability `CAP-habit-tracking` with `code: HAB` and the requirement `REQ-HAB-001`, and a type `release` with the id `"{version}"` and a release `1.2.0` with `version: 1.2.0`
- WHEN `bondstone check` runs
- THEN it reports nothing about their ids

#### Scenario: No id

- GIVEN `docs/adr/ADR-003-x.md` without `id`, and a capability with `constrained-by: [ADR-003]`
- WHEN `bondstone check` runs
- THEN it reports `id.missing` at `docs/adr/ADR-003-x.md`, and no `link.broken`

#### Scenario: Ids that do not fit

- GIVEN a decision with `id: ADR-01`, a capability with `id: CAP-Habits`, a release with `id: 1.2.0` and `version: 1.3.0`, and a requirement `REQ-REM-001` in a capability with `code: HAB`
- WHEN `bondstone check` runs
- THEN it reports four `id.format` errors, each with the pattern, and for the release and the requirement the value that `{version}` and `{document.code}` stand for

#### Scenario: Not where the place says

- GIVEN `docs/adr/ADR-002-x.md` with `id: ADR-003`, and `docs/adr/notes.md` with `id: ADR-004`
- WHEN `bondstone check` runs
- THEN it reports `id.place` at each, saying that the path of `ADR-003` fits `docs/adr/ADR-003-{slug}.md` and that of `ADR-004` fits `docs/adr/ADR-004-{slug}.md`

#### Scenario: The slug is not checked

- GIVEN `docs/adr/ADR-005-use-firebase.md` with the title `Store habits locally`
- WHEN `bondstone check` runs
- THEN it reports nothing about its place

#### Scenario: Used twice

- GIVEN `docs/adr/ADR-001-a.md` and `docs/adr/ADR-001-b.md`, both with `id: ADR-001`, and two capabilities with `code: HAB` that each have a requirement `REQ-HAB-001`
- WHEN `bondstone check` runs
- THEN it reports four `id.duplicate` errors, one at each, each naming the place of the other

### REQ-DOC-007: Check the fields of a document

status: active

The frontmatter of a document of a pack's type SHALL hold `id`, `type`, `title`, `status` when its type has a lifecycle, `owner` when it is owned, and every required field of its type, and no key but these, the other fields of the type and the links from it; each value SHALL be what its field expects: text that is not empty for `title` and `owner`, one of the lifecycle's statuses for `status`, and for a declared field a value of its `type` (text exactly as written, a date `YYYY-MM-DD`, a decimal integer, `true` or `false`, or a semantic version `MAJOR.MINOR.PATCH`), a list of such values when it is `many` and one value otherwise, one of its `values` when it has them, and text that matches its `pattern` when it has one. Bondstone SHALL report a missing field as `field.missing`, a key that is no field and no link as `field.unknown`, and a value that does not fit as `field.invalid`.

A file of another tool has no fields that bondstone checks, as REQ-ADP-008 says. A key without a value counts as missing. A `status` in a document whose type has a derived status is unknown, since the status follows from files; a key that is the inverse of a link to the type is unknown too, and its message names the link to write in the other node.

#### Scenario: Missing fields

- GIVEN a decision without `title` and `date`, and with `owner:` and no value
- WHEN `bondstone check` runs
- THEN it reports three `field.missing` errors, for `title`, `owner` and `date`

#### Scenario: An unknown key

- GIVEN a capability with `constrained_by: [ADR-001]`
- WHEN `bondstone check` runs
- THEN it reports `field.unknown` for `constrained_by`, listing the fields and links of `capability`

#### Scenario: An inverse

- GIVEN `ADR-001` with `superseded-by: ADR-002`
- WHEN `bondstone check` runs
- THEN it reports `field.unknown` for `superseded-by`, saying to write `supersedes: ADR-001` in `ADR-002` instead

#### Scenario: Values that do not fit

- GIVEN a decision with `status: approved` and `date: 08.12.2026`, a capability with `code: hab`, a bug with `cause: unknown`, and a release with `version: 1.0`
- WHEN `bondstone check` runs
- THEN it reports five `field.invalid` errors, each saying what was expected: the statuses of `adr`, a date `YYYY-MM-DD`, the pattern of `code`, the values of `cause`, and a semantic version

#### Scenario: Text stays as written

- GIVEN a decision with `title: no` and a capability with `title: 1.0`
- WHEN `bondstone check` runs
- THEN it reports nothing about their titles

#### Scenario: One value or many

- GIVEN a type with a field `tags` that is `many` and a field `area` that is not, and a document with `tags: urgent` and `area: [ui, db]`
- WHEN `bondstone check` runs
- THEN it reports `field.invalid` for both, saying that a list and one value were expected

#### Scenario: A status that is derived

- GIVEN a type whose status is derived, and one of its documents with `status: done`
- WHEN `bondstone check` runs
- THEN it reports `field.unknown` for `status`, saying that the status of that type follows from files

### REQ-DOC-008: Require the sections of a type

status: active

A document SHALL have each section that its type lists under `sections`, as a level-2 heading whose text is exactly the section's name, followed by something other than blank lines before the next heading of level 1 or 2; bondstone SHALL report each one that is missing or holds only blank lines as `section.missing`.

Headings in code blocks, and headings that are not at the top level of the body, do not count. A document may have sections that its type does not list.

#### Scenario: A missing section

- GIVEN a decision without `## Consequences`, and with a section `## Notes`
- WHEN `bondstone check` runs
- THEN it reports `section.missing` for `Consequences` only

#### Scenario: A section with only blank lines

- GIVEN a decision whose `## Context` is followed by three blank lines and then `## Decision`, and a copy with CRLF line endings and a byte-order mark
- WHEN `bondstone check` runs on each
- THEN both report `section.missing` for `Context`

#### Scenario: Headings that do not count

- GIVEN a decision whose only `## Decision` is inside a fenced code block, and whose only `## Consequences` is written `## consequences`
- WHEN `bondstone check` runs
- THEN it reports `section.missing` for `Decision` and for `Consequences`

### REQ-DOC-009: Read items

status: active

In the section that an item type names under `section`, bondstone SHALL read as an item each heading at the level of the type's `heading` pattern that fits it, where `{id}` stands for text without spaces and `{title}` for text that is not empty, with the content up to the next heading of the same or a higher level, and SHALL report a heading at that level in that section that does not fit as `document.item-heading`. It SHALL read an item's field block, the paragraph that directly follows its heading when the first line of that paragraph starts with a lowercase key followed by `: `, in which every line is `key: value`, each value read as in frontmatter, `status` is one of the lifecycle's statuses, and every other key is a field of the item type or a link from it; it SHALL report a line that is not `key: value`, a key written a second time and a value that does not fit as `field.invalid`, and a key that is no field and no link as `field.unknown`. An item without `status` has its type's `default` status, and without a default it is a `field.missing` error at its heading, as is an item without a required field of its type.

Deeper headings, such as a scenario's, are part of the item above them. Headings in code blocks, and headings that are not at the top level of the body, do not count. A paragraph that follows another block, or a deeper heading, is no field block.

#### Scenario: Items and their content

- GIVEN a capability with `code: HAB` whose section Requirements holds `### REQ-HAB-001: Create a habit` with a statement and `#### Scenario: One habit`, and `### REQ-HAB-002: Log a completion` with the field block `status: planned`
- WHEN `bondstone check` runs
- THEN it reports nothing, and writes `Checked 1 document and 2 items.`

#### Scenario: Headings that are no items

- GIVEN the same capability with `### REQ-HAB-003 Snooze` and `### REQ-HAB-004:` in its section Requirements
- WHEN `bondstone check` runs
- THEN it reports `document.item-heading` at each of the two headings, each with the pattern `### {id}: {title}`

#### Scenario: Headings elsewhere

- GIVEN the same capability with `### Background` in its section Purpose, `### REQ-HAB-009: Example` inside a fenced code block in its section Requirements, and `### REQ-HAB-008: Quoted` inside a block quote there
- WHEN `bondstone check` runs
- THEN it reports nothing about them, and they are no items

#### Scenario: A field block that does not fit

- GIVEN requirements with the field blocks `status: done`, `priority: high`, and `status: planned` followed by the line `owner Sam`
- WHEN `bondstone check` runs
- THEN it reports `field.invalid` for `done` with the statuses `planned`, `active` and `removed`, `field.unknown` for `priority`, and `field.invalid` at the line `owner Sam`

#### Scenario: Prose is no field block

- GIVEN a requirement whose first paragraph is `The app SHALL let the user snooze a reminder: once.`
- WHEN `bondstone check` runs
- THEN it reports nothing about it

#### Scenario: Only directly below the heading

- GIVEN a requirement `REQ-HAB-001` whose heading is followed directly by `#### Scenario: One` and then the paragraph `given: a habit`, and a requirement `REQ-HAB-002` whose heading is followed by the list `- a note` and then the paragraph `status: done`
- WHEN `bondstone check` runs
- THEN it reports nothing: no `field.unknown` for `given` and no `field.invalid` for `done`

#### Scenario: Default status

- GIVEN an item type with a lifecycle that has `default: active` and another whose lifecycle has no default, and an item of each without a field block
- WHEN `bondstone check` runs
- THEN it reports only `field.missing` for `status`, at the heading of the second item

#### Scenario: A required field, and a field written twice

- GIVEN an item type with a required field `priority`, and two of its items: one without a field block, and one whose field block writes `priority: high` on two lines
- WHEN `bondstone check` runs
- THEN it reports `field.missing` for `priority` at the heading of the first, and `field.invalid` at the second of the two lines

### REQ-DOC-010: Report placeholders left in a document

status: active

Bondstone SHALL report each placeholder in the body of a document of a pack's type, text from `{{` to the next `}}` outside code blocks and inline code, also when it spans lines, as `document.placeholder` at its start: a warning while the document is in the first status of its type's lifecycle, and an error in any other status and in a type without a lifecycle.

#### Scenario: In the first status

- GIVEN a proposed decision whose Context is `{{ Why a decision is needed }}`
- WHEN `bondstone check` runs
- THEN it reports a `document.placeholder` warning at that line, and the exit status is 0

#### Scenario: After the first status

- GIVEN the same decision, accepted
- WHEN `bondstone check` runs
- THEN it reports a `document.placeholder` error, and the exit status is 1

#### Scenario: A type without a lifecycle

- GIVEN a type `note` without a lifecycle, and a note with a placeholder
- WHEN `bondstone check` runs
- THEN it reports a `document.placeholder` error

#### Scenario: Over several lines

- GIVEN a proposed decision with `{{ What` on line 12 and `this is }}` on line 13
- WHEN `bondstone check` runs
- THEN it reports one `document.placeholder` at line 12

#### Scenario: Not placeholders

- GIVEN a proposed decision with `{{ x }}` in a fenced code block, `` `{{ y }}` `` in inline code, and `{{ z` with no `}}` after it
- WHEN `bondstone check` runs
- THEN it reports no `document.placeholder`

### REQ-DOC-011: Check links

status: active

Bondstone SHALL read as links the top-level frontmatter keys of a document of a pack's type, the keys of an item's field block, and the keys of a file of another tool that REQ-ADP-007 names, that name a link from the node's type, by its short name or as `<component>/<link>`, each with one id or a list of ids, and SHALL report a target that is no node as `link.broken`, a target whose type the link's `to` does not allow, by type or by role, as `link.target-type`, a node that names itself as `link.self`, fewer distinct targets than the link's `min` or more than its `max` as `link.count`, an id named twice under one link as `field.invalid`, and a short name that more than one component in use declares as a link from the type as `link.ambiguous`, which is then not read.

A value that is not an id or a list of ids is `field.invalid`. A path is no id: a link to one is broken.

#### Scenario: Links that hold

- GIVEN a capability with `constrained-by: [ADR-001, ADR-002]`, both of which exist
- WHEN `bondstone check` runs
- THEN it reports nothing about the link

#### Scenario: Broken links

- GIVEN a capability with `constrained-by: [ADR-001, ADR-009]` where only `ADR-001` exists, and another with `constrained-by: docs/adr/ADR-001-x.md`
- WHEN `bondstone check` runs
- THEN it reports `link.broken` for `ADR-009`, and `link.broken` for `docs/adr/ADR-001-x.md` with a hint that says to write the id `ADR-001` instead of a path

#### Scenario: A target of another type

- GIVEN a capability with `constrained-by: [CAP-other]`, an existing capability
- WHEN `bondstone check` runs
- THEN it reports `link.target-type`, saying that `constrained-by` goes to `adr`

#### Scenario: A target by role

- GIVEN a bridge that gives the type `bug` the role `change` and has a link `delivers` from `{role: change}` to `requirement`, a bug with `delivers: [REQ-HAB-001]`, and another with `delivers: [CAP-habits]`
- WHEN `bondstone check` runs
- THEN it reports `link.target-type` for `CAP-habits` only

#### Scenario: Itself

- GIVEN `ADR-002` with `supersedes: ADR-002`
- WHEN `bondstone check` runs
- THEN it reports `link.self`

#### Scenario: Too few or too many

- GIVEN `ADR-003` with `supersedes: [ADR-001, ADR-002]`, where `supersedes` has `max: 1`, and a link `implements` with `min: 1` that a command does not write
- WHEN `bondstone check` runs
- THEN it reports `link.count` for each, saying how many targets the link allows

#### Scenario: Named twice

- GIVEN a capability with `constrained-by: [ADR-001, ADR-001]`
- WHEN `bondstone check` runs
- THEN it reports `field.invalid` at the second `ADR-001`

#### Scenario: An ambiguous link

- GIVEN two bridges in use that each declare a link `implements` from `command`, a command with `implements: CAP-x`, and another with `one/implements: CAP-x`
- WHEN `bondstone check` runs
- THEN it reports `link.ambiguous` for the first, naming both qualified links, and nothing about the second

#### Scenario: A link of an item

- GIVEN a link `refines` from `requirement` to `requirement`, and requirements with the field blocks `refines: REQ-HAB-001` and `refines: REQ-HAB-099`, where only `REQ-HAB-001` exists
- WHEN `bondstone check` runs
- THEN it reports `link.broken` for `REQ-HAB-099` at its line in the field block, and nothing about the first

### REQ-DOC-012: Check supersession

status: active

For a type with the trait `supersedable`, where a successor names under the trait's `link` the document it replaces, bondstone SHALL report as `supersession.status` a replaced document whose status is not the trait's `status`, with the fix `bondstone status <id> <the trait's status>` when its lifecycle allows that step from its status and its status may still change, and no fix otherwise; as `supersession.multiple` a document that more than one successor names; as `supersession.final` a successor whose status is final, without a next step, and is not the trait's `status`; as `supersession.cycle` every document of a cycle of replacements; and as the warning `supersession.dangling` a document with the trait's `status` that no successor names.

A lifecycle without steps has no final status.

#### Scenario: A chain

- GIVEN `ADR-001` superseded, `ADR-002` superseded with `supersedes: ADR-001`, and `ADR-003` accepted with `supersedes: ADR-002`
- WHEN `bondstone check` runs
- THEN it reports nothing about supersession

#### Scenario: Replaced but not superseded

- GIVEN `ADR-001` accepted, and `ADR-002` with `supersedes: ADR-001`
- WHEN `bondstone check --format json` runs, then the fix it offers
- THEN it reports `supersession.status` at the `status` of `ADR-001`, naming `ADR-002`, with `fix` `["bondstone", "status", "ADR-001", "superseded"]`; the fix ends with exit status 0, and the next check reports nothing about supersession

#### Scenario: No fix where the step is not allowed

- GIVEN `ADR-001` proposed, and `ADR-002` with `supersedes: ADR-001`
- WHEN `bondstone check --format json` runs
- THEN it reports `supersession.status` on `ADR-001` with `fix` `null`, since `proposed` cannot step to `superseded`

#### Scenario: Replaced twice

- GIVEN `ADR-001` superseded, and `ADR-002` and `ADR-003` both with `supersedes: ADR-001`
- WHEN `bondstone check` runs
- THEN it reports `supersession.multiple` on `ADR-001`, naming `ADR-002` and `ADR-003`

#### Scenario: Replaced by a final status

- GIVEN `ADR-001` superseded, and `ADR-002` rejected with `supersedes: ADR-001`
- WHEN `bondstone check` runs
- THEN it reports `supersession.final` on `ADR-002`

#### Scenario: A cycle

- GIVEN `ADR-001` superseded with `supersedes: ADR-002`, and `ADR-002` superseded with `supersedes: ADR-001`
- WHEN `bondstone check` runs
- THEN it reports `supersession.cycle` on each, naming the cycle

#### Scenario: Superseded by nothing

- GIVEN `ADR-004` superseded, which no decision names under `supersedes`
- WHEN `bondstone check` runs
- THEN it reports a `supersession.dangling` warning on `ADR-004`, and the exit status is 0

#### Scenario: No steps, no final status

- GIVEN a supersedable type whose lifecycle has `statuses: [current, replaced, retired]` and no steps, with `status: replaced`, a document in `replaced`, and its successor in `retired`
- WHEN `bondstone check` runs
- THEN it reports nothing about supersession

### REQ-DOC-013: Derive a status from files

status: active

For a type with a `derived-status`, bondstone SHALL give each document the status of the first entry whose condition holds, `exists: <file>` when that file exists and `tasks-done: <file>` when it holds at least one task and every task is ticked, with files relative to the document's folder and seen as git sees them; when none holds the document has no status. A file that `tasks-done` names and that exists but cannot be read, because it is a symbolic link, which bondstone does not follow, or is not UTF-8, holds no task and SHALL be reported as `document.unreadable` at that file, on the document, once. A task is a line outside code blocks that starts, after spaces or tabs, with `- ` or `* ` followed by `[ ]`, `[x]` or `[X]` and a space or the end of the line, and it is ticked unless it holds `[ ]`.

The scenarios see a status through supersession. They use a type `memo` with the path `docs/memos/{id}/memo.md` that is supersedable with the status `retired`, so that a retired memo that no successor names is a `supersession.dangling` warning and a memo in any other status is not.

#### Scenario: A file exists

- GIVEN `memo` with `derived-status: [{status: retired, when: {exists: retired.txt}}]`, the memo `docs/memos/M-1/memo.md`, and `docs/memos/M-1/retired.txt`
- WHEN `bondstone check` runs, and again after `retired.txt` is deleted
- THEN the first run reports `supersession.dangling` on `M-1`, and the second reports nothing

#### Scenario: Tasks done

- GIVEN `memo` with `derived-status: [{status: retired, when: {tasks-done: tasks.md}}]`, and next to the memo a `tasks.md` with the lines `- [x] a`, `* [X] b` and `  - [x] c`
- WHEN `bondstone check` runs, again after the line `- [ ] d` is added, and again with a `tasks.md` that holds no task
- THEN the first run reports `supersession.dangling` on the memo, and the other two report nothing

#### Scenario: Tasks in code

- GIVEN the same `memo`, and a `tasks.md` with `- [x] a` and, inside a fenced code block, `- [ ] b`
- WHEN `bondstone check` runs
- THEN it reports `supersession.dangling` on the memo

#### Scenario: Tasks with CRLF and a byte-order mark

- GIVEN the same `memo`, and a `tasks.md` with CRLF line endings and a byte-order mark whose only line is `- [x] a`
- WHEN `bondstone check` runs
- THEN it reports `supersession.dangling` on the memo

#### Scenario: The first that holds

- GIVEN `memo` with `derived-status: [{status: open, when: {exists: open.txt}}, {status: retired, when: {exists: retired.txt}}]`, and both files next to the memo
- WHEN `bondstone check` runs
- THEN it reports nothing, since the memo is open

#### Scenario: An ignored file does not exist

- GIVEN `memo` with `derived-status: [{status: retired, when: {exists: retired.txt}}]`, and `retired.txt` next to the memo, listed in `.gitignore` and not tracked
- WHEN `bondstone check` runs
- THEN it reports nothing

#### Scenario: A task file that cannot be read

- GIVEN `memo` with `derived-status: [{status: retired, when: {tasks-done: tasks.md}}]`, the memo `M-1` with a `tasks.md` in Latin-1 whose only line is `- [x] café`, and the memo `M-2` whose `tasks.md` is a symbolic link to that of `M-1`
- WHEN `bondstone check` runs
- THEN it reports `document.unreadable` at each `tasks.md`, the first saying that it is not UTF-8 and the second that it is a symbolic link, each with the memo's id as `node`, and no `supersession.dangling`; the exit status is 1

### REQ-DOC-014: Report each problem of a document where it lies

status: active

Bondstone SHALL report each problem of a document at the line and column of what it concerns: a key or a value of the frontmatter, a line or a value of a field block, the heading of an item, the start of a placeholder; and at the file without a line when something is missing from a document, or at the heading of an item when it is missing from that item. With `--format json` it SHALL name under `node` the id of the node a problem lies on, or `null` for a document that is not loaded, and under `detail` what tells the problem apart from others of its rule on the same node: the field for `field.*` (the line itself for a line of a field block that is not `key: value`), the section for `section.missing`, the target for `link.broken`, `link.target-type` and `link.self`, the link for `link.count` and `link.ambiguous`, the id for `id.duplicate`, and `null` for every other check. It SHALL NOT report a problem that follows only from another one it reports: nothing but its own problem about a document that is not loaded, and no `link.broken` for the id that such a document states or that its place names, nor for the id of an item whose heading its body holds, when the body can be read and the document's type is known: the type it states, when that is a document type in use, or else the only type whose place it is in.

The line of a problem in a document with a byte-order mark or CRLF line endings is the same as in its copy without them.

#### Scenario: Places

- GIVEN `docs/adr/ADR-001-x.md` with an unknown key on line 6 and without the section Consequences, and a capability whose line 7 is `constrained-by: [ADR-001, ADR-009]`
- WHEN `bondstone check` runs
- THEN it reports `docs/adr/ADR-001-x.md:6:1: error field.unknown: `, `docs/adr/ADR-001-x.md: error section.missing: `, and `link.broken` at line 7, column 27, each followed by a message and a `Hint: ` that is not empty

#### Scenario: Node and detail as data

- GIVEN the same repository
- WHEN `bondstone check --format json` runs
- THEN the `section.missing` diagnostic has `node` `"ADR-001"` and `detail` `"Consequences"`, and the `link.broken` diagnostic has the capability's id as `node` and `detail` `"ADR-009"`

#### Scenario: A document that is not loaded

- GIVEN `docs/adr/ADR-005-x.md` with `type: decision` and `id: ADR-005`, `docs/adr/ADR-006-y.md`, which is not UTF-8, and a capability with `constrained-by: [ADR-005, ADR-006]`
- WHEN `bondstone check --format json` runs
- THEN it reports only `document.unknown-type` and `document.unreadable`, each with `node` `null`

#### Scenario: Items of a document that is not loaded

- GIVEN `docs/capabilities/CAP-old.md` with `type: capabilty` and the requirement `### REQ-OLD-001: Archive`, `docs/capabilities/CAP-new.md` without frontmatter and with the requirement `### REQ-NEW-001: Export`, and a capability whose requirement has the field block `refines: [REQ-OLD-001, REQ-NEW-001, REQ-OLD-002]`
- WHEN `bondstone check` runs
- THEN it reports `document.unknown-type` at `CAP-old`, `document.no-frontmatter` at `CAP-new`, and `link.broken` for `REQ-OLD-002` only
