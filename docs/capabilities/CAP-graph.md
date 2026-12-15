---
id: CAP-graph
type: capability
title: Export of the graph
status: active
owner: Adam Dworzyński
code: GRA
depends-on: [CAP-configuration, CAP-documents, CAP-adapters, CAP-code, CAP-output]
constrained-by: [ADR-072, ADR-073, ADR-025, ADR-035]
---
## Purpose

`bondstone graph` exports the model that a repository's documents and code make: its nodes with their types, statuses, fields and roles, the links between them, and the code tags with the lines they cover. Programs read it as versioned data, to build a portal or a report across repositories without parsing documents themselves; people read it as an outline, or as a Mermaid diagram that a code host renders, of the whole graph or of the part around the nodes they care about. It exports the graph as the check reads it, broken links included, and fails on nothing that the graph holds.

## Requirements

### REQ-GRA-001: Export the nodes of the graph

status: active

`bondstone graph` SHALL check the configuration as `bondstone profile check` does, and export nothing while it has an error; otherwise it SHALL read the documents, the files of other tools and the code tags as `bondstone check` does, and export every node that has an id, in the natural order of the ids, in which a run of digits counts as a number, and then of their files: its id; its type, by its full name; its title; its status, the default of its type for an item that writes none, or none when its type has neither a lifecycle nor a derived status; its file, relative to the root of the repository with `/` between folders; for an item, the id of its document and the line of its heading; the roles of its type, in the order of their names; and its `owner` and each field that its type declares and the node writes, in that order, each as its text as written, or as a list of texts when it is written as a list.

A document that cannot be loaded is no node and is not exported, and neither is a node without an id, since nothing can name it.

#### Scenario: Nodes as data

- GIVEN a repository with `packs: [adr@^1.0, capability@^1.0]`, `bridges: [adr-capability@^1.0]` and `code: {include: ["src/**"]}`, the library of this repository installed, and pins that `bondstone update` wrote; the decisions `ADR-001` *Use Firebase*, superseded, and `ADR-002` *Store habits locally*, accepted, owned by `sam`, dated 2026-02-01, in `docs/adr/ADR-002-store-habits-locally.md`, which supersedes `ADR-001`; the active capability `CAP-habits` *Habit tracking*, owned by `sam`, with `code: HAB`, constrained by `ADR-002`, whose requirements are `REQ-HAB-001` *Create a habit*, which writes no status, under a heading on line 15, and `REQ-HAB-002` *Log a completion*, planned, under a heading on line 21; and `src/habits.py`, whose line 1 is a tag that names `REQ-HAB-001` and whose lines 2 and 3 are a function
- WHEN `bondstone graph --format json` runs
- THEN `graph.nodes` holds `ADR-001`, `ADR-002`, `CAP-habits`, `REQ-HAB-001` and `REQ-HAB-002`, in this order; `ADR-002` is `{"id": "ADR-002", "type": "adr/adr", "title": "Store habits locally", "status": "accepted", "file": "docs/adr/ADR-002-store-habits-locally.md", "document": null, "line": null, "roles": [], "fields": {"owner": "sam", "date": "2026-02-01"}}`; `CAP-habits` has `roles` `["living-spec"]` and `fields` `{"owner": "sam", "code": "HAB"}`; `REQ-HAB-001` has `type` `"capability/requirement"`, `status` `"active"`, `file` `"docs/capabilities/CAP-habits.md"`, `document` `"CAP-habits"`, `line` 15 and `fields` `{}`; and the exit status is 0

#### Scenario: Natural order

- GIVEN the repository of *Nodes as data*, with the decisions `ADR-999` and `ADR-1000` added
- WHEN `bondstone graph --format json` runs
- THEN `ADR-999` comes before `ADR-1000`, and both after `ADR-002`

#### Scenario: Files of other tools

- GIVEN the repository of *Nodes as data*, with `adapters: [speckit@^1.0]` and a feature `specs/001-snooze/` whose `spec.md` has the heading `# Feature Specification: Snooze` and which has a `plan.md`
- WHEN `bondstone graph --format json` runs
- THEN `graph.nodes` holds `{"id": "001-snooze", "type": "speckit/feature", "title": "Snooze", "status": "planned", "file": "specs/001-snooze/spec.md", "document": null, "line": null, "roles": ["change"], "fields": {}}`, before `ADR-001`

