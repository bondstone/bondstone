---
id: CAP-agents
type: capability
title: Agents
status: active
owner: Adam Dworzyński
code: AGT
depends-on: [CAP-configuration, CAP-documents, CAP-code, CAP-rules, CAP-history, CAP-output]
constrained-by: [ADR-024, ADR-025, ADR-030, ADR-035, ADR-041, ADR-042, ADR-044, ADR-047, ADR-061, ADR-062, ADR-063]
---

## Purpose

People and agents learn, before they edit, what concerns the files at hand: `bondstone context` lists the documents among the files, the nodes that their code tags name, the documents of those items and every node one link away, each with the reason it is listed; it warns that a document may no longer be edited and must be superseded, gives the id of the next item in every listed document that holds items, so that nobody invents an id, and says for each diff rule what it will ask of the change and which documents must change. It reads files as the check does, whatever their line endings or byte-order mark, and changes none. One general skill, shipped with the engine, tells an agent in which order to use the commands, and names no method and no rule of any repository, since what a type, a link or a rule asks is in the configuration and the commands show it.

## Requirements

### REQ-AGT-001: List what to read before editing files

status: active

`bondstone context <file>...` SHALL list, each node once with every reason it is listed: each document among the files, for the reason `file`; each node that a code tag in the files names, for the reason `tagged`, with the file and the line of the tag; the document of each item listed so far, for the reason `document`, with those items; and each node one link away, in either direction, from a node listed for one of these three reasons, for the reason `link`, with the source, the name of the link and the target as written in the source. It SHALL list them in that order: the documents among the files in the order of their paths, the tagged nodes in the order of the files and of the lines of their tags, the documents of items in the order of their first item, and the nodes one link away in the natural order of their ids; and it SHALL say of each node its id, full type name, title, status, or none, its file and, for an item, the line of its heading.

A file of another tool that an adapter reads is a document here as in the check, and its links count. A tag counts only in a file that the profile reads as code, and a generated file is no document. A document without an id, which the check reports, cannot be named and is not listed.

#### Scenario: The reminder code of the example

- GIVEN the example of this repository, with the library installed from its sources in `library/`
- WHEN `bondstone context src/reminders.py --date 2027-01-01` runs
- THEN it lists `REQ-REM-001`, tagged in `src/reminders.py` at line 13, `REQ-REM-002`, tagged at line 25, `CAP-reminders`, which holds both, and then `ADR-002`, `ADR-003`, `CAP-habits` and `SOL-1`, the first three because `CAP-reminders` names them under `constrained-by` and `depends-on`, the last because it names `CAP-reminders` under `realised-by`; it lists neither `CAP-habits`'s requirements nor `ADR-001`, which are two links away; and the exit status is 0

#### Scenario: A document among the files

- GIVEN the same example
- WHEN `bondstone context docs/capabilities/CAP-habits.md --date 2027-01-01` runs
- THEN it lists `CAP-habits` for the reason `file`, then `ADR-002` and `CAP-reminders`, the latter because it names `CAP-habits` under `depends-on`, and nothing that a tag in code names

#### Scenario: One node for several reasons

- GIVEN a capability `CAP-a` with the requirements `REQ-A-001` and `REQ-A-002`, both tagged in `src/a.py`, and a capability `CAP-b` that depends on `CAP-a`
- WHEN `bondstone context src/a.py docs/capabilities/CAP-a.md` runs
- THEN `CAP-a` is listed once, first, with the reasons `file` and `document`, the latter with both requirements; `REQ-A-001` and `REQ-A-002` follow, each with its tag; and `CAP-b` is listed once, for the link `depends-on`

#### Scenario: A change record that delivers a tagged requirement

- GIVEN a profile with `extends: [starter-cli@^1.0]`, the library of this repository installed, pins that `bondstone update` wrote, the requirement `REQ-HAB-001` tagged in `src/habits.py`, and a fixed bug `BUG-001` that delivers it
- WHEN `bondstone context src/habits.py` runs
- THEN it lists `BUG-001` for the link `delivers` from `BUG-001` to `REQ-HAB-001`

### REQ-AGT-002: Take the files at hand

status: active

