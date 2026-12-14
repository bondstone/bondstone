# Research: Adoption

The requirements under `delivers` and the references CMD-baseline, CMD-report, CMD-check, CMD-profile-check, CMD-rules, CMD-explain, CMD-waive and CMD-pack-test fix the behaviour. This file records only how it is built, choosing the simplest way the requirements allow. Nothing was left to clarify.

## R1. The list is part of the configuration

**Decision**: `config.Load` reads `.bondstone/known.yaml`, when it exists, with the reader that reads every other file of the configuration (`l.doc`), into `Model.Known`, a list of entries with `Rule`, `Node`, `File`, `Detail` (a `*string`, so that an empty detail differs from none) and `Place`, where the entry starts. Keys and values are checked as REQ-ADO-007 says, each problem a `config.invalid` at its place; a missing file is an empty list. An unknown rule or a repeated entry is no configuration error: matching reports it (R3). A function `config.ReadKnown(r *repo.Repo)` does the reading for any `repo.Repo`, so the list of the working tree, of the base commit and of the adoption commit are read by the same code, CRLF, a byte-order mark and UTF-16 included.

**Rationale**: REQ-ADO-007 asks that the list be read "as the rest of the configuration", reported by `profile check` and every command that checks the configuration, and stop a check that finds it wrong. Reading it in `Load` gives exactly that, with no new path.

**Alternatives considered**: Reading it in `check` only (then `profile check`, `rules` and `explain` would not report it).

## R2. One package, `known`, holds everything about the list

**Decision**: A new package `internal/known` matches violations with entries, reports the entries that match nothing, reports the entries added since the base, tells what a change newly adopts, and gives the bytes of a recorded or pruned list. It writes nothing; the commands write. The identity of an entry and of a violation is one key: the rule, a NUL, `node:<id>` or `file:<path>`, a NUL, and the detail or a mark for none (REQ-ADO-006). The SARIF fingerprint is the SHA-256 of the same text without the mark (R10).

**Rationale**: Matching, the gate against a base and recording all depend on the same identity and on which rules may be known; one package keeps them from drifting. The commands stay wiring.

**Alternatives considered**: Putting matching into `gate` (mixes the configuration's layers with a file of its own); putting recording into `editing` (it plans edits of documents after a check of the result, which `baseline` does not need: it writes the run's own violations).

## R3. Severities, then waivers, then the list, then trailers

**Decision**: `gate` gains `Judge`, which does what `Apply` does and also gives the diagnostics that waivers dropped and the state of each waiver (`invalid`, `expired`, in force, and how many it dropped); `Apply` stays as it is for its callers, returning only what is kept. `checkRepo` then runs, in this order: `gate.Judge`; `known.Apply(m, kept, dropped)`, which marks each kept diagnostic that an entry matches as `info` with `Suppressed` `"known"` and `Known` the line of its entry, and adds a `known.unmatched` warning, at its effective severity, for each entry that matches nothing, saying why in the first that holds of: its rule is no rule in use and no built-in check; its rule may never be known; it repeats an entry on an earlier line; a dropped diagnostic matches it, so a waiver drops it; else no such violation is reported any more; then, against a base, `Exemptions.Apply` (R8). `known.added` is found before the gate (R6) and goes through severities and waivers like every diagnostic. `checkResult` keeps the gated diagnostics before the list as `violations`, the waivers' states and the matching, for `baseline` and `report`.

**Rationale**: REQ-ADO-008 fixes the order severities, waivers, list; REQ-EXM-005 already applies trailers after waivers. Splitting `Apply` only to return what it already computes avoids judging waivers twice. A violation at `ignore` is gone before the list, so its entry is unmatched, as a fixed one.

**Alternatives considered**: Matching before waivers (a waived violation would show as known); a second judging of waivers in `report` (two codes for one rule).

## R4. Which violations may be known

**Decision**: `config.(*Model).NeverKnown(name) string` gives `""` for a rule or check whose violations may be known, and otherwise why not: `"declaration"` for a rule with `known: false`, `"preset <name>"` for one that a preset locks with `{known: false}` (recorded on the severity layers while locks are applied), `"kind"` for a diff rule and for a built-in check of the areas `config`, `history`, `exemption`, `view`, `waiver` and `known`. `baseline`, `known.Apply`, `rules` (the column `never known`, the JSON `known`) and `explain` (the sentence and the JSON `known`) all ask it.

