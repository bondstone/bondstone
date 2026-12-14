---
id: CAP-editing
type: capability
title: Editing
status: active
owner: Adam Dworzyński
code: EDT
depends-on: [CAP-documents, CAP-configuration, CAP-views, CAP-output]
constrained-by: [ADR-004, ADR-009, ADR-010, ADR-013, ADR-014, ADR-015, ADR-016, ADR-028, ADR-037, ADR-057, ADR-058, ADR-059, ADR-060]
---

## Purpose

People and agents change what the check judges mechanically with commands instead of by hand: `bondstone new` scaffolds a document with its id, place, status, owner and template; `bondstone status` moves a document or an item one step along its lifecycle; `bondstone supersede` replaces a document by a successor and moves the links that say what holds today; and `bondstone waive` adds a waiver to the profile. Each command leaves the repository passing a check without a base as well as it did before, or refuses and changes nothing, so that an agent can run the fixes that a check offers without reading them. Each changes only the bytes it must, keeping comments, order, line endings and the byte-order mark of every file it edits, and regenerates the views that its edit made stale.

## Requirements

### REQ-EDT-001: Change only the bytes that an edit needs

status: active

When `bondstone new`, `bondstone status`, `bondstone supersede` or `bondstone waive` edits a file that exists, it SHALL replace only the bytes of each value it changes and insert only whole lines, keeping every other byte of the file, its comments, the order and quoting of its keys, its indentation, blank lines, line endings and byte-order mark included; each line it inserts SHALL end as the line it follows does, LF or CRLF, or, at the top of a file, as the line below it; when it inserts lines after a last line without a line ending, that line SHALL get the line ending of the line above it, LF in a file of one line, and the new last line none; and every file it does not change SHALL keep its bytes and its time of modification.

Places are found in the text as documents and configuration are read, with LF and without a byte-order mark (REQ-DOC-003, REQ-CFG-002), and mapped back to the bytes of the file.

#### Scenario: A status in a file with CRLF and a byte-order mark

- GIVEN a proposed decision `ADR-001` whose file has CRLF line endings, a byte-order mark, the comment `# why: see the review` after its `owner` line and `date: '2026-12-01'` in single quotes, complete as the rules of `adr` ask
- WHEN `bondstone status ADR-001 accepted` runs
- THEN the file differs from before only in the bytes `proposed`, now `accepted`: it keeps its byte-order mark, every CRLF, the comment and the quotes

#### Scenario: An inserted line takes the ending of the line it follows

- GIVEN a capability with `code: HAB` whose requirement `REQ-HAB-002` has no field block, whose lines end in LF up to the heading of `REQ-HAB-002` and in CRLF from that heading on
- WHEN `bondstone status REQ-HAB-002 removed` runs
- THEN the file holds, after the heading and its blank line, the lines `status: removed` and an empty line, each ending in CRLF, and every other byte is as it was

#### Scenario: A last line without a line ending

- GIVEN a profile whose last line is `managed: [docs]` without a line ending, whose other lines end in CRLF, and which has no `waivers`
- WHEN `bondstone waive section.missing --node ADR-001 --until 2027-06-30 --reason "Written next week" --date 2027-01-01` runs
- THEN `managed: [docs]` now ends in CRLF, the lines of the waiver follow it, each ending in CRLF but the last, which has no line ending, and the bytes before `managed: [docs]` are as they were

#### Scenario: Other files keep their time

- GIVEN a repository with two decisions and a capability, and its views current
- WHEN `bondstone status ADR-001 accepted` runs
- THEN only `docs/adr/ADR-001-<slug>.md` and the decision log change; the second decision, the capability and the other views keep their bytes and their times of modification

### REQ-EDT-002: Write each value so that it reads back as given

status: active