`bondstone context` SHALL take each file given as a path relative to the folder it runs in, with `/` or, on Windows, `\` between folders, and name it in its output relative to the root of the repository with `/`, listing each file once, in the order of the paths; a file that does not exist yet SHALL count as added and every other as modified; it SHALL say of each file whether the profile reads it as code, which document it is, which view generates it, and the ids that each of its tags names, with its line. It SHALL refuse, with exit status 1, a path that lies outside the working tree or inside a folder `.git`, and a path that is a folder, and change nothing; without a file and without `--base`, it SHALL say that it needs files or a base, with exit status 3.

A file that the check does not read, such as one that `.gitignore` ignores or a Markdown file outside every managed folder and place, is listed with nothing to read in it. A file that does not exist yet is code when the check will read it as code once it is written: the globs of `code` match it, it lies below no other repository and `.gitignore` does not ignore it.

#### Scenario: A file that does not exist yet

- GIVEN the example of this repository
- WHEN `bondstone context src/snooze.py docs/adr/ADR-004-snooze.md --date 2027-01-01 --format json` runs
- THEN `files` holds `docs/adr/ADR-004-snooze.md` and then `src/snooze.py`, each with `change` `"added"`, the second with `code` `true`, and both with `document` `null` and no tags; `nodes` is empty

#### Scenario: From a subfolder

- GIVEN the example of this repository
- WHEN `bondstone context reminders.py ./reminders.py -C src --date 2027-01-01 --format json` runs
- THEN `files` holds the one entry `src/reminders.py`

#### Scenario: A generated file and a tag that names nothing

- GIVEN a repository with the pack `adr` and `code: {include: ["src/**"]}`, its decision log current in `docs/adr/README.md`, and `src/x.py` with the tags `# bondstone: ADR-001` on line 1 and `# bondstone: REQ-X-009` on line 5, where `ADR-001` exists and `REQ-X-009` names no node
- WHEN `bondstone context docs/adr/README.md src/x.py --format json` runs
- THEN the first file has `view` `"adr/decision-log"` and `document` `null`; the second has the tags `{"line": 1, "ids": ["ADR-001"]}` and `{"line": 5, "ids": ["REQ-X-009"]}`, and `nodes` lists `ADR-001`, tagged, and no node `REQ-X-009`

#### Scenario: Paths that are refused

- GIVEN a repository in the folder `repo`, and a folder `src` in it
- WHEN `bondstone context ../outside.py` runs, then `bondstone context .git/config`, then `bondstone context src`, then `bondstone context`
- THEN the first three refuse, each naming the path, with exit status 1; the last says that it needs files or `--base`, with exit status 3

### REQ-AGT-003: Read the files at hand as the check reads them

status: active

`bondstone context` SHALL read documents, files of other tools, code and the configuration as `bondstone check` reads them (REQ-DOC-003, REQ-TAG-003, REQ-CFG-002), so that a file with CRLF line endings, a byte-order mark or without an LF at its end, and code in an encoding that writes ASCII as ASCII, such as Latin-1, give the same output as their copies in UTF-8 with LF line endings, the same lines included; and it SHALL change no file, write no view and need no network.

#### Scenario: CRLF, a byte-order mark and Latin-1

- GIVEN two copies of the example of this repository, one as it is, the other with CRLF line endings and a byte-order mark in every document and in `src/reminders.py`, and `src/reminders.py` holding the comment `# Café` in Latin-1 above its first tag in both, so that the tag stays on one line in both
- WHEN `bondstone context src/reminders.py --date 2027-01-01 --format json` runs in each
- THEN the two outputs are the same byte for byte, and every file of each copy keeps its bytes and its time of modification

### REQ-AGT-004: Warn that an immutable document must be superseded

status: active

`bondstone context` SHALL mark each listed document whose type is immutable in its status, judged as the check judges it (REQ-HIS-010): with a base, in its status at the base, so that a document that the base does not have is not immutable; without a base, in its status in the working tree; and it SHALL say which fields may still change and, when its type is supersedable, that it is replaced with `bondstone supersede <id> <title>`, and otherwise that it may no longer be edited.

#### Scenario: Accepted decisions

