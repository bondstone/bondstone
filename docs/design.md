# Bondstone: design

> **History.** This is the design that bondstone v1 was built from. It is kept as it was and no longer updated. What bondstone does today is in its [capabilities](capabilities/README.md), its [command references](cli/README.md) and its [decisions](adr/README.md), and the format of its files in the [format reference](format.md); where they disagree with this document, they are right.

Bondstone is a command-line tool that keeps a repository's living documentation true, by checking it against rules stored in the same repository. Agents run it to validate their own work; git hooks and CI run it as a gate.

## About this document

This document says what bondstone v1 does and why. It depends on no other file, and it leaves the implementation open.

**Fixed here:** the concepts, what each check means, what each command is for, the guarantees, and the decisions with their reasons.

**Open:** the programming language and libraries, the architecture, the storage and the syntax of configuration files, the shape of machine output, how the product is packaged, the algorithms, and the order of work after the first steps of [section 16](#16-how-bondstone-is-developed). Names of commands, traits and packs are working names; they are used so that the text can refer to them. Examples show an idea and are no format to keep.

Contents:

1. [Problem, goals and non-goals](#1-problem-goals-and-non-goals)
2. [Principles](#2-principles)
3. [Concepts](#3-concepts)
4. [Configuration](#4-configuration)
5. [Documents, items and links](#5-documents-items-and-links)
6. [Code traceability](#6-code-traceability)
7. [Rules](#7-rules)
8. [Built-in checks](#8-built-in-checks)
9. [Checks against a base commit](#9-checks-against-a-base-commit)
10. [Views](#10-views)
11. [Commands](#11-commands)
12. [Agents](#12-agents)
13. [Adoption](#13-adoption)
14. [Integration](#14-integration)
15. [The library](#15-the-library)
16. [How bondstone is developed](#16-how-bondstone-is-developed)
17. [Acceptance](#17-acceptance)
18. [Decisions](#18-decisions)

## 1. Problem, goals and non-goals

Bondstone addresses two problems with spec-driven tools:

1. **No living doc.** Per-change artifacts are written once and never folded back into a description of what is true today: the decision log, the capability specs, the architecture.
2. **Loose format and links.** Required content and links between documents are conventions that nothing checks.

| # | Goal | How we know it is met |
| --- | --- | --- |
| G1 | Living docs stay current | A change to code traced to a document fails the gate unless that document changes or an exemption is declared. |
| G2 | Structure is strict | Every document in a managed folder has a type, valid fields, required sections and typed links. A broken link is an error. |
| G3 | Methods compose | The example of section 17, a solo app, and bondstone's own repository, a command-line tool, use different combinations of packs, and no pack names another. Presets for teams and organisations come later. |
| G4 | Agents get it right first time | An agent can ask what to read before editing, what a rule or a type asks, scaffold a document, and act on machine-readable diagnostics that carry a fix. |
| G5 | Any change tool fits | The gate works with any tool that plans changes, or none. With an adapter, the tool's change records are nodes that rules can ask about. |
| G6 | Adoption is incremental | An existing repository can adopt bondstone without fixing every old document first. |

**Constraints.** Bondstone runs on Linux, macOS and Windows, with git 2.25 or later. A check is fast enough for a commit hook and an agent's stop hook; scenario 20 of [section 17](#17-acceptance) sets the limits.

**Non-goals of v1:**

- **A workflow engine.** Bondstone decides whether a result is acceptable, not how the work is done. A tool such as Spec Kit, OpenSpec or BMAD, or a person, owns the process. The engine gives no process advice and sets up no tool. The workflow of [section 16](#16-how-bondstone-is-developed) is a companion for one tool, outside the engine.
- **LLM judgement in the gate.** The check is deterministic.
- **A hosted service or UI.** Output is files in the repository; a portal can be built on the exported graph.
- **Documents other than Markdown with frontmatter.**
- **Merging change deltas into living docs** (D6). Bondstone verifies that it was done.
- **Links between repositories and portfolio views** (D13).

**Later, not part of v1:** adapters for OpenSpec and BMAD; a pack for change records in teams without such a tool; an architecture pack (principles, requirements, building blocks, work packages) and its bridges; presets for teams and organisations; migrations shipped with a pack's major version.

## 2. Principles

They decide the cases this document does not cover.

1. **The engine knows no methodology.** It never mentions a specific method such as ADR. It sees typed documents, links and rules.
2. **Methods are packs, and packs know neither each other nor any tool.** Everything that connects two packs (links, hand-off rules, views across packs) lives in a **bridge**. Everything that concerns another tool lives in an **adapter**.
3. **No shared ontology.** Mechanical behaviour comes from engine-defined **traits**. Generic meaning comes from **roles**, which bridges, adapters and profiles assign to concrete types.
4. **The repository owns its rules.** Packs, bridges, adapters, presets, overrides and waivers are in the repository, or pinned by it. They are reviewed like code.
5. **The gate is deterministic.** The same commit gives the same result on every machine with the same engine version. A check uses no network and no model. Besides the repository it depends on the base it is compared with and on today's date in UTC, which decides whether a waiver has expired. A run can be given both. Line endings never count: bondstone reads, compares and fingerprints text as if every line ended in LF, writes views with LF, and keeps the line endings of a file it edits. A byte-order mark never counts either, and a file it edits keeps it. Documents and configuration are UTF-8; a file in another encoding cannot be read.
6. **Living docs are edited in place; git is the history.** Per-change records are optional: one method among others, not part of the engine.
7. **Derived content is generated, never written.** Views come from the documents and the configuration, and the check fails on a stale one.
8. **Every diagnostic is actionable.** It names a rule and a location, with a hint, and with a command when one command fixes it.
9. **Exemptions are explicit and visible.** A waiver has a reason and an expiry date, an exemption sits in the commit history, and a known violation stays listed in every run.
10. **Strict by default, loosened by the profile.** Unknown fields and untyped documents in managed folders are errors until the profile lowers those rules. A reference to something that does not exist is an error in the configuration too.

## 3. Concepts

A profile selects presets, packs, bridges and adapters. Together they define types, links, rules and views. Bondstone reads documents and code into one graph and checks the rules against it.

```mermaid
flowchart LR
  subgraph rules["Rules (in the repository)"]
    profile["Profile and presets<br/>packs, bridges, overrides, waivers"] --> packs["Packs, bridges and adapters<br/>types, links, rules, views"]
  end
  subgraph content["Content"]
    docs["Documents"]
    code["Code tags"]
    changes["Change records of other tools"]
  end
  model["Typed graph and rules"]
  packs --> model
  docs --> model
  code --> model
  changes --> model
  model --> check["Diagnostics"]
  model --> gen["Generated views"]
  model --> context["What to read before editing"]
  model --> export["Export of the graph"]
```

| Concept | What it is | Defined by |
| --- | --- | --- |
| **Document** | A Markdown file with frontmatter. It names its type and lives where that type's documents live (D12). A file that belongs to another tool is a document too, when an adapter reads it. | Author, or the other tool |
| **Item** | A heading inside a document that is a node of its own, such as one requirement of a capability. Items can be linked to, tagged in code and given a status. | Pack (type) |
| **Node** | A document or an item, with an id, a type, fields, sections and links. | Engine |
| **Type** | What a node must look like: its id, its place, fields, sections and traits. A type belongs to one pack or adapter. | Pack or adapter |
| **Link** | A typed relation, written once, in the source node, as ids. | Pack or bridge |
| **Pack** | One method: its types, links, rules, views and templates. | Library, repository or git source |
| **Bridge** | What connects packs, or a pack and a role: links, roles, hand-off rules and views. Defines no types. | Same as packs |
| **Adapter** | What lets bondstone read one other tool's files: their types, and the role they take. Optional. | Same as packs |
| **Preset** | A partial profile that profiles extend: packs, bridges, adapters, rules, overrides and locked rules shared by repositories. | Same as packs |
| **Profile** | What one repository uses and how strict it is. | Repository |
| **Trait** | Engine-defined behaviour a type opts into. | Engine |
| **Role** | A name such as *living spec* or *change*, assigned to concrete types so that links and rules work across packs and tools. | Bridge, adapter or profile |
| **Rule** | A requirement on nodes, on a change, or on files. | Pack, bridge, preset, profile; the engine has its own |
| **View** | Generated Markdown: a table, a tree or a matrix. | Pack, bridge, adapter or profile |
| **Code tag** | A comment that names a node. The block of code below it implements that node. | Author |

*Component* means a pack, a bridge, an adapter or a preset. Only packs and adapters define types, and packs assign no roles, so a pack cannot assume what it is combined with.

## 4. Configuration

### 4.1 Packs and types

A pack declares its types, the links between them, rules, views and templates for new documents. A type declares:

- **A description**: what its documents are, and when to write one.

- **How its ids look and where its documents live**, once (D7). Numbering, scaffolding, finding documents and checking them all follow from that one declaration, so a scaffolded document is always in the right place with a valid id. When the place of a document names its id, the two must agree. A place may also hold a slug of the title, as in `ADR-001-use-sqlite.md`; it is not checked, so a title can change without moving the file. An id is made of a number, a slug of the title, a version or a field, such as `ADR-001`, `CAP-habits` or `1.0.0`; an item's id may carry a field of its document. Ids are unique in the repository.
- **A template**, whose placeholders say how to write the document well.
- **Fields**, with the values they allow, and which of them are required. Every document has an id, a type and a title. A field the type does not declare is an error.
- **Sections** the document must have. A section with nothing in it but blank lines counts as missing.
- **Items**, when its documents hold embedded nodes: how an item's heading and id look and which section the items are in.
- **Traits**:

| Trait | Behaviour |
| --- | --- |
| *lifecycle* | The node has one of the declared statuses. The first status is the one `new` gives. A lifecycle may name the statuses a new node may have, the allowed steps between statuses, and the default status of an item that writes none. A status without a next step is final; a lifecycle that declares no steps has no final status. |
| *derived status* | The status is not written but follows from files next to the document: a file exists, or it has tasks and every one is ticked. The first condition that holds gives the status; without any, there is none. Never together with a lifecycle. |
| *finished* | Names the statuses in which the node's work counts as finished. |
| *owned* | The document names an owner. |
| *immutable* | In the named statuses, or in all when none is named, only the named fields may change; by default only the status. |
| *supersedable* | Documents of the type replace each other through a link that the type names. Replacements form single chains, and a replaced document has a status that the type names too, called *superseded* in this document. |
| *code-traceable* | Code may be tagged for the node. The type says in which statuses a node needs code, how severe it is when there is none, and in which statuses code must no longer be tagged. |
| *indexed* | A marker without behaviour, for rules and views to select by. |

As an illustration, a decision type: ids `ADR-001`, `ADR-002` and so on, documents in `docs/adr/`, a title and a date, the sections Context, Decision and Consequences, an owner, the lifecycle proposed → accepted → superseded, immutable once accepted.

### 4.2 Links and bridges

A link says what it means, which types or roles it goes from and to, and the least and greatest number of targets. A bridge names the packs and bridges it requires, with the versions it works with, or a role that some type must have. It adds links, roles, rules and views, and may use the links of a bridge it requires. A bridge whose packs or bridges are not in use, or not in a version it accepts, or whose role no type has, is a configuration error. When several components define a link of the same name for a type, documents must say which one they mean. Role assignments of several bridges, adapters and the profile add up.

### 4.3 Adapters

An adapter lets bondstone read the files of one other tool, such as the change records of Spec Kit. It says

- which files are documents of which type, by their place alone;
- how to find a document's title, its status and which statuses count as finished;
- where the tool's files hold links;
- which role the type takes, usually *change*;
- which views it adds, and which versions of the tool it was tested with.

It has no rules and no links of its own. Bridges define those on the role, so the same bridge works with every tool (D14). Nothing else in a repository names the tool.

The other tool owns these files. Bondstone checks their ids and links and nothing else about their content, and never creates or changes them. How the tool is set up, for example to write the links, is the tool's and the team's concern; bondstone documents an example. An adapter may come with a **companion**: commands and templates in the tool's own format, installed the tool's own way. The engine does not know about it.

### 4.4 Presets

A preset has packs, bridges, adapters, rules, severities and locks, but no types, links, roles or views. It may extend other presets; those are applied before it, in the order they are named, and each is applied once. A preset that extends itself is a configuration error. A preset may say where its own components are fetched from, and finds those in its own source without saying so.

### 4.5 Profile

The profile is the one file a repository must have. It names:

- the engine versions it accepts;
- the target branch, which changes are merged into;
- the presets it extends, and packs, bridges and adapters of its own;
- where components come from;
- the managed folders, in which every document must have a type, and the files there or in a type's place that are not documents, such as a README;
- which files are code, and comment marks beyond those of [section 6](#6-code-traceability);
- extra role assignments, rules and views;
- severities that differ from the defaults, and waivers;
- the commit at which the repository adopted bondstone ([section 13](#13-adoption)).

### 4.6 Severities, overrides, locks and waivers

| Severity | Effect |
| --- | --- |
| error | Fails the run |
| warn | Fails the run only when asked to |
| info | Listed, never fails |
| ignore | The rule reports nothing |

The effective severity of a rule comes from layers, a later one winning: the rule's default, then each preset in the order it is applied, then the profile (D2, D3). Bondstone can say which layer set it.

**Locks.** A rule may be locked where it is declared, or by a preset at the severity in force there. A later layer may raise a locked rule. It cannot lower it, and a waiver cannot cover it.

**Waivers.** A waiver drops the violations of one rule, on one node, on one file or on all, up to and including its expiry date. It needs a reason. An incomplete waiver, one for an unknown or locked rule, an expired one and one that covers nothing are themselves reported. A waiver of a diff rule is not reported for covering nothing, since most changes do not set the rule off; its expiry date ends it. No waiver covers the checks on waivers, exemptions and known violations.

### 4.7 A configuration that contradicts itself

Bondstone checks nothing while its configuration is wrong. It reports every problem, as readable messages that name the place and say what was expected, and nothing can override or waive them. Wrong are, among others:

- an unknown key, type, link, role, trait, status or rule;
- a component that is missing, not available in an accepted version, or not made for the running engine (but pinned content that is only not fetched or installed here is an environment error, section 4.8);
- an id used twice inside one component (two components may use the same one; it is then named with its component);
- a status that the type's lifecycle does not have;
- a rule or a view whose parts do not fit together;
- two views that write the same file;
- a fix that is not a bondstone command, or that adds a waiver or a known violation or moves a pin;
- a rule that opts in to the trailer kept for known violations (section 13);
- a path that leaves the repository;
- lowering a locked rule.

One finding is a warning only: the profile's packs form groups that no bridge connects.

### 4.8 Where components come from

In this order, whatever order they are written in: folders of the repository, git sources, then installed libraries. The first copy whose version satisfies everything that asks for it wins, so a repository can replace any component with its own copy. Nothing is loaded unless the profile or a preset names it. Versions are semantic, and whoever names a component says which versions it accepts. Removing a type, field, status or link, or tightening a rule, is a major change of a component; nothing checks that.

**Pins and git sources (D10).** A repository or a preset can take components from a git repository, at a tag, a branch or a commit.

- Every component from outside the repository, from git or an installed library, is pinned in it: its version, the exact commit when it comes from git, and a fingerprint of its content. The fingerprint is the same on every platform: it covers the files that belong to the component, by their paths relative to it with `/` between folders, and their content, with text read as principle 5 of [section 2](#2-principles) says. The format of components says which files belong to one; files that tools add, such as caches and compiled code, never do.
- Only an explicit update uses the network and moves a pin. Every other command works offline with the pinned content and verifies it. Fetched content is kept outside the working tree, so it never counts as part of the repository.
- An update can be limited to named components, and it can restore exactly what is pinned without moving anything, for CI. Restoring fetches git sources; an installed library is installed by its own package manager, and bondstone only verifies it. A source that nothing names any more loses its pin. An update that meets an invalid profile stops and leaves the pins alone.
- A component from outside that is not pinned is a configuration error. Pinned content that is not available locally, or that differs from its pin, is an environment error. Both say which command helps.
- A component cannot reach files outside its own source.
- Bondstone keeps no credentials. It relies on those git already has, never prompts, and never shows or stores a user name or password that a URL carries.

## 5. Documents, items and links

**Type (D12).** Every document states its type in its frontmatter, and it must be where that type's documents live. Both must hold. The only exception is another tool's files: an adapter recognises them by their place alone, and they need no frontmatter.

Bondstone looks at the Markdown files in managed folders and in the place of a type, and at no others, so a template or a fixture elsewhere is not a document, and neither is a file there that the profile says is not one. The place of a pack's type is every folder that the pattern of its paths allows, so a misnamed document there is reported, and a README there must be named as no document (section 4.5). The place of an adapter's type is its pattern alone: another file of the tool, such as a plan next to a spec, is no document, and bondstone reads it only when it is a companion. Files that the repository's `.gitignore` files ignore, and that git does not track, do not exist for it. Ignore files outside the repository, such as a user's global one or `.git/info/exclude`, do not count, so that every machine sees the same files. A folder that holds a profile of its own, such as a fixture or an example, is another repository, and so is a submodule: bondstone neither reads nor changes anything in it. A symbolic link counts as the file that git records for it, which holds a path, as Windows checks it out by default: bondstone never follows one and never writes through one. Paths are compared as git records them, case and Unicode form included, so that a place matches alike on every platform.

| The document | Result |
| --- | --- |
| states a type and is in its place | Loaded |
| is in a type's place and states none | Error; still checked as the type its place implies, when there is only one |
| states an unknown type, or is elsewhere | Error, not loaded |
| is in a managed folder but in no type's place | Error, not loaded |
| has no frontmatter and is no other tool's file, or cannot be read | Error, not loaded |

A document that cannot be loaded is always an error, never skipped. Two types may share a folder. Generated files are not documents.

**Links** are written as ids, never as paths, in the source document only. They can be followed in both directions. A link to an id that does not exist stays visible in the graph and is reported.

When two branches take the same number, the one merged second reports an id used twice. Its document is still new, so it is scaffolded again with `new`, which picks a free id; its content and the links that meant it move over by hand, and the old file is deleted. A file of another tool is renamed by hand instead, since bondstone does not change such files.

**Items** are headings with an id. An item belongs to its document, and its content runs to the next heading of the same or a higher level. A heading at the level of the items, in their section, that does not look like one is reported, so that nothing silently escapes the checks; a deeper heading, such as a scenario's, is part of the item above it. An item's status, and any fields and links it has, are written below its heading; without a status, the item has its type's default status (D8).

**Companions.** The files a derived status depends on count as part of the document: changing one is changing the document.

Headings, placeholders and similar marks inside code blocks and inline code do not count.

## 6. Code traceability

A code tag is a comment that names one or more nodes, such as `bondstone: REQ-REM-001`, in any language. A tag covers the block of code below it, its *region*. Tags directly under each other share a region, as if they were one tag on the line of the last. A tag deeper inside a block has a region of its own and does not end the outer one.

Bondstone reads lines and indentation, not languages:

- A tag stands alone on its line, with nothing but comment marks around it: `#`, `//`, `--`, `;`, `%`, `*`, `/*` and `*/`, `<!--` and `-->`, and those the profile adds for some of its code. The same text inside a line of other code, such as a string, is no tag. A line inside a string that spans several lines cannot be told apart and is a tag, so a test keeps such text in a file that is not code.
- Lines may end in LF or CRLF. A line's indentation is the number of spaces and tabs before its first other character; a tab counts as one.
- A code file may use any encoding that writes ASCII as ASCII, such as UTF-8 or Latin-1. In another, such as UTF-16, bondstone finds no tag.
- A region starts at the line below the tag. It ends before the next tag that is indented as deep as this one or less, before a line that follows a blank line and is indented no deeper than the region's first line, or at the end of the file. So a neighbour that should not belong to it needs a blank line or a tag of its own. Inside a block, a line at the margin after a blank line, such as a preprocessor directive or a label, ends the region too; remove the blank line or tag the rest.
- A tag with a blank line below it covers the whole file, whatever tags follow it, when nothing but blank lines and lines that start with a comment mark stand above it; the tags that follow have regions of their own inside it. Anywhere else, a tag with a blank line below it covers no code, and neither does a tag at the end of the file.

```python
# bondstone: REQ-REM-001
def remind(habit):        # region of REQ-REM-001
    schedule(habit)

    log(habit)            # still inside

# bondstone: REQ-REM-002
def skip(habit):
    ...
```

| Situation | Reported |
| --- | --- |
| A tag names no node | error |
| A tag names a node whose type is not code-traceable | error |
| A tag names a node in a retired status | warning |
| A tag covers no code, so it counts for no node | warning |
| A node in a status that needs code has no tag | at the severity its type sets, by default a warning |

**Coverage depends on status (D8).** A requirement that is only planned should not have code yet, so a spec can be written first. One requirement's life:

| When | Status | Code | Check |
| --- | --- | --- | --- |
| A change adds the requirement | planned | No tag | Passes |
| Implementation starts | planned | Tag added | Passes; a change that delivers it warns until it is active |
| The change is implemented | active | Tagged | Passes; without the tag, not covered |
| The requirement is dropped | removed | Tag still there | Retired until the tag or the code goes |

The default status should be the strict one, so that forgetting to write it never weakens the check.

## 7. Rules

| Kind | Asks something of | Example |
| --- | --- | --- |
| Node rule | Every node that a selector matches | An accepted decision records its alternatives. |
| Existence rule | Every file that a pattern matches | Every package has a README document. |
| Diff rule | A change, compared with a base commit | Code changed in a tagged region; the spec must change too. |

Every rule has an id, a description and a default severity. It may have a hint, a fix, and a lock, and it may refuse known violations ([section 13](#13-adoption)). A fix is one bondstone command with its arguments, which may name the node and the values of the violation, and never a shell command: agents run it without reading it, and components can come from other repositories. For the same reason a fix never adds a waiver or a known violation and never moves a pin.

**Selectors** combine, with *and*, *or* and *not*: type, role, trait, status, whether the node is finished, whether code is tagged for the node, and the value of a field. In a diff rule, a selector can also ask for a node's status at the base, so that a rule can fire only in the change that, for example, fixes a bug.

**A node rule can require** that

- a number of targets of a link match a selector, or all of them do;
- a number of nodes that match a selector point here through a link;
- a field is set, a section is there, or the text matches a pattern;
- there is a number of items of a type;
- an item's document matches a selector;
- the node is, or is not, tagged in code;
- a value at a given key in another structured file (JSON, YAML or TOML), whose path is given or derived from the node's place, equals a field of the node or a fixed value; a file that is missing or cannot be read, or a missing key, breaks the rule;
- at least one of several such conditions holds.

**An existence rule** requires that a document, optionally of a given type, exists at a place derived from the file's own path. Without a type any file there will do; with one, it must be a document of that type.

**A diff rule** is set off by changes of given kinds (added, modified, deleted) to given paths, to whatever the profile calls code, or to nodes that match a selector, so that a pack, a bridge or a preset need not know a repository's paths. It can require that

- a number of nodes that match a selector changed (a deleted one does not count);
- every document that matches a selector and is *traced* from the changed code changed ([section 9](#9-checks-against-a-base-commit));
- a number of matching nodes exist, changed or not;
- when a node that matches a selector changed, every node it names under a link changed too;
- at least one of several such conditions holds.

In all of these, and in what sets the rule off, an item changes when its document does, and a selector sees a node as the change leaves it, or a deleted node as the base has it. A violation of a diff rule lies on each node that should have changed and did not: a traced document, or a node named under a link. Any other lies on the change as a whole and is shown at the files that set the rule off.

**From violations to a result.** The effective severity is applied first, then waivers, then exemptions, then known violations. What is exempted or known is still shown, as info. The order of the result is stable.

## 8. Built-in checks

The engine's own checks need no pack. Each has an id, an explanation of when it fires, why it exists and how to fix it, available from the tool itself (D15). All but the configuration check can be overridden. They are errors unless noted.

| Area | Reported |
| --- | --- |
| Configuration | Any contradiction of section 4.7. Packs that no bridge connects (warn). |
| Documents | Unreadable; no frontmatter; no type, an unknown, misplaced or ambiguous one; an untyped document in a managed folder; a malformed item heading; a placeholder left from scaffolding (warn while the document is in its first status, error afterwards and in a type without a lifecycle). |
| Ids | Missing; not as its type asks; not what its place says; used twice. |
| Fields and sections | Missing; unknown; invalid. A missing section. |
| Links | Broken; to a type the link does not allow; to itself; too few or too many; ambiguous. |
| Supersession | Replaced but without that status; replaced by more than one; replaced by a document whose status is final but not superseded; a cycle; that status but replaced by nothing (warn). |
| Code | The five situations of section 6. |
| Views | Missing; stale; left over from a view that is gone; kept from being written by a file that is not generated. |
| History | A new node in a status its type does not allow for new ones; a status step that is not allowed; an edit or a deletion of an immutable document; a deletion of a node that has a lifecycle and was not in a final status at the base (warn); an adoption commit that is not available; a node left unchecked because its base version cannot be read with the current configuration (info). |
| Exemptions | Used (info); malformed. |
| Waivers | Invalid; expired; unused (warn). |
| Known violations | An entry that matches nothing (warn); entries added since the base that section 13 does not allow. |

Four of them have a reason that is easy to miss:

- **Unknown fields are errors** because they are usually mistyped links, which would otherwise be silently ignored.
- **Malformed item headings are errors** because those items would never be checked or traced.
- **Malformed exemptions are errors** because a typo must neither exempt a change silently nor fail to exempt it silently.
- **Unused waivers are reported** because they hide future problems.

## 9. Checks against a base commit

Given a base, the check also asks how the repository changed. A run against a base names one, or takes the profile's target branch. Of the target branch's local and remote copy, the one that the work left later counts, or the remote one when neither was left later; on the target branch itself, the remote one. A detached HEAD is on no branch. The remote copy is the one the branch tracks, or else the one of `origin`. Without a remote copy the local one counts, and on the target branch itself the run then has no base, which is an environment error ([section 11](#11-commands)). It compares the working tree, committed or not, with the point where the branch left the base, so what happened on the base since does not count. It sees additions, modifications and deletions. A document is matched with its base version by its id, or by its path when it has no id that can be read, so it can be moved and edited in one change. A code file that moves unchanged is the same file; one that moves and changes counts as deleted and added. Git's rename detection is not used, because it guesses. It reads git history and nothing else, so local and CI results agree.

**The configuration (D20).** The base is read with the current configuration, so a change is judged by the rules it brings. When that configuration cannot read a node's base version, or does not know the type or status the node had there, as after a pack renamed a status, the node's status steps and immutability are not checked, as in the change that adopts bondstone, and the check lists the node. Only known violations also read the base's own configuration, to tell what a change newly adopts ([section 13](#13-adoption)). A component from outside the repository whose pin there differs from its pin now is not read but counts as newly adopted, whatever a machine has fetched before, so that local and CI results agree. Any other part that cannot be read counts as newly adopted too, and only that part.

**Lifecycles.** A new node has one of the statuses its lifecycle allows for new ones, so it can take more than one step in the change that creates it, but not skip to the end. A status changes only along the allowed steps, and one change may take several of them in a row, as `status` does when it runs twice. Either is checked only when the lifecycle declares it. Deleting a node that has a lifecycle, while its status at the base is not final, is a warning, since that skips the step that retires it.

**Immutability.** A document that was immutable at the base may differ only in the fields its type allows. Fields are compared by their values and the rest of the document by its text, as principle 5 of section 2 reads it, so that writing the same frontmatter differently changes nothing. It may not be deleted or get another id. The way to change it is to supersede it.

**Tracing.** A changed line touches the tags whose region contains it, before or after the change. A new or a deleted file touches all its tags. Adding a tag touches nothing, and removing one from code that stays touches the nodes it named. A node in a retired status is never touched, so the tag and the code of a removed requirement can go without another edit of its document. A tag on an item stands for the item's document. Each traced document that a rule asks for and that did not change is one violation, on that document. A traced document that the change deletes counts as changed. When nothing is traced the rule holds, unless it also asks for a minimum number of changed nodes.

**Exemptions (D4).** A traced rule fires on any edit in a tagged region, and many edits change no behaviour: a rename, a move, a reformat. Without an exemption the author edits the spec for nothing or weakens the profile for every future change. So a rule may opt in to a commit trailer, by naming its key:

```text
Move reminder scheduling into its own module

Spec-Impact: none (pure move, no behaviour change)
```

- It needs a reason, and it may name nodes.
- Rules that name the same key share one trailer. The check on known violations keeps a key of its own, so a trailer for a refactoring never resets that list (section 13).
- A trailer that names nodes exempts violations on them, for the whole change; naming a document covers its items. One that names none covers its own commit only: a violation is exempted when every commit that changed what caused it has such a trailer; each commit is compared with its parent for this. Only such a trailer exempts a violation that lies on the change as a whole. What caused a violation on a node is the code traced to it or the changed node that names it; what caused one on the change as a whole is what set the rule off. A merge commit counts only for the lines in which it differs from both its parents, such as a resolved conflict, so a clean merge counts for nothing.
- Changes that are not committed yet have no trailer. A run can be given the one that the next commit will have.
- A malformed trailer exempts nothing and is an error until the commit message is corrected. A rule that did not opt in cannot be exempted.
- An exempted violation is reported as info with the commit, the rule and the reason.
- A run can ignore all exemptions.

**Known violations** may not grow since the base ([section 13](#13-adoption)).

## 10. Views

A view is generated Markdown that is committed, so readers need no tool. It depends on nothing but the documents and the configuration, so a check can tell that it is stale.

| Layout | Shows |
| --- | --- |
| Table | One row per selected node; columns are its fields, its document or the nodes linked in either direction. |
| Tree | The selected nodes, and below each the nodes reached by following links level by level, each in the direction the view names. |
| Matrix | Which row nodes lead to which column nodes along a path of links, each followed in the direction the view names. |

Every id links to its document or item, by a path relative to the view. A link to an item names its heading by one fixed rule, GitHub's, so that generating stays repeatable; where a host names headings otherwise, the link still opens the document. A target that does not exist is plain text. Ids sort naturally, `ADR-2` before `ADR-10`, and a view may turn the order around, as a changelog does. A tree does not follow a link back to a node above it. A view says in its first line, in words of bondstone's own, that bondstone generated it and that it must not be edited; only a file with that line counts as generated. It may be written anywhere in the repository, which is how a changelog is generated from releases, but never over a file that is not generated: such a file is reported, and `gen` leaves it alone. Generating twice changes nothing. A generated file that no view makes any more is reported, and `gen` deletes it; it is looked for everywhere in the repository but in another repository's folder (section 5). Two branches that change the same view conflict when they are merged; the conflict is resolved by running `gen`, not by merging the text.

## 11. Commands

| Command | What it is for |
| --- | --- |
| `check` | Every check; with a base, also those of section 9. |
| `gen` | Writes the views that are missing or stale, and only those, and deletes those of views that are gone. |
| `profile check` | Checks the configuration alone. |
| `init` | Creates a profile, optionally from a preset, pins what it takes from an installed library, and writes the views. Never overwrites a profile. |
| `new` | Scaffolds a document. |
| `status` | Changes the status of a document or an item. |
| `supersede` | Replaces a document by a successor. |
| `context` | What to read before editing given files, or for the changes since a base, and which diff rules will fire. |
| `rules`, `explain` | Lists every rule with its effective severity and where that comes from; explains one rule, or one type. |
| `graph` | Exports nodes, links, roles and code regions as versioned data or as a diagram. |
| `packs` | Lists the components that are available and those in use. |
| `pack test` | Runs a component's fixtures. |
| `baseline` | Records the adoption commit, or the known violations, and prunes entries that match nothing. |
| `waive` | Adds a waiver to the profile. |
| `report` | Counts nodes by type and status, code coverage, waivers by state (including those that expire within 30 days, or as many days as the run gives), known violations and used exemptions. Never fails because of what it counts. |
| `update` | Pins components from outside the repository, and fetches git sources. The only command that uses the network. |

**Editing commands.** `new`, `status`, `supersede` and `waive` write the parts of a document that rules check mechanically. Each adds no error to a check without a base, or refuses and changes nothing; only placeholders may be left to fill in. What only a check against a base can tell, such as the violations of a diff rule, is left to that check, so that a command works in the middle of a change. Errors that were there before do not stop it, so several can be fixed one by one. They change no more than they must: comments, order and text stay as they are. The first three regenerate the views they made stale and say which.

- `new` picks the next id, after the highest in use and with more digits when it needs them, or derives it from the title or the given fields, the place, the lifecycle's first status, the owner, given or else git's user name, and today's date, and fills in the template. It refuses, and names what is missing, when a required field or link is not given, an owned type gets no owner, a key is unknown or a link leads nowhere. It can be tried without writing.
- `status` refuses an unknown status, a step the lifecycle does not allow, a document whose status may no longer change, a derived status and a file of another tool.
- `supersede` creates the successor as `new` does, in the first status unless another one allowed for new documents is given, and links it to the old document. It marks the old document and moves every link to the successor. Links in finished nodes, in immutable documents and in files of another tool stay, as history, and are listed. A successor may not end in a final status other than superseded (section 8), so an unwanted replacement is reverted before it merges.
- `waive` refuses an unknown or locked rule, an unknown node or file, a missing reason, a date in the past and a waiver that exists already.

**Context** lists a document among the files, the nodes tagged in them, the documents of those items, and everything one link away in either direction, each with the reason it is listed. It warns that a document immutable at the base must be superseded, as the check judges it (section 9), gives the id of the next item in every listed document that holds items, and says for each diff rule what it will ask and which documents must change. Files that do not exist yet count as added.

**Explain** says what a rule asks, why and how to satisfy it, with its effective severity and where that comes from. For a type it gives the description, the place, the id, fields, sections, statuses and their steps, links with their meaning, and the rules that concern it. `context` says what matters for given files, `explain` what a rule or a type wants; both only read.

**Fixtures.** A fixture is a small repository together with the violations it must produce. It may have a base: the state before the change, and the commit message of the change. The component under test and its neighbours need no pin. A component passes when each of its fixtures produces exactly those violations.

**Output.** For people, one line per violation with place, severity, rule, message and hint, and a summary. For programs, the same as versioned structured data, and in a standard format that code hosts display, such as SARIF. There, a violation keeps its identity when lines move, and known and exempted ones are shown as suppressed, with the reason. A fix is offered as a command only when one bondstone command resolves the violation, so an agent can run it without interpreting prose. A command that refuses or cannot run says why, in structured data too when that was asked for.

**Outcome.** The exit status tells four cases apart, so that CI and agents can tell "the work is wrong" from "the checker could not run": everything is fine; violations were found or a command refused; the configuration is wrong; the environment is (no profile, no git history or no base for a run against a base, an unknown commit, an engine version the profile does not accept, a pinned component that is not available or differs).

## 12. Agents

Bondstone says what is true in a repository. How people and agents work is not its concern, so it ships no process and generates no instructions (D16). What an agent needs to know is in the configuration, where the checks take it from, and is shown when it is needed:

| What | Where it is written | When an agent sees it |
| --- | --- | --- |
| When to write a document of a type | The type's description | `explain` |
| How to write it well | The template's placeholders | `new` |
| When to use a link | The link's description | `explain` |
| How to satisfy a rule | The rule's hint, or a built-in check's explanation | `check`, `context`, `explain` |
| What concerns the files at hand | Code tags, links and diff rules | `context` |

Following a hint must not run into another rule. When a lifecycle spreads a step over two changes, the hint says so.

**One general skill** is shipped with bondstone. It names no method and repeats no rule of a repository, so it fits every profile. In a repository without one it helps to set it up: to choose a preset, to name managed folders and code, and to record what exists at adoption. Otherwise it says:

1. Before editing code or documents, run `context` for those files.
2. Create a document with `new`, never by hand. Items are headings that are added by hand, with the id that `context` gives.
3. Change a status with `status`. Replace a document that may no longer be edited with `supersede`.
4. Write links as ids, never as paths.
5. Tag the code that implements a node, and update that node's document when the code changes.
6. After editing documents by hand, run `gen`. Never edit generated files.
7. Before finishing, run `check` against the target branch and fix every error. Run the fix when one is offered, and `explain` a rule or a type that is unclear.
8. Never weaken the configuration to make a check pass, by an override or a waiver. Ask the user instead.
9. Never create or extend the list of known violations. Removing the fixed ones is allowed.
10. Never move a pin. That is for the user to decide.
11. Never add an exemption to a commit unless the user asked for one.

Process belongs to the tool that plans changes, and house rules to the repository's own agent instructions.

## 13. Adoption

| Situation | Tool |
| --- | --- |
| Old documents look new when compared with a base, so lifecycle checks misfire | Adoption commit |
| Existing documents break rules, and they will be fixed over time | Known violations |
| One deliberate exception that should stay for a while | Waiver |
| One change that does not affect the docs | Exemption (section 9) |

**Adoption commit.** The profile records the commit at which the repository adopted bondstone. A document that is not at the base but was there at adoption, with the same id, is compared with that version. This holds only when the base is older than that commit. The commit is one of the target branch, recorded after the adopting change was merged, because a squash merge drops the commits of a branch. The change that adopts bondstone is the one whose base has no profile; in it, statuses and immutability are not checked.

**Known violations (D5).** The first check in an old repository can report hundreds of errors. Fixing them first blocks adoption, lowering severities removes the gate for new work, and one waiver per violation buries the waivers that matter. Known violations put the problems on record and fail only new ones.

1. **Record.** One command records every current error and warning that may be known, and says how many it recorded, how many are new and how many could not be recorded.
2. **Identify.** An entry names the rule, the node or file, and the problem, such as the missing section or the target of the broken link. It holds no line numbers or counts, so edits elsewhere do not break the match. Violations that these do not tell apart are one entry.
3. **Match.** A matching violation is info, marked as known, and never fails. Any other violation fails, also in a document that has known ones.
4. **Shrink.** An entry that matches nothing is reported with the reason. Pruning removes such entries and never adds one.
5. **Never grow.** Against a base, new entries are an error, except in the change that adopts bondstone and, on nodes and files that the base has, for what this change newly adopts: a rule it adds, or raises to warn or error from info or ignore, or a component it adds or moves to another version. A deliberate reset records the list again, in a commit with the trailer that only this check accepts (section 9), where a reviewer sees it. An override would stay in the profile and keep the check off for later changes too.

Never known: violations of diff rules, anything about a change, the configuration, views, waivers, exemptions or the list itself, and rules that say so, where they are declared or where a preset locks them. A locked rule accepts known violations otherwise.

## 14. Integration

Bondstone judges results, whatever tool produced them. CI is the guarantee; everything earlier makes it green on the first try.

| Where | What runs | Strength |
| --- | --- | --- |
| Agent, before editing | Context | Guidance |
| Agent, before finishing | Check against the target branch | Guidance; fix until it passes |
| Agent stop hook | the same | Soft gate |
| Before a commit | Check | Soft gate |
| Before a push | Check against the target branch | Soft gate |
| CI on pull requests | Check against the branch the pull request goes to | Hard gate |

Bondstone installs no hooks; a repository sets them up itself. CI needs the full history, and restores pinned sources before it checks. Merging the target branch itself into another one, such as a production branch, is checked without a base: its changes were checked one by one when they came in, and as one change they would seem to skip statuses.

**Getting started.** The engine and the library each install with one command. The engine's package carries the general skill, and the library's package carries the companion next to its adapter, each in the form its tool installs. A README says how, how to set up a repository, how to install the skill and the companion, and shows examples of git hooks, an agent stop hook and CI. A reference describes the format of packs, bridges, adapters, presets, the profile and fixtures, for those who write their own.

**Tools that plan changes.** The rule that code changes update their living specs compares code with specs only, so it holds with any tool and needs no adapter. Three levels are possible. The workflow of section 16 uses all of them:

| Level | Needs | Gives |
| --- | --- | --- |
| Gate | Nothing | Every check except those about change records |
| Guidance | The tool is set up, by the team, to run `context` before and `check` after the work | Fewer failed checks |
| Change records | The `bug` pack, or an adapter | Rules about changes: a finished one delivered what it names, rests on no open decision, is part of a release |

**Spec Kit** is the first adapter (D14):

- A feature folder is one document, its spec, with the role *change*. Its id is the folder's name, such as `001-snooze-reminder`. The plan and the task list are companions.
- The status is derived: *implemented* when every task is ticked, else *planned* when there is a plan, else *specified*. *Implemented* counts as finished.
- The links are in the spec's frontmatter. A finished feature without them is reported by the bridge.
- Its companion is the workflow of [section 16](#16-how-bondstone-is-developed): a Spec Kit extension, which adds commands and hooks, and a Spec Kit preset, which changes existing commands and templates. It writes the links. The adapter works without it.

**Other tools** must fit the same shape. These differences are known and are why files of other tools are recognised by place and not checked further: OpenSpec writes specs without frontmatter, moves finished changes to an archive and has living specs of its own, which would take the role *living spec* in place of the `capability` pack. BMAD uses the frontmatter key `type` for itself, keeps a story's status in its plan and brings a decision record of its own.

## 15. The library

The engine ships no packs. The library is optional, has versions of its own, and uses nothing that a user's own packs cannot use (D11).

| Pack | What it holds | Generates |
| --- | --- | --- |
| `adr` | Decisions with context, decision and consequences: proposed → accepted or rejected; accepted → deprecated or superseded; deprecated → superseded. New ones are proposed or accepted. Owned, and immutable once decided, except for status and owner. An accepted decision records its alternatives (warn). | Decision log |
| `capability` | Capabilities, the living specs of what the system does today: draft → active → deprecated (or straight to deprecated). New ones are draft or active. Owned; has a short code, which the ids of its requirements carry; may depend on other capabilities; an active one has requirements. Requirements are items: planned → active → removed (or straight to removed), new ones planned or active, active by default, with normative wording and at least one scenario, tagged in code while active (warn). An active requirement belongs to an active capability. | Capability index, requirement list, what is designed but not built |
| `cli` | One reference document per command, with options, exit codes and examples: planned → experimental → stable → deprecated (or experimental → deprecated). New ones are planned or experimental. Every command that exists is tagged in code; a planned one is not (warn). A stable one documents its machine output. | Command reference |
| `release` | Versions with their highlights: planned → released. New ones are planned. A released one has a date and is immutable. | List of releases |
| `bug` | One short record per bug, with symptom and reproduction: open → fixed or rejected. New ones are open or fixed. *Fixed* counts as finished. A fixed or rejected one says the cause: was the spec silent, wrong or right? | Bug list |

| Bridge | Connects | Rules |
| --- | --- | --- |
| `adr-capability` | A capability is *constrained by* decisions | Only proposed or accepted decisions; an accepted decision constrains a capability (warn). Gives capabilities the role *living spec*. |
| `change-capability` | A change *modifies* capabilities and *delivers* requirements | A finished change delivers only requirements that are active and tagged, or removed, which is history and which a node rule cannot date; it modifies or delivers at least one node (warn); an unfinished one delivers no planned requirement that is already tagged (warn), so that what is built is activated; the change in which one becomes finished updates the capabilities it modifies (warn). |
| `change-adr` | A change is *decided by* decisions | A finished change rests on no proposed or rejected decision. Deprecated and superseded ones are history, whenever that happened. |
| `cli-capability` | A command *implements* capabilities | A stable command implements at least one capability, and only active ones. |
| `change-cli` | A change *delivers* commands | A finished change delivers only commands that are no longer planned; an unfinished one delivers no planned command that is already tagged (warn), so that what is built is moved on. |
| `bug-capability` | A bug takes the role *change* | Requires `change-capability`, whose *delivers* it uses. A fixed bug *delivers* the requirement that holds again. A fix adds the scenario that would have caught the bug: the change in which a bug becomes fixed changes that requirement's capability (can be exempted). |
| `release-change` | A release *includes* changes | A released version includes only finished changes; a finished change is in a release (warn). Its view is the changelog: per version, the features and bugs it includes. |

| Adapter | Reads | Generates |
| --- | --- | --- |
| `speckit` | Spec Kit features, as changes | Feature list |

| Preset | Contents |
| --- | --- |
| `starter` | `adr`, `capability`, `adr-capability`, and a traced diff rule: a change to code updates the living specs it implements. Can be exempted. |
| `starter-cli` | For command-line tools: `starter`, `cli`, `release`, `bug` and all bridges above, and two diff rules: a change to code comes with a changed change record, a feature or a bug (warn); a change to a command's code updates its reference (traced, warn). Both can be exempted, with the same trailer as `starter`'s rule. |

Rules are errors unless noted. Every rule of the library that can be exempted names the same trailer key, so one trailer exempts them all (scenario 14). Every bridge but `adr-capability`, `bug-capability` and `change-cli` also generates a view of what it connects. Every pack and bridge has a fixture that passes and fixtures that break its rules, with a base where a rule needs one; every preset and adapter has one that passes. The bridges named after changes work on the role *change*, so a new tool needs one adapter and nothing else. Because `bug` takes that role, `starter-cli` works without an adapter; an adapter adds features.

**Bondstone documents itself** with `starter-cli` and the Spec Kit adapter: its decisions are those of section 18, its capabilities are living specs whose requirements are tagged in its code, and every command has its reference document. It raises the two rules of `starter-cli` to errors. Once those specs exist, they win where they disagree with this document. After v1 it is kept as history and no longer updated.

## 16. How bondstone is developed

Bondstone is developed with its own packs from the start, and with Spec Kit. This workflow is the Spec Kit adapter's companion and fits any project that uses `starter-cli`.

### 16.1 Four jobs

```text
design ─► specify ─► plan ─► tasks ─► implement ─► finish ─┐
bug ────► fix + scenario ─────────────────────────► finish ─┴─► release
```

| Document | After design | After build | At release |
| --- | --- | --- | --- |
| Requirement | planned | active, tagged | |
| Decision | proposed | accepted | |
| Command | planned | experimental | stable, when the user says so |
| New capability | draft | active | |
| Feature | none yet | implemented, in the planned release | released with it |

- **Design** changes documents only. What is designed and not built is the backlog, and a view lists it.
- **Build** is a Spec Kit feature that delivers designed requirements.
- **A capability says what is true today.** So only new behaviour is designed ahead, as planned. A change to existing behaviour is designed and built in one change, with the design as its first commit.
- **A design can be merged on its own,** to be reviewed first, or together with its build.
- **A release is always planned.** Finished changes are listed in it as they are built. A new release cannot start as released, so `release` scaffolds the next one. A release changes no behaviour, so where it must change code, such as a version number, it carries the exemption trailer, which the user agreed to.
- **A bug** needs no feature. Its fix makes the spec sharper.
- **A refactoring** changes no behaviour and carries the exemption trailer, which the user agreed to.

The gate leads through the jobs: whoever forgets to accept a decision, to activate a requirement or to list a change in a release is told so, with the command that does it where there is one; a link, such as the one that lists a change in a release, is written by hand.

### 16.2 Commands

A Spec Kit extension adds one command per pack, and `finish`. They work like Spec Kit's own: they take a description, find out what is there, ask at most three questions that only the user can answer, write, check, and name the next step. A command whose pack the profile does not use says so and stops. How a document is written well is in its pack's template, not in the command.

| Command | Pack | Steps |
| --- | --- | --- |
| `design` | `capability` | Read the capabilities, decisions and commands concerned. Write new requirements with scenarios, as planned, in the capability they belong to or a new draft. Change an active requirement in place, where it stays active, since its code changes in the same change (section 16.1). Use `decide` for each choice and `cli` for each command the design needs. Never touch code. |
| `decide` | `adr` | Say whether the choice is worth recording: could a later reader understand it from the code alone? Look for decisions it replaces. Record it as proposed, link it, and accept it when the user agrees. Also runs after Spec Kit's plan, for the choices found there. |
| `cli` | `cli` | Write the command's reference before its code: synopsis, options, exit codes, examples, machine output. Keep names and behaviour consistent with the other commands. |
| `bug` | `bug` | Reproduce it with a failing test, or say that it was not reproduced. Record it. Find the requirement: was the spec silent, wrong or right? Add the scenario when it was silent; ask the user when it was wrong; ask for the trailer when it was right. Fix, then close the record. What turns out to be a wish goes to `design`. |
| `release` | `release` | Collect finished changes that no release includes, open bugs and waivers about to expire. Write highlights for users. Ask which commands become stable. Set the version where the code holds one, and ask the user for the trailer. Date and release, and scaffold the next planned release. |
| `finish` | any | See that every task is ticked. Where the profile has releases, list the change in the planned one, and scaffold it when there is none. Check against the target branch and follow the hints until nothing is left. Accept nothing and exempt nothing without the user. Also runs after Spec Kit's implement. |

A Spec Kit preset makes two changes:

- **`specify` starts a feature from a design.** Its spec holds the links, why, the ids of the requirements, what is out of scope and when it is done. It never repeats a requirement. When the behaviour is not designed yet, it says to run `design`.
- **The task list ends with the documents:** tag the code, move the statuses, update the references. `finish` is no task, because it runs after the last one is ticked.

Plan, tasks and implement are Spec Kit's own.

### 16.3 First steps

1. Make the principles of section 2 Spec Kit's constitution, so that every plan is checked against them.
2. Decide the format of packs, documents and fixtures. Write the packs, bridges and presets this workflow needs; they are files and need no engine.
3. Write the extension and the Spec Kit preset. There is no bondstone to call yet, so the commands read the packs' files and follow them by hand, and explain what the traits ask, such as an owner.
4. Record the decisions the format of packs rests on, as proposed. Every other decision of section 18 is recorded when the first capability that rests on it is designed, and accepted when that is built.
5. Build the engine capability by capability: `design` each one just before it is built, `check` first. From then on the repository checks itself. As commands arrive, the extension uses them instead of the files.

## 17. Acceptance

Bondstone v1 is done when these hold, as tests that keep running. Where a scenario names an agent, the test is a script that plays one: it reads only machine output, runs only the fixes offered, and writes by hand only what the scenario allows. No model runs in the tests.

**The example** is a solo habit tracker. It uses `adr`, `capability`, `adr-capability` and two local components: a discovery pack (an opportunity solution tree) and a bridge that hands a committed solution over to a capability. That shows that local packs are a complete setup and that packs compose (G3). In the discovery pack an opportunity serves an outcome, a solution addresses an opportunity and an experiment tests a solution. A committed solution has a concluded experiment and names the capability that realises it, and an active capability is realised by a committed solution. The example's profile also has a traced diff rule for its code, as a warning.

| Node | Status | Links |
| --- | --- | --- |
| ADR-001 Use Firebase for storage | superseded | |
| ADR-002 Store habits locally with SQLite | accepted | supersedes ADR-001 |
| ADR-003 Schedule reminders with local notifications | accepted | |
| CAP-habits Habit tracking | active | constrained by ADR-002 |
| REQ-HAB-001 Create a habit, REQ-HAB-002 Log a completion | active | tagged in the code for habits |
| CAP-reminders Habit reminders | active | depends on CAP-habits; constrained by ADR-002, ADR-003 |
| REQ-REM-001 Remind at the usual time, REQ-REM-002 Skip reminders for completed habits | active | tagged in the code for reminders |
| OUT-1 More users keep their habits for a week | active | |
| OPP-1 I forget to log my habits | pursuing | serves OUT-1 |
| OPP-2 I lose motivation after breaking a streak | open | serves OUT-1 |
| SOL-1 Smart reminders at the usual habit time | committed | addresses OPP-1; realised by CAP-reminders |
| SOL-2 Streak freeze | idea | addresses OPP-2 |
| EXP-1 Reminder prototype with ten users | concluded | tests SOL-1 |

Scenarios 1 to 6 run on the example. The others run on small repositories of their own unless they name one, so that the example stays as described here.

1. **Clean.** The example is checked without violations, and generating its views changes nothing. One waiver covers CAP-habits, which predates discovery; the test gives the date.
2. **Broken.** With SOL-2 pointing at an opportunity that does not exist and a tag for a requirement that does not exist, both are reported, besides the views that are now stale.
3. **Changed.** With an accepted decision edited as well, the check against the base reports that it is immutable, and code changed without its spec.
4. **An agent adds a feature,** "snooze a reminder", reading machine output only, running every offered fix, never inventing an id, and never writing a place, status or view by hand, except the new requirement's heading with the id that `context` gives, and its first status. The context of the reminder code lists its requirements, CAP-reminders and the immutable ADR-003, and says that CAP-reminders must change. The agent scaffolds ADR-004, adds a planned requirement and its tagged code, constrains CAP-reminders by ADR-004 and activates the requirement. Where a view is stale, the check offers the fix, and the next check passes.
5. **An agent forgets the spec,** and the check says which one to update.
6. **An agent replaces ADR-003** with the command, and the check passes.
7. **Own rules.** Bondstone's own repository passes its check, and a change to its source without a change record fails.
8. **Adoption.** A repository whose documents break a newly adopted rule passes, also against a base, after recording the known violations once, without editing a document. A new violation fails, and so does adding it to the list.
9. **Offline.** With pinned sources, everything but an update works without network, and content that differs from its pin is detected, in an installed library too.
10. **Repeatable.** Generating views twice changes nothing, and a scaffolded document has nothing to report but its placeholders.
11. **Any tool.** A repository on `starter-cli` passes without an adapter, and with the Spec Kit adapter and features in it. No other component and no engine code names Spec Kit.
12. **No dead end.** A finished change that rests on a proposed decision is reported. Accepting the decision in the same change, as the hint says, passes, also when the same change created it. Design and build pass as one change and as two.
13. **Nothing forgotten.** After a design is merged, a build that only adds tagged code and a finished feature is told to accept the decision, activate the requirement, move the command and list the feature in a release. Doing that passes.
14. **Bug.** With the two rules of `starter-cli` raised to errors, a fix without a record, without a cause or without a changed spec fails. With all three it passes. When the spec was right, one trailer exempts every rule that asks for a changed spec. A trailer on one commit that names no node does not exempt what another commit changed.
15. **Start statuses.** A new command cannot appear as stable, nor a new decision as superseded.
16. **Release.** A released version with an unfinished change or without a date fails, and so does a later edit. The changelog lists the features and bugs of each version.
17. **History stays valid.** After a decision that a finished feature rests on is superseded or deprecated, and after a requirement that it delivered is removed, the check passes without editing the feature. Deleting an accepted decision fails.
18. **Every kind of rule.** Each selector, requirement and kind of rule of section 7 has a test, also those the library does not use.
19. **Installation.** In a clean environment, the engine and the library install from their built packages, the skill and the companion install from those, `init` with `starter-cli` succeeds, and `check` passes.
20. **Fast.** On a generated repository with 1,000 documents and 10,000 code files, a check takes under 2 seconds without a base, and under 5 seconds against a base with 100 changed files, on the machine that runs the tests.

## 18. Decisions

A later change to one of these is a new decision that supersedes it.

| # | Decision | Why | Rejected |
| --- | --- | --- | --- |
| D1 | **All configuration is in one folder of the repository.** | It is easy to review and to protect with ownership rules. | Configuration files in the root: more visible, but local packs still need a folder. |
| D2 | **Severities are error, warn, info and ignore.** No value may be one that the configuration syntax can read as something else. | A bare `off`, for example, is a boolean in YAML. | Accepting such values and guessing their meaning. |
| D3 | **Presets share standards across repositories**: partial profiles that are extended, with severities in layers and rules that can be locked. | Copied profiles drift apart, and an organisation needs rules that cannot be loosened. | Named profiles inside packs: a pack would know what it is combined with. Copying profiles. |
| D4 | **A commit trailer exempts its commit, or the nodes it names, from a diff rule**, only where the rule opts in. | It sits in history next to the change, is visible in review, and is read offline, so local and CI results agree. | Waivers only: not tied to one change. A pull request label: needs the code host's API. An ignore comment: outlives the change. Trivial spec edits: the noise to avoid. |
| D5 | **Known violations may only shrink**, except for what is newly adopted, are identified without line numbers, and are shown as info. | A repository adopts bondstone in one commit and gates new work from there. | One waiver per violation: invented reasons and dates. Fixing everything first. |
| D6 | **Verify that changes are folded into living docs; do not merge them.** | The engine stays a checker. Merging needs a delta format for every type and makes bondstone a workflow engine. The quality of the fold depends on the author. | Delta files merged by a command. |
| D7 | **A type declares its ids and its place once**; everything else about them is derived. | Scaffolding and validation follow the same source, so a scaffolded document passes both checks. | Separate settings for format, pattern, folder and file name. |
| D8 | **Coverage depends on status**, and items can have a status. | A spec written before its code must not fail, or teams switch coverage off or write specs late. | Coverage per type only. |
| D9 | **Views include matrices and linked nodes as columns.** | Which rows relate to which columns is what people ask for when they review coverage. | Tables and trees of fields only. |
| D10 | **Components can come from git, and all from outside the repository are pinned and verified offline.** | Presets are of little use without a way to fetch them, a check must stay offline, and two machines must not differ because of an installed version. | Local folders and installed libraries only. Pins for git only. |
| D11 | **The library is separate and optional.** | The engine stays free of methods, and the two are versioned apart. | Packs bundled in the engine. |
| D12 | **Every document states its type**, and its place must match. Files of other tools are recognised by place alone. | A reader or a tool can tell what a document is without knowing the folder layout, and two types may share a folder. Another tool decides what its files contain and may use the same key for itself. | Place only: the document does not describe itself. Statement only: a mistyped key silently removes a file from every check. |
| D13 | **Links between repositories come after v1**; the exported graph is their foundation. | They should not be fixed before one repository's model has settled. | Aggregating exports in a portfolio repository now. |
| D14 | **Other tools are optional, and each is one adapter, Spec Kit first.** Links and rules about changes name the role *change*, never a tool. | Teams use different tools. Rules written for one would be repeated for the next: a pack, three bridges and a preset for each. | Packs, bridges and presets per tool. Spec Kit as a requirement. An own pack for changes first. |
| D15 | **The tool itself explains its rules and types.** | An explanation must be available wherever the tool is, and there must be one source. Built-in checks are therefore not documents. | A hand-written document as the source. |
| D16 | **One general skill is shipped, and the engine has no process.** Knowledge about types, links and rules is in their descriptions, templates and hints. | A skill for a pack or a preset cannot know a repository's overrides and would compete with the tool that owns the process. Text shown by the commands comes from the active configuration, so it cannot disagree with the gate. | A skill per preset or pack. Generated agent instructions. Guidance tied to stages of a process. Workflows generated for each tool. |
| D17 | **A new document may have any status its type allows for new ones**, and a decision may be accepted in the change that proposes it. | The review of the change is the review. Starting in one fixed status needs a second change only to move statuses, and a finished feature with a new decision could not pass in one. | One first status for every new document. No check of new documents: a command could appear as stable. |
| D18 | **A bug is a small change record, and its fix adds the scenario that would have caught it.** | A fix should not cost a feature, and each one should leave the spec sharper. | A feature per fix. Spec Kit's bug extension: three reports per bug that know no requirement. Bugs only in an issue tracker. |
| D19 | **Behaviour is written once, in the capability.** Features name requirements; new behaviour is designed ahead as planned, changed behaviour together with its code. | Two texts about one behaviour drift apart, and a capability must say what is true today. | Requirements in the feature's spec, copied into the capability later. Planned texts for existing requirements. |
| D20 | **The base is read with the current configuration.** Only known violations also read the base's own, to tell what a change newly adopts. | A change to the rules is reviewed like code and applies to the change that makes it, as an override does. Reading the base with its own configuration needs the components and the engine it was written for, and a change that renames a status could never pass. | The base's own configuration for every check. |
