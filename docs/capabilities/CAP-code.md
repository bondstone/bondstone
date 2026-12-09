---
id: CAP-code
type: capability
title: Code traceability
status: active
owner: Adam Dworzyński
code: TAG
depends-on: [CAP-configuration, CAP-documents, CAP-output]
constrained-by: [ADR-005, ADR-020, ADR-030, ADR-032, ADR-035]
---

## Purpose

Code says which nodes it implements through code tags: comments such as `// bondstone: REQ-HAB-001`, in any language. Bondstone reads the tags in the files that the profile calls code, and the block of code that each tag covers, its region. It reports a tag that names no node, a node that code may not be tagged for or that is retired, and a tag that covers no code. It also reports each node whose status needs code and that no tag names. Whether a node needs code follows from its status, so a requirement can be written before its code. Bondstone reads lines and indentation, not languages, so one reading serves every language. The same files give the same tags, regions and report on every machine, whatever their line endings, in any encoding that writes ASCII as ASCII.

## Requirements

### REQ-TAG-001: Find the code

status: active

Bondstone SHALL read as code exactly the files that a glob of the profile's `code.include` matches and no glob of `code.exclude` matches, taken from git as it takes documents, so that a file that the repository's own `.gitignore` files ignore and git does not track, or a file deleted from the working tree, does not exist; it SHALL read no file that belongs to another repository, below a folder that holds a `.bondstone/profile.yaml` of its own or in a git submodule, and no symbolic link, which it does not follow and in which it finds no tag.

Without `code.include`, no file is code. What is code is always written in the profile, and a profile that forgets it finds every node that needs code uncovered instead of passing. Globs match as they do for documents. Any file can be code, Markdown included; the profile excludes files that hold tag text that is no tag, such as fixtures. A code file that cannot be read, such as one without permission to read it, is skipped, and nothing is reported about it.

The scenarios of this capability use the pack `capability` as the library has it, a capability `CAP-habits` with `code: HAB`, and `code: {include: ["src/**"]}` in the profile, unless they say otherwise. An id such as `REQ-HAB-099` names no node.

#### Scenario: Include and exclude

- GIVEN `code: {include: ["src/**"], exclude: ["src/vendor/**"]}`, and the files `src/a.go`, `src/vendor/b.go` and `lib/c.go`, each with the line `// bondstone: REQ-HAB-099` followed by a line of code
- WHEN `bondstone check` runs
- THEN it reports `code.unknown-node` at `src/a.go` only

#### Scenario: No code named

- GIVEN a profile without `code`, and `src/a.go` with the line `// bondstone: REQ-HAB-099` followed by a line of code
- WHEN `bondstone check` runs
- THEN it reports nothing about `src/a.go`, and the exit status is 0

#### Scenario: Ignored and not tracked

- GIVEN `src/gen.go` with the line `// bondstone: REQ-HAB-099` followed by a line of code, which `.gitignore` lists and git does not track
- WHEN `bondstone check` runs, and again after `git add -f src/gen.go`
- THEN the first run reports nothing about it, and the second reports `code.unknown-node` at it

#### Scenario: Other excludes do not count

- GIVEN `src/gen.go` with the line `// bondstone: REQ-HAB-099` followed by a line of code, not tracked, and listed in both `.git/info/exclude` and the file that `core.excludesFile` names
- WHEN `bondstone check` runs
- THEN it reports `code.unknown-node` at `src/gen.go`

#### Scenario: Another repository

- GIVEN `code: {include: ["**"]}`, a folder `src/example/` that holds a `.bondstone/profile.yaml` of its own and `src/example/x.go`, and a git submodule at `src/vendor/` with `src/vendor/y.go`, both files with the line `// bondstone: REQ-HAB-099` followed by a line of code
- WHEN `bondstone check` runs
- THEN it reports nothing about `src/example/` or `src/vendor/`

#### Scenario: A symbolic link