- GIVEN the example of this repository
- WHEN `bondstone context src/reminders.py --date 2027-01-01 --format json` runs
- THEN `ADR-002` and `ADR-003` each have `immutable` with `status` `"accepted"`, `fields` `["status", "owner"]` and `supersede` `true`, and the text says of each that it is replaced with `bondstone supersede`; `CAP-reminders` has `immutable` `null`

#### Scenario: Accepted in the change itself

- GIVEN a base commit with the proposed decision `ADR-001`, a capability that it constrains, and a change that accepts `ADR-001`
- WHEN `bondstone context docs/adr/ADR-001-x.md --base=main` runs, and then without `--base`
- THEN the first does not mark `ADR-001` immutable, since it was proposed at the base, and the second does

### REQ-AGT-005: Give the id of the next item

status: active

For each listed document that holds items, `bondstone context` SHALL give, for each item type of that document's type, the id of the next item: the item type's id pattern with `{document.<field>}` filled in from the document and `{n:K}` as the number after the highest one of the ids in use that agree with the pattern in every other part, written with at least K digits and more when it needs them, or 1 when there is none; the ids in use are those that `bondstone new` counts (REQ-EDT-007), and with a base also those of the nodes at the base. It SHALL give the item type, the section that holds the items and the heading with the id filled in and `{title}` left; when the pattern needs the item's own title or fields, the id SHALL be `null`, with the pattern as far as the document fills it in.

An id is never used again, so a removed item and an item that this change deleted count.

#### Scenario: The next requirement

- GIVEN the example of this repository
- WHEN `bondstone context src/reminders.py --date 2027-01-01 --format json` runs
- THEN `CAP-reminders` has `next` `[{"type": "capability/requirement", "id": "REQ-REM-003", "pattern": "REQ-REM-{n:3}", "section": "Requirements", "heading": "### REQ-REM-003: {title}"}]`, `CAP-habits` the id `REQ-HAB-003`, and `ADR-002` an empty `next`

#### Scenario: A removed requirement and one deleted in the change

- GIVEN a base commit with a capability with `code: EXP` and the requirements `REQ-EXP-001`, `REQ-EXP-007`, which is removed, and `REQ-EXP-008`, and a change that deletes the heading of `REQ-EXP-008` with its text
- WHEN `bondstone context docs/capabilities/CAP-export.md --base=main --format json` runs, and then without `--base`
- THEN the first gives the next id `REQ-EXP-009`, and the second `REQ-EXP-008`

#### Scenario: More digits

- GIVEN a capability with `code: EXP` and the requirement `REQ-EXP-999`
- WHEN `bondstone context docs/capabilities/CAP-export.md --format json` runs
- THEN the next id is `REQ-EXP-1000`

#### Scenario: An id that needs the item's title

- GIVEN a pack with a document type `book` with the field `code` and an item type `chapter` with the id `{document.code}-{slug}`, and a book with `code: B1`
- WHEN `bondstone context` runs on that book with `--format json`
- THEN its `next` holds `{"type": "<pack>/chapter", "id": null, "pattern": "B1-{slug}", ...}`

#### Scenario: CRLF and a byte-order mark

- GIVEN the example of this repository with CRLF line endings and a byte-order mark in `docs/capabilities/CAP-reminders.md`
- WHEN `bondstone context docs/capabilities/CAP-reminders.md --date 2027-01-01 --format json` runs
- THEN its next id is `REQ-REM-003`

### REQ-AGT-006: Say what each diff rule will ask

status: active

`bondstone context` SHALL judge each diff rule in use whose effective severity is not `ignore` on a change that touches exactly the files at hand, as ADR-062 says: each file changed as REQ-AGT-002 or, with a base, REQ-AGT-007 counts it, every tag of a code file at hand tracing the nodes it names as for an added or deleted file (REQ-RUL-029), each document at hand a changed node, with its items, as an item changes whenever its document does (REQ-RUL-025), and every other file unchanged, a `base` selector judging a node by its version at the base and, without a base, never matching, as for a node that the base does not have (REQ-RUL-027); and for each rule that this change sets off, it SHALL give its full name, its effective severity, the files that set it off, its requirement as written, and the nodes that it will ask to change: for `traced`, each traced document that its selector matches, and for `linked`, each node named under its link by a node at hand that its `select` matches, each with the rule's hint filled in for that node (REQ-RUL-018); for `changed`, `exists` and `any`, which name no node, `any` since it asks only one of several things, the hint as for a violation on the change as a whole, which a `traced` with a `min` above the number of documents it matches gives too. A rule that then names no node and asks nothing of the change as a whole SHALL be left out, as SHALL a node, and what a rule asks of the change as a whole, that a waiver would drop at the date of the run; commit trailers SHALL NOT be read.

