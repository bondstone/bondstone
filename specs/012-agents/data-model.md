# Data model: Agents

What each package gains. Names are those the code will use; the requirements say what each value holds, and [contracts/context.md](contracts/context.md) how it is written.

## athand (new package)

Decides what `context` lists, from what the check read. Writes nothing.

| Type | Fields | Notes |
| --- | --- | --- |
| `Input` | `Repo *repo.Repo`, `Model *config.Model`, `Graph *documents.Graph`, `Made []views.Made`, `Paths []string` (relative to the root, with `/`, sorted, unique), `Change *history.Change` (nil without a base) | With a base and no paths, `Paths` are those of `Change.Files`. |
| `File` | `Path`, `Change` (`added`, `modified`, `deleted`), `Code bool`, `Document string` (id or ""), `View string` (qualified name or ""), `Tags []Tag` | One per path, in the order of `Paths`. A deleted file's document is that of the base graph. |
| `Tag` | `Line int`, `IDs []string` | Only for a code file; read with `code.Parse` from the version the check reads (the base for a deleted file). |
| `Node` | `Node *documents.Node`, `Reasons []Reason`, `Immutable *Immutable`, `Changed *bool`, `Next []Next` | In the order of REQ-AGT-001: files, tagged, documents of items, links (natural order of ids, as `views.Less`). |
| `Reason` | `Kind` (`file`, `tagged`, `document`, `link`), `File`, `Line`, `Items []string`, `Source`, `Link`, `Target` | A node gathers every reason; a reason repeated is kept once. |
| `Immutable` | `Status string`, `Fields []string`, `Supersede bool` | R8: the status at the base with a base. |
| `Next` | `Type string` (full name), `ID string`, `HasID bool`, `Pattern`, `Section`, `Heading` | R9: one per item type of the document's type. |

Functions:

- `Files(in Input) ([]File, *diag.EnvError)`: the kind of each path (R5), whether it is code (R4: `code.Files`, or the globs and `repo.Ignored` for a path that does not exist), its document, view and tags. The error is git's, from `Ignored`.
- `Nodes(in Input, files []File) []Node`: the listing of REQ-AGT-001 with REQ-AGT-004, REQ-AGT-005 and `changed` of REQ-AGT-007. Links one away: the targets of the node's links that name a node, and the nodes whose links name it (one pass over the graph's links).
- `NextIDs(m *config.Model, doc *documents.Node, g, base *documents.Graph) []Next`: calls `editing.NextID` with a graph that holds the ids of both (R9).

## history

- `AtHand(head *repo.Repo, headGraph *documents.Graph, files []FileChange, nodes []NodeChange, real *Change) *Change` (new file `athand.go`): the change of R6. With `real`, it takes `BaseRepo`, `BaseGraph` and the matching (`base`, `head`) from it; without, `BaseGraph` is an empty graph and `BaseRepo` nil. `kind` holds the kinds of `nodes`, which are the documents at hand with their items, and `Deleted` for every node that the real change deleted, so that a tag traces it (REQ-RUL-029).

No region tagged for CAP-history is edited.

## rules

- `Asks(r *repo.Repo, m *config.Model, g *documents.Graph, tagged map[string]bool, c *history.Change, code map[string]bool) []Ask` (new file `asks.go`): R7.
- `Ask`: `Rule *config.Rule`, `Files []string`, `Nodes []AskedNode`, `Whole *diag.Diagnostic` (the change-wide entry, or nil).
- `AskedNode`: `Node *documents.Node`, `Diagnostic diag.Diagnostic` (with its hint, for the gate).
- `evaluator` gains `whole bool`; `touched` gives `code.AllCovering` of a modified file too when it is set. `Asks` presets `codeNow` with `code` and `codeThen` with `code.Files` of the base (empty without one), so `isCode` is unchanged.

## config

- `Commands`: `context` is built.

## diag

- `Report.Context *ContextPart`, only for `context` with exit status 0.
- `ContextPart`: `Files []ContextFile`, `Nodes []ContextNode`, `Rules []ContextRule`, `NoChange bool` (a base and no file touched).
- `ContextFile`, `ContextNode`, `ContextReason`, `ContextImmutable`, `ContextNext`, `ContextRule`, `ContextRuleNode`: the values of the JSON keys of REQ-AGT-009, already as text (`athand` and `rules` types are turned into them in `cli`, so `diag` depends on neither).
- Text and JSON writers: `writeContextText` and `writeContextJSON` in `context.go`, a file of their own, so that no line of a region of another capability changes.
- `Written` (`By`, `Set`, `Keys`, `Tool`) and `WrittenJSON`; `explain` puts its object among the fields of `ExplainPart`.

## cli

- `context.go`: `runContext` (CMD-context), the paths of R3, the order of work of the contract, and the conversion into `diag.ContextPart`.
- `explain.go`: `writtenOf(m, t)` gives the line and the object of [contracts/explain.md](contracts/explain.md).
- `cli.go`: `Commands`, the names of every command, used by the usage hint and by the skill's test; `context` dispatched.
- `command.go`: the options of `context` (`--base[=<rev>]`, `--format`, `--date`, `-C`) and its hints.

## Files outside the code

- `skill/bondstone/SKILL.md` and its copy `.claude/skills/bondstone/SKILL.md` (REQ-AGT-011 to 013).
- `testdata/scripts/req-agt-*.txtar`, `req-rul-035-*.txtar`, `acceptance-4-snooze.txtar` (with `want.json`), and the three scripts of R12.
- `cmd/bondstone/script_test.go`: `req-agt-` in `hintedScripts`; `context` rerun by `checkHints`.
- `cmd/bondstone/repository_test.go`: `TestSkill`, `TestSkillNamesNoMethod`, `TestSkillOfThisRepository`.
