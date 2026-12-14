# Research: Agents

The requirements under `delivers` and the references CMD-context and CMD-explain fix the behaviour. This file records only how it is built, choosing the simplest way the requirements allow. Nothing was left to clarify.

## R1. One read-only package, `athand`, gives the context

**Decision**: A new package `internal/athand` computes what `context` lists from what the check already reads: the files at hand with their change, code, document, view and tags; the nodes with their reasons in the order of REQ-AGT-001; for each node its immutability and its next ids. It takes the repository, the model, the graph of the working tree, the views that `views.Make` gives, and, with a base, the base graph and the change that `history.Changes` gives. It writes nothing and judges no violation. The command itself, `runContext` in `internal/cli/context.go`, wires it to the reading steps and to the diff rules (R6, R7).

**Rationale**: Every input exists already: `documents.Check` gives the graph, `code.Check` the tagged ids, `code.Parse` and `code.Marks` the tags of one file with their lines, `views.Make` the files that views generate, `history.Changes` the change since a base. What is new is listing and ordering, which is one package of plain functions. The name avoids the standard library's `context`.

**Alternatives considered**: Putting it in `cli` (mixes deciding with wiring, as editing avoided with its own package); reusing `checkRepo` whole (it also runs every rule and view check, reads trailers and applies exemptions, none of which `context` may do, and it closes the base before returning).

## R2. Read as the check reads, and stop where it stops

**Decision**: `runContext` runs the steps of `checkRepo` it needs, in the same order: `loadVerified`; the configuration's diagnostics through `gate.Apply`; with `--base`, `repo.FindBase` before anything else is read, so that an environment error wins over a wrong configuration as in the check (REQ-OUT-004); while the configuration has an error, it reports those diagnostics only, with exit status 2; then `documents.Check`, `code.Check` (its diagnostics dropped, its tagged ids kept), and with a base `readBase` and `history.Changes`. The tags of each code file at hand are read with `code.Parse(b, code.Marks(m, path))` from the bytes the check reads, so CRLF, a byte-order mark, a missing last LF and Latin-1 give the same lines (REQ-AGT-003). Nothing is written: no view, no index, no object.

**Rationale**: The same functions on the same bytes give the same answer as the check, so the requirement holds by construction. Every diagnostic but those of the configuration is dropped, since `context` fails nothing (REQ-AGT-010).

**Alternatives considered**: A reading of its own for documents or tags (would drift from the check).

## R3. The paths given

**Decision**: Each argument is joined to the folder the command runs in (`-C` applied), cleaned, and made relative to `repo.Root`. Before comparing, the longest existing prefix of the path is resolved with `filepath.EvalSymlinks`, since git gives the root with symbolic links resolved (such as `/private/var` on macOS). It is refused, with exit status 1 and nothing listed, when it lies outside the root, when one of its parts is `.git`, or when it is a folder (REQ-AGT-002); the message names the path as given. Paths are written with `/` (`filepath.ToSlash`), so `src\reminders.py` on Windows is `src/reminders.py`. The files are de-duplicated and sorted by path. Without files and without `--base`, the command line cannot run: exit status 3, nothing on standard output.