What a trailer would exempt is for the user to agree to, so it is listed, and the hint says when a trailer may apply.

#### Scenario: The reminder code asks for its capability

- GIVEN the example of this repository, whose profile has the diff rule `specs-updated` with `severity: warn`, `on: {code: true}` and `require: {traced: {role: living-spec}}`
- WHEN `bondstone context src/reminders.py --date 2027-01-01 --format json` runs
- THEN `rules` holds one entry, `profile/specs-updated`, with `severity` `"warn"`, `files` `["src/reminders.py"]`, `require` `{"traced": {"role": "living-spec"}}` and `nodes` `[{"id": "CAP-reminders", "changed": null, "hint": "Code tagged for CAP-reminders changed. ..."}]`

#### Scenario: A whole file traces every tag

- GIVEN a profile rule `traced` with `kind: diff`, `on: {code: true}` and `require: {traced: {type: capability}}`, and `src/a.py` with one tag for `REQ-A-001` of `CAP-a` and one for `REQ-B-001` of `CAP-b`
- WHEN `bondstone context src/a.py --format json` runs
- THEN the rule names `CAP-a` and `CAP-b`

#### Scenario: Rules that the files do not set off

- GIVEN three profile rules with `kind: diff` and `require: {changed: {type: adr}}`: one with `on: {paths: ["db/**"]}`, another with `on: {code: true, changes: [added]}`, and a third with `on: {code: true}` and `severity: ignore`
- WHEN `bondstone context src/a.py --format json` runs on a file `src/a.py` that exists
- THEN `rules` is empty; with `src/new.py`, which does not exist, it holds the second rule, with its hint for the change as a whole and `nodes` empty

#### Scenario: A rule set off by a document

- GIVEN a profile with `extends: [starter-cli@^1.0]`, the library of this repository installed, pins that `bondstone update` wrote, and a fixed bug `BUG-001` that delivers `REQ-HAB-002` of `CAP-habits`
- WHEN `bondstone context docs/bugs/BUG-001-x.md --format json` runs
- THEN the rule `bug-capability/scenario-added` names `REQ-HAB-002`, which the bug delivers, and `starter-cli/change-recorded` is not listed, since no code is at hand

#### Scenario: A waiver

- GIVEN the repository of *A whole file traces every tag*, and a waiver of `profile/traced` on `CAP-b` until 2027-06-30
- WHEN `bondstone context src/a.py --date 2027-06-30 --format json` runs, and again with `--date 2027-07-01`
- THEN the first names only `CAP-a`, and the second `CAP-a` and `CAP-b`

### REQ-AGT-007: Give the context of a change since a base

status: active

With `--base[=<rev>]`, `bondstone context` SHALL find the base as `bondstone check --base` does (REQ-HIS-002, REQ-HIS-003) and read it as the check does, with the configuration of the working tree (REQ-HIS-004, REQ-HIS-005); without files, it SHALL take as the files at hand those that the change added, modified or deleted since the base, committed or not, a file moved unchanged counting as no change; a file at hand that the base does not have SHALL count as added, one that the working tree no longer has as deleted, and every other as modified; and it SHALL say of each listed node, and of each node that a diff rule names, whether it changed since the base, `null` standing for no base.

A document deleted in the change is listed by the id it had at the base, with the file it had there. A file whose line endings or byte-order mark are all that changed since the base did not change.

#### Scenario: The files of the change