- GIVEN `src/a.go` with the line `// bondstone: REQ-HAB-099` followed by a line of code, and `src/b.go`, a symbolic link to it
- WHEN `bondstone check` runs
- THEN it reports `code.unknown-node` at `src/a.go` only

#### Scenario: Deleted and not staged

- GIVEN a tracked file `src/old.go` with the line `// bondstone: REQ-HAB-099` followed by a line of code, deleted from the working tree without `git add`
- WHEN `bondstone check` runs
- THEN it reports nothing about it, and the exit status is 0

### REQ-TAG-002: Read code tags

status: active

Bondstone SHALL read as a code tag each line of a code file that holds, in this order and with nothing else but spaces and tabs between and after them, optional indentation, one or more comment marks, `bondstone:` in lowercase, and one or more ids, where the comment marks are `#`, `//`, `--`, `;`, `%`, `*`, `/*`, `*/`, `<!--` and `-->`, and also the `marks` of each entry of the profile's `code.comments` whose `files` glob matches the file, and where the ids are the runs of characters other than spaces, tabs and commas after `bondstone:`, except the runs at the end of the line that are made of comment marks alone, which close the comment.

A line that holds `bondstone:` after other code, such as in a string or after a statement, is no tag, and neither is a line without a comment mark before `bondstone:` or without an id. A line inside a string that spans several lines cannot be told apart from a comment and is a tag, so a test keeps such text in a file that is not code. Ids are compared with the ids of nodes exactly, case included.

#### Scenario: Comment marks

- GIVEN `src/all.txt` with the ten lines `# bondstone: X-1`, `// bondstone: X-2`, `-- bondstone: X-3`, `; bondstone: X-4`, `% bondstone: X-5`, ` * bondstone: X-6`, `/* bondstone: X-7 */`, `<!-- bondstone: X-8 -->`, `#bondstone: X-9` and a tab, `//`, a tab, `bondstone:`, a tab and `X-10`, followed by the line `code()`
- WHEN `bondstone check --format json` runs
- THEN it reports ten `code.unknown-node` errors, with the details `X-1` to `X-10`, and nothing else

#### Scenario: Several ids

- GIVEN `src/a.go` whose line 3 is `// bondstone: REQ-HAB-097, REQ-HAB-098 REQ-HAB-099`, followed by a line of code
- WHEN `bondstone check` runs
- THEN it reports `code.unknown-node` at `src/a.go:3:15`, `src/a.go:3:28` and `src/a.go:3:40`

#### Scenario: Lines that are no tags

- GIVEN `src/a.py` with the lines `print("# bondstone: REQ-HAB-099")`, `x = 1  # bondstone: REQ-HAB-099`, `# Bondstone: REQ-HAB-099`, `bondstone: REQ-HAB-099`, `# bondstone:` and `# bondstone REQ-HAB-099`, each followed by a line of code
- WHEN `bondstone check` runs
- THEN it reports nothing about `src/a.py`, and the exit status is 0

#### Scenario: A string over several lines

- GIVEN `src/a.py` with a string that starts with `"""` on line 1, holds the line `# bondstone: REQ-HAB-099` on line 2, and ends with `"""` on line 3
- WHEN `bondstone check` runs
- THEN it reports `code.unknown-node` at `src/a.py:2:14`

#### Scenario: Closing marks

- GIVEN an active requirement `REQ-HAB-001`, and `src/a.c` with the tags `/* bondstone: REQ-HAB-001 */`, `<!-- bondstone: REQ-HAB-001 -->` and `/* bondstone: REQ-HAB-001*/`, each followed by a line of code
- WHEN `bondstone check --format json` runs
- THEN it reports one `code.unknown-node`, with the detail `REQ-HAB-001*/`, and no `code.uncovered`

#### Scenario: Marks of the profile

- GIVEN `code: {include: ["src/**"], comments: [{files: "**/*.bas", marks: ["'"]}]}`, and `src/a.bas` and `src/b.go`, both with the line `' bondstone: REQ-HAB-099` followed by a line of code
- WHEN `bondstone check` runs
- THEN it reports `code.unknown-node` at `src/a.bas` only