**Rationale**: `filepath` does what each system needs, so no code is specific to Windows; a script line under `[windows]` tests `\`.

## R4. Whether a file at hand is code

**Decision**: A file that exists is code when `code.Files` lists it, as for the check. A file that does not exist yet is code when it matches a glob of `code.include` and none of `code.exclude`, lies below no other repository, and `.gitignore` does not ignore it, asked with `repo.Ignored` in one call for every such path, as views ask for a file not in the file set. A deleted file (with a base) is code when `code.Files` of the base lists it. A file that is not in the file set and exists, such as an ignored one, is no code and no document: nothing to read in it.

**Rationale**: The profile reads a file as code by its path and by `.gitignore`; once written, the file will be read exactly so. `repo.Ignored` already asks git without writing the index or objects; AGENTS.md's git section gains this one use.

**Alternatives considered**: An overlay with empty files through `repo.With` (would count an ignored path as code); ignoring `.gitignore` for files that do not exist (`code` would be wrong for them).

## R5. The kind of change of a file, and `changed`

**Decision**: Without a base, a file at hand that is present in the working tree is `modified`, any other `added`. With a base and files given, a file that the base commit does not have is `added`, one that the base has and the working tree no longer has is `deleted`, and every other `modified`. With a base and no files, the files at hand are `change.Files` of `history.Changes`, which already leaves out moves and files whose line endings or byte-order mark alone changed; when it is empty, the text says `The change touches no file since the base.` and JSON has empty lists. A node's `changed` is `change.KindOf(n) != ""` for a node of the working tree and `true` for a node of the base that the change deleted; `null` without a base. A deleted document is listed from the base graph, with its file there.

**Rationale**: `history.Changes` is what `check --base` compares with, so `context --base` takes the same files.

## R6. A change made of the files at hand, for the diff rules

**Decision**: A new constructor `history.AtHand` builds a `*history.Change` that holds exactly the files at hand, each with its kind (R5), and as changed nodes the document node of each document at hand with its items, `added`, `modified` or `deleted` as its file, since an item is modified whenever its document is (REQ-RUL-025). With a base, it shares the real change's matching, so that `Base(n)` and `Head(n)` answer as in the check and a `base` selector judges a node by its version at the base; without a base, the base graph is empty and `Base(n)` is nil for every node, so a `base` selector never matches (REQ-RUL-027). `rules.Asks` runs on it with two settings of the evaluator: the code files are the set R4 gives (so a file that does not exist yet can set off `{code: true}`), and `whole`, under which `touched` gives every tag of a modified file as for an added one (`code.AllCovering` of the working tree version; of the base version when deleted), as ADR-062 says.

**Rationale** (ADR-063): The diff rules then run through the code that the check runs: `setOff`, `traced`, `tracedNodes`, `namedBy`, the selectors and the hints. The two settings are the only places where judging before an edit differs from judging a change.

**Alternatives considered**: A second implementation of triggers and tracing for `context` (two answers that can disagree); running `rules.Diff` and listing its violations (a document that changed already would not be listed, and `context` must list it with `changed` `true`).

## R7. What each rule asks

**Decision**: `rules.Asks` takes each diff rule in use whose severity is not `ignore`, in the order of `m.RuleNames()`, and keeps it when `setOff` gives files. For each of its requirements: `traced` gives every traced document that the requirement's selector matches (seen at the base when deleted), changed or not, in the order of their paths; `linked` gives every node that a changed node matching `select` names under the link, or that names it under an inverse, changed or not, in the order of first naming; `changed`, `exists` and `any` name no node and give the change-wide hint. A node named by two requirements of a rule is listed once. Each node and the change-wide entry are turned into the diagnostic a violation would give, with `diagnostic(rule, ofNode(...))` or `onChange(...)`, so the hint is filled as REQ-RUL-018 says (`{link}` from `linkValues`). `runContext` passes them through `gate.Apply` with the date and without the graph's ids, so the effective severity is applied, a waiver in force drops a node or the change-wide entry, and no waiver itself is reported. A rule with nothing left is left out. Trailers are never read.

**Rationale**: The hint, the severity and the waivers are then exactly those the check gives. `any` asks one of several things, so listing the nodes of every alternative would ask more than the rule does; its hint says what it asks.

**Alternatives considered**: Listing the nodes of each alternative of `any`; filling hints in `context` itself.

## R8. Immutable documents

**Decision**: A listed document is immutable when its type has the `immutable` trait and its status is one of the trait's statuses: the status of its version at the base when there is a base (a document the base does not have is not immutable), else its status in the working tree (REQ-AGT-004). `fields` is the trait's fields, `status` first, as written; `supersede` is whether the type is supersedable. Items are never marked: the trait is of document types.

## R9. The next id of an item

**Decision**: For each listed document, `athand` gives one entry per item type whose `item-of` is the document's type, in the order the model declares them. The ids in use are those `editing.NextID` counts (`ByID` and `Known` of the graph), with a base together with those of the base graph: `athand` passes `editing.NextID` a graph whose `ByID` and `Known` hold the ids of both, so `NextID`, tagged for CAP-editing, is called and not edited. Removed items are nodes and count; an item the change deleted counts through the base. When the pattern holds `{slug}` or a `{<field>}` of the item, `id` is `null`. In either case `pattern` is the pattern with `{document.<field>}` filled in and every other placeholder as written, as the scenarios of REQ-AGT-005 give it. `heading` is the item type's heading pattern with `{id}` filled in (or, when `id` is `null`, left) and `{title}` left. `section` is the item type's section.

**Rationale**: `new` already counts ids so that none is used again (REQ-EDT-007); giving `context` the same function keeps the two from disagreeing.

## R10. Output

**Decision**: `diag` gains a `ContextPart` on `Report` (files, nodes, rules, and whether the change touches no file), and writers of its text lines and JSON beside those of the other commands, in the order and with the keys of REQ-AGT-008, REQ-AGT-009 and CMD-context ([contracts/context.md](contracts/context.md)). `Report.Base` is reused for `base`. The diagnostics are those of the configuration, written as for `profile check`.

## R11. `explain <type>` says how a node is written

**Decision**: `explainType` adds the line `Written: ...` after `Place:` or `Item of:` and the object `written` after `section` and `heading` in JSON, with the sentences of [contracts/explain.md](contracts/explain.md): `new`, with `set` the required fields without a default and the links with `min` of 1 or more, in their order of declaration; `hand`, with `keys` `status` first when the type has a lifecycle, then its fields and links in their order of declaration; `tool` for the type of an adapter.

## R12. `context` is built

**Decision**: `config.Commands` marks `context` built, so a fix that names it is offered (REQ-RUL-018) and `explain` no longer says it is not (REQ-RUL-020); the three scripts whose rule named `bondstone context` as a fix the engine lacks now name `bondstone graph`, as their scenarios do (REQ-RUL-018, REQ-RUL-020, REQ-CFG-022). `cli` keeps the names of its commands in one list, `Commands`, used by the usage hint and by the test of the skill.

## R13. The skill and its tests

**Decision**: `skill/bondstone/SKILL.md` holds the skill of REQ-AGT-011, written in the steps it names and with no name of a component, type, link, rule, built-in check or id in a code span or block; `.claude/skills/bondstone/SKILL.md` is a byte copy. Three Go tests in `cmd/bondstone/repository_test.go` hold REQ-AGT-011 to 013, which have no code of their own and are tagged on them: `TestSkill` (the frontmatter, the order of first mention, and every `bondstone <command>` in `cli.Commands`), `TestSkillNamesNoMethod` (the words of its code spans and blocks against the names that the manifests of `library/` declare, read in the test as plain YAML, the ids of `diag`'s list of checks, and the id patterns of the library's types turned into regular expressions), and `TestSkillOfThisRepository` (the two copies, line endings and a byte-order mark not counting).

**Rationale**: A Go test can see the engine's list of commands and checks and the library's sources, which no script repository holds; reading manifests as YAML keeps the test independent of how the engine loads them.

## R14. Tests

**Decision**: One script per scenario of REQ-AGT-001 to REQ-AGT-010 (28) and of REQ-RUL-035 (5); the three changed scripts of R12; `acceptance-4-snooze.txtar`, which plays the agent of REQ-AGT-014 on the example, reading only `--format json` output and running the fixes it offers, and compares the last check with `want.json`. Scripts that run on the example give `--date 2027-01-01`. CRLF, a byte-order mark and Latin-1 use the harness's `crlf`, `bom` and `latin1`; `\` runs under `[windows]` in the subfolder scenario. Scripts with a base build their history with commands of git 2.25. `req-agt-` joins `hintedScripts`, and `checkHints` runs `context` again as JSON, since it only reads (REQ-OUT-005).

## R15. Tags

**Decision**: REQ-AGT-001 on the listing and ordering of nodes in `athand`; REQ-AGT-002 on reading the paths (`cli`) and on the files at hand in `athand`; REQ-AGT-003 on the reading of the tags of a file at hand; REQ-AGT-004 on the immutability; REQ-AGT-005 on the next id, with REQ-AGT-014, which holds when `context`, `new`, `status` and `check` run together; REQ-AGT-006 on `rules.Asks`, `history.AtHand` and the two settings of the evaluator; REQ-AGT-007 on the files of the change and `changed`; REQ-AGT-008 and REQ-AGT-009 on the text and JSON of `diag`; REQ-AGT-010 on the step of `runContext` that stops at the configuration; REQ-AGT-011 to 013 on their Go tests; REQ-RUL-035 on the line `Written:` of `explainType`; REQ-RUL-018, REQ-RUL-020 and REQ-CFG-022 stay where they are; `CMD-context` on `runContext`. AGENTS.md says where the requirements without code of their own are tagged.
