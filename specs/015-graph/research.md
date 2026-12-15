# Research: Graph

The requirements under `delivers` and the reference CMD-graph fix the behaviour. This file records only how it is built, choosing the simplest way the requirements allow. Nothing was left to clarify.

## R1. The export is built from what the check already reads

**Decision**: `bondstone graph` loads and verifies the configuration with `loadVerified`, applies severities and waivers to its diagnostics with `gate.Apply`, as `profile check` does, and stops with them when one is an error. Otherwise it calls `documents.Check` and drops its diagnostics, as `context` does, and reads the code with `code.Files`, `repo.Read`, `code.Marks` and `code.Parse`, as `code.Check` does, without its checks. It never calls `rules`, `views`, `history`, `known` or the gate on documents.

A new package `internal/export` turns that into the export: `Whole(r, m, g)` gives every node, link and region in the orders of REQ-GRA-001 to REQ-GRA-003, and `Around(x, ids, depth)` gives the part around ids (R2). Its result is the plain data of `diag.GraphExport` (R3), so that the writers in `diag` know nothing of documents or code.

**Rationale**: REQ-GRA-001 asks for the graph "as `bondstone check` does"; reading it through the same functions is the only way not to differ from the check. Line endings, a byte-order mark and Latin-1 code are already handled by `text.Source` and `code.splitLines` (REQ-GRA-009 and the CRLF scenarios need no code of their own). Dropping diagnostics, running no rule and writing no file is all REQ-GRA-008 asks.

**Alternatives considered**: Exporting from `checkRepo` (it runs rules and views, which REQ-GRA-008 forbids, and its result would have to carry the code files); a function `code.Regions` in `code` (three lines that `export` can call directly, with no second caller).

## R2. The part around ids is cut from the export itself

**Decision**: `Around` works on the whole export: it walks steps along every link that is not broken, either way, and between an item and its document (`document` of a node), breadth first, up to `depth` steps from the nodes the ids name; keeps those nodes in their order; keeps a link when both ends are kept, and a broken link when its `from` is kept; and keeps a region when one of its ids names a kept node. `select` is the ids given, each once, in the natural order. An id that names no node of the whole export refuses the run (R5).

**Rationale**: Everything a step needs is in the export: `from`, `to`, `broken` and `document`. Working on it keeps the selection a pure function with unit tests on hand-made exports, and the orders of the whole export hold for the part without being worked out twice.

**Alternatives considered**: Walking `documents.Graph` (the same steps through `Node.Links`, `Document.Items` and `ByID`, with the orders applied after).

## R3. The data lives in `diag`, the writers too

**Decision**: As for `report` (`tally` counts, `diag.TallyPart` holds, `diag` writes), `diag.Report` gains `Graph *GraphPart`, with `Export *GraphExport`, nil when there is none, and `Refused *EnvError`. `GraphExport` holds `Select`, `Nodes`, `Links` and `Regions` (see [data-model.md](data-model.md)). A new file `internal/diag/graph.go` writes it in text (`writeGraph`, REQ-GRA-005), in JSON (`writeGraphJSON`, REQ-GRA-006) and as Mermaid (`WriteMermaid`, REQ-GRA-007). `WriteText` and `WriteJSON` each hand a report with `Graph` set to these at their top, as they do for `Context`.

**Rationale**: Every other command writes its output in `diag`; one more part follows the same shape.

## R4. The command line

**Decision**:

- `graphName = "graph"` joins `cli.Commands`, after `explain`, and `Main`.
- `graph` takes names (the ids), as `context` does, and an option `--depth`, read as a string with no default so that "not given" is told apart. With ids and no `--depth`, the depth is 1. A value that is not `^[0-9]+$` is `--depth takes a number of steps, and was given "<value>"`; `--depth` without ids is `--depth is given only with ids`; each goes through `commandLineError` with the hint of CMD-graph, exit 3, as `--days` of `report` does.
- `writesFormat` accepts `mermaid` for `graph` only; `graph --format sarif` is an unknown format, as for every command but `check`.
- `graph` takes neither `--date` nor `--strict`: the configuration is judged with today's date, as `profile check` without `--date` does.