### REQ-TAG-003: Read code in any encoding that writes ASCII as ASCII, with any line ending

status: active

Bondstone SHALL read a code file as bytes, in any encoding that writes ASCII as ASCII, such as UTF-8 or Latin-1, ignore a UTF-8 byte-order mark at its start, and end its lines at LF, a CR directly before an LF belonging to the line ending, so that a file with CRLF line endings or a byte-order mark gives the same tags, regions, diagnostics and places as its copy with LF line endings and none; it SHALL report nothing about the encoding of a code file, and SHALL find no tag in a file whose encoding does not write ASCII as ASCII, such as UTF-16.

A byte-order mark is neither indentation nor part of a column, and CR is never part of an id. A CR that no LF follows ends no line, as in git, so that the lines of a region are the lines that git compares. Columns count bytes from 1, since the encoding of code is not known; before an id, a tag holds only ASCII.

#### Scenario: CRLF and a byte-order mark read alike

- GIVEN two repositories with the same configuration, documents and code, the code holding a tag that covers the whole file, a tag inside a block, a tag that covers no code, a tag that names no node and a tag for an active requirement; one with LF line endings and no byte-order mark, the other with CRLF line endings and a byte-order mark in every code file
- WHEN `bondstone check --format json` runs in each
- THEN both outputs are identical

#### Scenario: Mixed line endings

- GIVEN a code file whose lines end alternately in LF and CRLF, with the same tags as in *CRLF and a byte-order mark read alike*, and its copy with LF only
- WHEN `bondstone check --format json` runs on each
- THEN both outputs are identical

#### Scenario: A byte-order mark before the first tag

- GIVEN `src/a.go` with a byte-order mark and CRLF line endings, whose line 1 is `// bondstone: REQ-HAB-099`, line 2 is blank and line 3 is `package habits`
- WHEN `bondstone check` runs
- THEN it reports `code.unknown-node` at `src/a.go:1:15`, and no `code.empty-region`, since the tag covers the whole file

#### Scenario: No CR in ids

- GIVEN an active requirement `REQ-HAB-001`, and `src/a.go` with CRLF line endings whose line 1 is `// bondstone: REQ-HAB-001`, followed by a line of code
- WHEN `bondstone check` runs
- THEN it reports no `code.unknown-node` and no `code.uncovered`

#### Scenario: Latin-1

- GIVEN `src/a.py` in Latin-1, whose line 1 is `# café`, with the byte 0xE9, and whose line 3 is `# bondstone: REQ-HAB-099`, followed by a line of code
- WHEN `bondstone check` runs
- THEN it reports `code.unknown-node` at `src/a.py:3:14`, and nothing else about `src/a.py`

#### Scenario: UTF-16

- GIVEN `src/a.py` in UTF-16LE with its byte-order mark, whose line 1 is `# bondstone: REQ-HAB-099`, followed by a line of code
- WHEN `bondstone check` runs
- THEN it reports nothing about `src/a.py`, and the exit status is 0

### REQ-TAG-004: Find the region of each tag

status: active

Bondstone SHALL give each tag a region, the lines of its file that it covers: tags on lines directly under each other form a group, and every tag of a group has the region of the group's last tag, which starts at the line below it and ends before the first line that is a tag indented no deeper than it, or that follows a blank line and is indented no deeper than the region's first line, or at the end of the file, without the blank lines at its end; but when a blank line directly follows the group, the region is the whole file, without the blank lines at its end, when nothing but blank lines and lines that start with a comment mark after their indentation stand above the group and a line that is not blank stands below it, and no line otherwise.

A line's indentation is the number of spaces and tabs before its first other character, a tab counting as one, and a blank line holds nothing but spaces and tabs. A tag deeper inside a region has a region of its own and does not end the outer one, and the tags below a tag that covers the whole file have regions of their own inside it. A neighbour that should not belong to a region needs a blank line or a tag of its own; inside a block, a line at the margin after a blank line, such as a preprocessor directive or a label, ends the region. A tag followed by nothing but blank lines covers no code, wherever it stands. A tag covers code when its region holds a line. Where a region ends decides which nodes a change to a line touches.

