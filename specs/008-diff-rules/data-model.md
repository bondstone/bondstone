# Data Model: Diff rules

What this build adds to the entities that exist, by package. Everything not named here is unchanged. The behaviour of each entity is that of the requirement named; this file says only where it lives.

## `internal/repo`

`(r *Repo) Content(path string) ([]byte, error)`, in a new file: the bytes git records for a path. In the working tree, a symbolic link's target as `os.Readlink` gives it with `/`, or the file's bytes where the checkout wrote no link; any other file's bytes. At a commit, the blob, as `Read` gives it (REQ-RUL-025).

## `internal/history`, new file `change.go`

```go
type FileChange struct {
    Path string // in the working tree, or at the base when deleted
    Kind string // "added", "modified" or "deleted"
}

type NodeChange struct {
    Node *documents.Node // of the working tree; of the base when deleted
    Kind string          // "added", "modified" or "deleted"
}

type Change struct {
    Head, Base           *repo.Repo
    HeadGraph, BaseGraph *documents.Graph
    Files                []FileChange // sorted by path; moves left out
    Nodes                []NodeChange // in the order of the graphs' nodes, head first
}

func Changes(m *config.Model, head, base *repo.Repo, headGraph, baseGraph *documents.Graph) *Change
func (c *Change) Base(n *documents.Node) *documents.Node // readable base version; a deleted node itself; else nil
func (c *Change) KindOf(n *documents.Node) string       // "", "added", "modified" or "deleted"
```

Unexported: `normalise([]byte) []byte` (no BOM, no CR before LF, LF at the end), `blobID(content []byte, size int) string`, and the maps behind `Base` and `KindOf`. Built from `match`, `companions` and `Document.Source.Text` (REQ-RUL-025, REQ-HIS-006, 011, 012).

| Node | Kind | `Base(n)` |
| --- | --- | --- |
| head, matched, text or companions differ | modified | its base node, or nil when the base status is unknown |
| head, matched, the same | none | its base node, or nil when the base status is unknown |
| head item | its document's kind, or added when unmatched | its base item, or nil |
| head, unmatched, its path a file of the base that was not loaded | modified when the file's bytes differ, else none | nil |
| head, unmatched otherwise | added | nil |
| base, unmatched | deleted | itself |

## `internal/code`, new files `diff.go` and `trace.go`

| Function | Gives | Requirement |
| --- | --- | --- |
| `diffLines(a, b []Line) (removed, added []int)` | 1-based numbers of the lines of `a` removed and of `b` added by a shortest edit script; a deletion first at equal cost | REQ-RUL-029 |
| `Touched(before, after *File) []string` | the ids that the modification touches: removed lines through base regions, a removed tag its own ids, added lines through working-tree regions, an added tag nothing | REQ-RUL-029 |
| `AllCovering(f *File) []string` | the ids of every tag of `f` whose region covers code, for an added or a deleted file | REQ-RUL-029 |

Ids are given sorted and without duplicates.

## `internal/rules`

The `evaluator` gains `change *history.Change` and `baseTagged func() map[string]bool`, computed on first use from `code.Files(change.Base)`. `match` gains `matchBase` (REQ-RUL-027): `sel.Base` against `change.Base(n)` with an evaluator over the base graph and its tags.

New file `diff.go`:

```go
func Diff(r *repo.Repo, m *config.Model, g *documents.Graph, tagged map[string]bool, c *history.Change) []diag.Diagnostic
```

| Unexported | What | Requirement |
| --- | --- | --- |
| `setOff(rule) (files []string, nodes []NodeChange)` | the triggers of `on` over the change | REQ-RUL-026 |
| `traced(files) map[*documents.Document][]string` | traced documents and the code files that trace to each | REQ-RUL-029 |
| `changedReq`, `existsReq`, `tracedReq`, `linkedReq`, `anyReq` | the violations of one requirement | REQ-RUL-028, 030, 031, 032, 033 |
| `onChange(rule, files, message) violation` | a violation at the zero place, no node, no detail | REQ-RUL-024 |

`violation` gains `files []string`; `diagnostic` copies it to `Diagnostic.Files`. `hintOf` takes, for a violation on the change, the subject `the change`; for a `linked` one, `{link}` is the name as written (REQ-RUL-018). `Concerns` reads the requirements' `Select` and the endpoints of `linked`'s link (REQ-RUL-021).

## `internal/config`

| Entity | Change | Requirement |
| --- | --- | --- |
| `Requirement` | `Select *Selector`: what `changed`, `traced`, `exists` count, and `linked`'s `select`; `Link *LinkRef` also for `linked`; `Min`, `Max`, `HasMin`, `HasMax` also for `changed`, `traced`, `exists` | REQ-RUL-028–033 |
| `(r *Requirement) gives` | diff rules: `traced` without `min` gives node values; `linked` those and `link`; the rest none | REQ-CFG-039 |
| `fits`, `fitsNames`, `selector` | min above max of `changed` and `exists`; `traced` of item types only; `base` inside `base` | REQ-CFG-040 |
| `Model.ExemptKeys() []string` | replaces `HasActiveDiffRule`: the `exempt` keys of the diff rules in use not at `ignore`, sorted | REQ-FXT-005 |

## `internal/diag`

`Diagnostic.Files []string`: nil, or every file that caused a diff-rule violation, sorted. Written `"files"` in JSON after `"detail"`. `Line` writes the place `change` when `Place.File` is empty (REQ-OUT-001, 002).

## `internal/fixtures`

`CheckFunc` returns the exempt keys instead of a boolean. `runOne` skips a fixture with a base whose message's last paragraph holds a trailer with one of those keys, ignoring case; `SkipReason` becomes `it needs exemptions, which this engine does not run yet` (REQ-FXT-005).
