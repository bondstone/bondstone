# Research: Exemptions

The behaviour is fixed by the requirements under `delivers` and by the references CMD-check, CMD-pack-test and CMD-rules. This file records only how the build meets them, the simplest way the requirements allow.

## R1. The commits of the change and their messages

**Decision**: A new `repo.ChangeCommits(root, base)` runs `git --no-replace-objects rev-list HEAD ^<base>` for the ids of the commits that HEAD reaches and the base does not, and reads each commit object through the `cat-file --batch` process that `repo` already has: its `parent` headers and its message, the bytes after the first empty line. The message is read with a byte-order mark at its start dropped and every CRLF read as LF. Commits are then ordered as REQ-OUT-002 lists exemptions: a commit before those that descend from it, otherwise by id (Kahn's algorithm, the smallest id first among those ready). The id of HEAD comes from the same `rev-parse --verify` that `FindBase` uses, for the work that is not committed (R6).

**Rationale**: `rev-list A ^B` is exactly "HEAD reaches and the base does not", and git 2.25 has it; `--no-replace-objects` keeps replace refs out of it, as every command of `repo` already does. A raw commit object from `cat-file` is the message as stored: no `i18n.logOutputEncoding`, no mailmap, no `log.showSignature`, no re-encoding, so no setting changes what is read. The parents are taken from the object as well, so that the commits compared (R6) are those that git stores.

**Alternatives considered**: `git log --format=%B`: re-encodes messages and reads settings that change its output. Walking parents with `cat-file` alone: telling which commits the base reaches needs a walk of the base's whole history, or one `merge-base --is-ancestor` process per commit. `rev-list --parents`: the parents are in the object already.

**Consequence**: `rev-list` joins the git commands that AGENTS.md lists for a check against a base.

## R2. Reading trailers

**Decision**: A new package `internal/trailer`, pure and unit-tested, holds the grammar of REQ-EXM-001 and REQ-EXM-002:

- `Read(message string, keys []string) []Trailer`: paragraphs are split by lines that are empty or hold only spaces and tabs, blank lines at the end left out; the last paragraph counts when it is not the first; a line of it is a trailer when it starts with one of `keys`, compared with `strings.EqualFold`, followed by `:` and a space or the end of the line; a following line that starts with a space or a tab continues the value, joined with one space after both are trimmed.
- `Trailer` keeps the key and value as written, `Written` (`<key>: <value>`, or `<key>:` without a value), the ids in its brackets and its reason.
- `Problems(t Trailer, isNode func(string) bool) []string`: what makes it malformed, in the order of REQ-EXM-002; none for a well-formed trailer.
- `Given(s string) (Trailer, bool)`: a `--trailer` value, `<key>:` followed by a space or the end, with a key of letters, digits and `-` that starts with a letter, as `exempt` is written.

The keys are `Model.ExemptKeys()`, which already leaves out rules at `ignore`. A `--trailer` whose key no rule in use names is not read, as a line of a commit's message with such a key is not.

**Rationale**: The grammar is small and fully specified; a package of its own is tested without git, and `fixtures.hasTrailer`, which only skipped fixtures, goes away.

**Alternatives considered**: `git interpret-trailers`: reads settings (`trailer.*`), has rules of its own for what a trailer block is, and is one process per message.

## R3. Malformed trailers

**Decision**: Each trailer with problems is an `exemption.malformed` diagnostic, built before the gate, so that severities apply to it as to any built-in check: on the change as a whole (no file, no node, no files), with `Detail` the trailer as written, a message that names the commit by 12 digits or says `given with --trailer` and lists its problems joined by ` and `, and the hint of the check. A trailer with problems exempts nothing. Ids are checked against the nodes of the working tree (`Graph.IDs()`). The texts are in [contracts/diagnostics.md](contracts/diagnostics.md).

**Rationale**: REQ-EXM-002 and REQ-OUT-001/002 fix place, detail and content; one diagnostic per trailer keeps them apart by detail when one commit has several.

## R4. Applying exemptions

**Decision**: `checkRepo` calls, after `gate.Apply`, `rules.Exempt(...)`, a new function in `internal/rules/exempt.go`, on the gated diagnostics: so severities, then waivers, then exemptions (REQ-EXM-005). Only a diagnostic of a diff rule whose `Exempt` key has a trailer is looked at. It is exempted:

1. by every well-formed trailer of the key, of any commit or given, that names its node, or the document of its item (REQ-EXM-003); never when it lies on the change as a whole;
2. by the trailers of the key that name no node, when every step (R6) that caused it carries one, and at least one step did (REQ-EXM-004).

An exempted diagnostic gets the severity `info`, `Suppressed` `"exempted"` and `Exemptions`: every trailer of 1 and, when 2 holds, of 2, in the order of their commits (R1), those given last, each once. Everything else is left as it is.

**Rationale**: Exemptions act on the result of the gate, so a waiver wins and a severity is already applied; the diagnostics carry the rule, node and files that the attribution needs (R5).

## R5. What caused a violation, without editing the diff rules

**Decision**: The cause is read from the diagnostic and the rule, not stored by the diff rules:

- no node: on the change as a whole; its causes are its `Files`, the files that set the rule off;
- on a node, for a rule that has a `traced` requirement: the steps whose own changes trace to that node's document;
- on a node, for a rule that has a `linked` requirement: the steps that added, modified or deleted a node that the requirement takes (`select`) and that names the node under the link, found again with the evaluator's own `seen`, `match` and `namedBy`.

A rule with both a top-level `traced` and a top-level `linked` requirement counts a step that does either.

**Rationale**: The code of the diff rules is tagged for CAP-rules, which this build does not change; reading the cause from what is there edits none of it. Every rule of the library has one kind of node requirement, so the union never applies to it, and it can only ask for more trailers, never fewer.

**Alternatives considered**: A cause field filled by `onChange`, `tracedReq` and `linkedReq`: simpler to read, but edits code tagged for CAP-rules, which would then have to change for no change of its behaviour.

## R6. Steps: each commit compared with its parent

**Decision**: A step is a commit of the change, compared with each of its parents, or the work that is not committed, compared with HEAD and carrying the given trailers. Steps are built only when a diagnostic needs rule 2 of R4: a no-node trailer of its key exists, and no named trailer exempted it already.

- **Files**: a new `history.Step(whole *Change, head, parent *repo.Repo) *Change` gives a `Change` whose `Files` are those of `changedFiles(head, parent)`, compared as REQ-RUL-025 compares them, and whose graphs and node kinds are those of the whole change, so that ids are traced to the nodes of the working tree as REQ-EXM-004 asks. A commit's tree is `repo.AtCommit`, opened once per commit and closed at the end.
- **Tracing**: for a step with one parent, the evaluator of the diff rules over that step calls its existing `isCode`, `touched`, `tracedNodes` and `tracedDocument`; only the loop over the step's files is new.
- **Nodes**, only for a `linked` cause: `documents.Check` of the commit and its parent, cached by commit id, and `history.Changes` between them; a node of the step is the whole change's node with the same id (ADR-042).
- **Merges**: a file counts when it differs from every parent; a node when it changed against every parent; lines as R7 says.

**Rationale**: It reuses the comparison and tracing that the whole change uses, so a commit that only changes line endings or a byte-order mark changes nothing, as REQ-EXM-004 asks, and costs nothing when no trailer without nodes needs it (ADR-049).

**Alternatives considered**: A node changed when its document's file changed: wrong for moved documents and for companions, which `Changes` already handles.

## R7. The lines of a merge

**Decision**: A new `code.MergeTouched(parents []*File, merge *File) []string`. Against each parent the line diff of `diffLines` gives the lines that the merge adds, by their number in the merge, and the lines that it removes, placed at the line of the merge before which they were removed. A line added against every parent touches the tags whose region in the merge holds it, as `Touched` does; a removal at the same place against every parent touches the tags whose region holds the removed lines in each parent. A parent without the file counts as an empty file. The result is sorted, each id once.

**Rationale**: REQ-EXM-004 counts "a line that it adds or removes compared with every parent". A clean merge adds nothing against both parents, and a resolved conflict adds its new line against both. Comparing ids instead of lines would count a clean merge of two edits under one tag.

## R8. Output

**Decision**: `diag.Diagnostic` gains `Suppressed string` and `Exemptions []Exemption` (`Commit`, `Trailer`, `Nodes`, `Reason`). `diag.Line` writes ` Exempted: ` and each trailer with ` (commit <12 digits>)` or ` (next commit)`, `; ` between them, before ` Hint: `; `toJSON` writes `suppressed` and `exemptions`, `nodes` always a list. Sorting is unchanged: an exempted violation keeps its place. `exemption.malformed` joins `diag.Checks`, with its explanation, so `rules` lists it and `explain` explains it with no change of their own.

## R9. Configuration

**Decision**: `config/rules.go` reports `exempt` equal, without regard to case, to `Known-Violations-Reset` as `config.invalid` at the value (REQ-CFG-022). `gate.judge` refuses a waiver of `exemption.malformed` with its own reason (REQ-CFG-035).

## R10. The command line

**Decision**: `check` takes `--trailer` (repeatable, a `flag.Func`) and `--no-exemptions`. `command()` refuses either without `--base`, both together, and a `--trailer` that `trailer.Given` refuses, with exit status 3 and the texts of [contracts/commands.md](contracts/commands.md). `runCheck` passes them to `checkRepo` in `baseArg`; `pack test` passes none, so its fixtures read only the trailers of their commit.

**Consequence**: The call in `runCheck` lies in a region tagged for REQ-DOC-001, and `TestCheckWithinSeconds` (R12) in one tagged for REQ-HIS-013; neither requirement changes. As the user decided on 2026-12-10, the commit that makes these edits carries `Spec-Impact: [CAP-documents, CAP-history] <reason>`, which exempts both for the whole change. No other edit lands in a region tagged for a capability or a command that this build does not modify.

## R11. Fixtures

**Decision**: `fixtures.runOne` no longer skips: every fixture with a base is checked with its message as that of its one commit, which `build` already makes. `CheckFunc` gives no exempt keys any more; `SkipReason` and `hasTrailer` go. `Entry.Suppressed` keeps its value, and `Compare` pairs an entry with `suppressed: exempted` only with an exempted diagnostic, and an exempted diagnostic only with such an entry; `suppressed: known` pairs with nothing, since no violation is known yet. The JSON shape keeps `skip` and `reason`, always `null` now.

**Rationale**: REQ-FXT-005, 007 and 008. The fixtures `exempted` of `starter`, `starter-cli` and `bug-capability` should pass as written; one that fails only because its component is wrong goes to the user before the component changes and is pinned again.

## R12. Tests

**Decision**:

- One script per scenario: 40 of CAP-exemptions (`req-exm-001` to `007`), the new scenarios of REQ-CFG-022, REQ-OUT-001, REQ-OUT-002 and REQ-FXT-005, and the changed ones of REQ-CFG-035, REQ-FXT-005 and REQ-FXT-007, whose files are renamed with their scenarios.
- Acceptance 14 as `acceptance-14-<part>.txtar` on a repository of its own, one per part (no record, no cause, no changed spec, all three, the spec was right, the trailer on another commit), each with `want.json`, expanded with commit ids.
- Scripts that compare whole JSON diagnostics take in `"suppressed": null, "exemptions": null`.
- The harness's `rev NAME REVISION` also sets `NAME_SHORT`, the first 12 digits, for text output; AGENTS.md says so.
- Go tests: `TestFixturesOfTheLibrary` wants none skipped; `TestEveryCheckIsExplained` covers `exemption.malformed`; `TestCheckWithinSeconds` commits its change with `Spec-Impact: none (<reason>)` and tags one changed code file for a requirement whose capability the change leaves alone, so that the timed check reads the messages, exempts that violation and compares the commit with its parent; it still expects exit status 0.
- Unit tests: `trailer` (grammar, problems, `Given`), `repo.ChangeCommits` (order, replace ref, CRLF and byte-order mark), `code.MergeTouched` (clean merge, resolved conflict).

Merges, several commits and `git replace` use only git 2.25: `git merge --no-ff`, `git commit --cleanup=verbatim -F`, `git replace`.
