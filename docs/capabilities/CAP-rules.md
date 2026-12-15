---
id: CAP-rules
type: capability
title: Rules
status: active
owner: Adam Dworzyński
code: RUL
depends-on: [CAP-configuration, CAP-documents, CAP-code, CAP-history, CAP-output]
constrained-by: [ADR-005, ADR-020, ADR-021, ADR-023, ADR-024, ADR-031, ADR-032, ADR-035, ADR-036, ADR-037, ADR-038, ADR-039, ADR-041, ADR-042, ADR-045, ADR-046, ADR-047, ADR-048, ADR-061, ADR-063]
---

## Purpose

Packs, bridges, presets and the profile ask things of a repository that the engine itself does not know: an accepted decision records its alternatives, a finished change delivers only what is built, every package has a README. Bondstone runs these rules in every check: node rules on the nodes that their selectors match, and existence rules on the files that their globs match; and in a check against a base, diff rules on the change: code, files or nodes that changed set a diff rule off, and it asks that the change created or edited a change record, that every living spec whose tagged code changed was updated too, or that the capabilities a newly finished change names were. Bondstone verifies that a change was folded into the living documents and never merges anything into them. It reports each violation with its place, the rule's hint and, where one command resolves it, that command. People and agents can list every rule with the severity in force and where it comes from, and ask the tool what a rule, a type or a built-in check wants before they write. The same repository gives the same violations on every machine, whatever the line endings of its files.

## Requirements

### REQ-RUL-001: Run node and existence rules in every check

status: active

`bondstone check` SHALL run every node rule and every existence rule of the packs, bridges and presets in use and of the profile, after the built-in checks, and report each violation under the rule's full name, such as `adr/alternatives`, `team/signed` or `profile/readme`, at the rule's effective severity, without the violations that a waiver drops, with the node it lies on under `node` and the detail of its requirement under `detail`; a rule whose effective severity is `ignore` reports nothing. Diff rules SHALL NOT run in a check without a base.

A violation of a node rule lies on its node: at the node's document without a line, or at its heading when it is an item, unless its requirement gives another place. A violation of an existence rule lies on the file that matched, without a line and without a node. Its message names the node or the file, the rule, and what was found where the rule asked for something else.

#### Scenario: A rule that holds and one that breaks

- GIVEN the pack `adr` with its rule `alternatives`, a warning that an accepted decision has the section Alternatives, and two accepted decisions, `ADR-001` with that section and `ADR-002` without it
- WHEN `bondstone check --format json` runs
- THEN `diagnostics` holds one warning with `rule` `"adr/alternatives"`, `file` the document of `ADR-002`, `line` and `column` `null`, `node` `"ADR-002"`, `detail` `"Alternatives"` and the rule's hint with `ADR-002` in place of `{node}`; and the exit status is 0

#### Scenario: Rules of presets and the profile

- GIVEN a profile that extends a preset `team` whose rule `signed` requires the field `owner` of every `adr`, and that has a rule `dated` that requires the field `date`, and a decision without `owner` and without `date`
- WHEN `bondstone check` runs
- THEN it reports `team/signed` and `profile/dated` on that decision, besides `field.missing` for both fields, and the exit status is 1

#### Scenario: Severities and waivers

- GIVEN the repository of *A rule that holds and one that breaks* with a third accepted decision `ADR-003` without Alternatives, a profile with `severities: {adr/alternatives: error}`, and a waiver of `adr/alternatives` on the node `ADR-003` until 2027-06-30
- WHEN `bondstone check --date 2027-01-01` runs
- THEN it reports `adr/alternatives` as an error on `ADR-002` only, reports no `waiver.unused`, and the exit status is 1

#### Scenario: Ignored

- GIVEN the same repository with `severities: {adr/alternatives: ignore}` and no waiver
- WHEN `bondstone check` runs
- THEN it reports nothing about `adr/alternatives`, and the exit status is 0

#### Scenario: A violation on an item

- GIVEN the pack `capability`, and an active capability whose requirement `REQ-HAB-002`, under its heading on line 21, has no SHALL or MUST
- WHEN `bondstone check` runs
- THEN it reports `capability/normative` at line 21, column 1 of the capability's file, on the node `REQ-HAB-002`

#### Scenario: No diff rule without a base

- GIVEN a profile with a diff rule `specs-updated` whose `on` is `{code: true}`, and a code file that a tag covers
- WHEN `bondstone check` runs
- THEN it reports nothing about `profile/specs-updated`, and the exit status is 0

#### Scenario: CRLF and a byte-order mark

- GIVEN the repository of *A rule that holds and one that breaks*, and a copy whose profile, manifest and documents have CRLF line endings and a byte-order mark
- WHEN `bondstone check --format json` runs in each
- THEN both outputs are identical

### REQ-RUL-002: Select nodes by type, role and trait

status: active

A selector's `type` SHALL hold for a node whose type is the one named or one of a list, read as REQ-CFG-021 says; its `role` for a node whose type has the role named or one of a list, given by a bridge, an adapter or the profile; and its `trait` for a node whose type has the trait named or one of a list.

#### Scenario: By type

- GIVEN a pack `notes` with the document types `note` and `memo`, each with an optional field `summary`, a rule with `select: {type: note}` and `require: {field: summary}`, and a note and a memo without a summary
- WHEN `bondstone check` runs
- THEN it reports `notes/<rule>` on the note only

#### Scenario: A list of types

- GIVEN the same pack, a rule with `select: {type: [note, memo]}`, and the same documents
- WHEN `bondstone check` runs
- THEN it reports the rule on both

#### Scenario: A qualified type

- GIVEN the packs `a` and `b` in use, each with a type `note`, a profile rule with `select: {type: a/note}` and `require: {field: summary}`, and a note of each type without a summary
- WHEN `bondstone check` runs
- THEN it reports the rule on the note of `a/note` only

#### Scenario: By role

- GIVEN the pack `notes` and a profile with `roles: {change: [memo]}` and a rule with `select: {role: change}` and `require: {field: summary}`, and a note and a memo without a summary
- WHEN `bondstone check` runs
- THEN it reports `profile/<rule>` on the memo only

#### Scenario: By a role that an adapter gives

- GIVEN a profile with `adapters: [speckit@^1.0]` and a rule with `select: {role: change}` and `require: {section: Never}`, the library of this repository installed, pins that `bondstone update` wrote, and the feature `001-a`
- WHEN `bondstone check` runs
- THEN it reports `profile/<rule>` on `001-a`

#### Scenario: By trait

- GIVEN the pack `notes`, where only `memo` has the trait `owned`, a rule with `select: {trait: owned}`, and the same documents
- WHEN `bondstone check` runs
- THEN it reports the rule on the memo only

### REQ-RUL-003: Select nodes by status and whether they are finished

status: active

A selector's `status` SHALL hold for a node whose status is the one named or one of a list: the status it writes, its type's default status when it is an item that writes none, or the status derived from its files; a node without a status matches no `status`. `finished: true` SHALL hold for a node whose status is one that its type lists under `finished`, and `finished: false` for every other node, those of a type without the trait `finished` included.

#### Scenario: By status

- GIVEN the pack `adr`, decisions in the statuses proposed, accepted and rejected, and a profile rule with `select: {type: adr, status: [accepted, rejected]}` and `require: {section: Alternatives}`, none of them with that section
- WHEN `bondstone check` runs
- THEN it reports the profile rule on the accepted and the rejected decision only

#### Scenario: The default status of an item

- GIVEN the pack `capability`, whose requirements are active by default, a capability with `REQ-HAB-001` without a status line and `REQ-HAB-002` planned, and a profile rule with `select: {type: requirement, status: active}` and `require: {tagged: true}`, neither tagged
- WHEN `bondstone check` runs
- THEN it reports the profile rule on `REQ-HAB-001` only

#### Scenario: A derived status

- GIVEN a type `feature` with an optional field `summary`, whose status is derived, `done` when `tasks.md` next to it has every task ticked, a feature whose tasks are all ticked and one with a task left, and a rule with `select: {type: feature, status: done}` and `require: {field: summary}`, neither with a summary
- WHEN `bondstone check` runs
- THEN it reports the rule on the first feature only

#### Scenario: Finished

- GIVEN the pack `bug`, where `fixed` counts as finished, an open bug and a fixed one, the pack `notes` without the trait `finished` and one note, and profile rules with `select: {finished: true}` and `select: {finished: false}`, each requiring a field `summary` that none of them has
- WHEN `bondstone check` runs
- THEN it reports the first rule on the fixed bug, and the second on the open bug and on the note

### REQ-RUL-004: Select nodes by whether code is tagged for them

status: active

A selector's `tagged: true` SHALL hold for a node that a tag names whose region covers code, in a file that the profile reads as code, and `tagged: false` for every other node; a tag that covers no code, a tag of a node's item and a tag in a file that is not code do not tag the node.

#### Scenario: Tagged and not

- GIVEN the pack `capability`, a capability with the planned requirements `REQ-HAB-001`, tagged above a function in `src/habits.go`, and `REQ-HAB-002`, not tagged, and a profile rule with `select: {type: requirement, tagged: true}` and `require: {section: Notes}`, neither with that section
- WHEN `bondstone check` runs
- THEN it reports the profile rule on `REQ-HAB-001` only

#### Scenario: Tags that do not count

- GIVEN the same capability, with `REQ-HAB-002` named by a tag that has only blank lines below it, a tag of `REQ-HAB-001` in `notes/habits.txt`, which `code.include` does not name, and a profile rule with `select: {type: requirement, tagged: false}` and `require: {section: Notes}`, neither with that section
- WHEN `bondstone check` runs
- THEN it reports the profile rule on both requirements

#### Scenario: A document is not its items

- GIVEN the same capability, with `REQ-HAB-001` tagged and no tag for the capability, and a profile rule with `select: {type: capability, tagged: true}` and `require: {section: Notes}`, which it does not have
- WHEN `bondstone check` runs
- THEN it reports nothing about that rule

### REQ-RUL-005: Select nodes by the values of their fields

status: active

