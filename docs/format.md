# Bondstone: format reference

This reference is for people who write their own packs, bridges, adapters and presets ([section 14 of the design](design.md#14-integration)). It also describes the profile, fixtures, and how documents, code tags and commit trailers are written. [docs/design.md](design.md) explains what each part means and why it exists. This file only says how each part is written. The library's [`adr` pack](../library/packs/adr/pack.yaml), [`adr-capability` bridge](../library/bridges/adr-capability/bridge.yaml) and [`starter` preset](../library/presets/starter/preset.yaml) are complete examples.

## 1. Syntax

All configuration is YAML 1.2: one document per file, with the extension `.yaml`, in UTF-8.

- **Values are read as the key expects them.** Where text is expected, a value without quotes is taken exactly as written, so `1.0`, `no`, `on` and `2026-12-31` are text there. A date is written `YYYY-MM-DD`, with or without quotes. A boolean is `true` or `false` only. Numbers are decimal integers.
- **Names** are the names of components, types, fields, statuses, links, roles, rules and views. A name uses lowercase ASCII letters, digits and `-`, and starts with a letter. A name that YAML 1.1 or 1.2 could read as a boolean, a null or a number, such as `yes`, `no`, `on`, `off`, `y`, `n`, `null` or `true`, is a configuration error (D2).
- These are configuration errors: an unknown key, a duplicate key, an anchor, an alias, a merge key (`<<`) and a tag (`!x`).
- Put quotes around any value that starts with `{`, `[`, `>`, `|`, `*`, `&`, `!`, `%`, `@` or a backtick, or that contains `: ` or ` #`, for example `id: "{version}"`. In a flow list such as `[a, b]`, also quote any value that contains a comma.

## 2. Where things are

```text
.bondstone/                      all configuration of a repository (D1)
  profile.yaml                   the profile; the only file a repository must have
  pins.yaml                      written only by bondstone update
  known.yaml                     written only by bondstone baseline
  packs/<name>/pack.yaml         components of the repository itself
  bridges/<name>/bridge.yaml
  adapters/<name>/adapter.yaml
  presets/<name>/preset.yaml
```

A **source** of components uses the same four folders: `.bondstone/` in the repository, the root of a git source (or the folder named by its `path`), and an installed library.

A **component** is a folder:

| Path | What it is |
| --- | --- |
| `<kind>.yaml` | The manifest: `pack.yaml`, `bridge.yaml`, `adapter.yaml` or `preset.yaml`. |
| `templates/<type>.md` | A pack needs one template for each of its document types, and holds no other file in `templates/`. |
| `fixtures/<fixture>/` | Fixtures ([section 13](#13-fixtures)). |
| anything else | Ignored, for example a README. |

- **Name.** The component's name is its folder's name. It is unique per kind within a source. `profile` and `bondstone` are reserved.
- **Fingerprint.** It covers the manifest and every file under `templates/`, and nothing else.
- **Manifest keys.** Every manifest has `version` (a semantic version, written exactly `MAJOR.MINOR.PATCH`, with no pre-release part and no build metadata), `engine` (the range of engine versions it is made for) and `description`.

**Qualified names.** A type, link, rule or view that a component declares can be named as `component/name`. A short name is enough where it is unambiguous. Severities, locks, waivers, known violations and fixtures always use the full name of a rule. The profile's own rules and views are `profile/<name>`. Built-in checks are named `area.check`, such as `link.broken` ([section 14](#14-built-in-checks)). Roles are shared names and are never qualified.

**References** to components are written `name@range`, in lists, for example `packs: [adr@^1.0]`. A range is one or more comparators separated by commas:

| Comparator | Meaning |
| --- | --- |
| `^1.2` | `>=1.2.0, <2.0.0`; `^0.3` means `>=0.3.0, <0.4.0` |
| `~1.2` | `>=1.2.0, <1.3.0` |
| `=1.2.3`, `>1.2`, `>=1.2`, `<2`, `<=2.1` | as written |
| `*` | any version |

## 3. Packs

| Key | Value |
| --- | --- |
| `version`, `engine`, `description` | [Section 2](#2-where-things-are). |
| `types` | Map from a type name to a type. |
| `links` | Map from a link name to a link. |
| `rules` | Map from a rule name to a rule ([section 7](#7-rules)). |
| `views` | Map from a view name to a view ([section 8](#8-views)). |

### 3.1 Types

| Key | Value |
| --- | --- |
| `description` | Required. What the documents are, and when to write one. `explain` shows it. |
| `id` | Required. The pattern of ids. |
| `path` | Required for document types. The pattern of the place where documents live. |
| `item-of`, `heading`, `section` | Item types only ([section 3.2](#32-items)). |
| `fields` | Map from a field name to a field. |
| `sections` | Level-2 headings that the document must have, as exact heading text. A section that holds nothing but blank lines counts as missing. |
| `traits` | Map from a trait name to its settings ([section 3.3](#33-traits)). |

**Id patterns** are literal text with placeholders in them:

| Placeholder | What it stands for |
| --- | --- |
| `{n}` or `{n:K}` | A number with at least K digits (1 by default). `new` takes the next number after the highest in use among ids that agree in every other part, and adds digits when it needs them. |
| `{slug}` | A slug of the title when the node was created: lowercase ASCII letters and digits in groups separated by `-`. It does not change later. |
| `{<field>}` | The value of a required field of the node, such as `"{version}"`. |
| `{document.<field>}` | Item types only: a field of the item's document, such as `REQ-{document.code}-{n:3}`. |

Ids are unique in the repository.

**Path patterns** are relative to the repository root, with `/` between folders, and end in `.md`. `{id}` is the node's id, and it must agree with the id in the frontmatter. `{slug}` stands for any slug and is never checked. A type's place is every folder that its pattern allows.

**Fields:**

| Key | Value |
| --- | --- |
| `type` | `text` (the default), `date`, `integer`, `boolean` or `version` (a semantic version, written exactly `MAJOR.MINOR.PATCH` as that of a component). |
| `required` | `true` or `false` (the default). |
| `values` | The values allowed. |
| `pattern` | A pattern that text must match ([section 7.3](#73-patterns)). |
| `many` | `true` when the field holds a list. |
| `default` | The value that `new` writes. For a date it can be `today`. |
| `description` | What the field means. |

Every document has `id`, `type` and `title`. A type with a lifecycle has `status`, and an owned type has `owner`. These names are reserved. Within one type, the names of fields, of links from the type, and of the inverses of links to the type must all differ.

### 3.2 Items

An item type has no `path`. Instead it has:

| Key | Value |
| --- | --- |
| `item-of` | The document type whose documents hold the items. |
| `section` | The level-2 section of the document that holds the items. |
| `heading` | The heading pattern. It starts with 2 to 6 `#` and a space, which give the level, and holds `{id}` and `{title}`, for example `"### {id}: {title}"`. |

An item type can have `fields` and the traits `lifecycle`, `finished`, `code-traceable` and `indexed`.

### 3.3 Traits

| Trait | Settings |
| --- | --- |
| `lifecycle` | `statuses`: the list of statuses; the first is the one `new` gives. `new`: the statuses a new node may have (by default only the first). `steps`: map from a status to the statuses it may go to; without `steps`, steps are not checked and no status is final. `default`: for items, the status of an item that writes none; without it, an item must write its status. |
| `derived-status` | A list of `{status, when}`, tried in order. `when` is `{exists: <file>}`, or `{tasks-done: <file>}`, which holds when the file has tasks (`- [ ]` or `- [x]` lines outside code blocks, also with `*` or `[X]`) and every one is ticked. Files are relative to the document's folder. Never together with `lifecycle`. |
| `finished` | The list of statuses in which the node's work counts as finished. |
| `owned` | `true`. Adds the required text field `owner`. |
| `immutable` | `statuses` (all statuses by default) and `fields` (by default `[status]`): the fields that may still change in those statuses. |
| `supersedable` | `link`: the type's link to the document it replaces. `status`: the status of a replaced document. |
| `code-traceable` | `needs-code`: the statuses in which a node needs a code tag (by default, every status that is not retired). `severity`: how severe a missing tag is (`warn` by default). `retired`: the statuses in which code must no longer be tagged. |
| `indexed` | `true`. |

### 3.4 Links

| Key | Value |
| --- | --- |
| `description` | Required. What the link means, and when to write it. |
| `from`, `to` | Required. A type name, `{role: <role>}`, or a list of these. |
| `min`, `max` | The number of targets per source node: 0 and unbounded by default. |
| `inverse` | Required. The name of the link read backwards. Rules and views can use it, but documents never write it. |

### 3.5 Templates

`templates/<type>.md` holds the body of a new document, without frontmatter. `bondstone new` writes the frontmatter itself, in this order: `id`, `type`, `title`, `status` when the type has a lifecycle, `owner` when it is owned, then the fields that are given or have a default, in the order they are declared, then the links in the order they were given. The template follows it as it is, with LF line endings and without a byte-order mark. It holds placeholders ([section 10](#10-documents)) that say how to write each part well, and no substitutions.

## 4. Bridges

| Key | Value |
| --- | --- |
| `version`, `engine`, `description` | [Section 2](#2-where-things-are). |
| `requires` | `packs` and `bridges` as references; `roles` as names, each of which some type must have. |
| `roles` | Map from a role to the types that take it. |
| `links`, `rules`, `views` | As in packs. They may use the links of bridges that this one requires. |

A bridge defines no types.

## 5. Adapters

| Key | Value |
| --- | --- |
| `version`, `engine`, `description` | [Section 2](#2-where-things-are). |
| `tool` | Required. `name`, and `tested`: the ranges of the tool's versions that the adapter was tested with. |
| `types` | Required. Map from a type name to an adapter type (below). |
| `roles` | Map from a role to the adapter's types. |
| `views` | As in packs. |

An adapter type has these keys:

| Key | Value |
| --- | --- |
| `description` | Required. |
| `path` | Required. Holds `{id}` exactly once, and recognises the tool's files by their whole path alone, whether or not they have frontmatter and whatever type they state, for example `specs/{id}/spec.md`. |
| `id` | The id pattern that the text of `{id}` must fit, for example `"{n:3}-{slug}"`, with no placeholder but `{n}`, `{n:K}` and `{slug}`, since the type has no fields. The id of a tool's file is always the text of `{id}`. |
| `title` | `{key: <frontmatter key>}`, or `{heading: <level from 1 to 6>, pattern: <pattern>}`, whose first group is the title in the first heading of that level that the pattern matches. |
| `status` | `{key: <frontmatter key>}`, used together with a `lifecycle` that lists the statuses. A `derived-status` trait can be used instead. |
| `links` | `{key: <frontmatter key>}`, under which the links are written, or `frontmatter` when they are top-level keys. |
| `traits` | Only `lifecycle` (with `statuses` only), `derived-status`, `finished` and `indexed`. |

Adapters have no fields, sections, links or rules; the links and rules on a tool's files are those that bridges declare on the role the adapter gives. Of a tool's file, bondstone reads only the id, the title, the status and the links, reports only what is wrong with them or that the file cannot be read, and never changes it.

## 6. Presets

| Key | Value |
| --- | --- |
| `version`, `engine`, `description` | [Section 2](#2-where-things-are). |
| `extends` | Presets as references, in the order in which they are applied. |
| `sources` | Git sources, each `{git: <url>, ref: <ref>, path: <folder>}`; `path` is optional. `git` is a URL of `https`, `http`, `ssh`, `git` or `file`, or `[<user>@]<host>:<path>` with a host of two characters or more. `ref` is the full id of a commit (40 or 64 lowercase hexadecimal digits) or the name of a tag or branch that git allows, `refs/` included. `path` is relative, with `/` between folders and no `.` or `..`. No value starts with `-`, no other key is allowed, and a list holds each source once: two entries are the same source when their URLs without user name and password, their refs and their paths are equal. |
| `packs`, `bridges`, `adapters` | References. |
| `rules` | As in packs. Named `<preset>/<rule>`. |
| `severities` | Map from a full rule name or a built-in check, other than `config.invalid`, to `error`, `warn`, `info` or `ignore`. |
| `locks` | Map from a full rule name or a built-in check to `{}`, or to `{known: false}` when it also refuses known violations. |

A preset has no types, links, roles or views. The presets are applied in the order the profile names them, each after the presets it extends and only once, and the profile comes last.

## 7. Rules

| Key | Value |
| --- | --- |
| `kind` | `node` (the default), `exists` or `diff`. |
| `description` | Required. What the rule asks, and why. |
| `severity` | `error` (the default), `warn`, `info` or `ignore`. |
| `select` | Node rules, required there: which nodes the rule asks something of. |
| `files` | Existence rules, required there: a glob of files. |
| `on` | Diff rules, required there: what sets the rule off. |
| `require` | Required. What must hold: one requirement, or a list of requirements that must all hold. |
| `hint` | How to satisfy the rule, without running into another rule. |
| `fix` | One bondstone command that resolves the violation. |
| `lock` | `true` to lock the rule where it is declared. |
| `known` | `false` when the rule refuses known violations. |
| `exempt` | Diff rules only: the trailer key that exempts them. |

**Hints and fixes** may hold placeholders. Which ones a rule can use depends on its requirements, and using one that the requirement does not provide is a configuration error:

| Placeholder | What it stands for |
| --- | --- |
| `{node}` | The node of the violation. |
| `{document}` | That node's document. |
| `{file}` | The file of the violation. |
| `{target}` | The link target that broke the rule. |
| `{link}`, `{field}`, `{section}` | The link, field or section that the requirement names. |
| `{status}` | The node's status. |

A `fix` is written as `bondstone <command> <arguments>`, and names one of the commands `check`, `gen`, `profile check`, `init`, `new`, `status`, `supersede`, `context`, `rules`, `explain`, `graph`, `packs`, `pack test` and `report`; `waive`, `update` and `baseline` are refused, since a fix never adds a waiver, moves a pin or records known violations. It is split at spaces first, and the placeholders are filled in afterwards, so a value never becomes more than one argument and no shell is involved. The engine has every one of these commands, so a fix is offered with its violation: the violation ends with ` Fix: ` and the arguments in text, and has `fix` as a list in JSON; for a rule without a `fix`, it is `null`. A rule without a `hint` gets one that names the node or the file, holds the rule's description and says to run `bondstone explain <rule>`.

### 7.1 Selectors

Keys in one map must all hold.

| Key | Holds when |
| --- | --- |
| `type`, `role`, `trait`, `status` | The node's type, role, trait or status is the one named, or one of a list. |
| `finished`, `tagged` | `true` or `false`: whether the node is finished, and whether it is tagged in code. |
| `fields` | Map from a field to a value or a list of values. |
| `all`, `any`, `not` | A list of selectors that all hold, a list of selectors of which at least one holds, and a selector that does not hold. |
| `base` | Diff rules only: a selector that the node's version at the base matches. A node that the base does not have never matches it. |

### 7.2 Requirements

Each requirement is a map with one key that says what it asks, plus its settings. The **violation** column says where a violation lies, and what detail it carries for known violations and fixtures.

**Node rules:**

| Requirement | Settings | Violation |
| --- | --- | --- |
| `link: <link or inverse>` | `all: <selector>`, or `where: <selector>` with `min`/`max` | With `all`: one violation per target that fails, with that target as the detail. Otherwise: the node, with the link as the detail. |
| `field: <field>` | — | The node; the field. |
| `section: <section>` | — | The node; the section. |
| `text: <pattern>` | `section: <section>` to look in that section only | The node; the section, if one is named. |
| `items: <item type>` | `where`, `min`, `max` | The node; the item type. |
| `document: <selector>` | — | The item. |
| `tagged: true\|false` | — | The node. |
| `file: <path>` | `key: [<key>, …]`, and either `field: <field>` or `value: <value>` | The node; the path. |
| `any: [<requirement>, …]` | — | The node. |

A link requirement sees only targets that exist, each once, and a node without targets holds `all`. A broken link is reported by `link.broken`. `min` is 1 unless given and `max` is unbounded unless given, for `link` and `items`; a requirement that no node or file could satisfy is a configuration error where the rule is written: a `min` above the `max`, a `file` without `key` or with a path that does not end in `.json`, `.yaml`, `.yml` or `.toml`, a path with a placeholder or brace other than `{dir}` and `{stem}`, a `document` with a `type` whose path does not end in `.md`, a `document` requirement in a rule that does not select only item types, and `items` that no selected type holds. `file` compares the node's field, or `value`, with the scalar at `key` by its text as written, after the folder and the name of the node's document are filled in.

**Existence rules:** `require: {document: <path>, type: <type>}`. The `type` setting is optional. The violation lies on the file, with the expected path as the detail.

**Diff rules.** `on` is one trigger, or a list of them. A trigger is `{code: true}`, `{paths: [<glob>, …]}` or `{nodes: <selector>}`, and may add `changes:` with any of `added`, `modified` and `deleted` (all three by default).

| Requirement | Settings | Violation |
| --- | --- | --- |
| `changed: <selector>` | `min` (1 by default), `max` | The change as a whole. |
| `traced: <selector>` | `min` | Each traced document that did not change. With `min`, also the change as a whole. |
| `exists: <selector>` | `min` (1 by default), `max` | The change as a whole. |
| `linked: {select: <selector>, link: <link>}` | — | Each named node that did not change. |
| `any: [<requirement>, …]` | — | The change as a whole. |

**Paths** in `file` and `document` may hold `{dir}`, the folder of the node's document or of the file that matched, and `{stem}`, that file's name without its extension. **Globs** use `*` (any characters within one folder), `**` (any number of folders) and `?`.

### 7.3 Patterns

Patterns are regular expressions in the syntax that RE2, Go and Rust share: no lookaround and no backreferences, so that every implementation gives the same result. They are matched against text read as principle 5 says, with `^` and `$` matching at the start and end of each line.

## 8. Views

| Key | Value |
| --- | --- |
| `file` | Required. The path of the generated file in the repository, a Markdown file ending in `.md`. |
| `title` | The heading of the view. |
| `layout` | Required. `table`, `tree` or `matrix`. The keys below that name a layout are all required with it. |
| `select` | Table and tree: the rows, or the roots of the tree. |
| `columns` | Table: the list of columns. Each is `id`, `title`, `status`, a field, `document`, a link name (its targets) or an inverse name (its sources). Matrix: a selector for the columns. |
| `follow` | Tree: one link or inverse name per level. |
| `rows`, `path` | Matrix: a selector for the rows, and the links or inverses that lead from a row to a column. |
| `reverse` | `true` to turn the order of the ids around. |

A column can also be `type` or `owner`. The `file` cannot lie in `.bondstone/` or in a folder `.git`, nor be another view's file or lie below one, also where case is ignored, and a column or a name of `follow` or `path` that none of the selected types could ever have is a configuration error.

The first line of a generated file is exactly as follows, with the qualified name of the view filled in, and only a file that starts with this line, after a byte-order mark if there is one, counts as generated:

```markdown
<!-- Generated by bondstone (view adr/decision-log). Do not edit: run bondstone gen. -->
```

`bondstone gen` writes the views with LF line endings and no byte-order mark, and never writes over a file that is not generated. `bondstone check` compares the whole text of a view with its file, without counting line endings, a byte-order mark or the LF at the end.

Every view has the generated line, a blank line, `# <title>` and a blank line when it has a title, and then its layout. Ids are links, relative to the folder of the view, to the document of a node, with the anchor of its heading for an item; an id that names no node is plain text. Ids are in natural order, `ADR-2` before `ADR-10`; `reverse` turns around the rows and the first level of a tree.

- A **table** has a header, `| Id | Superseded by |` for the columns `[id, superseded-by]`, a line `| --- | --- |`, and a row for each selected node. In a cell, a line break is a space and `|` is written `\|`; several values are joined by `, `.
- A **tree** has a line `- <link>: <title> (<status>)` for each selected node, and below it, indented by two spaces per level, what each name of `follow` reaches. A node that already lies on the way from the root is left out.
- A **matrix** has the columns' nodes as its header, one row per node of `rows`, and `x` where following `path` from the row reaches the column.

## 9. The profile, pins and known violations

`.bondstone/profile.yaml`:

| Key | Value |
| --- | --- |
| `engine` | Required. The range of engine versions the repository accepts. |
| `target` | Required. The target branch. |
| `extends`, `sources`, `packs`, `bridges`, `adapters` | As in presets. |
| `managed` | Folders in which every Markdown file must be a document. |
| `not-documents` | Globs of Markdown files in managed folders or places that are not documents, such as a README. |
| `code` | `include` and `exclude`: globs. `comments`: a list of `{files: <glob>, marks: [<mark>, …]}`. |
| `roles` | Role assignments, as in bridges. |
| `rules`, `views` | As in packs. They are named `profile/<name>`. |
| `severities` | As in presets. |
| `waivers` | A list of `{rule, node \| file \| all: true, until: <date>, reason}`. A waiver holds up to and including `until`. |
| `adopted` | The full id of the commit at which the repository adopted bondstone: 40 or 64 lowercase hexadecimal digits. `bondstone baseline --adopted=<rev>` writes it. A check against a base that is older than that commit compares a node that the base lacks with its version there. |

`pins.yaml` and `known.yaml` are written by bondstone, never by hand:

- **`pins.yaml`** is a file that holds `pins`, `sources` or both, and nothing else. `pins` has one entry for each component that the repository takes from a git source or the installed library, with exactly `kind` (`pack`, `bridge`, `adapter` or `preset`), `name`, `version`, `source` (`library` or `git`) and `fingerprint` (`sha256:` and 64 lowercase hexadecimal digits), and, with `source: git`, also `git`, `ref` and, when its source has one, `path`. `sources` has one entry for each git source, with exactly `git`, `ref`, `commit` (the full id of a commit) and, when the source has one, `path`; every component pinned from git names one of them. No URL holds a user name or password. The file starts with a line that says that bondstone update writes it; `pins` is sorted by kind and then by name, `sources` by `git`, `ref` and `path`, byte by byte.
- **`known.yaml`** is a file that holds only `known`, a list of entries with `rule`, exactly one of `node` and `file`, and optionally `detail`, each text. `file` is relative to the root of the repository, with `/` between folders. An entry has no line numbers, so it matches every violation of its rule with its detail on its node, or in its file when the violation lies on no node. `bondstone baseline` writes it, sorted by rule, then by node or file, then by detail, and `bondstone baseline --prune` removes the entries that match nothing. No violation of a diff rule, of a check on the configuration, history, exemptions, views, waivers or the list itself, or of a rule that is declared or locked with `known: false`, is recorded.

## 10. Documents

```markdown
---
id: CAP-reminders
type: capability
title: Habit reminders
status: active
owner: sam
code: REM
constrained-by: [ADR-002, ADR-003]
---

## Requirements

### REQ-REM-003: Snooze a reminder

status: planned

The app SHALL let the user snooze a reminder for ten minutes.

#### Scenario: Snooze once
```

- **Frontmatter** starts on the first line (after a byte-order mark, if there is one), between two lines that hold `---`.
- **Type.** `type` names the type, qualified when the short name is ambiguous.
- **Fields** are top-level keys.
- **Links** are top-level keys named after the link, or `component/link` when several components define a link of that name for the type. A link's value is one id or a list of ids. It is written only in the source node, never under the link's inverse name.
- **Statuses** are the `status` field.
- **Items** are headings in the item type's section, at its level, as its `heading` pattern says. A heading at that level in that section that does not match the pattern is reported.
- **An item's status, fields and links** are written in its field block: the paragraph directly after its heading, when the first line of that paragraph starts with a lowercase key followed by `: `. Every line of the block is then `key: value`, and an unknown key is an error.
- **Placeholders** run from `{{` to the next `}}`. They may span lines.

The body is read as CommonMark. Headings, placeholders and field blocks inside code blocks and inline code do not count, and neither do headings in block quotes and lists.

## 11. Code tags

A code tag is a line that holds, in this order:

1. optional indentation, spaces and tabs;
2. one or more comment marks, separated by spaces or tabs or not at all: `#`, `//`, `--`, `;`, `%`, `*`, `/*`, `*/`, `<!--` and `-->` (those of [section 6 of the design](design.md#6-code-traceability)), and the `marks` of each entry of the profile's `code.comments` whose `files` glob matches the file;
3. `bondstone:` in lowercase;
4. one or more ids, separated by commas, spaces, tabs or any of them;
5. optionally, closing comment marks, which are the runs at the end of the line that are made of marks alone.

```python
# bondstone: REQ-REM-001, REQ-REM-002
```

A line that holds `bondstone:` after code, without a comment mark before it, in other letters than lowercase, or without an id is no tag. Only the files that `code.include` names and `code.exclude` does not are read; without `code.include` no file is code.

**Region.** A tag covers the lines below it, its region. Tags on consecutive lines form a group, and each has the region of the group's last tag. The region starts at the line below the group and ends before the first later line that is a tag indented no deeper than the group's last tag, or that follows a blank line and is indented no deeper than the region's first line, or at the end of the file, without the blank lines at its end. A blank line directly below the group gives the whole file, when only blank lines and lines that start with a comment mark stand above the group and a line that is not blank stands below it, and no line otherwise. A tag on the last line, or with nothing but blank lines below it, gets no line. A tag whose region holds no line is reported as `code.empty-region`, and counts for no node. Indentation counts spaces and tabs, each as one.

**Bytes and line endings.** A code file is read as bytes, in any encoding that writes ASCII as ASCII, and nothing is reported about its encoding; a file in UTF-16 holds no tag. A UTF-8 byte-order mark at the start is ignored. A line ends at LF, and a CR directly before it belongs to the line ending; a CR alone ends no line. Columns count bytes from 1, after the byte-order mark.

## 12. Commit trailers

A rule opts in with `exempt: <Key>`. The trailer is a git trailer in the last paragraph of the commit message, and its key is compared without regard to case:

```text
Spec-Impact: none (pure move, no behaviour change)
Spec-Impact: [REQ-REM-001, CAP-habits] rename of an internal helper
```

- **Naming nodes.** The value may start with ids in square brackets, separated by commas. Such a trailer exempts violations on those nodes, and on the items of a document it names, for the whole change. Without brackets, a trailer exempts what only commits that carry it changed, each compared with its parent.
- **The reason** is the rest of the value, and must not be empty.
- **Malformed.** These trailers are malformed: one with a missing `]`, with empty brackets or an empty id in them, with an id that names no node, with no reason, or with a value that is not UTF-8. A malformed trailer exempts nothing and is the error `exemption.malformed`, which no waiver covers.
- **The command line.** `check --base` takes `--trailer "<Key>: <value>"`, the trailer that the next commit will carry, for what is not committed yet, and `--no-exemptions`, which reads no trailer.
- **Library key.** Every rule of the library that can be exempted uses `Spec-Impact`.
- **Resetting known violations.** The deliberate reset of known violations uses `Known-Violations-Reset: <reason>`. No rule may opt in to that key.

## 13. Fixtures

```text
fixtures/<name>/
  fixture.yaml
  head/          the repository as the change leaves it, with its own .bondstone/profile.yaml
  base/          optional: the repository before the change
```

`fixture.yaml`:

| Key | Value |
| --- | --- |
| `description` | Required. What the fixture shows. |
| `date` | The date of the run, which decides whether waivers have expired. Required when there are waivers. |
| `message` | With `base/` only: the commit message of the change. |
| `gen` | `true` by default: views are generated before each state is committed, so fixtures hold no views. Set it to `false` to test the view checks. |
| `expect` | Required. The violations, as a list of `{rule, node \| file, severity, suppressed, detail}`, `rule` and `severity` required. Without `node` and `file`, a violation lies on the change as a whole. `suppressed` is `exempted` or `known`. `detail` is compared only when it is given. |

**How `pack test` runs a fixture:**

1. It copies the fixture into a new git repository outside the working tree, byte for byte, with an author, a committer and settings of its own, so that the user's git configuration changes nothing, and removes it afterwards.
2. With a base, it commits `base/`, then commits `head/` with `message`, and checks against the first commit. Without a base, it commits `head/` and checks without a base. No fixture is skipped: the trailers of `message` exempt the violations of the one commit as those of any commit do, and an exempted violation pairs only with an entry of `expect` with `severity: info` and `suppressed: exempted`.
3. It compares the diagnostics of the check, whatever their severity, with `expect`, in any order, but with as many of each as listed. A check that cannot run in a fixture is a `config.invalid` error at its `head/.bondstone/profile.yaml`.

`head/` and `base/` may each hold `.bondstone/known.yaml`, a list of known violations as in section 9, which the check reads at the head and at the base as it reads those of a repository. A known violation pairs only with an entry of `expect` with `severity: info` and `suppressed: known`. Since `base/` holds a profile, the change of a fixture never adopts bondstone.

The component under test, and the components in the same source, need no pin; the others come from the repository's own `.bondstone/` or the installed library, and need theirs. A fixture's folders hold a profile of their own, so the repository around them never reads them.

What a fixture cannot hold is left to the engine's own tests: several commits in one change, merge commits, uncommitted work and the trailer given for the next commit, the target branch's remote copy, an adoption commit (its id is not known when the fixture is written), git sources and pins. A fixture cannot take components from a git source: it never fetches, so a head profile that lists a source makes its check one that cannot run.

## 14. Built-in checks

These are errors unless the table says otherwise. All can be overridden except `config.invalid`.

| Area | Checks |
| --- | --- |
| Configuration | `config.invalid`; `config.unconnected` (warn) |
| Documents | `document.unreadable`, `document.no-frontmatter`, `document.no-type`, `document.unknown-type`, `document.misplaced`, `document.ambiguous-type`, `document.untyped`, `document.item-heading`, `document.placeholder` (warn in the first status, error afterwards and in a type without a lifecycle) |
| Ids | `id.missing`, `id.format`, `id.place`, `id.duplicate` |
| Fields and sections | `field.missing`, `field.unknown`, `field.invalid` (with the field as the detail), `section.missing` (with the section) |
| Links | `link.broken` (with the target as the detail), `link.target-type`, `link.self`, `link.count`, `link.ambiguous` |
| Supersession | `supersession.status`, `supersession.multiple`, `supersession.final` (on the successor), `supersession.cycle`, `supersession.dangling` (warn) |
| Code | `code.unknown-node`, `code.not-traceable`, `code.retired` (warn), each at the id in a tag with the id as the detail; `code.empty-region` (warn, at `bondstone:` with the tag's ids as the detail); `code.uncovered` (at the severity of the type's `code-traceable`, `warn` without one, on the node) |
| Views | `view.missing`, `view.stale`, `view.orphan`, `view.blocked` |
| History | `history.new-status`, `history.step`, `history.immutable` (an edit or a deletion), `history.deleted` (warn), `history.adoption-commit`, `history.unreadable-base` (info) |
| Exemptions | `exemption.malformed`. A used exemption is listed under the rule it exempts, as info, with `suppressed: exempted`. |
| Waivers | `waiver.invalid`, `waiver.expired`, `waiver.unused` (warn) |
| Known violations | `known.unmatched` (warn), `known.added`. No waiver covers either. |

## 15. Alternatives that were not taken

| Choice | Taken | Not taken, and why |
| --- | --- | --- |
| Syntax | YAML, read as each key expects | **TOML**: nested selectors are awkward, and frontmatter would use a second syntax. **JSON**: has no comments, and `waive` edits the profile. **Plain YAML typing**: `no` and `1.0` would silently change type. |
| Layout | A folder per component with a `<kind>.yaml` manifest, and templates found by convention | **One file per component**: leaves no place for templates and fixtures. **Files per concern** (`rules.yaml`, `views.yaml`): more files to find for small packs. **A `template` key**: a second declaration of what the type's name already says (D7). |
| Fingerprint | The manifest and `templates/` | **The whole folder**: caches and editor files would break pins. |
| Title | The frontmatter `title` | **The first H1**: more natural Markdown, but `new` and renames would edit the body, and it could drift from what views show. Adapters can still read an H1, because they read files they do not own. |
| Links in documents | Top-level frontmatter keys | **A `links:` map**: separated more clearly, but more verbose, and adapters can still choose a key of their own. |
| Item fields | A `key: value` paragraph below the heading | **An HTML comment**: readers would not see an item's status. **A suffix on the heading** (`[planned]`): leaves no room for fields and links, and changes the heading's anchor. |
| Placeholders | `{{ … }}` | **`<!-- … -->`**: invisible when rendered, so easy to miss. **`[…]`** as Spec Kit uses it: clashes with Markdown links. |
| Trailer | `Key: [ids] reason` | **`Key: ids (reason)`**: the ids cannot be told apart from the reason reliably. **One trailer per node**: long messages for a refactoring. |
| Fixtures | Full `base/` and `head/` trees, and views generated first | **`head/` as an overlay on `base/`**: less duplication, but it cannot be run on its own. **One YAML file with the files inline**: Markdown in YAML is hard to edit and review. **Views committed in fixtures**: their exact text would fix the engine's output before it exists. |
| References | `name@range` in lists | **Maps `{adr: ^1.0}`**: `extends` would still need a list for its order, so the profile would use two forms. |
| Rule names | Keys of a map, qualified as `component/rule`; built-in checks as `area.check` | **A list with `id:`**: more verbose, and duplicates are just as detectable. **One separator for both**: a component named like an area would clash with a built-in check. |
| Fix | One string, split before the values are filled in | **An argument list**: placeholders such as `{node}` would need quotes in YAML. **A shell command**: forbidden by section 7 of the design. |
| Inverse names | Required, and usable in rules and views | **A `backlink` requirement and a `direction` key**: they say the same thing less readably ("an accepted decision *constrains* a capability"). |