#### Scenario: A block

- GIVEN a file with these lines:

  ```python
  # bondstone: REQ-REM-001
  def remind(habit):
      schedule(habit)

      log(habit)

  # bondstone: REQ-REM-002
  def skip(habit):
      ...
  ```

- WHEN bondstone reads its tags
- THEN the region of `REQ-REM-001` is lines 2 to 5, and that of `REQ-REM-002` lines 8 to 9

#### Scenario: Tags directly under each other

- GIVEN a file whose lines are `# bondstone: REQ-HAB-001`, `# bondstone: REQ-HAB-002`, `def create_habit(name):` and `    return {"name": name}`
- WHEN bondstone reads its tags
- THEN the region of both tags is lines 3 to 4

#### Scenario: A tag inside a block

- GIVEN a file with these lines:

  ```go
  // bondstone: REQ-HAB-001
  func Create(name string) Habit {
      h := Habit{Name: name}
      // bondstone: REQ-HAB-002
      h.Log()

      return h
  }
  ```

- WHEN bondstone reads its tags
- THEN the region of `REQ-HAB-002` is line 5, and that of `REQ-HAB-001` lines 2 to 8

#### Scenario: A neighbour

- GIVEN a file whose lines are `// bondstone: REQ-HAB-001`, `func Create() {}`, `func Rename() {}`, a blank line and `func Delete() {}`
- WHEN bondstone reads its tags
- THEN the region of `REQ-HAB-001` is lines 2 to 3

#### Scenario: A line at the margin inside a block

- GIVEN a file with these lines:

  ```c
  // bondstone: REQ-HAB-001
  void create(void) {
      open();

  #ifdef LOG
      log();
  #endif
  }
  ```

- WHEN bondstone reads its tags
- THEN the region of `REQ-HAB-001` is lines 2 to 3

#### Scenario: The whole file

- GIVEN a file with these lines:

  ```python
  #!/usr/bin/env python3
  # Habits.
  # bondstone: REQ-HAB-001

  import json

  # bondstone: REQ-HAB-002
  def log(habit):
      habit["done"] = True
  ```

- WHEN bondstone reads its tags
- THEN the region of `REQ-HAB-001` is lines 1 to 9, and that of `REQ-HAB-002` lines 8 to 9

#### Scenario: No code

- GIVEN a file whose lines are `"""Habits."""`, `# bondstone: REQ-HAB-001`, a blank line, `def create(): pass` and `# bondstone: REQ-HAB-002`
- WHEN bondstone reads its tags
- THEN neither tag covers code

#### Scenario: Only blank lines below

- GIVEN a file whose lines are `// Habits.`, `// bondstone: REQ-HAB-001` and two blank lines
- WHEN bondstone reads its tags
- THEN the tag covers no code

#### Scenario: A tab counts as one

- GIVEN a file whose line 1 is a tab and `// bondstone: REQ-HAB-001`, line 2 a tab and `b()`, line 3 blank, and line 4 two spaces and `c()`
- WHEN bondstone reads its tags
- THEN the region of `REQ-HAB-001` is lines 2 to 4

#### Scenario: Line endings do not move a region

- GIVEN the file of *The whole file*, a copy with CRLF line endings and a byte-order mark, and a copy whose line 5 holds a CR alone between `import json` and `import os`
- WHEN bondstone reads the tags of each
- THEN in each the region of `REQ-HAB-001` is lines 1 to 9, and that of `REQ-HAB-002` lines 8 to 9

### REQ-TAG-005: Check the nodes that tags name

status: active