A selector's `fields` SHALL hold for a node when, for each field it names, the node's value equals the value given or one of a list, compared as the field's type reads them, so that a date with or without quotes is the same date; a field that holds a list matches when one of its values does; a node that does not set the field never matches. The fields `id`, `title`, `status` and `owner` are compared as text.

#### Scenario: Text and lists of values

- GIVEN the pack `notes`, whose note has a text field `area`, notes with `area: billing`, `area: search` and no `area`, and a rule with `select: {type: note, fields: {area: [billing, search]}}` and `require: {field: summary}`, none with a summary
- WHEN `bondstone check` runs
- THEN it reports the rule on the first two notes only

#### Scenario: Dates and booleans

- GIVEN a note type with a date field `due` and a boolean field `urgent`, notes with `due: 2027-01-31` and `urgent: true`, `due: "2027-01-31"` and `urgent: false`, and a rule with `select: {fields: {due: 2027-01-31, urgent: true}}` and `require: {section: Notes}`, neither with that section
- WHEN `bondstone check` runs
- THEN it reports the rule on the first note only

#### Scenario: A field that holds a list

- GIVEN a note type with a field `tags` that has `many: true`, a note with `tags: [ui, billing]` and one with `tags: [ui]`, and a rule with `select: {fields: {tags: billing}}` and `require: {section: Notes}`, neither with that section
- WHEN `bondstone check` runs
- THEN it reports the rule on the first note only

#### Scenario: Fields every node has

- GIVEN decisions owned by `kim` and `sam`, and a profile rule with `select: {type: adr, fields: {owner: kim}}` and `require: {section: Alternatives}`, neither with that section
- WHEN `bondstone check` runs
- THEN it reports the rule on the decision owned by `kim` only

#### Scenario: A field of an item

- GIVEN a requirement type with a field `priority`, a requirement whose field block holds `priority: high` and one with `priority: low`, and a rule with `select: {type: requirement, fields: {priority: high}}` and `require: {tagged: true}`, neither tagged
- WHEN `bondstone check` runs
- THEN it reports the rule on the first requirement only

### REQ-RUL-006: Combine selectors with all, any and not

status: active

The keys of one selector SHALL all have to hold; `all` SHALL hold when every selector of its list holds, and holds for an empty list; `any` SHALL hold when at least one selector of its list holds, and never for an empty list; and `not` SHALL hold when its selector does not; these nest to any depth. An empty selector holds for every node.

#### Scenario: Keys of one map

- GIVEN decisions proposed and accepted, owned by `kim` and by `sam`, and a profile rule with `select: {type: adr, status: accepted, fields: {owner: kim}}` and `require: {section: Alternatives}`, none with that section
- WHEN `bondstone check` runs
- THEN it reports the rule on the accepted decision of `kim` only

#### Scenario: any and not

- GIVEN the same decisions and a rule with `select: {type: adr, any: [{status: proposed}, {fields: {owner: kim}}], not: {status: rejected}}` and the same requirement
- WHEN `bondstone check` runs
- THEN it reports the rule on the proposed decisions and on the accepted decision of `kim`

#### Scenario: Nested

- GIVEN the same decisions and a rule with `select: {not: {any: [{type: capability}, {all: [{status: accepted}, {fields: {owner: sam}}]}]}}` and the same requirement, with the pack `capability` in use besides `adr`, since a selector names only types that are in use
- WHEN `bondstone check` runs
- THEN it reports the rule on every decision but the accepted one of `sam`

#### Scenario: Empty lists and an empty selector

- GIVEN the same decisions and three profile rules with `select: {all: []}`, `select: {any: []}` and `select: {}`, each with the same requirement
- WHEN `bondstone check` runs
- THEN it reports the first and the third rule on every decision, and the second on none

### REQ-RUL-007: Require that every target of a link matches

status: active

A `link` requirement with `all: <selector>` SHALL break once for each target of the link, or each source when it names an inverse, that exists and does not match the selector, with that target's id as the detail; it lies on the node, at the target's id in the node's frontmatter or field block for a link, and at the node itself for an inverse. A target that does not exist is no target, since `link.broken` reports it, and a node without targets holds.

#### Scenario: Targets that do not match

- GIVEN the pack `adr`, the pack `capability` and the bridge `adr-capability`, whose rule `open-decisions` requires that every decision a capability is constrained by is proposed or accepted, and `CAP-habits` on line 7 with `constrained-by: [ADR-001, ADR-002, ADR-003, ADR-009]`, where `ADR-001` is rejected, `ADR-002` accepted, `ADR-003` superseded by `ADR-004` and `ADR-009` does not exist
- WHEN `bondstone check --format json` runs
- THEN it reports `adr-capability/open-decisions` twice on `CAP-habits`, with the details `ADR-001` and `ADR-003`, each at the column of that id on line 7, and `link.broken` for `ADR-009`

#### Scenario: An inverse

- GIVEN the same packs, and a profile rule with `select: {type: adr, status: accepted}` and `require: {link: constrains, all: {status: active}}`, and an accepted decision that the active `CAP-habits` and the draft `CAP-export` are constrained by
- WHEN `bondstone check` runs
- THEN it reports the profile rule once on the decision, at its document without a line, with the detail `CAP-export`

#### Scenario: No targets

- GIVEN a capability with no `constrained-by`
- WHEN `bondstone check` runs
- THEN it reports nothing about `adr-capability/open-decisions`

### REQ-RUL-008: Require a number of linked nodes

status: active

A `link` requirement without `all` SHALL count the distinct targets of the link, or the sources when it names an inverse, that exist and match its `where` selector, or all that exist without one, and break when the count is below `min`, 1 unless given, or above `max`, unbounded unless given, with the link's name as written in the rule as the detail.

#### Scenario: At least one

- GIVEN the pack `cli`, the pack `capability` and the bridge `cli-capability`, whose rule `stable-implements` requires `{link: implements, min: 1}` of a stable command, and stable commands `CMD-add` without `implements` and `CMD-log` that implements `CAP-habits`
- WHEN `bondstone check --format json` runs
- THEN it reports `cli-capability/stable-implements` on `CMD-add` only, with the detail `implements`

#### Scenario: Where, and min by default

- GIVEN a profile rule with `select: {type: capability}` and `require: {link: constrained-by, where: {status: accepted}}`, a capability constrained only by a proposed decision, and one constrained by an accepted decision
- WHEN `bondstone check` runs
- THEN it reports the profile rule on the first capability only

#### Scenario: At most

- GIVEN a profile rule with `select: {type: capability}` and `require: {link: depends-on, min: 0, max: 1}`, and capabilities that depend on none, one and two others
- WHEN `bondstone check` runs
- THEN it reports the profile rule on the last capability only

#### Scenario: Counting an inverse

- GIVEN the bridge `adr-capability`, whose rule `accepted-constrains` requires `{link: constrains, min: 1}` of an accepted decision, an accepted decision that no capability names and one that `CAP-habits` names twice in the same list
- WHEN `bondstone check` runs
- THEN it reports `adr-capability/accepted-constrains` on the first decision only, besides what the built-in checks say about the repeated id

### REQ-RUL-009: Require a field

status: active

A `field` requirement SHALL break, with the field as the detail, when the node does not set the field: when it does not write it, or writes it with no value, with empty text or with an empty list; a value that its type does not allow still sets the field, since `field.invalid` reports it.

#### Scenario: Set and not

- GIVEN the pack `bug`, whose rule `cause-stated` requires the field `cause` of a fixed or rejected bug, and fixed bugs with `cause: silent`, without `cause`, with `cause:` and with `cause: ""`, and one with `cause: maybe`, which the field does not allow
- WHEN `bondstone check --format json` runs
- THEN it reports `bug/cause-stated` on the second, third and fourth bug, each with the detail `cause`, and `field.invalid` on the last, and on the fourth too, since empty text is no value that the field allows

#### Scenario: A field of an item

- GIVEN a requirement type with a field `priority`, and a profile rule with `select: {type: requirement}` and `require: {field: priority}`, and two requirements, one whose field block holds `priority: high` and one whose field block holds only `status: planned`
- WHEN `bondstone check` runs
- THEN it reports the profile rule at the heading of the second requirement only

### REQ-RUL-010: Require a section

status: active

A `section` requirement SHALL break, with the section as the detail, unless the node has a section of that heading text, exactly, that holds more than blank lines: for a document, a level-2 heading and what follows it up to the next heading of level 2 or higher; for an item, a heading below the item's own, inside it, and what follows it up to the next heading of the same level or higher. Headings in code blocks, inline code, block quotes and lists do not count.

#### Scenario: Missing, empty and present

- GIVEN accepted decisions, one with `## Alternatives` and a paragraph below it, one with `## Alternatives` and only blank lines up to the next heading, one with `## Alternatives considered`, and one with `## Alternatives` only inside a code block
- WHEN `bondstone check` runs
- THEN it reports `adr/alternatives` on the last three, each with the detail `Alternatives`

#### Scenario: A section of an item

- GIVEN a profile rule with `select: {type: requirement}` and `require: {section: Rationale}`, a requirement with a heading `#### Rationale` and text below it, and one whose `#### Rationale` stands in the next requirement's content only
- WHEN `bondstone check` runs
- THEN it reports the profile rule on the requirement without its own section only

### REQ-RUL-011: Require text that matches a pattern

status: active

A `text` requirement SHALL break unless its pattern matches somewhere in the node's text: a document's body below its frontmatter, an item's lines below its heading up to its end, or, with `section`, the lines of that section as REQ-RUL-010 finds it, which breaks when there is no such section; the detail is the section, or none. The text is read as principle 5 says: every line ends in LF, a CR before it is no part of the text, and a byte-order mark is not there; `^` and `$` match at the start and the end of each line.

#### Scenario: Normative words and scenarios

- GIVEN the pack `capability` and a capability with four requirements: the first and the last with a SHALL and a scenario, the second and the third with neither, so that the SHALL and the scenario that stand in the fourth do not count for the third
- WHEN `bondstone check` runs
- THEN it reports `capability/normative` and `capability/scenario` on the second and the third requirement, and nothing on the first and the last