#### Scenario: A document that cannot be loaded

- GIVEN the repository of *Nodes as data*, with a file `docs/adr/ADR-003-x.md` that has no frontmatter
- WHEN `bondstone graph --format json` runs
- THEN no node has the file `docs/adr/ADR-003-x.md`, `diagnostics` is empty, and the exit status is 0

#### Scenario: A wrong configuration

- GIVEN the repository of *Nodes as data*, whose pack `adr`, copied into `.bondstone/packs/adr/`, has an unknown key
- WHEN `bondstone graph --format json` runs
- THEN `diagnostics` holds the `config.invalid` error, `outcome` is `"configuration"`, `graph` is `null`, and the exit status is 2

#### Scenario: CRLF and a byte-order mark in documents

- GIVEN a copy of the repository of *Nodes as data* whose documents have CRLF line endings and a byte-order mark
- WHEN `bondstone graph --format json` runs
- THEN `REQ-HAB-001` has `line` 15 and `REQ-HAB-002` `line` 21, and every title and field is the same as in the repository with LF line endings, without a CR or a byte-order mark

### REQ-GRA-002: Export the links

status: active

`bondstone graph` SHALL export each link that a node writes, once for each target it names, however often it names it: the id of the node; the link, by its full name; the link's inverse; and the id of the target as written, marked as broken when it names no node; in the order of the nodes, then of the full names of the links, then of the targets in the natural order of ids.

A broken link stays in the export, as it stays in the graph, so that a program that gathers the exports of several repositories can resolve it in another one.

#### Scenario: Links as data

- GIVEN the repository of *Nodes as data* of REQ-GRA-001
- WHEN `bondstone graph --format json` runs
- THEN `graph.links` is `[{"from": "ADR-002", "link": "adr/supersedes", "inverse": "superseded-by", "to": "ADR-001", "broken": false}, {"from": "CAP-habits", "link": "adr-capability/constrained-by", "inverse": "constrains", "to": "ADR-002", "broken": false}]`

#### Scenario: A broken link stays

- GIVEN the repository of *Nodes as data* of REQ-GRA-001, where `CAP-habits` is constrained by `[ADR-009, ADR-002, ADR-002]`
- WHEN `bondstone graph --format json` runs
- THEN `graph.links` holds, from `CAP-habits`, the link to `ADR-002` with `broken` `false` and then the link to `ADR-009` with `broken` `true`, each once; `diagnostics` is empty; and the exit status is 0

### REQ-GRA-003: Export the code regions

status: active

`bondstone graph` SHALL export each code tag in the files that the profile's `code` names, as `bondstone check` reads them: its file; the line of the tag; the first and the last line of its region, or none when it covers no code; and the ids it names, as written, each once, in the order written, whether they name a node or not; in the order of the files, byte by byte, and then of the lines.

#### Scenario: Regions as data

- GIVEN the repository of *Nodes as data* of REQ-GRA-001
- WHEN `bondstone graph --format json` runs
- THEN `graph.regions` is `[{"file": "src/habits.py", "line": 1, "start": 2, "end": 3, "nodes": ["REQ-HAB-001"]}]`

#### Scenario: A group, a tag that names nothing and a tag without code

- GIVEN the repository of *Nodes as data* of REQ-GRA-001, with a file `src/log.py` whose lines are `# bondstone: REQ-HAB-002`, `# bondstone: REQ-HAB-009, REQ-HAB-002`, `def log(): pass`, a blank line and `# bondstone: REQ-HAB-001`
- WHEN `bondstone graph --format json` runs
- THEN `graph.regions` holds, after the region of `src/habits.py`, `{"file": "src/log.py", "line": 1, "start": 3, "end": 3, "nodes": ["REQ-HAB-002"]}`, `{"file": "src/log.py", "line": 2, "start": 3, "end": 3, "nodes": ["REQ-HAB-009", "REQ-HAB-002"]}` and `{"file": "src/log.py", "line": 5, "start": null, "end": null, "nodes": ["REQ-HAB-001"]}`; and the exit status is 0

#### Scenario: CRLF, a byte-order mark and another encoding in code

- GIVEN the repository of *Nodes as data* of REQ-GRA-001, whose `src/habits.py` has CRLF line endings and a byte-order mark, and a file `src/names.py` in Latin-1 with CRLF line endings, whose line 1 is a comment `# Größe`, line 2 a tag that names `REQ-HAB-002` and line 3 code
- WHEN `bondstone graph --format json` runs
- THEN the region of `src/habits.py` has `line` 1, `start` 2 and `end` 3, and that of `src/names.py` `line` 2, `start` 3 and `end` 3

