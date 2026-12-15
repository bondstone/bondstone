---
id: CMD-graph
type: command
title: graph
status: experimental
summary: Exports the nodes, links, roles and code regions of the repository, or of the part around given nodes, as an outline, as versioned data or as a Mermaid diagram.
implements: [CAP-graph, CAP-output]
---
## Synopsis

```text
bondstone graph [<id>...] [--depth <n>] [--format text|json|mermaid] [--date YYYY-MM-DD] [-C <dir>]
```

Exports the graph that `bondstone check` reads: every node with its id, type, title, status, file, the document and heading line of an item, the roles of its type, its owner and fields; every link that a node writes, once per target, a link to an id that names no node included and marked as broken; and every code tag in the files that the profile's `code` names, with the line of the tag, the first and last line of its region, and the ids it names as written. Nodes come in the natural order of their ids, in which `ADR-999` comes before `ADR-1000`; links in the order of their nodes, then of the links' full names, then of their targets; tags in the order of their files and lines. Given ids, it exports only the nodes they name, those within `--depth` steps of them, a step following a link either way or going between an item and its document, the links and broken links among them, and the tags that name them.

First checks the configuration as `bondstone profile check` does, waivers included, and stops there when it is wrong. Reads documents, files of other tools and code as `bondstone check` does, whatever their line endings, byte-order mark or, for code, encoding, and writes the same bytes for a copy with CRLF line endings and a byte-order mark as for one without. It writes UTF-8 in every format: a byte of a path that is not UTF-8 is written as U+FFFD. Only reads: it runs no rule and reports no problem of the documents or the code, writes no file and no view and needs no network, so whatever the graph holds, it fails nothing.

In text it writes a line for each node, `<id> <title> (<type>, <status>) in <file>[:<line>]`, with `(<type>)` for a node without a status, followed by indented lines `role <role>`, `<link> <target>`, with ` (no such node)` after a broken target, and `tagged in <file>:<start>[-<end>]`; then the problems of the configuration; then `Nodes: <n>, links: <m>, code tags: <k>.` A line break in a title is written as a space.

## Options

- `<id>...`: the nodes to export the part around, by their ids, each taken once. Without ids, the whole graph is exported. An id that names no node is refused.
- `--depth <n>`: with ids only, how many steps from them a node may lie and still be exported, a whole number from 0; 1 by default, and 0 for only the nodes named. Any other value writes `bondstone: --depth takes a number of steps, and was given "<value>"`, and `--depth` without ids `bondstone: --depth is given only with ids`, each followed by `Hint: graph takes ids, --depth <n> with ids, --format text|json|mermaid, --date YYYY-MM-DD and -C <dir>.`, to standard error, with exit status 3.
- `--format text|json|mermaid`: how the graph is written. `text`, the default, for people; `json`, one JSON object for programs, as *Machine output* describes; `mermaid`, a Mermaid flowchart, as *Diagram* below describes. With `mermaid`, standard output holds only the flowchart: the problems of the configuration, warnings included, and a refusal go to standard error, in text, with the summary line only when the configuration is wrong.
- `--date YYYY-MM-DD`: the date of the run, which decides whether a waiver of a problem of the configuration has expired, and so whether `graph` reports that problem; a waiver holds up to and including its `until`. Without it, today's date in UTC counts, whatever the time zone of the machine. A run that repeats an earlier one gives the date, and then writes the same bytes. The same option as for `profile check`.
- `-C <dir>`: run as if bondstone had started in `<dir>`. The same option as for every command.

## Exit codes

- `0`: the graph was written, whatever it holds: broken links, documents that cannot be loaded and other violations do not fail it.
- `1`: refused, and nothing exported: an id names no node.
- `2`: the configuration is wrong: at least one `config.invalid` error, which is reported instead of the graph.
- `3`: the command could not run: the command line cannot be parsed, as when `--depth` is no whole number from 0 or is given without ids, or `--format` names no format of `graph`; `--date` is not a valid date; the folder is in no git working tree, `.bondstone/profile.yaml` is missing there, the profile's `engine` range does not accept the running engine, or a pinned component is not installed or fetched as it is pinned.

## Examples

See the whole graph of a small repository:

```text
$ bondstone graph
ADR-001 Use Firebase (adr/adr, superseded) in docs/adr/ADR-001-use-firebase.md
ADR-002 Store habits locally (adr/adr, accepted) in docs/adr/ADR-002-store-habits-locally.md
  supersedes ADR-001
CAP-habits Habit tracking (capability/capability, active) in docs/capabilities/CAP-habits.md
  role living-spec
  constrained-by ADR-002
  constrained-by ADR-009 (no such node)
REQ-HAB-001 Create a habit (capability/requirement, active) in docs/capabilities/CAP-habits.md:15
  tagged in src/habits.py:2-3
REQ-HAB-002 Log a completion (capability/requirement, planned) in docs/capabilities/CAP-habits.md:21
Nodes: 5, links: 3, code tags: 1.
```