#### Scenario: In a section

- GIVEN a profile rule with `select: {type: adr}` and `require: {text: '^Owner approved\.$', section: Decision}`, a decision whose Decision ends with the line `Owner approved.`, one whose Context holds that line and whose Decision does not, and one without a section Decision
- WHEN `bondstone check --format json` runs
- THEN it reports the profile rule on the second and the third decision, each with the detail `Decision`

#### Scenario: CRLF and a byte-order mark

- GIVEN the repository of *In a section*, and a copy whose documents have CRLF line endings and a byte-order mark
- WHEN `bondstone check --format json` runs in each
- THEN both outputs are identical: `$` matches before each CRLF, so the first decision passes in both

### REQ-RUL-012: Require a number of items

status: active

An `items` requirement SHALL count the items of the item type in the node that match its `where` selector, or all of them without one, and break when the count is below `min`, 1 unless given, or above `max`, unbounded unless given, with the item type as written in the rule as the detail; a node that holds no items of that type counts none.

#### Scenario: An active capability without requirements

- GIVEN the pack `capability`, whose rule `active-has-requirements` requires at least one requirement that is not removed of an active capability, and active capabilities with no requirement, with only removed ones, and with one planned
- WHEN `bondstone check --format json` runs
- THEN it reports `capability/active-has-requirements` on the first two, each with the detail `requirement`

#### Scenario: At most

- GIVEN a profile rule with `select: {type: capability}` and `require: {items: requirement, where: {status: planned}, min: 0, max: 2}`, and capabilities with two and three planned requirements
- WHEN `bondstone check` runs
- THEN it reports the profile rule on the second capability only

### REQ-RUL-013: Require that an item's document matches

status: active

A `document` requirement SHALL break, with no detail, when the document that holds the item does not match its selector; the violation lies on the item.

#### Scenario: An active requirement in a draft capability

- GIVEN the pack `capability`, whose rule `active-in-active` requires that an active requirement's document is active, a draft capability with an active requirement and a planned one, and an active capability with an active requirement
- WHEN `bondstone check` runs
- THEN it reports `capability/active-in-active` at the heading of the active requirement of the draft capability only, with a hint that names that requirement and its capability

### REQ-RUL-014: Require that a node is, or is not, tagged in code

status: active

A `tagged` requirement SHALL break, with no detail, when `tagged: true` is required of a node that is not tagged in code, or `tagged: false` of one that is, as REQ-RUL-004 tells them apart.

#### Scenario: Planned but tagged

- GIVEN the pack `cli`, whose rule `planned-untagged` warns when a planned command is tagged, a planned command `CMD-export` tagged in `src/export.go` and a planned command `CMD-log` that is not
- WHEN `bondstone check` runs
- THEN it reports `cli/planned-untagged` as a warning on `CMD-export` only

#### Scenario: Required to be tagged

- GIVEN a profile rule with `select: {type: command, status: stable}` and `require: {tagged: true}`, a stable command tagged in code and one whose only tag covers no code
- WHEN `bondstone check` runs
- THEN it reports the profile rule on the second command, besides `code.empty-region` at its tag

### REQ-RUL-015: Require a value in a structured file

status: active

A `file` requirement SHALL read the file at its path, with `{dir}` filled in by the folder of the node's document and `{stem}` by that document's name without its extension, as JSON when the path ends in `.json`, as YAML when it ends in `.yaml` or `.yml` and as TOML when it ends in `.toml`, follow its `key`, one map key after another, and break, with the path as filled in as the detail, unless the value there is a scalar that equals the node's `field`, or the `value` given, by its text as ADR-038 says. A file that the repository does not have, as git sees it, a symbolic link, a file that is not valid UTF-8 or cannot be parsed, a missing key, and a value that is a list, a map or a null break it too. The file is read as principle 5 says.

#### Scenario: A version in package.json

- GIVEN a type `module` with a text field `version` and the path `modules/{id}/module.md`, a profile rule with `select: {type: module}` and `require: {file: '{dir}/package.json', key: [version], field: version}`, `MOD-a` with `version: 1.2.0` beside a `package.json` that holds `"version": "1.2.0"`, and `MOD-b` with `version: 1.3.0` beside one that holds `"version": "1.2.9"`
- WHEN `bondstone check --format json` runs
- THEN it reports the profile rule on `MOD-b` only, with the detail `modules/MOD-b/package.json`

#### Scenario: Text as written

- GIVEN a profile rule with `select: {type: module}` and `require: {file: '{dir}/{stem}.yaml', key: [version], field: version}`, and `MOD-c` in `modules/MOD-c/module.md` with `version: 1.10`, beside `modules/MOD-c/module.yaml` that holds `version: 1.10`
- WHEN `bondstone check` runs
- THEN it reports nothing about `MOD-c`, although a YAML parser that types values reads `1.10` as the number 1.1

#### Scenario: A nested key and a fixed value

- GIVEN a profile rule with `select: {type: module}` and `require: {file: '{dir}/pyproject.toml', key: [tool, bondstone, managed], value: 'true'}`, and modules beside a `pyproject.toml` with `[tool.bondstone]` and `managed = true`, with `managed = false`, and with no table `tool`
- WHEN `bondstone check` runs
- THEN it reports the profile rule on the second and the third module

#### Scenario: Files that cannot be read

- GIVEN the rule of *A version in package.json* and modules beside no `package.json`, beside one whose `version` is `["1.2.0"]`, beside one that is not valid JSON, beside one that is a symbolic link to a valid file, beside one that `.gitignore` ignores and git does not track, and beside one that holds `"version": "1.2.0"` in UTF-16
- WHEN `bondstone check` runs
- THEN it reports the profile rule on each of the six modules, each message saying what was found at the path, and for the last that it is not valid UTF-8

#### Scenario: CRLF and a byte-order mark

- GIVEN the repository of *A version in package.json*, and a copy whose `package.json` files and documents have CRLF line endings and a byte-order mark, a YAML file whose value spans two lines folded with CRLF, and a TOML file with CRLF line endings and a byte-order mark whose multi-line string spans two lines
- WHEN `bondstone check --format json` runs in each
- THEN both outputs are identical, and neither the folded value nor the multi-line string holds a CR

### REQ-RUL-016: Require one of several conditions, or all of a list

status: active

An `any` requirement SHALL hold when at least one of its requirements holds, and otherwise break once, on the node, with no detail; a rule whose `require` is a list SHALL check each requirement of the list on its own, and report the violations of each.

#### Scenario: One of two links

- GIVEN the bridge `change-capability`, whose rule `names-something` requires of a finished change that it modifies or delivers at least one node, and fixed bugs that deliver a requirement, that modify a capability, and that name neither
- WHEN `bondstone check --format json` runs
- THEN it reports `change-capability/names-something` once, on the last bug, with the detail `null`

#### Scenario: A list of requirements

- GIVEN a profile rule with `select: {type: adr}` and `require: [{field: date}, {section: Alternatives}]`, and a decision that has neither
- WHEN `bondstone check` runs
- THEN it reports the profile rule twice on that decision, with the details `date` and `Alternatives`

### REQ-RUL-017: Require a document beside a file

status: active

An existence rule SHALL take every file of the repository, as git sees it, that one of its `files` globs matches, fill in the path of its `document` requirement, `{dir}` with the file's folder and `{stem}` with the file's name without its extension, and break, on that file, with the filled-in path as the detail, unless the repository has a file at that path, compared as git records paths, case included; with `type`, unless that file is a document of that type that bondstone read. For a file at the root of the repository, `{dir}` is empty, and a `/` that follows it at the start of the path is dropped.

#### Scenario: Every package has a README

- GIVEN a profile rule `readme` with `kind: exists`, `files: "**/go.mod"` and `require: {document: '{dir}/README.md'}`, and `go.mod` files at the root, in `tools/` and in `lib/`, with `README.md` at the root and in `tools/` and `Readme.md` in `lib/`
- WHEN `bondstone check --format json` runs
- THEN it reports one `profile/readme` error, at `lib/go.mod` without a line, with `node` `null` and `detail` `"lib/README.md"`, and the exit status is 1

#### Scenario: A document of a type

- GIVEN the pack `notes` with the type `memo` at `docs/memos/{id}.md`, an existence rule with `files: src/*.go` and `require: {document: 'docs/memos/{stem}.md', type: memo}`, and `src/a.go`, `src/b.go` and `src/c.go`, where `docs/memos/a.md` is a memo, `docs/memos/b.md` is a note and `docs/memos/c.md` does not exist
- WHEN `bondstone check` runs
- THEN it reports the rule at `src/b.go` and at `src/c.go`, besides what the built-in checks say about `docs/memos/b.md`

#### Scenario: What git does not have

- GIVEN the rule of *Every package has a README*, a `go.mod` in `build/` that `.gitignore` ignores and git does not track, and a `go.mod` in `example/`, which holds a profile of its own
- WHEN `bondstone check` runs
- THEN it reports nothing about `build/` or `example/`

#### Scenario: Several globs

- GIVEN an existence rule with `files: ["cmd/*/main.go", "tools/*/main.go"]` and `require: {document: '{dir}/README.md'}`, and `cmd/a/main.go` and `tools/b/main.go`, neither with a README
- WHEN `bondstone check` runs
- THEN it reports the rule at both files

### REQ-RUL-018: Give each violation its hint and fix

status: active

The hint of a rule's violation SHALL be the rule's `hint` with each placeholder filled in, `{node}` with the node's id, `{document}` with the id of its document, `{file}` with the file of the violation, `{target}` with the target, `{link}`, `{field}` and `{section}` with what the requirement names, and `{status}` with the node's status, or `none` without one; for a violation of a diff rule on a node, `{node}`, `{document}`, `{file}` and `{status}` as for a node rule, and `{link}` with the link of its `linked` requirement; without a `hint`, it SHALL say to make the node or the file satisfy the rule, or, for a violation on the change as a whole, the change, give the rule's description, and name `bondstone explain <rule>`. The fix SHALL be the rule's `fix`, split at spaces and then filled in, so that each value stays one argument, and SHALL be offered only when the running engine has its command, and never for a violation on the change as a whole, which has no node to fill it in with; otherwise `fix` is `null`, and the hint stays.

