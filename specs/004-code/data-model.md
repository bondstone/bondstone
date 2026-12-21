# Data Model: Code

What each package holds after this build. Names are Go identifiers; only what is new or changed is listed. Behaviour is in the capabilities; see [research.md](research.md) for how.

## `internal/code` (new)

| Entity | Fields | Notes |
| --- | --- | --- |
| `File` | `Lines []Line`, `Tags []*Tag` | What `Parse` gives for one file. |
| `Line` | `Text string` (bytes as they are, without LF and the CR before it), `Indent int`, `Blank bool` | R3. Line numbers count from 1; `Lines[i]` is line `i+1`. |
| `Tag` | `Line int`, `Column int` (of `bondstone:`), `IDs []ID`, `First, Last int` | The region is lines `First` to `Last`; empty when `Last < First` (R5). |
| `ID` | `Text string`, `Column int` | Compared with node ids byte for byte. |
| `Tag.Covers()` | → `bool` | The region holds a line. |
| `BuiltinMarks` | `#`, `//`, `--`, `;`, `%`, `*`, `/*`, `*/`, `<!--`, `-->` | REQ-TAG-002. |
| `Marks(m *config.Model, path string)` | → `[]string` | Built-in marks, then those of every `code.comments` entry whose `files` matches. |
| `Parse(b []byte, marks []string)` | → `*File` | Pure: lines (R3), tags (R4), regions (R5). |
| `Files(r *repo.Repo, m *config.Model)` | → sorted paths | R2. |
| `Check(r, m, g *documents.Graph)` | → `[]diag.Diagnostic` | R6, R7. |

## `internal/documents` (changed)

| Entity | Change |
| --- | --- |
| `Check(r, m)` | → `diags, checked, *Graph` instead of `diags, checked, ids`. |
| `Graph.IDs()` | New: the set of ids of the graph's nodes, which `gate.Run.Nodes` takes. |

`Node.Status`, `Node.Type`, `Node.Item`, `Node.Heading`, `Node.Document.Path`, `Graph.ByID`, `Graph.Known` and `Graph.Nodes` are read by `code.Check` as they are.

## `internal/diag` (changed)

| Entity | Change |
| --- | --- |
| Check ids | + `CodeUnknownNode` (`code.unknown-node`, error), `CodeNotTraceable` (`code.not-traceable`, error), `CodeRetired` (`code.retired`, warn), `CodeEmptyRegion` (`code.empty-region`, warn), `CodeUncovered` (`code.uncovered`, warn). |
| `Checks` | + one entry for each, with when it fires, why and how to fix it. That of `code.uncovered` says that its default severity is the one the node's type gives under `code-traceable`, `warn` when it gives none. |

## `internal/cli` (changed)

| Entity | Change |
| --- | --- |
| `runCheck` | After `documents.Check`, appends `code.Check(e.repo, m, g)` to the diagnostics before `gate.Apply`; `run.Nodes = g.IDs()`. |

## Unchanged and used

- `config.Profile.Code` (`Include`, `Exclude []PathGlob`, `Comments []CommentEntry`) and `config.CodeTraceable` (`NeedsCode`, `Retired`, `Severity`): read by build `configuration`.
- `repo.Repo` (`Files`, `InOther`, `Present`, `Read`) and `config.PathGlob.Match`.
- `gate.Apply`: effective severities and waivers, which match a code diagnostic by its file (`Place.File`) or, for `code.uncovered`, by its node.