Draw what lies around a capability, to paste into a pull request or a Markdown file inside a `mermaid` code block:

```text
$ bondstone graph CAP-habits --format mermaid
flowchart LR
    n1["ADR-002: Store habits locally<br/>adr/adr, accepted"]
    n2["CAP-habits: Habit tracking<br/>capability/capability, active"]
    n3["REQ-HAB-001: Create a habit<br/>capability/requirement, active"]
    n4["REQ-HAB-002: Log a completion<br/>capability/requirement, planned"]
    m1["ADR-009"]:::missing
    f1[["src/habits.py"]]
    n2 -->|constrained-by| n1
    n2 -->|constrained-by| m1
    n2 -.- n3
    n2 -.- n4
    f1 -.-> n3
    classDef missing stroke-dasharray: 4 4
```

Export the graph for a program, such as a portal that gathers the exports of several repositories:

```text
$ bondstone graph --format json > graph.json
```

## Diagram

`--format mermaid` writes the line `flowchart LR`, then, each indented by four spaces: `n<k>["<id>: <title><br/><type>, <status>"]` for the k-th node, with `<type>` alone for a node without a status; `m<k>["<id>"]:::missing` for the k-th target of a broken link, in the natural order of ids; `f<k>[["<file>"]]` for the k-th code file, in the order of the paths, that holds a region that covers code and names a node that is exported; `<from> -->|<link>| <to>` for each link, by its short name; `<document> -.- <item>` for each item whose document is exported; `<file> -.-> <node>` for each such file and each node its regions name; and, when a target is broken, `classDef missing stroke-dasharray: 4 4`. Keys follow the order of the ids, so adding a node renumbers those after it (ADR-073). In a label, `#` is written `#35;`, `"` `#quot;`, `<` `#lt;` and `>` `#gt;`, and a line break as a space.

## Machine output

`--format json` writes one JSON object to standard output, in UTF-8, ending in LF, indented by two spaces, with its keys in the order of the table:

| Field | Meaning |
| --- | --- |
| `version` | The version of this shape, the integer `1`. A field may be added without changing it; removing or changing one raises it. |
| `command` | `"graph"`. |
| `outcome` | `"ok"`, `"violations"` (the command refused), `"configuration"` or `"environment"`, matching the exit statuses 0 to 3. |
| `diagnostics` | The problems of the configuration, as `profile check` gives them; an empty list when it is valid. |
| `summary` | The counts `errors`, `warnings` and `infos` of `diagnostics`. |
| `graph` | `null` when the configuration is wrong or the command refused. Else `select`: `{"ids", "depth"}`, the ids given, each once, in the natural order of ids, or `null` without ids; `nodes`: a list of `{"id", "type", "title", "status", "file", "document", "line", "roles", "fields"}`, where `type` is the full name, `status` is `null` for a type without one, `document` and `line` are the document and the heading line of an item and `null` for a document, `roles` is a list in the order of the names, and `fields` an object of `owner` and the fields the type declares and the node writes, in that order, each as its text as written or a list of texts; `links`: a list of `{"from", "link", "inverse", "to", "broken"}`, where `link` is the full name and `broken` is `true` when `to` names no node; `regions`: a list of `{"file", "line", "start", "end", "nodes"}`, where `line` is that of the tag, `start` and `end` are the first and last line of its region, both `null` when it covers no code, and `nodes` the ids it names as written. |
| `refused` | Only when the command refused: `message` and `hint`. |
| `error` | Only when the outcome is `"environment"`: `message` and `hint`. |

```json
{
  "version": 1,
  "command": "graph",
  "outcome": "ok",
  "diagnostics": [],
  "summary": {
    "errors": 0,
    "warnings": 0,
    "infos": 0
  },
  "graph": {
    "select": null,
    "nodes": [
      {
        "id": "ADR-002",
        "type": "adr/adr",
        "title": "Store habits locally",
        "status": "accepted",
        "file": "docs/adr/ADR-002-store-habits-locally.md",
        "document": null,
        "line": null,
        "roles": [],
        "fields": {
          "owner": "sam",
          "date": "2026-02-01"
        }
      },
      {
        "id": "REQ-HAB-001",
        "type": "capability/requirement",
        "title": "Create a habit",
        "status": "active",
        "file": "docs/capabilities/CAP-habits.md",
        "document": "CAP-habits",
        "line": 15,
        "roles": [],
        "fields": {}
      }
    ],
    "links": [
      {
        "from": "CAP-habits",
        "link": "adr-capability/constrained-by",
        "inverse": "constrains",
        "to": "ADR-009",
        "broken": true
      }
    ],
    "regions": [
      {
        "file": "src/habits.py",
        "line": 1,
        "start": 2,
        "end": 3,
        "nodes": [
          "REQ-HAB-001"
        ]
      }
    ]
  }
}
```

The example shows one entry of each kind; a real export lists every one. When the command line cannot be parsed, nothing is written to standard output, and the message goes to standard error.