**Rationale**: CMD-graph gives the synopsis, the texts and the exit statuses; the rest reuses what `context` and `report` already do.

## R5. Where each output goes

**Decision**: In `command`, after the run:

| Format | Graph written | Refused | Configuration wrong | Environment |
| --- | --- | --- | --- | --- |
| text | stdout: nodes, problems, `Nodes:` line | stderr: `WriteRefusal` | stdout: problems and summary line | stderr: `WriteEnvText` |
| json | stdout: `writeGraphJSON` | stdout | stdout | stdout |
| mermaid | stdout: the flowchart; stderr: a line for each problem of the configuration | stderr: `WriteRefusal` | stderr: problems and summary line | stderr: `WriteEnvText` |

A refusal has outcome `violations`, exit 1; a wrong configuration `configuration`, exit 2. In text, a valid configuration with warnings writes them between the nodes and the `Nodes:` line, and no summary line, as REQ-GRA-005 says; with `mermaid` the same lines go to standard error, so that standard output holds only the flowchart.

The message of a refusal names every id that names no node, in the natural order: `CAP-nothing names no node`, `ADR-9 and CAP-nothing name no node`, with the hint of [contracts/output.md](contracts/output.md).

**Rationale**: CMD-graph says that with `mermaid` problems and a refusal go to standard error, in text; the table extends the same rule to warnings, the only case it leaves open.

## R6. `graph` is in every JSON report of `graph`

**Decision**: `runGraph` sets `Report.Graph` on every report it gives, an environment error included, so that `graph` is always a key of its JSON: the object when written, else `null`. `refused` is present only when it refused, `error` only on an environment error.

**Rationale**: REQ-GRA-006 lists `graph` among the keys of the object and says when it is `null`; a program that reads the key never needs to test for its absence. An environment error is one more case where nothing was exported.

**Alternatives considered**: Leaving `graph` out on an environment error, as `context` leaves out its lists (a key that is sometimes missing in a shape that programs rely on, ADR-072).

## R7. Orders, duplicates and what a node writes

**Decision**:

- **Natural order** is `views.Less`, which already orders ids for views and `context`. Nodes are sorted stably by `Less` of their ids, then by file byte by byte, then by line (an item before another of the same id and file only when two headings carry one id, which `id.duplicate` already reports).
- **Links**: for each node, the `LinkUse`s are grouped by the link's qualified name, so that a link written once short and once qualified is one link; its targets are taken each once and sorted by `Less`. `broken` is `len(g.ByID[to]) == 0`: a document that cannot be loaded is no node.
- **Regions**: `code.Files` is already sorted by path; tags come in the order of their lines; the ids of a tag are taken each once, in the order written.
- **Status**: `Node.Status` as the graph holds it, `null` when empty. An item that writes none has the default already (REQ-DOC-009); a type with neither a lifecycle nor a derived status, and a derived status whose entries all fail, give `null`; a status that `field.invalid` rejects is not in the graph, so it is `null` too.
- **Fields**: `owner` when the node writes it, then each name of `Type.FieldOrder` that is in `Node.Fields`, each the `Text` of a scalar or the texts of a sequence's items, as a `diag.Object` so the keys keep this order. A value that `field.invalid` rejected is not in `Node.Fields`, as the check reads it.
- **Roles**: the names of `Model.RoleHolders` whose types include the node's type, sorted.
- **Document and line**: for an item, the id of its document's node, or `null` when that has none, and `Heading.Line`.

**Rationale**: Every value comes from a field the check already fills; only the orders are new, and they are what REQ-GRA-001 to REQ-GRA-003 say.

## R8. The Mermaid flowchart

