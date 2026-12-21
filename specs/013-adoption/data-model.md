# Data model: Adoption

What each package gains. Behaviour is in the requirements; the choices are in [research.md](research.md).

## config

| Name | What it holds |
| --- | --- |
| `Profile.Adopted`, `Profile.AdoptedPlace` | The full id of the adoption commit, 40 or 64 lowercase hexadecimal digits, and the place of its value; `""` without one. `adopted` joins `profileKeys` (REQ-CFG-006). |
| `KnownEntry` | One entry of `.bondstone/known.yaml`: `Rule`, `Node` or `File` (exactly one not empty), `Detail *string` (nil without one), `Place` (where the entry starts: the `-` of a block list, else its first character). |
| `Model.Known []KnownEntry` | The list of the working tree, in the order of the file; empty when the file is missing. |
| `ReadKnown(r *repo.Repo) ([]KnownEntry, []diag.Diagnostic)` | Reads the list of any repository, the working tree or a commit, with the configuration's reader (REQ-ADO-007). |
| `(*Model).NeverKnown(name) string` | `""` when the violations of a rule or check may be known; else `"declaration"`, `"preset <name>"` or `"kind"` (REQ-ADO-009). |
| `(*Model).ExemptKeys()` | Adds `Known-Violations-Reset` while `known.added` is not at `ignore` (REQ-EXM-001). |
| `Commands` | `report` is built (REQ-CFG-022). |

## diag

| Name | What it holds |
| --- | --- |
| `Diagnostic.Known int` | The line where the entry of a known violation starts; 0 for every other diagnostic. `Suppressed` takes `"known"` besides `"exempted"`. |
| Checks `history.adoption-commit` (error), `known.added` (error), `known.unmatched` (warn) | With their explanations (REQ-OUT-005). |
| `Report.Baseline *BaselinePart` | `Changes []EditChange` (action `created`, `edited` or `deleted`), `Known *BaselineCounts` (`Written`, `New`, `Removed`, `Unrecorded{Errors, Warnings}`), `Adopted string`, `Refused *EnvError`. |
| `Report.Tally *TallyPart` | `Nodes`, `Coverage`, `Waivers`, `Known`, `Exemptions` (nil without a base), as CMD-report's *Machine output* lists them. |
| `Report.SARIF *SARIFPart` | For each rule or check with a result: its description and effective severity. |
| `RuleLine.Known bool`, `ExplainPart` known and why | For `rules` and `explain` (REQ-RUL-019, REQ-RUL-020, REQ-RUL-022). |
| `WriteSARIF(w, *Report)` | The SARIF log (REQ-OUT-007). |
| `Fingerprint(Diagnostic) string` | SHA-256 of rule, NUL, `node:<id>` / `file:<path>` / `change`, NUL, detail. |

## gate

| Name | What it holds |
| --- | --- |
| `Judge(m, diags, run) Result` | `Kept` (what `Apply` gives), `Dropped` (what valid waivers dropped), `Waivers []Judged` (`Waiver`, `State`: invalid, expired or in force, `Dropped` count). `Apply` returns `Judge(...).Kept`. |

## known (new)

| Name | What it does |
| --- | --- |
| `Key` | The identity of an entry or a violation: rule, node or file, detail (REQ-ADO-006). |
| `Apply(m, kept, dropped) Matched` | Marks each matched diagnostic as known; gives `Diags` (with `known.unmatched` added), `Matched` and `Unmatched` entries, each unmatched with its reason (REQ-ADO-008, REQ-ADO-010). |
| `Added(m, base, adoption *Version, lib) []diag.Diagnostic` | `known.added` for each entry neither list holds and that the change does not newly adopt (REQ-ADO-012, REQ-ADO-013). `Version` is a commit read: its repository, graph and list. |
| `Record(entries []config.KnownEntry, old []byte) []byte` | The bytes of the list; nil when no entry is left (REQ-ADO-005). |
| `Prune(old []byte, drop []config.KnownEntry) []byte` | The bytes without those entries; nil when none is left (REQ-ADO-011). |

## history

| Name | What it does |
| --- | --- |
| `Adoption(m, root, base string, baseHasProfile bool) (at string, adopting bool, diags []diag.Diagnostic)` | The adoption commit to read, or whether the change adopts bondstone, and `history.adoption-commit` (REQ-ADO-002 to REQ-ADO-004). |
| `Check(..., adoption *Version)` | Pairs a node that the base lacks and the adoption commit has with its version there (REQ-ADO-003). A pair carries the repository of its base version. |

## repo

| Name | What it does |
| --- | --- |
| `CommitOf(root, rev)` | `commitOf`, exported. |
| `IsAncestor(root, a, b)` | `isAncestor`, exported. |
| `OnTarget(root, target, commit) bool` | Whether the local or the remote copy of the target branch (REQ-HIS-002) reaches the commit. |

## rules

| Name | What it does |
| --- | --- |
| `Exemptions.Apply` | Takes the key of each diagnostic from its rule's `exempt`, or `Known-Violations-Reset` for `known.added`; the causes of `known.added` are the steps that changed `.bondstone/known.yaml` (REQ-ADO-014). |

## editing

| Name | What it does |
| --- | --- |
| `Adopt(profile []byte, id string) []byte` | Replaces the value of `adopted` or appends the line (REQ-ADO-001). |
| `waivable` | Refuses `known.unmatched` and `known.added` (REQ-EDT-017). |

## fixtures, tally (new), cli

| Name | What it does |
| --- | --- |
| `config.(*CodeTraceable).Needs(status)` | Whether a status needs code, as `code.uncovered` judges it; `code` itself is not edited. |
| `fixtures.suppressedAlike` | `known` pairs with a known violation only (REQ-FXT-009). |
| `tally.Count(...) diag.TallyPart` | The counts of `report` (REQ-REP-001 to REQ-REP-004). |
| `cli.runBaseline`, `cli.runReport` | The two commands; `checkResult` gains `violations` (gated, before the list), `waivers` and `matched`; `--format sarif` for `check`; `--prune`, `--adopted=`, `--days`. |
