# Data model: Graph

What each package gains. The shape of the JSON is CMD-graph's *Machine output*; this file names the Go types that hold it and where each value comes from ([research.md](research.md) R7).

## `internal/diag` (`graph.go`)

```text
GraphPart            on Report.Graph, set on every report of graph (R6)
  Export  *GraphExport   nil when the configuration is wrong, the command refused, or the environment is wrong
  Refused *EnvError      message and hint of a refusal, or nil

GraphExport
  Select  *GraphSelect   nil without ids
  Nodes   []GraphNode
  Links   []GraphLink
  Regions []GraphRegion

GraphSelect     IDs []string (each once, natural order); Depth int
GraphNode       ID, Type, Title string; Status *string; File string; Document *string; Line *int;
                Roles []string; Fields Object (owner, then the declared fields in order; value string or []string)
GraphLink       From, Link, Inverse, To string; Short string (not in JSON: the link's name for text and Mermaid); Broken bool
GraphRegion     File string; Line int; Start, End *int (both nil when the tag covers no code); Nodes []string
```

`Roles`, `Nodes` and the lists of `GraphExport` are written as `[]` when empty, never `null`.

| Value | Taken from |
| --- | --- |
| `ID`, `Title` | `documents.Node.ID`, `.Title` |
| `Type` | `Node.Type.QualifiedName()` |
| `Status` | `Node.Status`, nil when `""` |
| `File` | `Node.Document.Path` |
| `Document`, `Line` | for an item: `Node.Document.Node.ID` (nil when `""`) and `Node.Heading.Line`; nil for a document |
| `Roles` | the names `r` of `Model.RoleHolders` whose types hold `Node.Type`, sorted |
| `Fields` | `owner` from `Node.Fields["owner"]`, then `Type.FieldOrder` ∩ `Node.Fields` |
| `Link`, `Short`, `Inverse` | `LinkUse.Link.QualifiedName()`, `.Name`, `.Inverse` |
| `To`, `Broken` | `Target.ID`; `len(Graph.ByID[To]) == 0` |
| `GraphRegion` | `code.Tag`: `Line`, `First`/`Last` when `Covers()`, the `Text` of its `IDs` each once |

## `internal/export` (new)

```text
Whole(r *repo.Repo, m *config.Model, g *documents.Graph) *diag.GraphExport
    every node with an id, its links and every region, in the orders of REQ-GRA-001 to 003
Around(x *diag.GraphExport, ids []string, depth int) (part *diag.GraphExport, missing []string)
    missing: the ids given that name no node of x, in the natural order; part is nil when any is missing
```

A step of `Around` joins two node ids when a link that is not broken joins them, in either direction, or when one is the `Document` of the other. The nodes within `depth` steps of the ids are kept, in their order in `x`; a link when `From` and `To` are kept, or when `From` is kept and it is broken; a region when one of its `Nodes` is kept.

## `internal/cli`

- `options.depth *string`: `--depth` as given, nil when not.
- `graph.go`: `runGraph(e *env) *diag.Report`, `depthOf(given string) (int, string)`.
- `command`: `graphName` takes names; `--depth` is declared for it alone; `mermaid` routing (R5).

## `internal/config`

- `Commands`: `{"graph", true}`.

## States of one run

```text
command line ── cannot parse ──────────────────────────────▶ exit 3 (stderr only)
     │
load + verify ── environment error ────────────────────────▶ exit 3, Graph{nil, nil}
     │
gate.Apply ── an error ────────────────────────────────────▶ exit 2, Graph{nil, nil}, diagnostics
     │
documents.Check + code ─▶ Whole ─▶ ids given? ── no ───────▶ exit 0, Graph{whole, nil}
                                         │ yes
                                       Around ── missing ──▶ exit 1, Graph{nil, refusal}
                                         └──────────────────▶ exit 0, Graph{part, nil}
```