**Decision**: Keys are given in the order of the lines: `n<k>` by the place of the node in the export, `m<k>` by the place of a broken target in the natural order of the distinct broken targets of the exported links, `f<k>` by the place of a path among the files that hold a region that covers code and names an exported node. A link to an id that several exported nodes carry is drawn to the first of them. `<file> -.-> <node>` is written once for each pair, in the order of the files, then of the nodes in the export. Labels pass one `strings.NewReplacer` of `#`, `"`, `<`, `>` and LF, which replaces in one pass, so that `#quot;` is never escaped again. Link names need no escaping, since the configuration allows only letters, digits and `-` in them.

**Rationale**: ADR-073 fixes the keys and the escapes; a single replacer is the simplest way to apply them without escaping twice.

## R9. `graph` becomes a command that fixes may name and the skill may mention

**Decision**: `config.Commands` marks `graph` as built, so a fix `bondstone graph` is offered and explained as offered. The scripts of *Fixes for commands that come later* (REQ-CFG-022), *A fix for a command that does not exist yet* (REQ-RUL-018) and *A fix that this engine does not offer* (REQ-RUL-020) take `init` instead, as their capabilities now say, and the example of CMD-explain already does. `TestSkill` keeps only `init` as a command that comes later. The skill gains one sentence on `bondstone graph <id>` in its first step, and its copy in `.claude/skills/bondstone/` follows; the companion's `by-hand.md` lists `graph` among the commands that exist with a row *See what lies around a node*, and `.specify/extensions/bondstone/by-hand.md` is copied from it.

**Rationale**: REQ-AGT-011 lists the steps the skill must name, in order, and allows more; the skill names only commands that exist (*Only commands that exist*), which `graph` now is.

## R10. Tests

**Decision**:

- One testscript per scenario of REQ-GRA-001 to REQ-GRA-009 (26), `req-gra-<nnn>-<scenario>.txtar`, each writing the repository of *Nodes as data* with the library of this repository installed and pinned by `bondstone update`, as the scenario gives it. JSON is matched with `stdout` regular expressions as other scripts do; *The outline*, *The diagram* and *CRLF and a byte-order mark* compare whole outputs with `cmp`. *Every platform* runs on every CI platform, with `-C` given with `\` under `[windows]`.
- `hintedScripts` gains `req-gra-`, and `checkHints` runs `graph` again with `--format json` (it writes nothing); this holds REQ-OUT-005 for CAP-graph.
- Unit tests in `internal/export` on hand-made graphs: natural order and order of files, links grouped and deduplicated, `Around` at depths 0, 1 and 2 with broken links and items; in `internal/diag/graph_test.go`: escaping of labels and the keys `m<k>` and `f<k>`.
- The three rewritten scripts of R9 and `TestSkill`.

**Rationale**: As AGENTS.md *Tests* asks: every scenario a script, Go tests only for what a script cannot show.

## R11. Tags

| Code | Tag |
| --- | --- |
| `runGraph` in `internal/cli/graph.go` | `CMD-graph`, `REQ-GRA-008` |
| `depthOf` in `internal/cli/graph.go` | `REQ-GRA-004` |
| `export.Whole`, its nodes | `REQ-GRA-001`, `REQ-GRA-009` |
| the links of `Whole` | `REQ-GRA-002` |
| the regions of `Whole` | `REQ-GRA-003` |
| `export.Around` | `REQ-GRA-004` |
| `writeGraph` in `internal/diag/graph.go` | `REQ-GRA-005` |
| `writeGraphJSON` | `REQ-GRA-006` |
| `WriteMermaid` | `REQ-GRA-007` |

REQ-GRA-009 has no code of its own: it holds because the readers of documents and code drop CRs and byte-order marks and the writers write LF and paths from the file set. It is tagged with REQ-GRA-001 on `export.Whole`, which takes every path and text from those readers, and AGENTS.md *Tag text* says so. REQ-OUT-005, REQ-CFG-022, REQ-RUL-018, REQ-RUL-020 and REQ-AGT-011 keep their tags; only data and tests change for them.