For each id of a tag, bondstone SHALL report a `code.unknown-node` error when it names no node, a `code.not-traceable` error when it names a node whose type has no trait `code-traceable`, and a `code.retired` warning when it names a node whose status its type's `code-traceable` lists under `retired`, each at the line of the tag and the column of the id, on the code file, with `null` under `node` and the id under `detail`; it SHALL NOT report `code.unknown-node` for an id for which it reports no `link.broken` because its document is not loaded.

A tag is checked whether or not it covers code. A node in a status that neither needs code nor is retired, such as a planned requirement, may be tagged. A violation of these checks lies on the code file, so that a waiver on that file drops it.

#### Scenario: Tags that hold

- GIVEN an active requirement `REQ-HAB-001` and a planned requirement `REQ-HAB-002`, both tagged in `src/habits.go`
- WHEN `bondstone check` runs
- THEN it reports nothing, and the exit status is 0

#### Scenario: No node

- GIVEN an active requirement `REQ-HAB-001`, and `src/a.go` whose line 1 is `// bondstone: REQ-HAB-099, REQ-hab-001`, followed by a line of code
- WHEN `bondstone check --format json` runs
- THEN it reports two `code.unknown-node` errors at line 1, at columns 15 and 28, each with `file` `"src/a.go"`, `node` `null` and the id as `detail`, `REQ-HAB-001` is reported as `code.uncovered`, and the exit status is 1

#### Scenario: Not traceable

- GIVEN the packs `adr` and `capability` and the bridge `adr-capability`, a decision `ADR-001`, and `src/a.go` with the line `// bondstone: ADR-001` followed by a line of code
- WHEN `bondstone check` runs
- THEN it reports `code.not-traceable` at `src/a.go:1:15`, saying that the type `adr` is not code-traceable, and the exit status is 1

#### Scenario: Retired

- GIVEN a removed requirement `REQ-HAB-003`, tagged in `src/habits.go`
- WHEN `bondstone check` runs
- THEN it reports a `code.retired` warning at the tag, and the exit status is 0

#### Scenario: A document that is not loaded

- GIVEN `docs/capabilities/CAP-old.md` with `id: CAP-old`, `type: capabilty` and the requirement `### REQ-OLD-001: Archive`, and `src/a.go` with the line `// bondstone: CAP-old, REQ-OLD-001, REQ-OLD-002` followed by a line of code
- WHEN `bondstone check` runs
- THEN it reports `document.unknown-type` at `CAP-old`, and `code.unknown-node` for `REQ-OLD-002` only

### REQ-TAG-006: Report tags that cover no code

status: active

Bondstone SHALL report a `code.empty-region` warning at each tag that covers no code, at the line of the tag and the column of `bondstone:`, on the code file, with `null` under `node` and the tag's ids, joined by `, `, under `detail`; such a tag SHALL count for no node.

A tag covers no code when a blank line follows it and it does not cover the whole file, or when nothing but blank lines follow it, as when it stands on the last line of its file. The ids of such a tag are still checked.

#### Scenario: A blank line below

- GIVEN an active requirement `REQ-HAB-001`, and `src/habits.py` whose lines are `import json`, `# bondstone: REQ-HAB-001`, a blank line and `def create(): pass`
- WHEN `bondstone check --format json` runs
- THEN it reports a `code.empty-region` warning at line 2, column 3, with the detail `REQ-HAB-001`, and `code.uncovered` for `REQ-HAB-001`; the exit status is 0

#### Scenario: At the end of the file

- GIVEN `src/habits.go` whose last line is `// bondstone: REQ-HAB-001, REQ-HAB-002`, once ending in LF and once without a line ending
- WHEN `bondstone check` runs on each
- THEN each reports `code.empty-region` at that line, with the detail `REQ-HAB-001, REQ-HAB-002`

#### Scenario: The whole file

- GIVEN an active requirement `REQ-HAB-001`, and `src/habits.go` whose lines are `// Copyright 2026 Sam`, a blank line, `// bondstone: REQ-HAB-001`, a blank line and `package habits`, and a copy of the repository where that file has CRLF line endings and a byte-order mark
- WHEN `bondstone check` runs in each
- THEN neither reports anything