#### Scenario: Placeholders filled in

- GIVEN the bridge `change-capability`, whose rule `delivered-built` has a hint that names `{node}` and `{target}`, and a fixed bug `BUG-001` that delivers the planned requirement `REQ-HAB-002`
- WHEN `bondstone check --format json` runs
- THEN the hint of `change-capability/delivered-built` names `BUG-001` and `REQ-HAB-002`, and holds no `{`

#### Scenario: The hint of a diff rule

- GIVEN the repository of *A fix without its scenario* of REQ-RUL-032, and a profile rule `named-updated` with `kind: diff`, `on: {nodes: {type: bug}}`, `require: {linked: {select: {type: bug, status: fixed}, link: delivers}}` and `hint: Update {document}, which holds {node}, since a bug names it under {link}.`
- WHEN `bondstone check --base=main --format json` runs
- THEN the hint of `profile/named-updated` is `Update CAP-habits, which holds REQ-HAB-002, since a bug names it under delivers.`

#### Scenario: A rule without a hint

- GIVEN a profile rule `dated` with the description `A decision has a date.`, no hint, `select: {type: adr}` and `require: {field: date}`, and a decision without a date
- WHEN `bondstone check` runs
- THEN the hint of `profile/dated` names the decision, holds `A decision has a date.` and names `bondstone explain profile/dated`

#### Scenario: A fix this engine has

- GIVEN a profile rule with `fix: bondstone explain {field}` and `require: {field: date}`, and a decision without a date
- WHEN `bondstone check --format json` runs
- THEN its `fix` is `["bondstone", "explain", "date"]`

#### Scenario: A fix for a command that does not exist yet

- GIVEN a profile rule with `fix: bondstone init`, `hint: Set up the repository with bondstone init, then date {node}.` and `require: {field: date}`, and a decision without a date
- WHEN `bondstone check --format json` runs with an engine that has no command `init`
- THEN the violation of the rule has `fix` `null` and its hint, and the exit status is 1

#### Scenario: A fix that status makes possible

- GIVEN the bridge `change-capability`, whose rule `built-activated` has `fix: bondstone status {target} active`, and an open bug `BUG-001` that delivers the planned requirement `REQ-HAB-002`, which is tagged, of an active capability
- WHEN `bondstone check --format json` runs, then the fix it offers
- THEN `change-capability/built-activated` has `fix` `["bondstone", "status", "REQ-HAB-002", "active"]`; the fix ends with exit status 0, and the next check reports nothing about `BUG-001`

#### Scenario: A value that holds a space

- GIVEN the pack `cli`, a profile rule with `select: {type: command}`, `require: {section: Machine output}` and `fix: bondstone explain {section}`, and a command without that section
- WHEN `bondstone check --format json` runs
- THEN its `fix` is `["bondstone", "explain", "Machine output"]`

### REQ-RUL-019: List every rule with its severity and where it comes from

status: active

`bondstone rules` SHALL list every rule of the packs, bridges and presets in use and of the profile, and every built-in check, one line each, sorted by full name, with its full name, its kind (`node`, `exists`, `diff` or `built-in`), its effective severity, the layer that set it (`default`, `preset <name>` or `profile`), when it is locked, where and at which severity, and, when its violations may never be known (REQ-ADO-009), `never known`; it SHALL first check the configuration as `bondstone profile check` does, and list nothing while it has an error. A built-in check whose default severity depends on the node, and that no layer sets, shows `varies` as its severity.

#### Scenario: Rules and checks

- GIVEN a profile that extends a preset `team` with `severities: {adr/alternatives: error}` and `locks: {link.broken: {}}`, the pack `adr`, and a profile rule `dated` with `severity: warn`
- WHEN `bondstone rules` runs
- THEN it lists `adr/alternatives` as `node`, `error`, set by `preset team`; `link.broken` as `built-in`, `error`, `default`, locked by `team` at `error`; `profile/dated` as `node`, `warn`, `default`; `document.placeholder` with the severity `varies`; and every other built-in check; and the exit status is 0

#### Scenario: As data

- GIVEN the same repository
- WHEN `bondstone rules --format json` runs
- THEN `rules` holds one entry per line of the text output, in the same order, each with `name`, `kind`, `component`, `description`, `severity`, `default`, `set-by`, `locked` and `known`, `true` when its violations may be known and else `false`

#### Scenario: A wrong configuration

- GIVEN a profile with an unknown key
- WHEN `bondstone rules` runs
- THEN it reports the `config.invalid` error, lists no rule, and the exit status is 2

#### Scenario: Diff rules are listed

- GIVEN a profile with `extends: [starter-cli@^1.0]`, the library of this repository installed, and pins that `bondstone update` wrote
- WHEN `bondstone rules` runs
- THEN it lists `starter/living-specs-updated`, `starter-cli/change-recorded` and `starter-cli/references-updated` as `diff`

#### Scenario: Rules that are never known

- GIVEN the pack `adr`, a preset `team` with `locks: {adr/alternatives: {known: false}}` that the profile extends, and a profile rule `signed` with `known: false`
- WHEN `bondstone rules` runs
- THEN it marks `adr/alternatives`, `profile/signed`, every diff rule and the built-in checks of the areas `config`, `history`, `exemption`, `view`, `waiver` and `known` as `never known`, and no other rule or check

### REQ-RUL-020: Explain a rule

status: active

`bondstone explain <rule>` SHALL say, for a rule of a component in use or of the profile, named by its full name or by a short name that only it has: its full name, kind and the component that declares it; its description; what it selects, which files it takes, or, for a diff rule, what sets it off; what it requires; for a diff rule, the trailer key that it names under `exempt`, or that it names none; its effective severity and the layer that set it, and its lock; whether its violations may be known, and, when not, whether its declaration, a preset's lock or its kind says so; its hint, as written; and its fix, saying when the running engine does not offer it because it has no such command.

#### Scenario: A rule of the library

- GIVEN a profile with `extends: [starter-cli@^1.0]`, the library of this repository installed, and pins that `bondstone update` wrote
- WHEN `bondstone explain change-capability/built-activated` runs
- THEN it names the bridge `change-capability`, the kind `node`, the description, the selector and the requirement, the severity `warn` set by `default`, the hint with `{node}` and `{target}` as written, and the fix `bondstone status {target} active`, offered by this engine; and the exit status is 0

#### Scenario: A fix that this engine does not offer

- GIVEN a profile rule `read-first` with `select: {type: adr}`, `require: {field: date}` and `fix: bondstone init`
- WHEN `bondstone explain profile/read-first` runs, and again with `--format json`
- THEN the text gives the fix `bondstone init`, saying that this engine does not offer it because it has no command `init`, and the JSON has `fix` `"bondstone init"` and `fix-offered` `false`

#### Scenario: A diff rule

- GIVEN a profile with `extends: [starter-cli@^1.0]`, the library of this repository installed, and pins that `bondstone update` wrote
- WHEN `bondstone explain starter/living-specs-updated` runs, and again with `--format json`
- THEN the text names the preset `starter`, the kind `diff`, the description, `{code: true}` as what sets it off, the requirement `{traced: {role: living-spec}}`, the trailer key `Spec-Impact`, the severity `error` set by `default`, and the hint as written; the JSON has `on` and `require` as written and `exempt` `"Spec-Impact"`, and `exempt` is `null` for a node rule; and the exit status is 0

#### Scenario: A short name

- GIVEN the pack `adr` in use, whose rule `alternatives` no other component has
- WHEN `bondstone explain alternatives` runs
- THEN it explains `adr/alternatives`

#### Scenario: Never known

- GIVEN the repository of *Rules that are never known* of REQ-RUL-019
- WHEN `bondstone explain adr/alternatives` runs, and then `bondstone explain profile/signed --format json`
- THEN the first says that its violations may never be known, since the preset `team` locks it so; the JSON of the second has `known` `false`, and that of a rule that accepts them `true`

#### Scenario: As data

- GIVEN the same repository
- WHEN `bondstone explain adr/alternatives --format json` runs
- THEN `explained` has `what` `"rule"`, `name` `"adr/alternatives"`, and the parts of the text output as fields

### REQ-RUL-021: Explain a type

status: active

`bondstone explain <type>` SHALL say, for a type of a pack or an adapter in use, named as REQ-CFG-021 says: its description and the component that declares it; its id pattern and its place, or for an item type the type that holds it, its section and its heading; for the type of an adapter, the tool, the versions it was tested with, and where the title, the status and the links of its files are read; its fields with their types, values, defaults, whether they are required, and descriptions; its sections; its traits, with the statuses of its lifecycle, those allowed for new nodes, the steps between them, its default and its finished, immutable, retired and needs-code statuses; its roles; the links from it and to it, each with its description, the other end, the inverse and the number of targets allowed; and the rules that concern it. A rule concerns a type when its selectors can match a node of it, judged by `type`, `role`, `trait` and `status` alone, every other key, `base` included, counting as possibly true, through `all`, `any` and `not`; the selectors of a diff rule are those of its `on` and of its requirements, the `select` of a `linked` requirement included, and a `linked` requirement also concerns the types that its link leads to; an existence rule concerns the type its requirement names.

#### Scenario: A type of the library

- GIVEN a profile with `extends: [starter-cli@^1.0]`, the library of this repository installed, and pins that `bondstone update` wrote
- WHEN `bondstone explain requirement` runs
- THEN it says that requirements are items of `capability` in the section Requirements with the heading `### {id}: {title}`, the id `REQ-{document.code}-{n:3}`, the statuses planned, active and removed with their steps, the default status active, that code is needed while active and retired when removed, the link `delivers` to it from the role `change`, and the rules `capability/normative`, `capability/scenario`, and `capability/active-in-active`, and neither `cli/machine-output` nor `change-capability/delivered-built`, whose selector takes changes

#### Scenario: Diff rules that concern a type