- GIVEN a base commit with the example of this repository, and a change that adds a line inside the function below the tag of `REQ-REM-002` in `src/reminders.py` and adds `src/snooze.py`
- WHEN `bondstone context --base=main --date 2027-01-01 --format json` runs
- THEN `base` names the commit of `main`, `files` holds `src/reminders.py` as `"modified"` and `src/snooze.py` as `"added"`, and `profile/specs-updated` names `CAP-reminders` with `changed` `false`; with `CAP-reminders` edited as well, `changed` is `true`

#### Scenario: Only line endings changed

- GIVEN a base commit with the example of this repository, and a change that writes `docs/capabilities/CAP-habits.md` with CRLF line endings and a byte-order mark and changes nothing else
- WHEN `bondstone context --base=main --date 2027-01-01 --format json` runs, and then `bondstone context docs/capabilities/CAP-habits.md --base=main --date 2027-01-01 --format json`
- THEN the first has `files` empty, and in text says that the change touches no file; the second lists `CAP-habits` with `changed` `false`

#### Scenario: A document deleted

- GIVEN a base commit with the accepted decision `ADR-001` in `docs/adr/ADR-001-x.md`, and a change that deletes that file
- WHEN `bondstone context --base=main --format json` runs, and then `bondstone context docs/adr/ADR-001-x.md --base=main`
- THEN `files` holds `docs/adr/ADR-001-x.md` as `"deleted"`, with `document` `"ADR-001"`, and `nodes` lists `ADR-001` with that file and `changed` `true`; the text lists `ADR-001` among the files, immutable while accepted, as it was at the base

#### Scenario: No base to compare with

- GIVEN a repository on its target branch `main` without a remote
- WHEN `bondstone context --base` runs
- THEN it says why there is no base, as `bondstone check --base` does, and the exit status is 3

### REQ-AGT-008: Report the context as text

status: active

`bondstone context` SHALL write in text, in this order: with a base, the line `Compared with <base> at <full id of the base commit>.`, as `bondstone check --base` names it; one line per file at hand, `<file>: <added|modified|deleted>`, followed by `, code`, `, document <id>`, `, view <name>` and `, tags <id> at line <n>` for each id of each tag, as they apply; one line per listed node, `<id> <title> (<type>, <status>) in <file>[:<line>]: <reasons>`, the reasons joined by `; ` and written `among the files`, `tagged in <file>:<line>`, `holds <ids>` and `<source> <link> <target>`, followed by indented lines `immutable while <status>: only <fields> may change; replace it with bondstone supersede <id> <title>`, or `; it may no longer be edited` for a type that is not supersedable, `next <item type>: <id> as "<heading>" in the section <section>` and, with a base, `changed since the base`, as they apply; one line per diff rule, `<rule> (<severity>): set off by <files>`, followed by an indented line per node it names, `<id> must change[, changed already]. Hint: <hint>`, or one line `Hint: <hint>`; and a summary line, `<n> nodes for <m> files; <k> diff rules ask about <j> nodes.`, a count of 1 taking the singular. The problems of the configuration SHALL come before the summary line, as `bondstone profile check` writes them. With a base and no file given, when the change touches none, the line `The change touches no file since the base.` SHALL follow the first line instead of everything else but those problems.

#### Scenario: The reminder code as text

- GIVEN the example of this repository
- WHEN `bondstone context src/reminders.py --date 2027-01-01` runs
- THEN the first line is `src/reminders.py: modified, code, tags REQ-REM-001 at line 13, REQ-REM-002 at line 25`; it holds the line `CAP-reminders Habit reminders (capability/capability, active) in docs/capabilities/CAP-reminders.md: holds REQ-REM-001, REQ-REM-002` with the indented line `next capability/requirement: REQ-REM-003 as "### REQ-REM-003: {title}" in the section Requirements`; the line of `SOL-1` ends in `SOL-1 realised-by CAP-reminders`; and the last line is `7 nodes for 1 file; 1 diff rule asks about 1 node.`

### REQ-AGT-009: Give programs the context

status: active