#### Scenario: Not at the top

- GIVEN an active requirement `REQ-HAB-001`, and `src/habits.py` whose lines are `"""Habits."""`, `# bondstone: REQ-HAB-001`, a blank line and `def create(): pass`
- WHEN `bondstone check` runs
- THEN it reports `code.empty-region` at line 2 and `code.uncovered` for `REQ-HAB-001`

#### Scenario: Only blank lines below

- GIVEN an active requirement `REQ-HAB-001`, and `src/habits.go` whose lines are `// Habits.`, `// bondstone: REQ-HAB-001` and a blank line
- WHEN `bondstone check` runs
- THEN it reports `code.empty-region` at line 2 and `code.uncovered` for `REQ-HAB-001`

### REQ-TAG-007: Report nodes that need code and have no tag

status: active

A node of a type with the trait `code-traceable` SHALL need code when its status is one that the trait lists under `needs-code`, or, when the trait lists none, when its status is not one that it lists under `retired`, a node without a status included; bondstone SHALL report each node that needs code and that no tag that covers code names as `code.uncovered`, at its document without a line, or at its heading when it is an item, with its id under `node` and `null` under `detail`, at the severity that the trait's `severity` gives, `warn` when it gives none, unless a preset or the profile sets a severity for `code.uncovered`, which then holds for every type.

An item without a status line has its type's default status. A tag names one node: a tag of an item does not cover its document, nor a tag of a document its items. The hint says to tag the code that implements the node, and that a file is read for tags only when the profile's `code.include` names it.

#### Scenario: Status decides

- GIVEN `CAP-habits` with `REQ-HAB-001` active, `REQ-HAB-002` planned, `REQ-HAB-003` removed and `REQ-HAB-004` without a status line, none of them tagged
- WHEN `bondstone check` runs
- THEN it reports `code.uncovered` warnings at the headings of `REQ-HAB-001` and `REQ-HAB-004` only, and the exit status is 0

#### Scenario: Tagged

- GIVEN the same capability, with `REQ-HAB-001` and `REQ-HAB-004` tagged in `src/habits.go`
- WHEN `bondstone check` runs
- THEN it reports nothing

#### Scenario: No code named

- GIVEN a profile without `code`, an active requirement `REQ-HAB-001`, and `src/habits.go` with a tag for it
- WHEN `bondstone check --format json` runs
- THEN it reports `code.uncovered` for `REQ-HAB-001`, with `node` `"REQ-HAB-001"`, `detail` `null`, and a hint that names `code.include`

#### Scenario: The severity of the type

- GIVEN a pack whose requirement type has `code-traceable: {needs-code: [active], severity: error}`, and an active requirement that is not tagged; and a copy of the repository where the type has `severity: ignore`
- WHEN `bondstone check` runs in each
- THEN the first reports a `code.uncovered` error and the exit status is 1; the second reports nothing

#### Scenario: The severity of the profile

- GIVEN two code-traceable types, one with `severity: error` and one without a severity, a node of each that needs code and is not tagged, and a profile with `severities: {code.uncovered: info}`
- WHEN `bondstone check` runs
- THEN it lists both as `code.uncovered` infos, and the exit status is 0

#### Scenario: Without needs-code

- GIVEN a type `module` without a lifecycle, with `code-traceable: {}` and the path `docs/modules/{id}.md`, and a module `MOD-001` that is not tagged
- WHEN `bondstone check` runs, and again after `# bondstone: MOD-001` is added above a line of code in `src/mod.py`
- THEN the first run reports `code.uncovered` at `docs/modules/MOD-001.md` without a line, and the second reports nothing

#### Scenario: A document is not its items

- GIVEN a pack whose capability type has `code-traceable: {needs-code: [active]}`, an active capability `CAP-habits` whose active requirement `REQ-HAB-001` is tagged, and no tag for `CAP-habits`
- WHEN `bondstone check` runs
- THEN it reports `code.uncovered` for `CAP-habits` only