- GIVEN a profile with `extends: [starter-cli@^1.0]`, the library of this repository installed, and pins that `bondstone update` wrote
- WHEN `bondstone explain capability` runs, and then `bondstone explain bug`
- THEN the first lists `starter/living-specs-updated`, whose traced selector takes the role `living-spec`, and `change-capability/capabilities-updated`, whose link `modifies` leads to capabilities, besides `capability/active-has-requirements` and `adr-capability/open-decisions`; the second lists `starter-cli/change-recorded`, `bug-capability/scenario-added` and `change-capability/capabilities-updated`, and not `starter-cli/references-updated`

#### Scenario: A type of an adapter

- GIVEN a profile with `extends: [starter-cli@^1.0]` and `adapters: [speckit@^1.0]`, the library of this repository installed, and pins that `bondstone update` wrote
- WHEN `bondstone explain feature` runs
- THEN it says that `feature` is a document type of the adapter `speckit` for the tool `spec-kit`, tested with `=1.4.5`; its place `specs/{id}/spec.md` and its id `{n:3}-{slug}`; that its title is the first group of `^Feature Specification: (.+)$` in a level-1 heading, its status derived from its files, `implemented` when every task of `tasks.md` is ticked, `planned` when `plan.md` exists, `specified` when `spec.md` exists, and finished when implemented, and its links top-level keys of the frontmatter; the role `change`; the links `decided-by`, `modifies`, `delivers` and `delivers-commands` from it, in the order of the bridges that declare them, and `includes` to it; and among its rules `change-capability/delivered-built` and `release-change/change-released`; and the exit status is 0

#### Scenario: Rules that concern a type

- GIVEN the pack `adr`, and profile rules with `select: {type: adr}`, `select: {status: accepted}`, `select: {not: {type: adr}}`, `select: {fields: {owner: kim}}` and `select: {type: adr, trait: indexed}`, which `adr` does not have
- WHEN `bondstone explain adr` runs
- THEN it lists the first, second and fourth rule, and neither the third nor the fifth

#### Scenario: A qualified name

- GIVEN the packs `a` and `b` in use, each with a type `note`
- WHEN `bondstone explain a/note` runs
- THEN it explains the type `note` of `a`

### REQ-RUL-022: Explain a built-in check

status: active

`bondstone explain <check>` SHALL say, for a built-in check named by its id: when it fires, why it exists and how to fix it, its default severity, its effective severity and the layer that set it, whether it is locked, and whether its violations may be known; the text is the one the engine holds for the check (REQ-OUT-005).

#### Scenario: A check

- GIVEN a profile with `severities: {link.broken: warn}`
- WHEN `bondstone explain link.broken` runs
- THEN it says when `link.broken` fires, why it exists and how to fix it, its default severity `error`, its severity `warn` set by `profile`, and that its violations may be recorded by `bondstone baseline`; and the exit status is 0

#### Scenario: The check that cannot change

- GIVEN any valid configuration
- WHEN `bondstone explain config.invalid` runs
- THEN it says that the severity of `config.invalid` is `error` and cannot be changed or waived, and that its violations are never known, since a check on the configuration must always be seen

### REQ-RUL-023: Refuse a name that names nothing or more than one thing

status: active

`bondstone explain` SHALL refuse, with exit status 1, a name that is no rule, built-in check or type of the configuration, saying so and naming those whose names are closest, and a name that names more than one of them, naming each by its full name; like every command that reads the configuration, it SHALL report the problems of a wrong configuration and explain nothing, with exit status 2.

#### Scenario: Unknown

- GIVEN the pack `adr` in use
- WHEN `bondstone explain alternative` runs
- THEN it says that no rule, built-in check or type is named `alternative`, names `adr/alternatives`, and the exit status is 1

#### Scenario: Ambiguous

- GIVEN the packs `a` and `b` in use, each with a type `note` and a rule `signed`
- WHEN `bondstone explain note` runs, and then `bondstone explain signed`
- THEN the first names `a/note` and `b/note` and the second `a/signed` and `b/signed`, and both exit statuses are 1

#### Scenario: A type and a rule of the same name

- GIVEN a pack `notes` with a type `memo` and a profile rule `memo`
- WHEN `bondstone explain memo` runs
- THEN it explains the type `notes/memo`, since a rule's short name counts only where no type has it; and `bondstone explain profile/memo` explains the rule

### REQ-RUL-024: Run diff rules in a check against a base

status: active

`bondstone check --base[=<rev>]` SHALL run every diff rule of the packs, bridges and presets in use and of the profile, after the node and existence rules, on the change from the base commit to the working tree, committed or not: a rule that something of the change sets off (REQ-RUL-026) SHALL report each violation of its requirements under the rule's full name, at the rule's effective severity, without the violations that a waiver drops; a rule that nothing sets off, or whose effective severity is `ignore`, reports nothing. A violation SHALL lie on the node that should have changed and did not, a traced document (REQ-RUL-030) or a node named under a link (REQ-RUL-032), at that node's document without a line, or at its heading when it is an item; every other violation SHALL lie on the change as a whole, on no node and in no file, as REQ-OUT-001 shows it. Each violation of a diff rule SHALL carry the files that caused it: for one on the change as a whole, the files that set the rule off; for one on a traced document, the code files whose changes trace to it; for one on a named node, the files of the changed nodes that name it.

A waiver of a diff rule drops a violation that lies on its node or in its file, and one on the change as a whole only with `all: true`, since that one lies in no file; it is never reported as unused (REQ-CFG-037). Without a base, no diff rule runs (REQ-RUL-001).

#### Scenario: A spec forgotten

- GIVEN a profile with `extends: [starter@^1.0]` and `code: {include: ["src/**"]}`, the library of this repository installed, pins that `bondstone update` wrote, and a base commit on `main` with the accepted decision `ADR-001`, the active capability `CAP-habits` with the active requirements `REQ-HAB-001` and `REQ-HAB-002`, and `src/habits.py`, whose function `create_habit` is tagged for `REQ-HAB-001` and `log_completion` for `REQ-HAB-002`; and a branch `work` that adds a parameter to `create_habit` and leaves `CAP-habits` as it was
- WHEN `bondstone check --base=main --format json` runs on `work`
- THEN `diagnostics` holds one error with `rule` `"starter/living-specs-updated"`, `file` the document of `CAP-habits`, `line` `null`, `node` `"CAP-habits"`, `detail` `null`, `files` `["src/habits.py"]` and the rule's hint with `CAP-habits` in place of `{node}`; and the exit status is 1

#### Scenario: The spec updated

- GIVEN the repository of *A spec forgotten*, where `work` also adds a scenario for the new parameter to `REQ-HAB-001` in `CAP-habits`
- WHEN `bondstone check --base=main` runs
- THEN it reports nothing, and the exit status is 0

#### Scenario: Not committed yet

- GIVEN the repository of *A spec forgotten*, where the change to `create_habit` is in the working tree of `work` and not committed
- WHEN `bondstone check --base=main` runs
- THEN it reports `starter/living-specs-updated` on `CAP-habits`, as when the change is committed

#### Scenario: Nothing sets the rule off

- GIVEN the repository of *A spec forgotten*, where `work` adds the proposed decision `ADR-002` and changes no code
- WHEN `bondstone check --base=main` runs
- THEN it reports nothing, and the exit status is 0

#### Scenario: Severity and a waiver on the node

- GIVEN the repository of *A spec forgotten* with `severities: {starter/living-specs-updated: warn}`; and a copy without that severity, with a waiver of `starter/living-specs-updated` on the node `CAP-habits` until 2027-06-30
- WHEN `bondstone check --base=main --date 2027-01-01` runs in each
- THEN the first reports the rule as a warning, and the exit status is 0; the second reports nothing, neither the rule nor `waiver.unused`, and the exit status is 0

#### Scenario: A waiver on the change as a whole

- GIVEN a profile with `extends: [starter-cli@^1.0]` and `code: {include: ["src/**"]}`, the library of this repository installed, pins that `bondstone update` wrote, a base commit as in *A spec forgotten*, a change that edits `create_habit` and `CAP-habits` and creates no change record, and a waiver of `starter-cli/change-recorded` on the file `src/habits.py` until 2027-06-30; and a copy whose waiver has `all: true` instead
- WHEN `bondstone check --base=main --date 2027-01-01` runs in each
- THEN the first reports `starter-cli/change-recorded` as a warning on the change as a whole, since it lies in no file; the second reports nothing about it

#### Scenario: CRLF and a byte-order mark

- GIVEN the repository of *A spec forgotten*; a copy whose base commit holds every file with CRLF line endings and a byte-order mark and whose working tree holds them with LF; and a copy whose base holds them with LF and whose working tree with CRLF line endings and a byte-order mark
- WHEN `bondstone check --base=main --format json` runs in each
- THEN the three outputs are identical

### REQ-RUL-025: Tell what a change added, modified and deleted

status: active

For diff rules, bondstone SHALL compare the files of the base commit, as REQ-HIS-005 takes them, with the files of the working tree, as `bondstone check` reads them, without the files of another repository, a folder that holds a profile of its own or a submodule: a file SHALL be added when only the working tree has its path, deleted when only the base has it, and modified when both have it and its content differs, where content is compared as bytes after a UTF-8 byte-order mark at the start is dropped, a CR directly before an LF is read as part of the line ending, and a last line without LF is read as if it had one, a CR at its very end as part of that line ending, so that line endings, a byte-order mark and the LF at the end never make a change; a deleted file and an added file with the same content SHALL be the same file moved, which adds, deletes and modifies nothing, paired in the order of their paths when more than one could pair; a file that moves and changes is deleted and added. A symbolic link is the file that git records for it.

Nodes SHALL be matched with their base versions as REQ-HIS-006 says: a node is added when the base has no match, deleted when the working tree has none, and modified when the text of its document, read as REQ-HIS-005 reads it, differs from that of its base version, or a file that its derived status reads was added, deleted or changed; a document that only moved is not modified, and an item SHALL be modified whenever its document is. A node whose base version cannot be read (REQ-HIS-012) is modified when the text of its file differs.