### REQ-GRA-004: Export the part around given nodes

status: active

Given ids, `bondstone graph <id>...` SHALL export only the nodes they name and every node that lies within `--depth` steps of them, 1 by default, where a step follows a link from or to a node, or goes from an item to its document or from a document to its items; of the links, only those between two exported nodes and the broken links of exported nodes; and of the code tags, only those that name an exported node. It SHALL refuse, export nothing and say so when an id names no node, and SHALL take `--depth` only with ids and only as a whole number from 0.

A diagram of a whole repository is rarely readable; the part around a capability, a decision or a feature is what a person asks about.

#### Scenario: Around a capability

- GIVEN the repository of *Nodes as data* of REQ-GRA-001
- WHEN `bondstone graph CAP-habits --format json` runs
- THEN `graph.select` is `{"ids": ["CAP-habits"], "depth": 1}`; `graph.nodes` holds `ADR-002`, `CAP-habits`, `REQ-HAB-001` and `REQ-HAB-002`, and not `ADR-001`, which lies two steps away; `graph.links` holds only the link `constrained-by` from `CAP-habits`; `graph.regions` holds the region of `src/habits.py`; and without ids, `graph.select` is `null`

#### Scenario: Deeper, and only the nodes named

- GIVEN the repository of *Nodes as data* of REQ-GRA-001
- WHEN `bondstone graph CAP-habits --depth 2 --format json` runs, and then `bondstone graph CAP-habits ADR-001 --depth 0 --format json`
- THEN the first also holds `ADR-001` and the link `supersedes` from `ADR-002`; the second holds only the nodes `ADR-001` and `CAP-habits`, no link and no region

#### Scenario: An id that names no node

- GIVEN the repository of *Nodes as data* of REQ-GRA-001
- WHEN `bondstone graph CAP-nothing` runs, and again with `--format json`
- THEN the first writes to standard error that `CAP-nothing` names no node, with a hint; the second writes `outcome` `"violations"`, `graph` `null` and `refused` with that `message` and `hint`; and the exit status of each is 1

#### Scenario: A depth that is no number, or without ids

- GIVEN any repository
- WHEN `bondstone graph CAP-habits --depth far` runs, and then `bondstone graph --depth 2`
- THEN standard error says that `--depth` takes a number of steps for the first, and that it is given only with ids for the second, and the exit status of each is 3

### REQ-GRA-005: Write the graph as text

status: active

Without `--format`, or with `--format text`, `bondstone graph` SHALL write a line for each exported node, `<id> <title> (<type>, <status>) in <file>`, with `(<type>)` for a node without a status and `<file>:<line>` for an item, followed by an indented line `  role <role>` for each of its roles, `  <link> <target>` for each link it writes, by the link's short name and with ` (no such node)` after a broken target, and `  tagged in <file>:<start>-<end>` for each region that covers code and names it, or `<file>:<start>` for a region of one line; then the problems of the configuration; and then the line `Nodes: <n>, links: <m>, code tags: <k>.` A line break in a title is written as a space.

#### Scenario: The outline

- GIVEN the repository of *Nodes as data* of REQ-GRA-001, whose `ADR-001` lies in `docs/adr/ADR-001-use-firebase.md`
- WHEN `bondstone graph` runs
- THEN it writes exactly:

  ```text
  ADR-001 Use Firebase (adr/adr, superseded) in docs/adr/ADR-001-use-firebase.md
  ADR-002 Store habits locally (adr/adr, accepted) in docs/adr/ADR-002-store-habits-locally.md
    supersedes ADR-001
  CAP-habits Habit tracking (capability/capability, active) in docs/capabilities/CAP-habits.md
    role living-spec
    constrained-by ADR-002
  REQ-HAB-001 Create a habit (capability/requirement, active) in docs/capabilities/CAP-habits.md:15
    tagged in src/habits.py:2-3
  REQ-HAB-002 Log a completion (capability/requirement, planned) in docs/capabilities/CAP-habits.md:21
  Nodes: 5, links: 2, code tags: 1.
  ```

- AND the exit status is 0

#### Scenario: A broken link and a title over two lines