An editing command SHALL write a value into YAML without quotes when YAML, read as its key expects (REQ-CFG-005), gives back the same text, and otherwise in double quotes, with `"` and `\` escaped by `\`; a list as a flow list, `[a, b]`, each element written the same way, with a comma counting as a character that needs quotes; and it SHALL refuse a value that is not UTF-8, or that holds a line break or another control character, naming the option that gave it, and change nothing.

#### Scenario: Text that YAML would read otherwise

- GIVEN the pack `cli`
- WHEN `bondstone new command "list: all" --set "summary=Lists #1 and \"more\", in order" --owner kim` runs
- THEN the new reference holds `title: "list: all"` and `summary: "Lists #1 and \"more\", in order"`, and `bondstone check` reads them back as given

#### Scenario: Text that stays plain

- GIVEN the pack `adr`
- WHEN `bondstone new adr no --owner kim --date 2027-01-01` runs
- THEN the new decision holds `title: no` and `date: 2027-01-01`, without quotes

#### Scenario: A line break

- GIVEN the pack `adr`
- WHEN `bondstone new adr` runs with the title `two` LF `lines`
- THEN it refuses, saying that the title holds a line break, writes no file, and the exit status is 1

#### Scenario: Text that is not UTF-8

- GIVEN the pack `adr`
- WHEN `bondstone new adr` runs with the title `Café` in Latin-1, and `bondstone new adr Café` with the same name for `--owner`
- THEN each refuses, saying that the title, or `--owner`, is not UTF-8, lists no diagnostic, writes no file, and the exit status is 1

### REQ-EDT-003: Refuse an edit that would add an error

status: active

Before it writes, an editing command SHALL check the repository as it would be after its edit, with the views that the edit made stale regenerated (REQ-EDT-004), as `bondstone check` without a base does, at the date of the run; when that check has an error that the repository did not have, judged by its rule, node, file and detail and counted, other than a `document.placeholder` in a document the command creates, it SHALL refuse, change no file, list the diagnostics that the edit would add, and say that it refused; otherwise it SHALL write, and list the diagnostics that the edit adds. While the configuration has an error, it SHALL report only those problems, as `bondstone profile check` does, and change no file.

Errors that were there before do not stop a command, so several can be fixed one by one. The checks of history and the diff rules need a base and are left to `bondstone check --base`, so that a command works in the middle of a change. The date of a run is `--date`, else today's date in UTC (REQ-CFG-038), and decides which waivers hold and which date `today` stands for.

#### Scenario: A capability without requirements cannot become active

- GIVEN a draft capability `CAP-export` whose section Requirements holds only prose, so that it has no requirement
- WHEN `bondstone status CAP-export active` runs
- THEN it lists `capability/active-has-requirements` on `CAP-export` as an error, says that it refused because the edit would add 1 error, leaves the file as it was, and the exit status is 1

#### Scenario: A requirement before its capability

- GIVEN a draft capability `CAP-export` with the planned requirement `REQ-EXP-001`, tagged in code
- WHEN `bondstone status REQ-EXP-001 active` runs, then `bondstone status CAP-export active`, then `bondstone status REQ-EXP-001 active` again
- THEN the first refuses and lists `capability/active-in-active` on `REQ-EXP-001`, with the hint that says to activate `CAP-export`; the second and the third change the statuses, and `bondstone check` then reports nothing

#### Scenario: Errors that were there before

- GIVEN a repository where `ADR-002` has a broken link and `ADR-003` no section Consequences, and a proposed, complete decision `ADR-001`
- WHEN `bondstone status ADR-001 accepted` runs
- THEN it changes the status of `ADR-001`, lists no diagnostic, and the exit status is 0

#### Scenario: Placeholders become errors

- GIVEN a proposed decision `ADR-001` whose Context is still `{{ Why a decision is needed }}`
- WHEN `bondstone status ADR-001 accepted` runs
- THEN it refuses, listing `document.placeholder` on `ADR-001` as an error, and the file is as it was

#### Scenario: A waiver holds on the date of the run

- GIVEN the repository of *A capability without requirements cannot become active*, and a waiver of `capability/active-has-requirements` on `CAP-export` until 2027-06-30
- WHEN `bondstone status CAP-export active --date 2027-06-30` runs, and in a copy with `--date 2027-07-01`
- THEN the first changes the status, and the second refuses

#### Scenario: A wrong configuration

- GIVEN a repository whose pack `adr` has an unknown key, and a proposed decision `ADR-001`
- WHEN `bondstone status ADR-001 accepted` runs
- THEN it reports the `config.invalid` error, changes no file, and the exit status is 2

### REQ-EDT-004: Regenerate the views that an edit made stale

status: active

`bondstone new`, `bondstone status` and `bondstone supersede` SHALL write, as `bondstone gen` writes it (REQ-VEW-011), every view that was current before the edit and is stale after it, and leave every other view as it is, also one that was missing, stale or blocked before; they SHALL say which views they wrote.

A view that was already stale shows edits of others too, which `bondstone gen` is for, and a command changes no more than it must.

#### Scenario: A status that a view shows

- GIVEN a repository with the pack `adr`, its decision log current, and a proposed, complete decision `ADR-001`
- WHEN `bondstone status ADR-001 accepted` runs
- THEN it writes `docs/adr/README.md` with `accepted` in the row of `ADR-001`, says so with the line `wrote docs/adr/README.md (view adr/decision-log)`, and `bondstone check` then reports nothing

#### Scenario: A view that was stale before

- GIVEN the same repository, where the title of `ADR-002` changed after the decision log was generated
- WHEN `bondstone status ADR-001 accepted` runs
- THEN it leaves `docs/adr/README.md` as it was, and `bondstone check` still reports `view.stale` at it

#### Scenario: A current view with CRLF

- GIVEN the same repository with its decision log current, checked out with CRLF line endings
- WHEN `bondstone status ADR-001 accepted` runs
- THEN it writes `docs/adr/README.md` with LF line endings and no byte-order mark, as `bondstone gen` does

### REQ-EDT-005: Report what an editing command did

status: active

An editing command SHALL write in text one line for each file it created, `created <file> (<id>)`, then for each it edited, `edited <file> (<ids of the nodes it changed there, separated by ", ">)`, `edited <file>` for the profile, each in the order of their paths, then one line for each view it wrote, `wrote <file> (view <name>)`, in the order of their paths, then the line that its command's requirement gives, then the diagnostics it lists (REQ-EDT-003), as REQ-OUT-001 writes them, and then the summary line; with `--dry-run`, `created`, `edited` and `wrote` read `would create`, `would edit` and `would write`. When it refuses, it SHALL write the diagnostics and the summary line on standard output and `bondstone <command>: <why it refused>` with a line `Hint: <what to do>` on standard error. With `--format json`, it SHALL write the shape of REQ-OUT-002 with its `command`, `diagnostics` the diagnostics it lists, `changes`, a list in the order of the text output with one entry per file it created, edited or wrote, each with `action` (`"created"`, `"edited"` or `"written"`), `file`, `nodes` (the ids it created or changed in the file, a list that is empty for a view and for the profile) and `view` (the qualified name of the view, or `null`), `dry-run` (a boolean), `refused` (when it refused, `message` and `hint`; else `null`), and what its command's requirement adds.

A refusal has the exit status 1 and the outcome `"violations"`; an edit that was made has the exit status 0 and the outcome `"ok"`, whatever it lists, since a placeholder in a document it created is there to be filled in. While the configuration is wrong, `changes` is empty and the fields that a command adds are `null`. In the lines of text, a count of 1 takes the noun in the singular, as the summary line does: `1 placeholder`, `moved 1 link`, `drops 1 violation`.

#### Scenario: Files and views as text

- GIVEN the repository of *A status that a view shows* of REQ-EDT-004
- WHEN `bondstone status ADR-001 accepted` runs
- THEN it writes the lines `edited docs/adr/ADR-001-<slug>.md (ADR-001)`, `wrote docs/adr/README.md (view adr/decision-log)`, `ADR-001: proposed -> accepted` and `0 errors, 0 warnings`, and the exit status is 0

#### Scenario: Files and views as data

- GIVEN the same repository
- WHEN `bondstone status ADR-001 accepted --format json` runs
- THEN `command` is `"status"`, `outcome` `"ok"`, `diagnostics` empty, `changes` `[{"action": "edited", "file": "docs/adr/ADR-001-<slug>.md", "nodes": ["ADR-001"], "view": null}, {"action": "written", "file": "docs/adr/README.md", "nodes": [], "view": "adr/decision-log"}]`, `dry-run` `false` and `refused` `null`

#### Scenario: A refusal as data

- GIVEN the repository of *A capability without requirements cannot become active* of REQ-EDT-003
- WHEN `bondstone status CAP-export active --format json` runs
- THEN `outcome` is `"violations"`, `diagnostics` holds the error of `capability/active-has-requirements`, `changes` is empty, `refused` has a `message` that says that the edit would add 1 error and a `hint` that is not empty, and the exit status is 1

### REQ-EDT-006: Scaffold a document

status: active

`bondstone new <type> <title>` SHALL create, for a document type of a pack in use named by its short name or as `<component>/<type>`, one document at the place that its type's `path` gives with its id and the slug of its title filled in, creating the folders it needs, written in UTF-8 with LF line endings, no byte-order mark and an LF at its end; its frontmatter SHALL hold, in this order, `id`, `type` (the short name, or the qualified one when the short name is ambiguous), `title`, `status` when the type has a lifecycle, `owner` when it is owned, then each field of the type in the order of its declaration that is given with `--set` or has a `default`, `today` standing for the date of the run, then each link given with `--set` in the order given; and its body SHALL be the type's template, read as templates are (REQ-CFG-026), with its placeholders left to fill in.

A field that is neither given nor has a default is left out. Without the files of the template's component in the repository, the template comes from where the component does (REQ-CMP-002).

#### Scenario: A decision

- GIVEN the pack `adr`, whose type `adr` has the id `ADR-{n:3}`, the path `docs/adr/{id}-{slug}.md`, the field `date` with `default: today` and the statuses `proposed` first, and the decisions `ADR-001` and `ADR-002`
- WHEN `bondstone new adr "Use SQLite for storage" --owner sam --date 2027-01-01` runs
- THEN it creates `docs/adr/ADR-003-use-sqlite-for-storage.md`, which starts with the lines `---`, `id: ADR-003`, `type: adr`, `title: Use SQLite for storage`, `status: proposed`, `owner: sam`, `date: 2027-01-01` and `---`, followed by the template of `adr`; and the exit status is 0

#### Scenario: Fields and links

- GIVEN a profile with `extends: [starter-cli@^1.0]`, the library installed, pins that `bondstone update` wrote, and the capability `CAP-habits`
- WHEN `bondstone new capability Reminders --owner sam --set code=REM --set depends-on=CAP-habits` runs
- THEN `docs/capabilities/CAP-reminders.md` has the frontmatter `id: CAP-reminders`, `type: capability`, `title: Reminders`, `status: draft`, `owner: sam`, `code: REM` and `depends-on: CAP-habits`, in this order

#### Scenario: A list

- GIVEN the same repository and the decisions `ADR-001` and `ADR-002`
- WHEN `bondstone new capability Export --owner sam --set code=EXP --set constrained-by=ADR-002 --set constrained-by=ADR-001` runs
- THEN the new capability holds `constrained-by: [ADR-002, ADR-001]`

#### Scenario: A template with CRLF and a byte-order mark

- GIVEN the pack `adr` copied into `.bondstone/packs/adr/`, whose template has CRLF line endings and a byte-order mark
- WHEN `bondstone new adr "Use SQLite" --owner sam` runs
- THEN the new decision has no CR and no byte-order mark, and its body is the text of the template

#### Scenario: A new folder

- GIVEN the pack `bug`, whose path is `docs/bugs/{id}-{slug}.md`, and no folder `docs/bugs/`
- WHEN `bondstone new bug "Reminder fires twice" --owner sam` runs
- THEN it creates `docs/bugs/` and `docs/bugs/BUG-001-reminder-fires-twice.md`

### REQ-EDT-007: Pick the id of a new document

status: active

`bondstone new` SHALL fill in the type's `id` pattern with `{n:K}` as the number after the highest one of the ids in use that agree with the pattern in every other part, written with at least K digits and with more when it needs them, or 1 when there is none; `{slug}` as the slug of the title: the title with every letter decomposed and its marks dropped, in lowercase, every run of characters that are not ASCII letters or digits replaced by `-`, and `-` removed at both ends; and `{<field>}` as that field's value. The ids in use SHALL be those of every node, documents and items, and those that the places of documents that are not loaded name.

A title that gives no slug, a type whose id needs a field that is not given, and an id that a node already has are refused; the last one names that node, and the command changes nothing.

#### Scenario: More digits

- GIVEN the decisions `ADR-001`, `ADR-007` and `ADR-999`, and a type `note` with the id `NOTE-{n}` and the note `NOTE-5000`
- WHEN `bondstone new adr "Next" --owner sam` runs
- THEN it creates `docs/adr/ADR-1000-next.md` with the id `ADR-1000`, since `NOTE-5000` does not agree with `ADR-{n:3}`

#### Scenario: A document that is not loaded counts

- GIVEN `docs/adr/ADR-001-a.md`, a decision, and `docs/adr/ADR-002-b.md` without frontmatter
- WHEN `bondstone new adr "Third" --owner sam` runs
- THEN it creates `ADR-003`

#### Scenario: A slug from any title

- GIVEN the pack `capability`
- WHEN `bondstone new capability "Zählt Gewohnheiten — täglich!" --owner sam --set code=ZG` runs
- THEN it creates `docs/capabilities/CAP-zahlt-gewohnheiten-taglich.md` with the id `CAP-zahlt-gewohnheiten-taglich`

#### Scenario: No slug

- GIVEN the pack `capability`
- WHEN `bondstone new capability "日本" --owner sam --set code=JP` runs
- THEN it refuses, saying that the title gives no slug of ASCII letters and digits, and the exit status is 1

#### Scenario: An id from a field

- GIVEN the pack `release`, whose id is `"{version}"`, and the release `1.0.0`
- WHEN `bondstone new release Snoozing --set version=1.1.0` runs, then `bondstone new release Again --set version=1.0.0`, then `bondstone new release Nothing`
- THEN the first creates `docs/releases/1.1.0.md`; the second refuses, naming `1.0.0` and its file; the third refuses, naming the required field `version`

### REQ-EDT-008: Fill in the status, the owner and what is given, or refuse

status: active

`bondstone new` SHALL give a new document the first status of its type's lifecycle, or the one that `--status` gives when the lifecycle allows it for new ones; the owner that `--owner` gives, or else the value of `git config user.name`; and each value of `--set <key>=<value>`, split at the first `=`, read as its key expects, a key given more than once giving a list in the order given. It SHALL refuse, name what is wrong and change nothing when the type is unknown, an item type, which says that items are added by hand under a heading in their document, or a type of an adapter, whose files bondstone does not write; when the title is empty; when `--status` is not a status that the lifecycle allows for new ones; when an owned type gets no owner; when a key is `id`, `type`, `title`, `status` or `owner`, or is neither a field of the type nor a link from it; when a key is given more than once for a field that holds one value; when a required field without a default, or a link that needs at least one target, is not given; when a link names an id that no node has; when the link of the type's trait `supersedable` names a document that does not have the trait's `status` yet, saying that `bondstone supersede` replaces it; when a value makes an id that does not fit the place of its type, such as one with `/`; and when the place of the new document holds a file, a symbolic link or a folder, lies below a symbolic link or a file, or lies in another repository's folder.

Whatever else the new document breaks is refused as REQ-EDT-003 says, such as a value that does not fit its field, or a capability that starts active without requirements.

#### Scenario: Another status allowed for new ones

- GIVEN the pack `adr`, whose decisions may start as proposed or accepted
- WHEN `bondstone new adr "Use SQLite" --owner sam --status accepted` runs, and in a copy `--status superseded`
- THEN the first creates the decision as accepted, listing its placeholders as errors, with exit status 0; the second refuses, naming `proposed` and `accepted`, and the exit status is 1

#### Scenario: The owner from git

- GIVEN the pack `adr`, and `git config user.name` that gives `Kim Doe`
- WHEN `bondstone new adr "Use SQLite"` runs, and in a copy where `user.name` is not set
- THEN the first writes `owner: Kim Doe`; the second refuses, saying to give `--owner`

#### Scenario: Missing and unknown keys

- GIVEN the packs `cli` and `capability` and the bridge `cli-capability`
- WHEN `bondstone new command add --owner sam` runs, then `bondstone new command add --set summary=Adds --set colour=red`, then `bondstone new command add --set summary=Adds --set summary=More`, then `bondstone new command add --set summary=Adds --set implements=CAP-none`
- THEN each refuses and changes nothing: the first names the required field `summary`, the second the unknown key `colour` with the fields and links of `command`, the third says that `summary` holds one value, and the fourth that `CAP-none` names no node

#### Scenario: Types that new does not scaffold

- GIVEN a profile with `extends: [starter-cli@^1.0]` and `adapters: [speckit@^1.0]`, the library installed, and pins that `bondstone update` wrote
- WHEN `bondstone new requirement Snooze`, `bondstone new feature Snooze` and `bondstone new decision Snooze` run
- THEN each refuses: the first says that requirements are items of `capability`, added by hand as headings `### {id}: {title}` in its section Requirements; the second that the files of the adapter `speckit` are written by their tool; the third names the document types in use

