# Data Model: Rules

What each package holds after this build. Names are Go identifiers; only what is new or changed is listed. Behaviour is in the capabilities; see [research.md](research.md) for how.

## `internal/config` (changed)

| Entity | Change |
| --- | --- |
| `Requirement` | Typed instead of raw YAML (R2): `Asks`, `Place`, `Written`; `Link *LinkRef`, `All`, `Where *Selector`, `Min` (1 unless given), `Max` (−1 unless given); `Field`, `Section string`; `Text *regexp.Regexp`; `Items *NameRef`; `Document *Selector`; `Tagged bool`; `File string`, `Key []string`, `Value *string`; `Any []Requirement`; existence rules: `Path string`, `Type *NameRef`. |
| `LinkRef` | New: `Text`, `Place`, `Links []*Link` (the links of that name), `Inverses []*Link` (the links whose inverse has that name). Filled by `resolveLink`. |
| `Selector` | + `Written string`, the selector as flow YAML. `TypeRefs` resolve to the types that `type` names, as now. |
| `Rule` | + `SelectWritten`, `FilesWritten`, `OnWritten string` (R11). `Hint`, `Fix` unchanged, as written. |
| `Traits.Has(name)` | New: whether a type has a trait by its name. |
| `Commands` | New: every command a fix may name, in the order of REQ-CFG-022, each with `Built bool`; `update` is built and refused in a fix. `Command(fix)` gives the command a fix names, one or two words. |
| `Load(r, lib, source)` | + `source *library.Library`, nil but for `pack test`: a second library whose copies are taken after the repository's and before the installed library's, and need no pin (R13). |
| `Copy.Source` | + `FromSource` (`"source"`), named `<source>/…` in output. |
| `Model.SetBy(name)` | New: `""` (default), `"preset <name>"` or `"profile"`. |
| `Model.LockedBy(name)` | New: `""` for a rule locked where declared, a preset's name, or `"engine"` for `config.invalid`; with the severity. |
| Loader checks | REQ-CFG-022 (the list of commands), REQ-CFG-039 (placeholders each requirement gives) and REQ-CFG-040 (parts that fit), as `config.invalid` with the texts of [contracts/configuration.md](contracts/configuration.md). |

## `internal/documents` (changed)

| Entity | Change |
| --- | --- |
| `Node.Title`, `Node.Owner` | New: as text, for `fields` (REQ-RUL-005). |
| `Node` item range | New, unexported: the offsets of the item's lines below its heading, up to its end. |
| `(*Node).Text()` | New: the text a `text` requirement reads (R3). |
| `(*Node).Section(name)` | New: `(text string, found bool)` for a document or an item (R3). REQ-DOC-008 uses it. |
| `Graph.Path` | New: `map[string]*Document`, the loaded documents by path. |

## `internal/code` (changed)

| Entity | Change |
| --- | --- |
| `Check(r, m, g)` | → `diags, tagged map[string]bool`: the ids that a tag covering code names. |

## `internal/rules` (new)

| Entity | Fields / signature | Notes |
| --- | --- | --- |
| `Check(r *repo.Repo, m *config.Model, g *documents.Graph, tagged map[string]bool)` | → `[]diag.Diagnostic` | Every node rule and existence rule in use, at its declared severity; diff rules are skipped (REQ-RUL-001). |
| `Match(sel *config.Selector, n *documents.Node)` | → `bool` | R5. An unexported evaluator holds `m`, `tagged` and the inverse index. |
| `violation` | `rule *config.Rule`, `node *documents.Node`, `file string`, `at text.Place`, `detail *string`, `values map[string]string`, `message string` | Becomes one `diag.Diagnostic` with the filled hint and fix (R9). |
| `inverse` | `map[*documents.Node]map[*config.Link][]*documents.Node` | Sources by target, built once per check (R6). |
| `readKey(r, path, key)` | → `(text string, problem string)` | R7: JSON, YAML, TOML; `problem` says what was found when there is no scalar. |
| `Concerns(m, rule, t *config.Type)` | → `bool` | R12, three-valued. |
| `Fill(s string, values map[string]string)`, `SplitFix(fix, values)` | → `string`, `[]string` | R9; `explain` prints both as written. |

## `internal/fixtures` (new)

| Entity | Fields | Notes |
| --- | --- | --- |
| `Component` | `Kind`, `Name`, `Folder` (relative to the current folder, with `/`), `Source` (the folder above `<kind>s/`) | REQ-FXT-001. |
| `Fixture` | `Name`, `Dir`, `Description`, `Expect []Entry`, `Date string`, `HasBase bool`, `Gen bool` | REQ-FXT-002. |
| `Entry` | `Rule`, `Node`, `File`, `Severity`, `Suppressed`, `Detail *string`, `Written` (the keys as written, in order) | Pairs by R13. |
| `Result` | `Component`, `Fixture`, `Outcome` (`pass`, `fail`, `skip`), `Reason *string`, `Missing []Entry`, `Unexpected []diag.Diagnostic` | REQ-FXT-007. |
| `Run(components, lib, check)` | → `[]Result`, `[]diag.Diagnostic`, `*diag.EnvError` | `check` is `cli.checkRepo`, passed in so that `fixtures` does not import `cli`. |

## `internal/diag` (changed)

| Entity | Change |
| --- | --- |
| `Diagnostic.Fix` | `*string` → `[]string`; nil is `null` (ADR-036). |
| `Check.Varies` | New: `true` for `document.placeholder` and `code.uncovered`. |
| `Report` | + `Rules *RulesPart`, `Explained *ExplainPart`, `Refused *Refusal`, `Fixtures *FixturesPart`, each written by `WriteText` and `WriteJSON` in the shapes of the references and [contracts/commands.md](contracts/commands.md). |
| `RulesPart` | `Lines []RuleLine`: `Name`, `Kind`, `Component *string`, `Description`, `Severity *Severity` (nil for `varies`), `Default *Severity`, `SetBy`, `Locked *Lock`. |
| `ExplainPart` | `What` (`rule`, `check`, `type`), `Name`, and the fields of CMD-explain's `explained` for each. |
| `Refusal` | `Message`, `Names []string`. Outcome `violations`, exit status 1. |
| `FixturesPart` | `Results`, `None []string` (components without fixtures, for text only), `Tested{Passed, Failed, Skipped}`. |
| `WriteText` | Writes ` Fix: <args>` after the hint, quoted as REQ-OUT-001 says. |

## `internal/cli` (changed)

| Entity | Change |
| --- | --- |
| `checkRepo(r, lib, source, date)` | New: the body of `runCheck`: configuration, documents, code, rules, gate. → `diags, *diag.Checked, *diag.EnvError`. |
| `runCheck` | Calls `checkRepo`. |
| `runRules`, `runExplain`, `runPackTest` | New commands `rules`, `explain <name>`, `pack test [<folder>...]`; `Main` dispatches them, and the usage hint lists them. `explain` takes exactly one name; `pack test` takes folders and needs a git working tree only without them. |

## Unchanged and used

- `repo.Repo` (`Files`, `Lookup`, `InOther`, `Read`) for existence rules and structured files; `config.PathGlob.Match` for `files`.
- `gate.Apply`: severities, `ignore` and waivers, which match a rule's violation by its node or, for an existence rule, by its file.
- `library.Open`, which lists any folder of `packs/`, `bridges/` and `presets/`, for the source under test.
- `text.NewSource` for structured files: UTF-8, no byte-order mark, LF.