The scenarios use the repository of *A spec forgotten* of REQ-RUL-024 with three profile rules `added`, `modified` and `deleted`, each with `kind: diff`, `on: {paths: ["**"], changes: [<its kind>]}` and `require: {changed: {type: adr}, min: 2}`, which no change here satisfies, so that each reports, on the change as a whole, the files of its kind under `files`.

#### Scenario: Added, modified and deleted

- GIVEN a base that also holds `src/old.py`, and a change that adds `src/streaks.py`, edits `src/habits.py` and `CAP-habits`, and deletes `src/old.py`
- WHEN `bondstone check --base=main --format json` runs
- THEN `profile/added` has `files` `["src/streaks.py"]`, `profile/modified` has the document of `CAP-habits` and `src/habits.py`, and `profile/deleted` has `["src/old.py"]`

#### Scenario: Only line endings and a byte-order mark

- GIVEN a change that writes `src/habits.py` with CRLF line endings and a byte-order mark, and `CAP-habits` with CRLF line endings and no LF after its last line, and changes nothing else
- WHEN `bondstone check --base=main` runs
- THEN it reports nothing, and the exit status is 0

#### Scenario: A file moved

- GIVEN a base that also holds `src/old.py`, and a change that moves it to `src/legacy/old.py` unchanged; and a copy of the change that also edits one line of it
- WHEN `bondstone check --base=main --format json` runs on each
- THEN the first reports nothing; the second reports `profile/added` with `["src/legacy/old.py"]` and `profile/deleted` with `["src/old.py"]`

#### Scenario: A document moved

- GIVEN a base that also holds the proposed decision `ADR-002` in `docs/adr/ADR-002-snooze.md`, a profile rule `adr-edited` with `kind: diff`, `on: {nodes: {type: adr}, changes: [modified]}` and `require: {changed: {type: capability}}`, and a change that moves `ADR-002` to `docs/adr/ADR-002-snooze-reminders.md` unchanged; and a copy of the change that also edits a line of its section Context, each with the views as `bondstone gen` writes them at the base and in the change
- WHEN `bondstone check --base=main --format json` runs on each
- THEN the first reports only `profile/modified` with `["docs/adr/README.md"]`, the decision log, which links the moved file; the second reports that too, `profile/adr-edited` with `files` `["docs/adr/ADR-002-snooze-reminders.md"]`, since the node is the same, and `profile/added` with that file and `profile/deleted` with `["docs/adr/ADR-002-snooze.md"]`, since a file that moves and changes is deleted and added

#### Scenario: An item changes with its document

- GIVEN a profile rule `requirement-edited` with `kind: diff`, `on: {nodes: {type: requirement}, changes: [modified]}` and `require: {changed: {type: adr}}`, and a change that edits only the section Purpose of `CAP-habits`
- WHEN `bondstone check --base=main --format json` runs
- THEN it reports `profile/requirement-edited` once, on the change as a whole, with the document of `CAP-habits` under `files`

#### Scenario: What is no file of the change

- GIVEN a base whose `.gitignore` lists `build/`, and a change that adds `build/out.py`, which git does not track, and `example/.bondstone/profile.yaml` and `example/src/a.py`, a repository of its own
- WHEN `bondstone check --base=main` runs
- THEN it reports nothing about `profile/added`

### REQ-RUL-026: Set a diff rule off

status: active

A diff rule's `on` SHALL set the rule off when at least one of its triggers matches at least one change of the kinds that its `changes` names, `added`, `modified` and `deleted` when it names none: `{code: true}` a file that the profile reads as code (REQ-TAG-001), judged by its path in the working tree, or at the base when it was deleted; `{paths: [<glob>, …]}` a file whose path, in the working tree or for a deleted file at the base, one of the globs matches, as REQ-RUL-017 matches them; and `{nodes: <selector>}` a node that matches the selector, seen as the change leaves it, or a deleted node as the base has it. The files that set the rule off SHALL be those files and the files of those nodes, for a deleted node the file it had at the base.

#### Scenario: Code and other files

- GIVEN the repository of *A waiver on the change as a whole* of REQ-RUL-024 without the waiver, and a change that edits only `README.md`; and a copy of the change that edits `create_habit` and `CAP-habits` and creates no change record
- WHEN `bondstone check --base=main --format json` runs on each
- THEN the first reports nothing; the second reports `starter-cli/change-recorded` as a warning on the change as a whole with `files` `["src/habits.py"]`, and the exit status is 0

#### Scenario: Only some kinds of change

- GIVEN the repository of *A spec forgotten* of REQ-RUL-024 with a profile rule `new-code` with `kind: diff`, `on: {code: true, changes: [added]}` and `require: {changed: {type: adr}}`; a change that edits `src/habits.py` and `CAP-habits`; and a change that adds `src/streaks.py`
- WHEN `bondstone check --base=main` runs on each
- THEN the first reports nothing about `profile/new-code`, and the second reports it on the change as a whole

#### Scenario: Paths

- GIVEN the same repository with a profile rule `migration-decided` with `kind: diff`, `on: {paths: ["migrations/**"]}` and `require: {changed: {type: adr}}`, and a change that adds `migrations/002-colour.sql`
- WHEN `bondstone check --base=main --format json` runs
- THEN it reports `profile/migration-decided` with `files` `["migrations/002-colour.sql"]`; with the proposed decision `ADR-002` added too, nothing

#### Scenario: A deleted node

- GIVEN the same repository with the proposed decision `ADR-002` at the base, a profile rule `decision-dropped` with `kind: diff`, `on: {nodes: {type: adr, status: proposed}, changes: [deleted]}` and `require: {changed: {type: capability}}`, and a change that deletes `ADR-002`
- WHEN `bondstone check --base=main --format json` runs
- THEN it reports `profile/decision-dropped` with the file that `ADR-002` had at the base under `files`, besides `history.deleted` on `ADR-002`

#### Scenario: A list of triggers

- GIVEN the same repository with a profile rule `recorded` with `kind: diff`, `on: [{paths: ["docs/capabilities/**"]}, {code: true}]` and `require: {changed: {type: adr}}`; a change that edits only `CAP-habits`; and a change that edits only `src/habits.py`
- WHEN `bondstone check --base=main` runs on each
- THEN each reports `profile/recorded` once

### REQ-RUL-027: Select nodes by their version at the base

status: active

A selector's `base` SHALL hold for a node whose version at the base, read with the current configuration as REQ-HIS-004 says, matches the selector inside it: by its type, role and traits, the status and fields it had at the base, whether it was finished there, and whether code of the base commit tagged it, its tags read from the base's files with the current profile; it SHALL never hold for a node that the base does not have or whose base version cannot be read (REQ-HIS-012), so that `not: {base: …}` holds for a new node.

#### Scenario: The change that fixes a bug

- GIVEN the repository of *A waiver on the change as a whole* of REQ-RUL-024 without the waiver, a base with the open bug `BUG-001` and the fixed bug `BUG-002`, both delivering `REQ-HAB-002`; and a change that makes `BUG-001` fixed and corrects a word in the body of `BUG-002`, and does not change `CAP-habits`
- WHEN `bondstone check --base=main --format json` runs
- THEN, of the diff rules, it reports only `bug-capability/scenario-added` on `REQ-HAB-002`, with the file of `BUG-001` under `files`

#### Scenario: A bug fixed in the change that records it

- GIVEN the same repository, and a change that adds the fixed bug `BUG-003`, which delivers `REQ-HAB-002`, and does not change `CAP-habits`
- WHEN `bondstone check --base=main` runs
- THEN it reports `bug-capability/scenario-added` on `REQ-HAB-002`, since `BUG-003` has no version at the base

#### Scenario: Tagged at the base

- GIVEN the repository of *A spec forgotten* of REQ-RUL-024 with a profile rule `untagged` with `kind: diff`, `on: {code: true}` and `require: {exists: {type: requirement, tagged: false, base: {tagged: true}}, min: 0, max: 0}`, and a change that removes the tag above `log_completion` and keeps its code
- WHEN `bondstone check --base=main` runs
- THEN it reports `profile/untagged` on the change as a whole, besides `starter/living-specs-updated` on `CAP-habits` and `code.uncovered` on `REQ-HAB-002`

### REQ-RUL-028: Require that nodes changed

status: active

A `changed` requirement SHALL count the distinct nodes that the change added or modified and that match its selector, seen as the change leaves them, and break once, on the change as a whole, with no detail, when the count is below `min`, 1 unless given, or above `max`, unbounded unless given; a deleted node does not count.

#### Scenario: No change record

- GIVEN the repository of *A waiver on the change as a whole* of REQ-RUL-024 without the waiver, and a change that edits `create_habit` and `CAP-habits` and creates no change record
- WHEN `bondstone check --base=main --format json` runs
- THEN it reports one `starter-cli/change-recorded` warning, with `file`, `line` and `node` `null`, `files` `["src/habits.py"]`, and a message that names `src/habits.py`; and the exit status is 0

#### Scenario: A change record created, edited or deleted

- GIVEN the same repository with the open bug `BUG-001` at the base, and three changes that each edit `create_habit` and `CAP-habits`: the first adds the open bug `BUG-002`, the second edits the body of `BUG-001`, the third deletes `BUG-001`
- WHEN `bondstone check --base=main` runs on each
- THEN the first two report nothing about `starter-cli/change-recorded`, and the third reports it, besides `history.deleted` on `BUG-001`

#### Scenario: At most

- GIVEN the same repository with a profile rule `one-bug` with `kind: diff`, `on: {code: true}` and `require: {changed: {type: bug}, min: 0, max: 1}`, and a change that edits `create_habit` and `CAP-habits` and adds two open bugs
- WHEN `bondstone check --base=main` runs
- THEN it reports `profile/one-bug` once, on the change as a whole

#### Scenario: This repository

- GIVEN a copy of this repository at HEAD with nothing left to commit, such as a git worktree, with the library installed from its sources in `library/`
- WHEN `bondstone check --base=HEAD` runs, and again after a line of a Go file in `internal/` is edited and no change record is created or edited
- THEN the first reports no error and no warning, and the exit status is 0; the second reports `starter-cli/change-recorded` as an error on the change as a whole with that file under `files`, and the exit status is 1