#### Scenario: A place that is taken

- GIVEN the pack `adr`, and a folder `docs/adr/ADR-001-use-sqlite.md/`
- WHEN `bondstone new adr "Use SQLite" --owner sam` runs
- THEN it refuses, naming `docs/adr/ADR-001-use-sqlite.md`, and changes nothing

#### Scenario: A replacement that supersede makes

- GIVEN the pack `adr`, an accepted decision `ADR-001`, and a superseded decision `ADR-002` that no decision names under `supersedes`
- WHEN `bondstone new adr "Store in files" --owner sam --set supersedes=ADR-001` runs, then `bondstone new adr "Store in files" --owner sam --set supersedes=ADR-002`
- THEN the first refuses, lists no diagnostic, says that `ADR-001` is not superseded yet, with the hint to run `bondstone supersede ADR-001 <title>` instead, and changes nothing; the second creates `ADR-003` with `supersedes: ADR-002`, and `bondstone check` then reports nothing but the placeholders of `ADR-003`

### REQ-EDT-009: Try a new document without writing it

status: active

With `--dry-run`, `bondstone new` SHALL do and report everything that it would do without it, refusals included, and write no file.

#### Scenario: Nothing written

- GIVEN the repository of *A decision* of REQ-EDT-006, with its decision log current
- WHEN `bondstone new adr "Use SQLite for storage" --owner sam --dry-run` runs
- THEN it writes `would create docs/adr/ADR-003-use-sqlite-for-storage.md (ADR-003)` and `would write docs/adr/README.md (view adr/decision-log)`, its JSON has `dry-run` `true`, no file changes, and the exit status is 0