With `--format json`, `bondstone context` SHALL write the shape of REQ-OUT-002 with `command` `"context"`, `diagnostics` the problems of the configuration, and: `base` (`null`, or the full id of the base commit under `commit`); `files`, in the order of the text, each with `file`, `change` (`"added"`, `"modified"` or `"deleted"`), `code` (a boolean), `document` (an id or `null`), `view` (a qualified name or `null`) and `tags` (a list of `{line, ids}`); `nodes`, in the order of the text, each with `id`, `type` (its full name), `title`, `status` (or `null`), `file`, `line` (of an item's heading, else `null`), `document` (the id of an item's document, else `null`), `reasons` (a list of `{reason, file, line, items, source, link, target}`, each key that does not apply `null`), `immutable` (`null`, or `status`, `fields` and `supersede`, a boolean), `changed` (a boolean with a base, else `null`) and `next` (a list of `{type, id, pattern, section, heading}`); and `rules`, in the order of the text, each with `rule`, `severity`, `files`, `require` as written, `hint` (what it asks of the change as a whole, or `null`) and `nodes` (a list of `{id, changed, hint}`).

#### Scenario: The reminder code as data

- GIVEN the example of this repository
- WHEN `bondstone context src/reminders.py --date 2027-01-01 --format json` runs
- THEN `command` is `"context"`, `outcome` `"ok"`, `diagnostics` empty, `base` `null`; `nodes` holds 7 entries, the first `{"id": "REQ-REM-001", "type": "capability/requirement", "title": "Remind at the usual time", "status": "active", "file": "docs/capabilities/CAP-reminders.md", "line": 18, "document": "CAP-reminders", "reasons": [{"reason": "tagged", "file": "src/reminders.py", "line": 13, "items": null, "source": null, "link": null, "target": null}], "immutable": null, "changed": null, "next": []}`; and the exit status is 0

### REQ-AGT-010: Only read, and stop where the check stops

status: active

`bondstone context` SHALL first check the configuration as `bondstone profile check` does and, while it has an error, report only those problems, list nothing and end with exit status 2; it SHALL end with exit status 3 where `bondstone check` with the same options cannot run (REQ-OUT-004), and otherwise with 0, whatever the documents hold and whatever the diff rules will ask, since it judges no violation.

#### Scenario: A wrong configuration

- GIVEN a repository whose pack `adr` has an unknown key
- WHEN `bondstone context src/a.py` runs
- THEN it reports the `config.invalid` error, lists no file and no node, and the exit status is 2

#### Scenario: Broken documents fail nothing

- GIVEN a repository whose decision `ADR-001` has a broken link and no section Consequences, and which is tagged in `src/a.py`
- WHEN `bondstone context src/a.py` runs
- THEN it lists `ADR-001`, reports no diagnostic, and the exit status is 0

### REQ-AGT-011: Ship one general skill

status: active

Bondstone SHALL ship one skill for agents, `skill/bondstone/SKILL.md`, in the Agent Skills format: a frontmatter with `name: bondstone` and a `description` that says when to use it, then a body that says, as steps: before editing code or documents, run `bondstone context` for those files, and `bondstone graph <id>` to see what lies around a node; create a document with `bondstone new`, never by hand, and add an item by hand as a heading with the id that `bondstone context` gives; change a status with `bondstone status`, and replace a document that may no longer be edited with `bondstone supersede`; write links as ids, never as paths; tag the code that implements a node, and update that node's document when the code changes; after editing documents by hand, run `bondstone gen`, and never edit a generated file; before finishing, run `bondstone check --base` and fix every error, running the fix when one is offered and `bondstone explain` for a rule or a type that is unclear; never weaken the configuration by a severity or a waiver to make a check pass, but ask the user; never create or extend the list of known violations, though removing fixed ones with `bondstone baseline --prune` is allowed; never move a pin; and never add an exemption to a commit unless the user asked for one.

In a repository without `.bondstone/profile.yaml`, the skill SHALL say to set bondstone up only when the user asks for it, and then: to list the presets and adapters that are installed with `bondstone packs`, to choose one with the user, with the folders whose every Markdown file is a document and the globs of the code, to try `bondstone init` with `--dry-run` and run it with the options chosen, and to commit what it wrote; when the check then reports errors or warnings in documents that existed before, to ask the user whether to fix them, or to record them as known violations with `bondstone baseline`; and, once the change that set bondstone up is merged, to record the adoption commit with `bondstone baseline --adopted` only when the user agrees. Its `description` SHALL say that it is used in a repository that has `.bondstone/profile.yaml`, and when the user asks to set bondstone up in one that has none.