**Rationale**: The answer depends on declarations, locks and kinds, which only the model knows; one function serves the four places of REQ-ADO-009, REQ-RUL-019, REQ-RUL-020 and REQ-RUL-022.

## R5. `bondstone baseline`

**Decision**: `runBaseline` in `internal/cli/baseline.go` takes `--prune`, `--adopted=<rev>` (its value after `=` only, as `--base`), `--date`, `--format` and `-C`.

- **Record** (REQ-ADO-005): `checkRepo` without a base; while the configuration is wrong, its diagnostics and exit status 2. Of the `violations` (R3), each error and warning whose rule `NeverKnown` accepts becomes an entry; the others are listed as `check` lists them and counted as not recorded. `known.Record(entries, old []byte)` sorts and de-duplicates the entries by rule, node or file, then detail (none first), in byte order, and writes the first line, `known:` and a block list, each value through `yamlx.Write` so that it reads back as given (REQ-EDT-002); over an existing file, every line ends as its first line ends and a byte-order mark stays. No entry left: the file is deleted, or nothing happens when there is none. New entries are counted against `Model.Known` by identity.
- **Prune** (REQ-ADO-011): `checkRepo` without a base; the entries that `known.Apply` reports unmatched are removed with `text.Editor`: a block entry from the start of its line to the start of the next entry or the end of the list; an entry of a flow list with the comma that separates it. Every other byte stays. No entry left: the file is deleted.
- **Adopted** (REQ-ADO-001): the configuration is loaded and gated (exit status 2 when wrong); the revision is resolved with `rev-parse --verify` (`repo.CommitOf`, today's `commitOf` exported); it must be reached by the local or the remote copy of the target branch as REQ-HIS-002 names them (`repo.OnTarget`, `merge-base --is-ancestor` on each copy that exists), and hold `.bondstone/profile.yaml` (`repo.AtCommit`). `editing.Adopt` replaces the value of `adopted` in place, or appends `adopted: <id>` ending as the profile's first line ends, as `waive` adds `waivers` (ADR-028).

The output is a part of its own, `diag.BaselinePart` (`changes`, `known`, `adopted`, `refused`), with a text writer and a JSON writer next to those of the editing commands.

**Rationale**: Recording is "the violations of one run", so it is the check's own result; writing bytes needs only `yamlx` and `text`, which the editing commands already use. The three modes share a command and nothing else.

**Alternatives considered**: Going through `edit()` (it checks the repository again after the edit and refuses on new errors, which recording must not do: recording never adds an error).

## R6. The list may not grow since the base

**Decision**: In `checkRepo` with a base, `known.Added` compares the entries of `Model.Known` with the list at the base commit, read with `config.ReadKnown` on the base `repo.Repo` (a list that cannot be read holds nothing), and, when the base is older than the adoption commit, with the list there as well (R7). Each entry neither holds becomes `known.added` at the entry's place, on its node or on no node, with the entry written as `<rule> on <node>` or `<rule> in <file>`, then `: <detail>`; unless the entry's node is in the base graph, or else its file is in the base commit, and the change newly adopts its rule there (R9). Nothing of this runs in the change that adopts bondstone (R7).

**Rationale**: The comparison is by identity, so order, line endings and a byte-order mark count for nothing (REQ-ADO-012); the base is read once, as for history.

## R7. The change that adopts bondstone, and the adoption commit

**Decision**: A function `history.Adoption` decides, in a check against a base, from the profile's `adopted` (read by `config` with its place; 40 or 64 lowercase hexadecimal digits, REQ-CFG-006) and whether the base commit holds `.bondstone/profile.yaml`:

- `adopted` names no commit of the repository (`repo.CommitOf`): `history.adoption-commit` at the value, on no node, with the id as detail, and the check goes on as if none were recorded (REQ-ADO-004). A check without a base never asks.
- `adopted` names a commit that the base commit is a proper ancestor of (`repo.IsAncestor` and not equal): that commit is read as the base is (`readBase`), its graph and its list are used as R6 and below say, and the change is not adopting (REQ-ADO-003).
- Otherwise, when the base commit holds no profile, the change adopts bondstone: `checkRepo` does not call `history.Check` and `known.Added`, and runs everything else, the diff rules and exemptions included (REQ-ADO-002).

`history.Check` gains one argument, the version at adoption or nil. After `match(head, base)`, each node left as added whose id the adoption graph has is paired with its version there, the pair carrying the repository it comes from, so that `companions` reads its files from the adoption commit and every check of REQ-HIS-006 to REQ-HIS-012 runs on it unchanged. What cannot be read at adoption is handled by `unreadable` as at the base.

**Rationale** (ADR-067): The checks of history stay as they are; only the matching learns a second source for nodes the base lacks. One branch in `checkRepo` skips what the adopting change may not be held to.

**Alternatives considered**: Merging the two graphs into one (the files of a pair would come from two commits, which `companions` cannot tell apart); running `history.Check` a second time against the adoption commit (would report deletions and steps of nodes the base has).

## R8. The reset trailer

**Decision**: `Model.ExemptKeys` adds `Known-Violations-Reset` while the effective severity of `known.added` is not `ignore` (REQ-EXM-001), so `trailer.Read` and `--trailer` read it with no other change, and `exemption.malformed` reports it as any key. `Exemptions.Apply` takes the key of a diagnostic from a function: a diff rule's `exempt`, or `Known-Violations-Reset` for `known.added`, and none for anything else. `byName` and `byCommits` take that key instead of the rule. `causes` of a `known.added` are the steps whose files, against their parent, include `.bondstone/known.yaml`, work not committed counting as the next commit (REQ-ADO-014).

**Rationale**: REQ-ADO-014 asks for exactly the exemption of REQ-EXM-003 to REQ-EXM-005 with another key and another cause; the code that does it exists and needs only these two seams.

## R9. What a change newly adopts

**Decision**: Only when an added entry is left after R6's lists, `known.Added` loads the configuration of the base commit with `config.Load(baseRepo, lib, nil)`, reading the profile, the presets and components of the repository and the pins as git stores them, through the reader of the working tree (CRLF and a byte-order mark alike). An environment error or a profile that is not a map means nothing is in use at the base. A component taken from the library is in use at the base in the version in use now only when its pin at the base equals its pin now; one from the repository only when its manifest's `version` is the same; an unreadable one is not in use. A rule is newly adopted on an entry when it is no built-in check and the base does not use it (no such rule there, or its declaring component is not in use there in the version now); when its effective severity at the base is `info` or `ignore` and now `warn` or `error`, built-in checks included, a default that varies by node counting as neither; or when the entry's node has a type whose component is not in use at the base in the version now. `VerifyPins` is not run on the base.

**Rationale** (ADR-066): `config.Load` already takes a `repo.Repo` and reads any copy of the configuration; comparing pins and versions after loading gives REQ-ADO-013's rule "the version in use now" without a second loader. Loading only when needed keeps a check without added entries as fast as now (REQ-HIS-013).

**Alternatives considered**: A reader of the base configuration of its own (a second parser of profiles and manifests that would drift); loading the base configuration on every check against a base (a cost nobody needs).

## R10. SARIF

**Decision**: `diag.WriteSARIF` writes the report of `check` as REQ-OUT-007 and CMD-check say, with `encoding/json` on ordered objects (`diag.Object`), indented by two spaces. `command()` accepts `--format sarif` for `check` only; any other command gives the command-line error of an unknown format, with the hint that lists its formats, and writes nothing to standard output. `runCheck` adds to the report, when the format is SARIF, the description and effective severity of each rule or check that has a result (`Report.SARIF`). Choices left open:

- `message.text` is the text line after `<rule>: `, from the function that writes the text line, so the two cannot differ.
- A URI path segment keeps the unreserved characters, the sub-delimiters, `:` and `@` (RFC 3986 `pchar`), and percent-encodes every other byte of its UTF-8 in uppercase hexadecimal; segments are joined by `/`.
- A built-in check whose default varies by node and that no layer sets gets `defaultConfiguration.level` `"warning"`, since SARIF needs one level and each result carries its own.
- An environment error gives a log with no rule and no result; a wrong configuration gives its `config.invalid` results. Both have `executionSuccessful` `false`.
- The version is `version.Engine`.

**Rationale**: The fingerprint is the identity of R2, so a host follows a violation exactly as the list does (ADR-065). Writing the message from the text line keeps text, JSON and SARIF in step.

## R11. `bondstone report`

**Decision**: `runReport` in `internal/cli/report.go` runs `checkRepo` with the base options as `check` takes them; while the configuration is wrong it reports those diagnostics with exit status 2; otherwise it lists no diagnostic and ends with 0 (REQ-REP-005). A new package `internal/tally` counts from what the check gives: nodes of each type in use with nodes, by status in the lifecycle's order (REQ-REP-001); for each type with `code-traceable`, the nodes that need code as `code.uncovered` judges it and how many are tagged, the percent rounded down, `null` without one (REQ-REP-002); the waivers by state from `gate.Judge`, those in force whose `until` is at most `--days` after the date listed by `until`, then place (REQ-REP-003); the entries of the list, matched, unmatched and matched by rule, from `known.Apply` (REQ-REP-004); and, with a base, the violations with `Suppressed` `"exempted"` by the key of their trailers, each with its commits in the order of the change, the next commit last. `--days` is a whole number from 0, 30 by default; any other value is a command line that cannot be parsed. `report` is built in `config.Commands`, so a rule may offer it as a fix (REQ-CFG-022), and joins `cli.Commands`.

**Rationale**: Every count is a view of what the check already computes; one package of plain functions turns it into the report's part. "Needs code" is the condition of `code.checkCoverage`, written once more as `(*config.CodeTraceable).Needs(status)`, since this build modifies no requirement of CAP-code and leaves its tagged code as it is; a unit test of `tally` holds both to the same answers.

**Alternatives considered**: Counting inside `cli` (mixes counting with wiring, as `athand` avoided).

## R12. Waivers never cover the checks on known violations

**Decision**: `gate.judge` refuses a waiver of `known.unmatched` or `known.added` as it refuses one of `exemption.malformed` (REQ-CFG-035); `editing.waivable` refuses `waive` the same way (REQ-EDT-017). Both say that no waiver covers a check on known violations.

## R13. Fixtures

**Decision**: A fixture's `head/` and `base/` are real repositories checked by `checkRepo`, so the list is read, matched and compared with the base with no code of the fixtures (REQ-FXT-009). `fixtures.suppressedAlike` drops its special case: `suppressed: known` pairs only with a known violation, as `exempted` with an exempted one. The three scenarios are scripts with fixtures of a pack in their archive.

## R14. Tests

**Decision**: One testscript per scenario, `req-ado-`, `req-rep-`, `req-out-007-`, `req-fxt-009-` and the new scenarios of REQ-OUT-001, REQ-OUT-002, REQ-CFG-006, REQ-CFG-035, REQ-EDT-017, REQ-RUL-019 and REQ-RUL-020; the scripts of REQ-CFG-022 and REQ-AGT-011 that name `report` or `baseline` as later commands switch to `graph` and `init`. `acceptance-8-adoption.txtar` holds scenario 8 of section 17 and compares `check --base=main --format json` with `want.json`. `TestScripts` adds `req-ado-` and `req-rep-` to `hintedScripts` and reruns `report` as JSON; `baseline` edits, so the check after it is what holds the hints. CRLF and a byte-order mark with the harness's `crlf` and `bom`; UTF-16 with `utf16le`; `\` in paths under `[windows]`; histories built with commands of git 2.25 as AGENTS.md says. Unit tests where a script cannot see the detail: identity and matching order in `known`, `Record` sorting and line endings, `Prune` spans in block and flow lists, the URI encoder and the fingerprint in `diag`, the adoption pairing in `history`.

## R15. Tags

**Decision**: Each requirement is tagged on the function that holds it: REQ-ADO-001 on `editing.Adopt` and the refusals of `runBaseline`; REQ-ADO-002 and REQ-ADO-004 on `history.Adoption` and its branch in `checkRepo`; REQ-ADO-003 on the pairing in `history`; REQ-ADO-005 on `known.Record` and the recording in `runBaseline`; REQ-ADO-006 on the identity; REQ-ADO-007 on `config` reading the list; REQ-ADO-008 on `known.Apply`; REQ-ADO-009 on `NeverKnown`; REQ-ADO-010 on the unmatched entries; REQ-ADO-011 on `known.Prune`; REQ-ADO-012 on `known.Added`; REQ-ADO-013 on what is newly adopted; REQ-ADO-014 on the key and causes in `Exemptions`; REQ-REP-001 to REQ-REP-005 on `tally` and `runReport`; REQ-OUT-007 on `WriteSARIF`; REQ-FXT-009 on `suppressedAlike`; the changed active requirements where their code changes. REQ-ADO-015 holds when `baseline` and `check` run together and has no code of its own: it is tagged with REQ-ADO-012 on `known.Added`, and AGENTS.md says so. `CMD-baseline` is tagged on `runBaseline`, `CMD-report` on `runReport`.