### REQ-EDT-010: Scaffold a document that reports nothing but its placeholders

status: active

A document that `bondstone new` creates in the first status of its type SHALL give `bondstone check` nothing to report but `document.placeholder` warnings on it, for every document type of the library's packs, in a repository on `starter-cli` that the check passed before.

#### Scenario: Every type of the library

- GIVEN a profile with `extends: [starter-cli@^1.0]` and `adapters: [speckit@^1.0]`, the library installed, pins that `bondstone update` wrote, the active capability `CAP-habits` with one active, tagged requirement, the views current, and a check that reports nothing
- WHEN `bondstone new adr "Use SQLite" --owner sam`, `bondstone new capability Export --owner sam --set code=EXP`, `bondstone new command export --owner sam --set "summary=Exports the habits"`, `bondstone new release Export --set version=1.1.0` and `bondstone new bug "Export fails" --owner sam` run, then `bondstone check --format json`
- THEN each command ends with exit status 0, and the check reports only `document.placeholder` warnings, each on one of the five new documents, and exits with 0

### REQ-EDT-011: Give programs the document that new created

status: active

With `--format json`, `bondstone new` SHALL add `document`, with `id`, `type` (its full name), `title`, `status`, `owner` and `file`, the path of the new document relative to the root of the repository with `/`, and `placeholders`, how many it holds; `null` when it refused. In text, its line is `New <id> (<type>) in <file>, <status>; <n> placeholders to fill in.`, without `, <status>` for a type without a lifecycle.