- GIVEN the repository of *A broken link stays* of REQ-GRA-002, where the title of `ADR-002` is written as a literal YAML block, `|-`, over the two lines `Store habits` and `locally`
- WHEN `bondstone graph` runs
- THEN the lines of `CAP-habits` hold `  constrained-by ADR-002` and then `  constrained-by ADR-009 (no such node)`, and the line of `ADR-002` starts `ADR-002 Store habits locally (`

### REQ-GRA-006: Give programs the graph as data

status: active

With `--format json`, `bondstone graph` SHALL write one JSON object as REQ-OUT-002 says, with `command` `"graph"`, `diagnostics`, the problems of the configuration as `bondstone profile check` gives them, and `graph`, `null` when the configuration is wrong or the command refused, else an object with `select`, the ids given, each once in the natural order of ids, and `depth`, or `null` without ids; `nodes`, each with `id`, `type`, `title`, `status`, `file`, `document`, `line`, `roles` and `fields`; `links`, each with `from`, `link`, `inverse`, `to` and `broken`; and `regions`, each with `file`, `line`, `start`, `end` and `nodes`; in the orders of REQ-GRA-001 to REQ-GRA-003, with `null` for what a node or a region does not have.

A field is only added to this shape while `version` stays the same, so that programs that read the export keep working; removing or changing one raises `version`.

#### Scenario: As data

- GIVEN the repository of *Nodes as data* of REQ-GRA-001
- WHEN `bondstone graph --format json` runs
- THEN standard output parses as one object with `version` 1, `command` `"graph"`, `outcome` `"ok"`, an empty `diagnostics`, `summary` `{"errors": 0, "warnings": 0, "infos": 0}` and `graph` with `select`, `nodes`, `links` and `regions`, in this order

#### Scenario: Text and data agree

- GIVEN the repository of *Nodes as data* of REQ-GRA-001
- WHEN `bondstone graph` runs with and without `--format json`
- THEN the data has the nodes of the text output in the same order, each with the same roles and the same links in the same order, and as many regions as the text counts code tags

### REQ-GRA-007: Draw the graph as a Mermaid flowchart

status: active

With `--format mermaid`, `bondstone graph` SHALL write a Mermaid flowchart: the line `flowchart LR`; then, each indented by four spaces, a line `n<k>["<id>: <title><br/><type>, <status>"]` for the k-th exported node, with `<type>` alone for a node without a status; a line `m<k>["<id>"]:::missing` for the k-th target of a broken link, in the natural order of ids, each once; a line `f<k>[["<file>"]]` for the k-th file, in the order of the paths, that holds a region that covers code and names an exported node; a line `<from> -->|<link>| <to>` for each exported link, by the link's short name; a line `<document> -.- <item>` for each exported item whose document is exported; a line `<file> -.-> <node>` for each such file and each exported node that its regions name, in the order of the files and then of the nodes; and, when a target is broken, the line `classDef missing stroke-dasharray: 4 4`. In a label, `#` SHALL be written `#35;`, `"` `#quot;`, `<` `#lt;` and `>` `#gt;`, and a line break as a space. The problems of the configuration, warnings included, SHALL go to standard error, in text, and the summary line with them only when the configuration is wrong; with a wrong configuration, or when it refuses, it SHALL write nothing to standard output, and what is wrong to standard error, in text.

#### Scenario: The diagram

- GIVEN the repository of *Nodes as data* of REQ-GRA-001
- WHEN `bondstone graph --format mermaid` runs
- THEN it writes exactly:

  ```text
  flowchart LR
      n1["ADR-001: Use Firebase<br/>adr/adr, superseded"]
      n2["ADR-002: Store habits locally<br/>adr/adr, accepted"]
      n3["CAP-habits: Habit tracking<br/>capability/capability, active"]
      n4["REQ-HAB-001: Create a habit<br/>capability/requirement, active"]
      n5["REQ-HAB-002: Log a completion<br/>capability/requirement, planned"]
      f1[["src/habits.py"]]
      n2 -->|supersedes| n1
      n3 -->|constrained-by| n2
      n3 -.- n4
      n3 -.- n5
      f1 -.-> n4
  ```

- AND the exit status is 0

#### Scenario: A broken link and characters of Mermaid