### REQ-RUL-029: Trace a change to the documents its code implements

status: active

For a diff rule, bondstone SHALL find the documents traced from the code files that set the rule off: in a modified file, each line that bondstone's own line-by-line diff of its base version and its working-tree version, both read as REQ-RUL-025 compares them, removes from the base touches the tags whose region at the base contains it, and each line it adds touches the tags whose region in the working tree contains it; an added or a deleted file touches every tag in it whose region covers code; a line that is a tag touches nothing when it is added and, when it is removed, only the nodes that it names. A touched tag SHALL trace the nodes that it names in the working tree, and, for an id that names none there, the nodes with that id that the change deleted, as the base has them; it SHALL trace nothing for an id that names neither, and no node whose status, as the change leaves it or, for a deleted node, as the base has it, its type lists as retired. A traced item SHALL stand for its document: the one the change leaves, or, when the change deleted that document too, the deleted one. Regions SHALL be found as REQ-TAG-004 finds them, in each version, with the current profile; git's diff SHALL NOT be used, and a file moved unchanged traces nothing.

So the tag and the code of a removed requirement can go without another edit of its capability, and tagging code that does not change asks for no edit of a spec.

The scenarios use the repository of *A spec forgotten* of REQ-RUL-024, where the base also holds the active capability `CAP-reminders` with the active requirement `REQ-REM-001`, tagged above the function `send_due_reminders` in `src/reminders.py`, and an untagged function `_normalise` in `src/habits.py`, after a blank line; each reports what `starter/living-specs-updated` says.

#### Scenario: A line outside every region

- GIVEN a change that edits the docstring at the top of `src/habits.py`, above every tag, and a line of `_normalise`
- WHEN `bondstone check --base=main` runs
- THEN it reports nothing

#### Scenario: A line removed

- GIVEN a change that deletes the last line of `log_completion`
- WHEN `bondstone check --base=main` runs
- THEN it reports the rule on `CAP-habits`

#### Scenario: Two capabilities, one updated

- GIVEN a change that edits `create_habit` and `send_due_reminders`, and adds a scenario to `REQ-REM-001` in `CAP-reminders`
- WHEN `bondstone check --base=main --format json` runs
- THEN it reports the rule on `CAP-habits` only, with `files` `["src/habits.py"]`

#### Scenario: A tag added and a tag removed

- GIVEN a change that adds the line `# bondstone: REQ-HAB-002` directly above `_normalise` and changes its code in no way; and a change that removes the tag above `log_completion` and keeps its code
- WHEN `bondstone check --base=main` runs on each
- THEN the first reports nothing about the rule; the second reports it on `CAP-habits`, besides `code.uncovered` on `REQ-HAB-002`

#### Scenario: New and deleted files

- GIVEN a change that adds `src/streaks.py`, with a function tagged for `REQ-HAB-002`; and a change that deletes `src/reminders.py`
- WHEN `bondstone check --base=main` runs on each
- THEN the first reports the rule on `CAP-habits`; the second reports it on `CAP-reminders`, besides `code.uncovered` on `REQ-REM-001`

#### Scenario: A removed requirement

- GIVEN a base where `CAP-habits` also holds the removed requirement `REQ-HAB-003`, whose tag still stands above the function `archive_habit` in `src/habits.py`, and a change that deletes that function and its tag and leaves `CAP-habits` as it was
- WHEN `bondstone check --base=main` runs
- THEN it reports nothing, and the exit status is 0

#### Scenario: Nested regions

- GIVEN a base whose `src/habits.py` holds a class tagged for `REQ-HAB-001` with a method, indented inside it, tagged for `REQ-REM-001`, and a change that edits a line of that method
- WHEN `bondstone check --base=main` runs
- THEN it reports the rule on `CAP-habits` and on `CAP-reminders`

#### Scenario: Moved files

- GIVEN a change that moves `src/habits.py` to `src/habits/core.py` unchanged; and a change that moves it and edits a line of `create_habit`
- WHEN `bondstone check --base=main` runs on each
- THEN the first reports nothing; the second reports the rule on `CAP-habits`

#### Scenario: CRLF, a byte-order mark and Latin-1

- GIVEN a change that writes `src/habits.py` with CRLF line endings and a byte-order mark; a change that does that and edits a line of `create_habit`; and a base that also holds `src/legacy.py` in Latin-1, whose comment holds the byte 0xE9 and whose function is tagged for `REQ-HAB-002`, and a change that edits a line of that function
- WHEN `bondstone check --base=main --format json` runs on each
- THEN the first reports nothing; the second reports the rule on `CAP-habits`, the same output as for the edit with LF; and the third reports it on `CAP-habits` with `files` `["src/legacy.py"]`

### REQ-RUL-030: Require that every traced document changed

status: active

A `traced` requirement SHALL break once for each document traced from the code files that set its rule off (REQ-RUL-029) that matches its selector, seen as the change leaves it, or as the base has it when the change deleted it, and that the change neither added, modified nor deleted; the violation lies on that document, with no detail. With `min`, it SHALL also break once, on the change as a whole, when fewer than `min` documents that are traced and match its selector changed, a deleted one counting as changed. A rule that no code file sets off traces nothing, so its `traced` holds unless its `min` is above 0.

#### Scenario: The example

- GIVEN the example of this repository, committed on `main`, with the library installed from its sources in `library/`, and a branch that edits the body of `send_due_reminders` in `src/reminders.py` and no document
- WHEN `bondstone check --base=main --date 2027-01-01 --format json` runs
- THEN `diagnostics` holds one warning, `profile/specs-updated` on `CAP-reminders` with `files` `["src/reminders.py"]` and a hint that names `CAP-reminders`, and the exit status is 0; with a scenario added to `REQ-REM-001` as well, nothing

#### Scenario: Only the documents the selector takes

- GIVEN the repository of *A waiver on the change as a whole* of REQ-RUL-024 without the waiver, the complete stable command `CMD-add`, which implements `CAP-habits`, and a function `add` in `src/cli.py` tagged for both `CMD-add` and `REQ-HAB-001`, and a change that edits that function, `CAP-habits` and the open bug `BUG-001`
- WHEN `bondstone check --base=main --format json` runs
- THEN it reports `starter-cli/references-updated` on `CMD-add`, and nothing about `starter/living-specs-updated`

#### Scenario: A deleted document counts as changed

- GIVEN the repository of *A spec forgotten* of REQ-RUL-024 with the profile rule `traced-somewhere` of *At least one traced document*; a change that edits `create_habit` and deletes the document of `CAP-habits`; and a change that deletes `src/habits.py` and the document of `CAP-habits`
- WHEN `bondstone check --base=main` runs on each
- THEN neither reports `starter/living-specs-updated` or `profile/traced-somewhere`, besides what the built-in checks say about the tags and the deletion

#### Scenario: A requirement deleted with its code

- GIVEN the repository of *A spec forgotten* of REQ-RUL-024 with the profile rule `traced-somewhere` of *At least one traced document*, and a change that deletes `log_completion` with its tag, and `REQ-HAB-002` from `CAP-habits`
- WHEN `bondstone check --base=main` runs
- THEN it reports nothing about `starter/living-specs-updated` or `profile/traced-somewhere`, but `history.deleted` on `REQ-HAB-002`, and the exit status is 0

#### Scenario: At least one traced document

- GIVEN the repository of *A spec forgotten* with a profile rule `traced-somewhere` with `kind: diff`, `on: {code: true}` and `require: {traced: {role: living-spec}, min: 1}`; a change that edits only `_normalise`, which no tag covers; and a change that edits `create_habit` and `CAP-habits`
- WHEN `bondstone check --base=main --format json` runs on each
- THEN the first reports `profile/traced-somewhere` once, on the change as a whole, with `files` `["src/habits.py"]`; the second reports nothing

#### Scenario: Set off by nodes only

- GIVEN the repository of *A spec forgotten* with a profile rule `decided-traced` with `kind: diff`, `on: {nodes: {type: adr}}` and `require: {traced: {type: capability}}`, and a change that adds the proposed decision `ADR-002` and edits `create_habit` and `CAP-habits`
- WHEN `bondstone check --base=main` runs
- THEN it reports nothing about `profile/decided-traced`

### REQ-RUL-031: Require that nodes exist

status: active

An `exists` requirement SHALL count the nodes of the working tree that match its selector, changed or not, and break once, on the change as a whole, with no detail, when the count is below `min`, 1 unless given, or above `max`, unbounded unless given.

#### Scenario: A planned release

- GIVEN the repository of *A spec forgotten* of REQ-RUL-024 with the pack `release` and a profile rule `release-planned` with `kind: diff`, `on: {code: true}` and `require: {exists: {type: release, status: planned}}`, and a change that edits `create_habit` and `CAP-habits`; and a copy whose base also holds the planned release `1.1.0`, which the change does not touch
- WHEN `bondstone check --base=main` runs on each
- THEN the first reports `profile/release-planned` on the change as a whole, and the second reports nothing

#### Scenario: At most

- GIVEN the second repository of *A planned release*, with `min: 0` and `max: 1` in the requirement, and a change that also adds the planned release `1.2.0`
- WHEN `bondstone check --base=main` runs
- THEN it reports `profile/release-planned` once

### REQ-RUL-032: Require that the nodes a changed node names changed too

status: active

A `linked` requirement SHALL take every node that the change added, modified or deleted and that matches its `select`, seen as the change leaves it or a deleted one as the base has it, and the nodes that it names under `link`, with its links in the working tree or, when it was deleted, at the base, or, when `link` names an inverse, the nodes that name it under that link; it SHALL break once for each such named node that the working tree has and that the change neither added nor modified, on that node, with no detail. A named node that the change deleted counts as changed, an id that names no node names nothing, and a node that several changed nodes name breaks it once.

#### Scenario: A fix without its scenario