An agent takes the id and the place of a new document from here, never by working them out.

#### Scenario: The id and the place as data

- GIVEN the repository of *A decision* of REQ-EDT-006
- WHEN `bondstone new adr "Use SQLite for storage" --owner sam --date 2027-01-01 --format json` runs
- THEN `document` is `{"id": "ADR-003", "type": "adr/adr", "title": "Use SQLite for storage", "status": "proposed", "owner": "sam", "file": "docs/adr/ADR-003-use-sqlite-for-storage.md", "placeholders": 4}`, and `changes` starts with `{"action": "created", "file": "docs/adr/ADR-003-use-sqlite-for-storage.md", "nodes": ["ADR-003"], "view": null}`

### REQ-EDT-012: Move a status one step

status: active

`bondstone status <id> <status>` SHALL give the document or the item with that id the status given, when its lifecycle allows that step from its status, or allows every step since it has no `steps`: in a document, as the value of `status` in its frontmatter, inserting the line `status: <status>` below `title`, or below the last key when there is no `title`, when it has none; in an item, as the value of `status` in its field block, inserting `status: <status>` as the first line of the field block when it has none, and a field block of that line, followed by a blank line, below the heading and its blank line when the item has no field block. It SHALL refuse, name what is wrong and change nothing when the id names no node, or a node whose type has no lifecycle; when the status is not one of its lifecycle's statuses, naming them; when the step is not allowed, naming the statuses it allows from there; when the document, or the document of the item, is immutable in its status and its type does not let `status` change there; when its status is derived from files; and when it is a file of another tool. When the node is already in that status, it SHALL change nothing and say so, with exit status 0.

A node that has no status, since none is written and its type gives no default, may be given one that its lifecycle allows for new ones, or the first status when it names none.

One run takes one step, so `planned` to `removed` through `active` takes two runs. Whatever else the step breaks is refused as REQ-EDT-003 says.

#### Scenario: A requirement with no field block

- GIVEN an active capability with `code: HAB` whose requirement `REQ-HAB-001` has no field block, so that it is active by default, and is tagged in code, and whose requirement `REQ-HAB-002` is active and tagged too
- WHEN `bondstone status REQ-HAB-001 removed` runs
- THEN the heading of `REQ-HAB-001` is followed by a blank line, `status: removed`, a blank line and the text that followed before, and `bondstone check` reports `code.retired` for its tag and nothing else

#### Scenario: Steps that are not allowed

- GIVEN a decision `ADR-001` that is accepted, a planned requirement `REQ-HAB-002`, and a planned command `CMD-add`
- WHEN `bondstone status ADR-001 proposed`, `bondstone status REQ-HAB-002 done` and `bondstone status CMD-add stable` run
- THEN each refuses and changes nothing: the first names `deprecated` and `superseded` as the steps from `accepted`, the second the statuses `planned`, `active` and `removed`, and the third `experimental` as the step from `planned`

#### Scenario: Nothing to change

- GIVEN an accepted decision `ADR-001`
- WHEN `bondstone status ADR-001 accepted` runs
- THEN it says that `ADR-001` is accepted already, changes no file, and the exit status is 0

#### Scenario: A status that may no longer change

- GIVEN a type `record` whose lifecycle has the statuses `open` and `closed` and the step from `open` to `closed`, and `immutable: {statuses: [closed], fields: [owner]}`, and a closed record `R-1`
- WHEN `bondstone status R-1 open` runs
- THEN it refuses, saying that `R-1` is immutable while closed and its status may not change

#### Scenario: Statuses that are not written

- GIVEN a profile with `extends: [starter-cli@^1.0]` and `adapters: [speckit@^1.0]`, the feature `001-export` with a plan, and a type `note` without a lifecycle with the note `NOTE-1`
- WHEN `bondstone status 001-export implemented`, `bondstone status NOTE-1 done` and `bondstone status ADR-404 accepted` run
- THEN each refuses: the first says that the status of a feature is derived from its files and that its files belong to Spec Kit, the second that `note` has no lifecycle, and the third that `ADR-404` names no node

#### Scenario: A document without a status

