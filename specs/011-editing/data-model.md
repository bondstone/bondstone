# Data model: Editing

What each package gains. Everything is in memory until the pipeline decides to write; the files it writes are documents, the profile and views.

## text

| Name | Kind | Fields / meaning |
| --- | --- | --- |
| `Editor` | new type | The bytes of one file and its `Source`; the edits taken so far |
| `NewEditor(path string, b []byte) (*Editor, error)` | new func | `ErrNotUTF8` for bytes that are not UTF-8 |
| `(*Editor) Replace(from, to int, s string)` | new method | Offsets in `Source.Text`; `s` holds no line ending (R2) |
| `(*Editor) Insert(line int, lines []string)` | new method | Whole lines before `line` (from 1; one past the last to append), each ending as the line it follows (R2) |
| `(*Editor) Bytes() []byte` | new method | The original bytes with every edit, the byte-order mark and every other byte kept |
| `(*Editor) Changed() bool` | new method | Whether any edit was taken |

## yamlx

| Name | Kind | Fields / meaning |
| --- | --- | --- |
| `Span(src *text.Source, n *Node) (from, to int, ok bool)` | new func | The offsets of a scalar in the text; `ok` false for a block scalar or one over several lines (R3) |
| `LastLine(src *text.Source, m *Node, i int) int` | new func | The last line of the `i`-th pair of a mapping, before blank and comment lines (R3) |
| `FlowEnd(src *text.Source, n *Node) int` | new func | The offset of the `]` of a flow sequence (R3) |
| `Write(s string, inList bool) string` | new func | `s` plain when it reads back as given, else double-quoted (R4) |
| `WriteList(values []string) string` | new func | `[a, b]`, each by `Write(e, true)` |

## repo

| Name | Kind | Fields / meaning |
| --- | --- | --- |
| `(*Repo) With(files map[string][]byte) *Repo` | new method | A copy whose `Read` and `Present` give these bytes; a path not in the file set is listed as untracked (R5) |
| `Repo.overlay` | new field | The bytes of `With`, nil for a repository as it is |
| `(*Repo) UserName() string` | new method | `git config user.name`, "" when it is not set (R7) |

## config

| Name | Kind | Fields / meaning |
| --- | --- | --- |
| `(*Lifecycle) Allows(from, to string) bool` | new method | Every step without `steps`; else `to` in `steps[from]` |
| `(*Model) Template(t *Type) ([]byte, error)` | new method | The template of a document type, from the folder its component comes from (REQ-CMP-002) |
| `Commands` | changed | `new`, `status` and `supersede` are built |

## documents

| Name | Kind | Fields / meaning |
| --- | --- | --- |
| `Placeholders(body string) int` | new func | How many placeholders a body holds outside code, as `document.placeholder` finds them |
| `replaced` | changed | `supersession.status` has the fix `bondstone status <id> <status>` where the step is allowed and the status may change (REQ-DOC-012) |

`Node.StatusPlace`, `Node.Links` (`LinkUse.Targets` with places), `Node.Heading`, the field block of an item and `Graph.Known` are used as they are.

## editing (new package)

| Name | Kind | Fields / meaning |
| --- | --- | --- |
| `Plan` | new type | `Created []File`, `Edited []File` (each `Path`, `Bytes`, `Nodes []string`, in the order of their paths), `Part` (what the command adds to the report), `Unchanged` (the node was in that status already) |
| `Refusal` | new type | `Message`, `Hint`; implements `error` |
| `NewArgs` | new type | `Type`, `Title`, `Status`, `Owner`, `Set []KeyValue` (in the order given), `Date` |
| `New(r, m, g, a NewArgs) (*Plan, *Refusal)` | new func | REQ-EDT-006 to 008, 010 (R7) |
| `Slug(title string) string` | new func | REQ-EDT-007 |
| `NextID(p *config.IDPattern, g *documents.Graph, values map[string]string) string` | new func | REQ-EDT-007 |
| `Status(r, m, g, id, to string) (*Plan, *Refusal)` | new func | REQ-EDT-012 (R8) |
| `SupersedeArgs` | new type | `ID`, and the `NewArgs` of the successor |
| `Supersede(r, m, g, a SupersedeArgs) (*Plan, *Refusal)` | new func | REQ-EDT-014, 015 (R9) |
| `WaiveArgs` | new type | `Rule` (its full name), `Node`, `File`, `All`, `Until`, `Reason`, `Date` |
| `Waive(r, m, g, a WaiveArgs) (*Plan, *Refusal)` | new func | REQ-EDT-017 (R10) |

## diag

| Name | Kind | Fields / meaning |
| --- | --- | --- |
| `Report.Edit` | new field | `*EditPart`, only for the four editing commands |
| `EditPart` | new type | `Changes []EditChange`, `DryRun`, `Refused *EnvError`, `Line string` (the command's line of text), and one of `Document`, `Status`, `Superseded`, `Moved`, `Kept`, `Waiver` |
| `EditChange` | new type | `Action` (`created`, `edited`, `written`), `File`, `Nodes []string`, `View` (or "") |
| `NewDocument` | new type | `ID`, `Type` (full name), `Title`, `Status`, `Owner`, `File`, `Placeholders` |
| `StatusStep` | new type | `Node`, `File`, `From` (or "" for `null`), `To` |
| `LinkEntry` | new type | `Node`, `File`, `Link`, `Reason` (only in `kept`: `finished`, `immutable`, `other tool`) |
| `WaiverPart` | new type | `Rule`, `Node`, `File`, `All`, `Until`, `Reason`, `Drops` |
| explanations | changed | `supersession.status` names `bondstone status`; `history.immutable` names `bondstone supersede` (REQ-OUT-005) |

The JSON of each command is in [contracts/commands.md](contracts/commands.md).

## cli

| Name | Kind | Fields / meaning |
| --- | --- | --- |
| `checkRepo` | changed | Also gives the model, the graph and the tagged nodes it read, for the pipeline |
| `edit(e *env, name string, plan func(m, g) (*editing.Plan, *editing.Refusal), views bool) *diag.Report` | new func | The pipeline of R5, R6 and R11 |
| `runNew`, `runStatus`, `runSupersede`, `runWaive` | new funcs | Read the arguments, call `edit` |
| `options` | changed | `set []string`, `status`, `owner`, `dryRun`, `node`, `file`, `all`, `until`, `reason` |

## State of an edit

```text
before (check) ──config wrong──▶ report problems, exit 2
   │
   ▼
plan (editing) ──refusal──▶ report refusal, exit 1
   │
   ▼
overlay ─▶ views stale (were current) ─▶ overlay + views ─▶ after (check)
   │
   ▼
errors added? ──yes──▶ list them, refuse, exit 1
   │ no
   ▼
--dry-run? ──yes──▶ report "would …", exit 0
   │ no
   ▼
write created, edited, views ──cannot──▶ environment error, exit 3
   │
   ▼
report, exit 0
```