- GIVEN the repository of *A waiver on the change as a whole* of REQ-RUL-024 without the waiver, a base with the open bug `BUG-001`, which delivers `REQ-HAB-002`, whose heading is on line 24 of the document of `CAP-habits`; and a change that makes `BUG-001` fixed and leaves `CAP-habits` as it was
- WHEN `bondstone check --base=main --format json` runs
- THEN it reports `bug-capability/scenario-added` as an error at line 24, column 1 of the document of `CAP-habits`, with `node` `"REQ-HAB-002"`, `files` the file of `BUG-001`, and a hint that names `REQ-HAB-002` and holds no `{`; and the exit status is 1

#### Scenario: Its scenario added

- GIVEN the repository of *A fix without its scenario*, where the change also adds a scenario to `REQ-HAB-002`
- WHEN `bondstone check --base=main` runs
- THEN it reports nothing about `bug-capability/scenario-added`

#### Scenario: Named by two

- GIVEN the repository of *A fix without its scenario* with a second open bug `BUG-002` that delivers `REQ-HAB-002`, and a change that makes both fixed
- WHEN `bondstone check --base=main --format json` runs
- THEN it reports `bug-capability/scenario-added` once, on `REQ-HAB-002`, with the files of both bugs under `files`

#### Scenario: An inverse

- GIVEN the packs `adr` and `capability` and the bridge `adr-capability`, a base with the proposed decision `ADR-002` and the active capability `CAP-reminders` constrained by it, a profile rule `constrained-updated` with `kind: diff`, `on: {nodes: {type: adr}}` and `require: {linked: {select: {type: adr, status: accepted, not: {base: {status: accepted}}}, link: constrains}}`, and a change that accepts `ADR-002` and leaves `CAP-reminders` as it was
- WHEN `bondstone check --base=main` runs
- THEN it reports `profile/constrained-updated` on `CAP-reminders`

#### Scenario: A link that names nothing

- GIVEN the repository of *A fix without its scenario*, where `BUG-001` delivers `REQ-HAB-009` instead, which no node has
- WHEN `bondstone check --base=main` runs
- THEN it reports `link.broken` for `REQ-HAB-009`, and nothing about `bug-capability/scenario-added`

#### Scenario: A deleted node with its links at the base

- GIVEN the packs `adr` and `capability`, a base with the proposed decision `ADR-002` and the active capability `CAP-reminders` constrained by it, a profile rule `withdrawn` with `kind: diff`, `on: {nodes: {type: capability}, changes: [deleted]}` and `require: {linked: {select: {type: capability}, link: constrained-by}}`, and a change that deletes `CAP-reminders`
- WHEN `bondstone check --base=main` runs
- THEN it reports `profile/withdrawn` on `ADR-002`, besides what the other checks say about the deletion

### REQ-RUL-033: Require one of several conditions of a change

status: active

In a diff rule, an `any` requirement SHALL hold when at least one of its requirements holds, and otherwise break once, on the change as a whole, with no detail, without reporting the violations of its requirements on their own; a `require` that is a list SHALL check each requirement on its own and report the violations of each.

#### Scenario: One of two

- GIVEN the repository of *A spec forgotten* of REQ-RUL-024 with the pack `bug` and a profile rule `accounted` with `kind: diff`, `on: {code: true}` and `require: {any: [{changed: {type: bug}}, {traced: {role: living-spec}, min: 1}]}`; a change that edits `create_habit` and `CAP-habits`; and a change that edits only `_normalise`, which no tag covers
- WHEN `bondstone check --base=main --format json` runs on each
- THEN the first reports nothing about `profile/accounted`; the second reports it once, on the change as a whole, with the detail `null`

#### Scenario: A list of requirements

- GIVEN the same repository with a profile rule `both` with `kind: diff`, `on: {code: true}` and `require: [{changed: {type: bug}}, {changed: {type: adr}}]`, and a change that edits only `_normalise`
- WHEN `bondstone check --base=main` runs
- THEN it reports `profile/both` twice, on the change as a whole

### REQ-RUL-034: Pass a design and its build with the rules of starter-cli

status: active

With the library's preset `starter-cli` and its adapter `speckit`, `bondstone check --base` SHALL report a finished change that rests on a decision that is still proposed, and SHALL report no error and no warning for a change that designs behaviour, nor for one that builds it once every decision it rests on is accepted, whether design and build are one change or two, also when the decision is proposed and accepted in the change that builds it.

So no change that does what the hints say ends in a dead end: each step of the work passes.

The scenarios use a profile with `extends: [starter-cli@^1.0]`, `adapters: [speckit@^1.0]` and `code: {include: ["src/**"]}`, the library of this repository installed, pins that `bondstone update` wrote, and a base commit on `main` with the accepted decision `ADR-001` and its alternatives, the active capability `CAP-reminders`, constrained by `ADR-001`, with the active requirement `REQ-REM-001` tagged in `src/reminders.py`, and the planned release `1.1.0`. The design adds the proposed decision `ADR-002` on snoozing, constrains `CAP-reminders` by it, adds to it the planned requirement `REQ-REM-002` with a SHALL and a scenario, and adds the feature `001-snooze-reminder` with only its `spec.md`, which has `decided-by: [ADR-002]`, `modifies: [CAP-reminders]` and `delivers: [REQ-REM-002]`. The build adds code tagged for `REQ-REM-002` to `src/reminders.py`, activates `REQ-REM-002`, adds the feature's `plan.md` and a `tasks.md` whose every task is ticked, and adds the feature to `includes` of `1.1.0`.

#### Scenario: The design alone

- GIVEN a branch `design` from `main` with the design
- WHEN `bondstone check --base=main` runs
- THEN it reports no error and no warning, and the exit status is 0

#### Scenario: The build on a decision still proposed

- GIVEN the branch `design` merged into `main`, and a branch `build` from it with the build
- WHEN `bondstone check --base=main --format json` runs
- THEN it reports only `change-adr/decided` on `001-snooze-reminder`, with the detail `ADR-002` and a hint that says to accept `ADR-002` in this change; and the exit status is 1

#### Scenario: The decision accepted in the build

- GIVEN the repository of *The build on a decision still proposed*, where `build` also gives `ADR-002` its alternatives and makes it accepted
- WHEN `bondstone check --base=main` runs
- THEN it reports no error and no warning, and the exit status is 0

#### Scenario: Design and build in one change

- GIVEN a branch from `main` with the design and the build, where `ADR-002` is proposed; and a copy where it is accepted, with its alternatives
- WHEN `bondstone check --base=main` runs on each
- THEN the first reports only `change-adr/decided` on `001-snooze-reminder`; the second reports no error and no warning, and the exit status is 0

#### Scenario: CRLF and a byte-order mark

- GIVEN the repository of *The decision accepted in the build*, where every document and the code of the build have CRLF line endings and a byte-order mark
- WHEN `bondstone check --base=main` runs
- THEN it reports no error and no warning, and the exit status is 0

### REQ-RUL-035: Say how a node of a type is written

status: active

`bondstone explain <type>` SHALL say how a node of the type comes to be written: for a document type of a pack, that `bondstone new <type> <title>` scaffolds it, with each key that `new` must be given with `--set`, the required fields without a `default` and the links from the type with a `min` of 1 or more, in the order of their declaration, and that its fields and links are top-level keys of its frontmatter; for an item type, that it is added by hand as a heading of its `heading` pattern in its section of a document of its `item-of` type, with the id that `bondstone context` gives, and that the paragraph directly below the heading holds its status, fields and links as `key: value` lines, naming the keys it may hold, `status` first when it has a lifecycle, then its fields and the links from it in the order of their declaration, the statuses allowed for new ones and the status of an item that writes none; and for the type of an adapter, that the tool writes its files and bondstone changes none of them. In text this SHALL be the line `Written: <how>` after the place; with `--format json`, `explained` SHALL add `written`, with `by` (`"new"`, `"hand"` or `"tool"`), `set` (the keys `new` must be given, for `"new"`, else `null`), `keys` (the keys of an item's field block, for `"hand"`, else `null`) and `tool` (the tool's name, for `"tool"`, else `null`).

What a type asks is in the configuration, so an agent reads from the tool how to write a node, never from a text about a method.

#### Scenario: A document type

- GIVEN a profile with `extends: [starter-cli@^1.0]`, the library of this repository installed, and pins that `bondstone update` wrote
- WHEN `bondstone explain capability --format json` runs, and then `bondstone explain adr --format json`
- THEN the first has `written` `{"by": "new", "set": ["code"], "keys": null, "tool": null}`, and the second `set` `[]`, since `date` has a default; the text of the first holds `Written: with bondstone new capability <title> --set code=<value>; its fields and links are top-level keys of its frontmatter.`

#### Scenario: An item type

- GIVEN the same repository
- WHEN `bondstone explain requirement` runs, and again with `--format json`
- THEN the text holds `Written: by hand, as a heading "### {id}: {title}" in the section Requirements of a capability, with the id that bondstone context gives; the paragraph directly below it holds "status: planned" or "status: active", and without it the status is active.`, and the JSON has `written` `{"by": "hand", "set": null, "keys": ["status"], "tool": null}`

#### Scenario: The fields and links of an item

- GIVEN a pack with an item type `task` of a document type `plan`, with a lifecycle without a default, the field `effort` and a link `blocks` to `task`
- WHEN `bondstone explain task --format json` runs
- THEN `written.keys` is `["status", "effort", "blocks"]`, and the text says that an item without `status` is reported

#### Scenario: A link that a new document needs

- GIVEN the pack `adr`, a pack with a type `note` without required fields, and a bridge with a link `about` from `note` to `adr` with `min: 1`
- WHEN `bondstone explain note --format json` runs
- THEN `written.set` is `["about"]`

#### Scenario: The type of an adapter

- GIVEN a profile with `extends: [starter-cli@^1.0]` and `adapters: [speckit@^1.0]`, the library of this repository installed, and pins that `bondstone update` wrote
- WHEN `bondstone explain feature --format json` runs
- THEN `written` is `{"by": "tool", "set": null, "keys": null, "tool": "spec-kit"}`, and the text holds `Written: by spec-kit; bondstone reads its files and changes none of them.`