- GIVEN a decision whose frontmatter has `id`, `type`, `title`, `owner` and `date` but no `status`
- WHEN `bondstone status ADR-001 proposed` runs
- THEN the frontmatter holds `status: proposed` on the line below `title`, and nothing else changed

### REQ-EDT-013: Give programs the status that changed

status: active

With `--format json`, `bondstone status` SHALL add `status`, with `node`, `file` (that of the node's document), `from` (the status before, or `null`) and `to`; `null` when it refused. In text, its line is `<id>: <from> -> <to>`, or `<id> is <status> already.` when nothing changed.

#### Scenario: A step as data

- GIVEN a capability with the planned requirement `REQ-HAB-002`, tagged in code
- WHEN `bondstone status REQ-HAB-002 active --format json` runs
- THEN `status` is `{"node": "REQ-HAB-002", "file": "docs/capabilities/CAP-habits.md", "from": "planned", "to": "active"}`

### REQ-EDT-014: Replace a document by a successor

status: active

`bondstone supersede <id> <title>` SHALL create, for a document whose type is `supersedable`, a successor of the same type as `bondstone new` would with that title, its options `--status`, `--owner` and `--set` and their refusals, the successor naming the replaced document under the trait's `link`; and give the replaced document the trait's `status` as `bondstone status` would. It SHALL refuse, name what is wrong and change nothing when the id names no node, an item or a file of another tool; when its type is not supersedable; when a successor already names it; when its lifecycle does not allow the step to the trait's status from its status, or its status may no longer change; and when `--set` gives the trait's link.

Whatever else the replacement breaks is refused as REQ-EDT-003 says. A successor that later ends in a final status other than the superseded one is reported by `supersession.final` (REQ-DOC-012), so an unwanted replacement is reverted before it merges.

#### Scenario: A decision replaced

- GIVEN the pack `adr`, the accepted decision `ADR-001` and the decision `ADR-002`
- WHEN `bondstone supersede ADR-001 "Store habits locally" --owner sam --date 2027-01-01` runs
- THEN it creates `docs/adr/ADR-003-store-habits-locally.md`, proposed, with `supersedes: ADR-001` as its last key and the template of `adr`, gives `ADR-001` the status `superseded`, and `bondstone check` reports only the placeholders of `ADR-003`

#### Scenario: What cannot be replaced

- GIVEN a proposed decision `ADR-001`, a superseded `ADR-002` that `ADR-003` names under `supersedes`, a capability `CAP-habits` and its requirement `REQ-HAB-001`
- WHEN `bondstone supersede` runs with `ADR-001`, `ADR-002`, `CAP-habits` and `REQ-HAB-001`, each with the title `New` and `--owner sam`
- THEN each refuses and changes nothing: the first names `accepted` and `rejected` as the steps from `proposed`, the second names `ADR-003`, the third says that `capability` is not supersedable, and the fourth that `REQ-HAB-001` is an item

#### Scenario: CRLF and a byte-order mark

- GIVEN the repository of *A decision replaced*, where `ADR-001` and a capability `CAP-habits` with `constrained-by: [ADR-001]` have CRLF line endings and a byte-order mark
- WHEN the same command runs
- THEN `ADR-001` and `CAP-habits` keep their byte-order marks and CRLF line endings and differ only in `accepted`, now `superseded`, and in `ADR-001`, now `ADR-003`; `ADR-003` has LF line endings and no byte-order mark

### REQ-EDT-015: Move the links that say what holds today

status: active

`bondstone supersede` SHALL replace the replaced document's id by the successor's in every link that names it, in place, in the frontmatter of documents and in the field blocks of items, keeping the order of a list, except in nodes that are finished, in documents that are immutable in their status and their items, and in the files of other tools, which keep the old id; and it SHALL list each link that it moved and each one it kept, with the reason.

The links of the replaced document itself stay as they are, and so do code tags, waivers and commit trailers, which are no links.

#### Scenario: Links moved and kept

- GIVEN a profile with `extends: [starter-cli@^1.0]` and `adapters: [speckit@^1.0]`, the library installed, pins that `bondstone update` wrote, the accepted decisions `ADR-001` and `ADR-002`, the capabilities `CAP-habits` with `constrained-by: [ADR-001, ADR-002]` and `CAP-sync` with `constrained-by: ADR-001`, the implemented feature `001-store` with `decided-by: [ADR-001]`, the open bug `BUG-001` with `decided-by: ADR-001`, and the fixed bug `BUG-002` with `decided-by: [ADR-001]`, each otherwise complete as the rules ask, and a check that reports nothing
- WHEN `bondstone supersede ADR-001 "Store habits locally" --owner sam` runs
- THEN `CAP-habits` holds `constrained-by: [ADR-003, ADR-002]`, `CAP-sync` `constrained-by: ADR-003`, `BUG-001` `decided-by: ADR-003`, and the files of `001-store` and `BUG-002` keep their bytes; it lists three links moved and two kept, `001-store`, finished and a file of Spec Kit, and `BUG-002`, finished; and `bondstone check` reports only the placeholders of `ADR-003`

#### Scenario: A link in an immutable document

- GIVEN a type `note` that is immutable when `final`, with a link `cites` to `adr`, the final note `NOTE-1` with `cites: ADR-001`, and the accepted decision `ADR-001`
- WHEN `bondstone supersede ADR-001 "Again" --owner sam` runs
- THEN `NOTE-1` keeps its bytes, and the link is listed as kept because `NOTE-1` is immutable

#### Scenario: A link of an item

- GIVEN a link `follows` from `requirement` to `adr`, and a requirement whose field block holds `follows: ADR-001`
- WHEN `bondstone supersede ADR-001 "Again" --owner sam` runs
- THEN the field block holds `follows: ADR-003`, and the link is listed as moved

### REQ-EDT-016: Give programs what supersede did

status: active

With `--format json`, `bondstone supersede` SHALL add `document`, the successor as `bondstone new` gives it (REQ-EDT-011); `superseded`, with `node`, `file`, `from` and `to`, as `bondstone status` gives it; `moved`, a list of the links it moved; and `kept`, a list of those it kept, each entry with `node` (that holds the link), `file`, `link` (the link's name as written) and, in `kept`, `reason`: `"finished"`, `"immutable"` or `"other tool"`, the first that holds; each list in the order of the nodes' ids; all `null` when it refused. In text, its lines are `Superseded <old> by <new> in <file>; moved <n> links, kept <m>.` and, for each link kept, `kept <link> of <node> in <file>: <reason>`.

#### Scenario: Moved and kept as data

- GIVEN the repository of *Links moved and kept* of REQ-EDT-015
- WHEN the same command runs with `--format json`
- THEN `document.id` is `"ADR-003"`, `superseded` is `{"node": "ADR-001", "file": "docs/adr/ADR-001-<slug>.md", "from": "accepted", "to": "superseded"}`, `moved` lists `BUG-001`, `CAP-habits` and `CAP-sync` with the link `decided-by`, `constrained-by` and `constrained-by`, and `kept` lists `001-store` with `reason` `"finished"` and `BUG-002` with `reason` `"finished"`

### REQ-EDT-017: Add a waiver

status: active

`bondstone waive <rule> (--node <id> | --file <path> | --all) --until <YYYY-MM-DD> --reason <text>` SHALL add to the profile's `waivers` an entry with `rule`, the rule's full name, `node`, `file` or `all: true`, `until` and `reason`, in that order: in a block list, as a block entry indented as its entries are, after its last entry; in a flow list, as a flow mapping before its `]`; and without `waivers`, as the key `waivers` with a block list of the entry, indented by two spaces, at the end of the profile. It SHALL take a rule by its full name, or by a short name that only one rule has, as `bondstone explain` does, and refuse, name what is wrong and change nothing when the rule names no rule and no built-in check, naming the closest ones, or more than one; when the rule is locked, or is `config.invalid`, a check on waivers, `exemption.malformed` or a check on known violations, which no waiver covers; when not exactly one of `--node`, `--file` and `--all` is given; when the node is no node of the graph, or the file no file of the repository; when the reason is missing or empty; when `--until` is not a date `YYYY-MM-DD` or is before the date of the run; and when the profile has a waiver with the same rule and the same node, file or `all`, expired or not.

A waiver that drops nothing is added, and the warning `waiver.unused` that it adds is listed. It changes no view.

#### Scenario: The first waiver

- GIVEN a profile without `waivers`, and the decision `ADR-001` without the section Consequences
- WHEN `bondstone waive section.missing --node ADR-001 --until 2027-06-30 --reason "Written with the next release" --date 2027-01-01` runs
- THEN the profile ends with the lines `waivers:`, `  - rule: section.missing`, `    node: ADR-001`, `    until: 2027-06-30` and `    reason: Written with the next release`, every byte before them is as it was, and `bondstone check --date 2027-01-01` reports nothing

#### Scenario: A list that exists

- GIVEN a profile whose `waivers` is a block list with one entry whose `-` is not indented and whose keys are indented by two spaces, followed by a comment line and the key `severities`, and a copy whose `waivers` is `[]`
- WHEN `bondstone waive link.broken --all --until 2027-06-30 --reason Migrating --date 2027-01-01` runs in each
- THEN the first holds the new entry after the old one, its `-` not indented and its keys by two spaces, before the comment line; the second holds `waivers: [{rule: link.broken, all: true, until: 2027-06-30, reason: Migrating}]`

#### Scenario: A short name and a rule of a component

- GIVEN the pack `adr` in use, and an accepted decision `ADR-001` without the section Alternatives
- WHEN `bondstone waive alternatives --node ADR-001 --until 2027-06-30 --reason "Decided long ago" --date 2027-01-01` runs
- THEN the entry holds `rule: adr/alternatives`

#### Scenario: Waivers that are refused

- GIVEN a profile that extends a preset with `locks: {link.broken: {}}`, a waiver of `section.missing` on `ADR-001` until 2026-12-31, and the decision `ADR-001`
- WHEN `bondstone waive` runs with `--date 2027-01-01` and, in turn, the rule `adr/colour`, the locked `link.broken`, `waiver.unused`, `exemption.malformed`, `section.missing` with `--node ADR-099`, `section.missing` with `--file docs/none.md`, `section.missing` with `--node ADR-001` and `--all`, `section.missing` without `--reason`, `field.missing` on `ADR-001` until 2026-12-31, and `section.missing` on `ADR-001` until 2027-06-30, each with the other options it needs
- THEN each refuses with exit status 1 and the profile keeps its bytes: an unknown rule, a locked rule, a check on waivers, the check on malformed trailers, an unknown node, an unknown file, two targets, no reason, a date before 2027-01-01, and a waiver that exists already, naming its entry

#### Scenario: The checks on known violations are refused

- GIVEN any valid repository
- WHEN `bondstone waive known.unmatched --all --until 2027-06-30 --reason Later --date 2027-01-01` runs, and then the same with `known.added`
- THEN each refuses with exit status 1, saying that no waiver covers a check on known violations, and the profile keeps its bytes

#### Scenario: CRLF and a byte-order mark

- GIVEN a profile with CRLF line endings, a byte-order mark, comments and a `waivers` block list
- WHEN `bondstone waive section.missing --node ADR-001 --until 2027-06-30 --reason Later --date 2027-01-01` runs
- THEN the profile keeps its byte-order mark, comments and other bytes, and the lines of the new entry end in CRLF

### REQ-EDT-018: Give programs the waiver that was added

status: active

With `--format json`, `bondstone waive` SHALL add `waiver`, with `rule` (its full name), `node`, `file` and `all` (`true`, or `null` with a node or a file), `until`, `reason`, and `drops`, how many violations it drops on the date of the run; `null` when it refused. In text, its line is `Waived <rule> on <node <id> | file <path> | everything> until <date>; it drops <n> violations now.`

#### Scenario: A waiver as data

- GIVEN the repository of *The first waiver* of REQ-EDT-017
- WHEN the same command runs with `--format json`
- THEN `waiver` is `{"rule": "section.missing", "node": "ADR-001", "file": null, "all": null, "until": "2027-06-30", "reason": "Written with the next release", "drops": 1}`, and `changes` is `[{"action": "edited", "file": ".bondstone/profile.yaml", "nodes": [], "view": null}]`

### REQ-EDT-019: Replace a decision of the example with the command

status: active

On the example of this repository, replacing its accepted decision `ADR-003` with `bondstone supersede` SHALL leave a change that passes `bondstone check` against its base, with nothing to report but the placeholders of the successor.

#### Scenario: An agent replaces ADR-003

- GIVEN the example of this repository committed on `main` in a repository of its own, with the library installed from its sources in `library/`, and a branch `work`
- WHEN an agent runs `bondstone supersede ADR-003 "Schedule reminders with a background job" --owner sam --date 2027-01-01 --format json`, reads the id and file of the successor from its output, then runs `bondstone check --base=main --date 2027-01-01 --format json`
- THEN the first creates `ADR-004` in `docs/adr/ADR-004-schedule-reminders-with-a-background-job.md` with `supersedes: ADR-003`, marks `ADR-003` superseded, moves the link of `CAP-reminders` to `constrained-by: [ADR-002, ADR-004]`, and writes the decision log; the check reports only `document.placeholder` warnings on `ADR-004`, and its exit status is 0

### REQ-EDT-020: Move a build on with the commands that the check names

status: active

A repository on `starter-cli` with the Spec Kit adapter SHALL pass `bondstone check` against its base after a build that adds only tagged code and a finished feature is completed with the commands that the check names: `bondstone status` for the decision, the requirement and the command, the last as the fix the check offers, and the feature listed in the planned release by hand.

#### Scenario: Nothing forgotten

- GIVEN a profile with `extends: [starter-cli@^1.0]` and `adapters: [speckit@^1.0]`, the library installed, pins that `bondstone update` wrote, and on `main` a merged design: the proposed decision `ADR-002` with its alternatives, the active capability `CAP-reminders` with the planned requirement `REQ-REM-003` and `constrained-by: [ADR-002]`, the planned command `CMD-snooze`, and the planned release `1.1.0`; and a branch that adds code tagged for `REQ-REM-003` and `CMD-snooze` and the feature `004-snooze`, all its tasks ticked, with `decided-by: [ADR-002]`, `modifies: [CAP-reminders]`, `delivers: [REQ-REM-003]` and `delivers-commands: [CMD-snooze]`
- WHEN `bondstone check --base=main --format json` runs, then `bondstone status ADR-002 accepted`, `bondstone status REQ-REM-003 active`, the fix that the check offered for `cli/planned-untagged`, `bondstone status CMD-snooze experimental`, and `includes: [004-snooze]` is written in `1.1.0` by hand, then `bondstone check --base=main` again
- THEN the first check reports `change-adr/decided` on `004-snooze` with a hint that names `bondstone status ADR-002 accepted` and no fix, `change-capability/delivered-built` and `change-cli/commands-built` on `004-snooze`, `cli/planned-untagged` on `CMD-snooze` with `fix` `["bondstone", "status", "CMD-snooze", "experimental"]`, `release-change/change-released` on `004-snooze`, `starter/living-specs-updated` and `change-capability/capabilities-updated` on `CAP-reminders`, and `starter-cli/references-updated` on `CMD-snooze`, and exits with 1; each command exits with 0; and the second check reports nothing and exits with 0

### REQ-EDT-021: Keep history valid when decisions and requirements retire

status: active

After `bondstone supersede` or `bondstone status` retires a decision that a finished change rests on, and `bondstone status` removes a requirement that it delivered, a repository on `starter-cli` with the Spec Kit adapter SHALL pass `bondstone check` against its base without an edit of that change; deleting an accepted decision SHALL still fail.

#### Scenario: History stays valid

- GIVEN a profile with `extends: [starter-cli@^1.0]` and `adapters: [speckit@^1.0]`, the library installed, pins that `bondstone update` wrote, and on `main` the accepted decisions `ADR-001` and `ADR-002`, the active capability `CAP-habits` constrained by both with the active, tagged requirements `REQ-HAB-001` and `REQ-HAB-002`, and the implemented feature `001-habits`, listed in a released version, with `decided-by: [ADR-001, ADR-002]` and `delivers: [REQ-HAB-001]`; and a branch `work`
- WHEN `bondstone supersede ADR-001 "Store habits in files" --owner sam` runs, `ADR-002` is removed from `constrained-by` of `CAP-habits` by hand, `bondstone status ADR-002 deprecated` and `bondstone status REQ-HAB-001 removed` run, and then `bondstone check --base=main`
- THEN `supersede` lists the link `decided-by` of `001-habits` as kept; the files of `001-habits` keep their bytes; and the check reports only the placeholders of the successor and `code.retired` for the tag of `REQ-HAB-001`, all warnings, and exits with 0

#### Scenario: Deleting an accepted decision

- GIVEN the same repository on `main`, and a branch that deletes `ADR-002` and removes it from `constrained-by` of `CAP-habits`
- WHEN `bondstone check --base=main` runs
- THEN it reports `history.immutable` on `ADR-002`, and `link.broken` in `001-habits` with the detail `ADR-002`, and the exit status is 1