- GIVEN the repository of *A broken link stays* of REQ-GRA-002, where the title of `CAP-habits` is `Habits "#1" <core>`
- WHEN `bondstone graph --format mermaid` runs
- THEN the line of `CAP-habits` is `    n3["CAP-habits: Habits #quot;#35;1#quot; #lt;core#gt;<br/>capability/capability, active"]`; it holds the lines `    m1["ADR-009"]:::missing` and `    n3 -->|constrained-by| m1`; and its last line is `    classDef missing stroke-dasharray: 4 4`

#### Scenario: Around one node

- GIVEN the repository of *Nodes as data* of REQ-GRA-001
- WHEN `bondstone graph REQ-HAB-001 --format mermaid` runs
- THEN it draws `CAP-habits` as `n1`, `REQ-HAB-001` as `n2` and `src/habits.py` as `f1`, with the lines `n1 -.- n2` and `f1 -.-> n2`, and nothing of `REQ-HAB-002` and `ADR-002`, which lie two steps away

#### Scenario: A wrong configuration

- GIVEN the repository of *A wrong configuration* of REQ-GRA-001
- WHEN `bondstone graph --format mermaid` runs
- THEN standard output is empty, standard error holds the line of the `config.invalid` error and the summary line, and the exit status is 2

### REQ-GRA-008: Fail on nothing the graph holds, and change nothing

status: active

`bondstone graph` SHALL end with exit status 0 whatever the graph holds, broken links, documents that cannot be loaded and other violations included, 1 when it refuses an id, 2 when the configuration is wrong and 3 when the environment is, as REQ-OUT-004 says; it SHALL report no problem but those of the configuration, run no rule, write no file, view included, and use no network.

The export shows the graph as it is, so that it helps to find what is wrong; whether it passes is for `bondstone check` to say.

#### Scenario: Violations do not fail it

- GIVEN the repository of *Nodes as data* of REQ-GRA-001, where `ADR-002` has no section Consequences and a placeholder, `CAP-habits` is constrained by `ADR-009`, which does not exist, a tag in a new file `src/log.py` names `REQ-HAB-009`, and every view is missing
- WHEN `bondstone graph` runs, and then `git status --porcelain`
- THEN it lists every node and link and the region of `src/habits.py`, reports no problem, and ends with exit status 0; and `git status --porcelain` lists only what it listed before

### REQ-GRA-009: Export the same bytes in every run

status: active

`bondstone graph` SHALL write the same bytes, in every format, for a repository whose documents, configuration and code have CRLF line endings or a byte-order mark as for its copy with LF line endings and none, and on every platform and in every run on the same date; it SHALL write UTF-8, without a byte-order mark, with every line ending in LF and every path with `/` between folders, and each byte of a path that is not UTF-8 as U+FFFD, in every format alike. It SHALL take `--date YYYY-MM-DD`, the date at which it judges whether a waiver of a problem of the configuration has expired, as `bondstone profile check` does, and without it today's date in UTC.

A waiver can hide a problem of the configuration until a date, so the date decides what `graph` reports, as it does for the check; a run that repeats an earlier one gives the date.

#### Scenario: CRLF and a byte-order mark

- GIVEN two copies of the repository of *Nodes as data* of REQ-GRA-001, one whose profile, documents and code have LF line endings and no byte-order mark, the other whose profile, documents and code have CRLF line endings and a byte-order mark
- WHEN `bondstone graph`, `bondstone graph --format json` and `bondstone graph --format mermaid` run in each
- THEN each format writes the same bytes in both copies, and no output holds a CR or a byte-order mark

#### Scenario: Every platform

- GIVEN the repository of *Nodes as data* of REQ-GRA-001
- WHEN `bondstone graph --format json` runs twice, on Linux, macOS and Windows
- THEN all outputs are identical byte for byte, and every `file` uses `/`

#### Scenario: A given date

- GIVEN the repository of *Nodes as data* of REQ-GRA-001, whose profile has no bridge and a waiver of `config.unconnected` on the file `.bondstone/profile.yaml` until 2027-06-30
- WHEN `bondstone graph --date 2027-06-30 --format json` runs twice, and then `bondstone graph --date 2027-07-01 --format json` and `bondstone graph --date 2027-07-01`
- THEN the first two write the same bytes, with an empty `diagnostics`; the third has the `config.unconnected` warning in `diagnostics` and `outcome` `"ok"`; the fourth writes the line of that warning before the line `Nodes: 5, links: 1, code tags: 1.`; and the exit status of each is 0
