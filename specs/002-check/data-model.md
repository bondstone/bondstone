# Data model: Check

The in-memory structures that this build adds or changes, by package. Their validation rules are the requirements named next to them, which are not repeated here. Every value read from a file keeps its `text.Place`.

## internal/repo (changed)

| Entity | Change | Notes |
| --- | --- | --- |
| `Repo` | `Open` lists the whole tree, not only `.bondstone/` | Research R2. |
| `Entry` | adds `Gitlink bool` | Mode `160000`: a submodule. Nothing below it is listed. |
| `Repo.Others []string` | new | Folders that are another repository: submodules, untracked git repositories (listed as `dir/`), and folders that hold `.bondstone/profile.yaml` below the root. Sorted. |
| `Repo.InOther(path) bool` | new | Whether a path lies below one of `Others`. |

## internal/markdown (new)

Wraps goldmark (research R1). Offsets are into the text it is given; the caller adds the body's start.

| Entity | Fields | Notes |
| --- | --- | --- |
| `Doc` | `Blocks []Block`, `Code []Range` | Built by `Parse(text string)`. |
| `Block` | `Kind` (heading, paragraph, other), `Start`, `End`, `Level`, `Text`, `Lines []Line` | Top-level blocks of the body only, in order. `Level` and `Text` for headings; `Lines` for paragraphs. |
| `Line` | `Start int`, `Text string` | One line of a paragraph, without its indentation. |
| `Range` | `Start`, `End` | A code block or a code span, at any depth. |
| `Tasks(text) []Task` | `Task{Line int, Done bool}` | Task lines outside code (REQ-DOC-013, research R8). |

## internal/config (additions)

| Entity | Addition | Notes |
| --- | --- | --- |
| `PathGlob` | `Match(path) bool` | `*`, `**`, `?`, compiled once (research R2). |
| `PathPattern` | `InPlace(path) bool`, `Fits(path, id) bool`, `IDFrom(path, t *Type) (string, bool)` | Research R2, R6. |
| `IDPattern` | `Match(id, value func(field string) (string, bool)) (ok, checked bool)` | `checked` is false when a field it needs has no readable value. |
| `Model` | `DocumentType`, `LinksFrom`, `LinksTo`, `ItemTypesOf`, `Allows` | Research R5. |
| `Type` | `FirstStatus() string`, `IsFinal(status) bool` | From the lifecycle; empty and false for a type without one, or without steps. |

## internal/documents (new)

| Entity | Fields | Notes |
| --- | --- | --- |
| `Graph` | `Documents []*Document` (sorted by path), `Nodes []*Node`, `ByID map[string][]*Node`, `Known map[string]bool` | `Known`: ids of documents not loaded (research R7). |
| `Document` | `Path`, `Source *text.Source`, `Front *yamlx.Node` (a mapping), `BodyStart int`, `Type *config.Type`, `Node *Node`, `Items []*Node` | Only loaded documents are in the graph (REQ-DOC-005). |
| `Node` | `ID string`, `IDPlace text.Place`, `Type *config.Type`, `Document *Document`, `Item bool`, `Heading text.Place` (items), `Status string`, `StatusPlace text.Place`, `StatusKnown bool`, `Fields map[string]*yamlx.Node`, `Links []*LinkUse` | `ID` may be empty: `id.missing` and no id from the place. `StatusKnown` is false when the status is missing or invalid. |
| `LinkUse` | `Link *config.Link`, `Key text.Place`, `Targets []Target` | One key of a node that names a link. |
| `Target` | `ID string`, `Place text.Place` | One id under a link, with the place of its value. |

**Steps of `Check(repo, model) (diags, checked)`**, each over the result of the one before:

1. **Find** the candidate paths (REQ-DOC-002).
2. **Read** each: bytes, `text.Source`, frontmatter, type (REQ-DOC-003 to REQ-DOC-005). A document that cannot be loaded adds its diagnostic and its ids to `Known`.
3. **Fill** each loaded document: fields, sections, placeholders, then its items with their field blocks (REQ-DOC-007 to REQ-DOC-010).
4. **Derive** statuses (REQ-DOC-013).
5. **Across the graph**: ids, then links, then supersession (REQ-DOC-006, REQ-DOC-011, REQ-DOC-012).

Each diagnostic carries its node and detail (REQ-DOC-014).

## internal/diag (changed)

| Entity | Change | Notes |
| --- | --- | --- |
| `Diagnostic` | adds `Node *string`, `Detail *string` | `null` in JSON when nil (REQ-OUT-002). |
| `Checked` | new: `Documents`, `Items` | |
| `Report` | adds `Checked *Checked` | Written only by `check`, and only when the configuration has no error. |
| `Checks` | adds every check of REQ-OUT-005 | Ids as constants, such as `diag.SectionMissing`. |

## internal/cli (changed)

`Main` knows `check` and `profile check`. Both go through one function that takes the command's name and what it runs (research R10).