#### Scenario: The steps

- GIVEN the skill of this repository
- WHEN a test reads it
- THEN its frontmatter holds `name: bondstone` and a `description` that is not empty, and its body names `bondstone context`, `bondstone new`, `bondstone status`, `bondstone supersede`, `bondstone gen`, `bondstone check --base` and `bondstone explain`, in this order of first mention

#### Scenario: Only commands that exist

- GIVEN the skill of this repository
- WHEN a test reads every `bondstone <command>` in it
- THEN each is a command in the engine's own list of commands, `init` among them

#### Scenario: Setting a repository up

- GIVEN the skill of this repository
- WHEN a test reads it
- THEN its `description` names `.bondstone/profile.yaml` and setting bondstone up, and its body names `bondstone packs`, `bondstone init --dry-run`, `bondstone init`, `bondstone baseline` and `bondstone baseline --adopted`, in this order of first mention, in a part that it says applies only when the repository has no profile and the user asks for it

### REQ-AGT-012: Name no method and no rule of a repository in the skill

status: active

The skill SHALL name, in its code spans and code blocks, no component, type, link or rule of the library and no built-in check, and no id of a node, so that it fits every profile; what a type, a link or a rule asks is shown by `bondstone explain`, `bondstone new`, `bondstone context` and `bondstone check` from the configuration in use.

#### Scenario: No name of the library

- GIVEN the skill of this repository and the components of `library/`
- WHEN a test collects the words of every code span and code block of the skill, split at characters other than letters, digits, `-`, `.` and `/`
- THEN none is the name of a pack, bridge, adapter or preset of the library, of a type, link or rule they declare, short or full, or of a built-in check, and none matches an id pattern of a type of the library

### REQ-AGT-013: Let the sessions of this repository use the skill

status: active

This repository SHALL hold the skill where its agent reads skills, `.claude/skills/bondstone/SKILL.md`, with the same text as `skill/bondstone/SKILL.md`, line endings and a byte-order mark not counting.

#### Scenario: This repository

- GIVEN this repository at HEAD
- WHEN a test compares `.claude/skills/bondstone/SKILL.md` with `skill/bondstone/SKILL.md`, both read with every line ending as LF and without a byte-order mark
- THEN their texts are the same

### REQ-AGT-014: Add a feature to the example as an agent

status: active

On the example of this repository, an agent that reads only machine output, runs every fix that a check offers, never invents an id and writes by hand no place, status or view, but only the heading of a new requirement with the id that `bondstone context` gives and its first status, the text of documents and code, and links, SHALL be able to add the feature "snooze a reminder" in a change that passes `bondstone check` against its base.

#### Scenario: An agent adds a feature

- GIVEN the example of this repository committed on `main` in a repository of its own, with the library installed from its sources in `library/`, and a branch `work`
- WHEN an agent runs `bondstone context src/reminders.py --date 2027-01-01 --format json`; runs `bondstone new adr "Snooze reminders with a delayed notification" --owner sam --date 2027-01-01 --format json` and fills in the placeholders of the file that `document.file` names; adds to the file of `CAP-reminders` the heading that `next` gives, with the title `Snooze a reminder`, the line `status: planned`, a SHALL sentence and a scenario, and adds `ADR-004` under `constrained-by`; adds to `src/reminders.py` a function tagged `# bondstone: REQ-REM-003`; runs `bondstone status REQ-REM-003 active`; then runs `bondstone check --base=main --date 2027-01-01 --format json`, runs each fix it offers, and runs the check again
- THEN the context lists `REQ-REM-001`, `REQ-REM-002`, `CAP-reminders` and `ADR-003` marked immutable, gives `REQ-REM-003` as the next requirement of `CAP-reminders`, and says under `profile/specs-updated` that `CAP-reminders` must change; `new` creates `ADR-004`; the first check offers `bondstone gen` for each stale view and reports no other error; and the last check reports nothing, with exit status 0
