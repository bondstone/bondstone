# Research: Editing

The behaviour is fixed by the requirements under `delivers` and by the references CMD-new, CMD-status, CMD-supersede, CMD-waive, CMD-check and CMD-explain, which the design already wrote. This file records only how the build meets them, the simplest way the requirements allow. Nothing in the Technical Context was left to clarify.

## R1. Where editing lives

**Decision**: A new package `internal/editing` holds one function per command, `New`, `Status`, `Supersede` and `Waive`. Each takes the model, the graph, the repository (to read the bytes of the files it edits and see what stands at a place) and the command's arguments, and gives a `Plan`: the new bytes of each file it creates or edits, the ids it created or changed in each, and the command's own part of the report; or a `Refusal` with its message and hint. It writes nothing and runs no check. `cli/edit.go` holds the one pipeline that every command runs (R5, R6, R11), and `cli/<command>.go` the reading of its arguments.

**Rationale**: The four commands share the same questions (which type, which lifecycle step, which place, which links) and the same pipeline. A plan in memory is what lets the pipeline check before writing, as ADR-057 asks. `cli` keeps doing only what it does now: options, loading, wiring and writing.

**Alternatives considered**: Everything in `cli`: four commands and their helpers would double its size, and `editing` is testable without a command line. Commands that write and then check, restoring files on failure: rejected by ADR-057.

## R2. Editing bytes by place

**Decision**: `text.Editor` wraps the bytes of a file and the `text.Source` read from them. It takes edits at offsets of `Source.Text`, the text as read, with LF and without a byte-order mark:

- `Replace(from, to, s)`: the bytes between the two offsets, mapped back with `Source.OrigOffset`, become `s`. A span never holds a line ending, so `s` holds none.
- `Insert(line, lines)`: whole lines inserted before the line `line` (from 1; one past the last line to append). Each takes the ending of the line it follows, read from the bytes (CRLF, or LF, or a lone CR as it is); at the top of the file, that of the line below it. When it follows a last line without an ending, that line first gets the ending of the line above it, LF in a file of one line, and the last inserted line gets none.
- `Bytes()`: applies the edits from the last place to the first, so earlier offsets stay valid, keeping the byte-order mark and every byte outside the edits. Two edits that overlap are a programming error.

A file whose bytes do not change is not written (R11), so its time of modification stays.

**Rationale**: `text.Source` already remembers where each part of the text came from (REQ-CFG-002); the editor is the inverse of that mapping, in one place, for YAML, Markdown and field blocks alike, as ADR-028 decides.

## R3. Where a YAML value ends

**Decision**: `yamlx` gives places where a value starts; `span.go` adds where it ends, on the text as read:

- `Span(src, n)` of a scalar: plain, when `n.Text` stands verbatim at its place, up to its end; single-quoted, up to the quote that is not doubled; double-quoted, up to the quote not escaped by `\`. A scalar over several lines, or a block scalar, has no span: a command that would edit one refuses, saying that the value is written over several lines (ids and statuses never are).
- `LastLine(src, pairs, i)` of the `i`-th pair of a mapping: the line before the next pair's key, or before the end of the mapping, going back over blank lines and comment lines. Used to insert `status` below `title` or below the last key of frontmatter, and the entry of a waiver after the last entry of a block list.
- `FlowEnd(src, n)` of a flow sequence: the offset of its `]`, found by scanning from its `[`, skipping quoted scalars and nested brackets.
- The indentation of a block list's entries: the column of the last entry's `-` and of its first key.

**Rationale**: The YAML library gives only where a value starts; these four cases are all that the commands edit. The end of a pair taken from the next key, rather than from the value, works for any value, multi-line ones included, and leaves trailing comments where they are, as *A list that exists* of REQ-EDT-017 asks.

**Alternatives considered**: Re-encoding the tree with comments: rejected by ADR-028. Tracking ends inside a YAML parser of our own: far more code for the same four cases.

## R4. Writing a value so that it reads back

**Decision**: `yamlx.Write(s, inList)` gives `s` plain when `yamlx.Parse` reads `k: <s>` back as one plain scalar whose text is `s`, and `s` is not empty and is not read as null (`~`, `null`); in a list (a flow list, or a flow mapping in a flow list) also only when `s` holds no `,`, `[`, `]`, `{` or `}`. Otherwise it gives `"` + `s` with `"` and `\` escaped by `\` + `"`. A value with a line break or another control character never reaches it: `editing` refuses it first, naming the option that gave it (`<title>`, `--set <key>`, `--owner`, `--reason`). A list is written `[a, b]`, each element by `Write(e, true)`; a key given once is one scalar.

**Rationale**: The reader of documents takes the text of a scalar as written (REQ-CFG-005, ADR-010), so a value that parses back as the same plain text is read as given for every kind of key: `title: no` stays text and `date: 2027-01-01` a date. Round-tripping through the parser that reads it is shorter and exacter than a table of YAML's special cases.

## R5. Checking the result before writing (ADR-057)

**Decision**: `repo.Repo` gains `With(files map[string][]byte) *Repo`, a copy whose `Read` and `Present` give those bytes for those paths, and whose file set lists a created path as an untracked file. `checkRepo`, unchanged but for also giving back what it read (the model, the graph and the tagged nodes), then runs on it exactly as `check` without a base: configuration, documents, code, rules and views, through the gate, at the date of the run. The pipeline in `cli/edit.go`:

1. **Before**: `checkRepo` on the repository. While the configuration has an error, report only that (exit 2) and stop.
2. **Plan**: the command's function in `editing` (R1); a refusal ends the run (exit 1), changing nothing.
3. **Views**: `checkRepo` on the overlay of the plan, then the views of R6, added to the overlay.
4. **After**: `checkRepo` on that overlay.
5. **Compare**: each diagnostic is keyed by rule, node, file and detail. The errors after, less those before, counted as a multiset, less `document.placeholder` on a created node, are what the edit adds. Any: refuse, list the diagnostics that the edit adds and the refusal. None: write.
6. **Write** (R11), unless `--dry-run`, and report the diagnostics that the edit adds, of every severity, keyed the same way.

The checks of history, the diff rules and exemptions are not run: there is no base.

**Rationale**: Every read of the checks goes through `repo.Read` and `repo.Present`, so an overlay there checks the edited repository with no change to any check, and nothing is written before the decision. Running `checkRepo` itself, rather than a copy of its steps, guarantees that the command judges exactly as `check` does, the profile edited by `waive` included. Three checks are a few milliseconds on a usual repository, and stay within seconds at the size REQ-HIS-013 measures.

**Alternatives considered**: Removing from the second check only the `view.stale` of the views written, instead of a third check: a waiver of `view.stale` would then be judged on a state that is never written. Writing into a temporary copy of the working tree: copies every file, and git would have to list it again.

## R6. The views an edit made stale

**Decision**: From the check before, `views.Judge` on the repository says which views were current; from the check on the overlay, `views.Make` and `views.Judge` on the overlay say which are stale after the plan. Each view that was current and is stale is added to the overlay with its text and written, with LF and no byte-order mark, as `gen` writes it; every other view stays as it is. `waive` writes no view (REQ-EDT-017).

**Rationale**: REQ-EDT-004 names exactly these two states, and `views` already computes both; the functions are called, not changed.

## R7. `new`: type, id, place, frontmatter and body

**Decision**: `editing.New`:

- **Type** by `Model.DocumentType`, by short or qualified name; an item type, a type of an adapter and an unknown type are refused (REQ-EDT-008), each as [refusals](contracts/refusals.md) says.
- **Values**: `--set key=value` split at the first `=`, collected per key in the order given; refused as REQ-EDT-008 lists. A link's ids must name nodes of the graph. `--owner`, else `repo.UserName()` (`git config user.name`; unset gives ""), only for an owned type. `--status` must be in the lifecycle's `new`, else the first status.
- **Id** (REQ-EDT-007): `{slug}` is the title decomposed with `golang.org/x/text/unicode/norm` (NFD), its marks (`unicode.Mn`) dropped, lowercased, every run of other characters than ASCII letters and digits made `-`, trimmed of `-`; empty is refused. `{<field>}` is the field's value. `{n:K}` is the next number: the pattern with `{n}` as a group of digits and every other placeholder filled in is matched against every id in use, the ids of `Graph.ByID` and `Graph.Known`; the largest number, compared by length then by digits, plus one in decimal, padded to K digits; 1 when none matches. An id that a node has already is refused, naming the node and its file.
- **Place**: the type's `path` with `{id}`, `{slug}` and fields filled in. Refused when the path, or a folder above it, is a file, a symbolic link or a folder in the file set or on disk (`os.Lstat`), or lies in another repository (`Repo.InOther`).
- **Frontmatter**, each value by `yamlx.Write`: `id`, `type` (the short name, qualified when ambiguous), `title`, `status` (with a lifecycle), `owner` (when owned), the fields in their declared order that are given or have a default (`today` as the date of the run), then the links in the order first given.
- **Body**: the type's template, read where its component is (`Model.Template`, from the library or the repository, REQ-CMP-002), through `text.NewSource`, so a byte-order mark and CR are dropped; the file is `---`, the frontmatter, `---`, the template, ending in one LF.
- **Placeholders**: `documents.Placeholders` on the body, as the check counts them (REQ-EDT-011).

**Rationale**: Each step uses what the loader already resolved: patterns, lifecycles, fields, links and templates. The highest number is compared as text, so ids with more digits than an integer holds still work.

**Alternatives considered** (ADR-060): For the slug, a table of our own of letters and their base letters: a partial copy of Unicode's decompositions that would miss letters; `golang.org/x/text` is maintained by the Go project, pure Go, and adds no command or network use at run time. Without decomposition, `Zählt` would give `z-hlt`, not `zahlt` as the scenario asks.

## R8. `status`: the step and where it is written

**Decision**: `editing.Status` finds the node by id; refuses as REQ-EDT-012 lists, using `Lifecycle.Allows(from, to)` (a new method: every step when there are no `steps`, else `to` in `steps[from]`), the type's `Immutable` (the document's status in `Statuses` and `status` not in `Fields`), `DerivedStatus` and `Adapted()`. Already in that status: no plan, the line `<id> is <status> already.`, exit 0. Otherwise:

- a document with `status` in its frontmatter: `Replace` its scalar's span;
- a document without: `Insert` `status: <to>` after `LastLine` of `title`, or of the last key;
- an item with `status` in its field block: `Replace` that span;
- an item with a field block without it: `Insert` the line before the first line of the block;
- an item without a field block: `Insert` `status: <to>` and an empty line after the heading's blank line (after the heading, with a blank line first, when none follows it).

**Rationale**: The graph already holds each node's status and its place, its field block and its heading; only the insertion places are new.

## R9. `supersede`: successor, status, and links moved or kept (ADR-058)

**Decision**: `editing.Supersede` refuses as REQ-EDT-014 lists, then combines: the successor as `New` makes it, with the trait's link appended after the given links, naming the old id; the old document's status as `Status` writes it; and for every node, but the old document, with a `LinkUse` whose targets name the old id, either a `Replace` of each such target's span with the successor's id, or a kept link with its reason, the first that holds: `finished` (its status is under its type's `finished`), `immutable` (its document's status is under its type's `immutable` statuses), `other tool` (its type is an adapter's). Edits of one file are made with one editor. Moved and kept are listed in the order of the nodes' ids.

**Rationale**: Links are already resolved to their places in the graph, frontmatter and field blocks alike; a target is a scalar, so moving it is the same `Replace` as a status.

## R10. `waive`: the rule, the checks, and where the entry goes

**Decision**: `cli/waive.go` resolves the rule as `explain` does (`lookUp`, `refuseUnknown` with the closest names) and passes its full name; `editing.Waive` refuses as REQ-EDT-017 lists (`Model.Locked`; `config.invalid`, `waiver.*` and `exemption.malformed`; the target; the date against the date of the run; the reason; a waiver of the profile with the same rule and target). The entry is `rule`, then `node`, `file` or `all: true`, `until`, `reason`, each value by `yamlx.Write`:

- `waivers` a block list: lines inserted after `LastLine` of its last entry, indented as that entry;
- `waivers` a flow list: `{rule: …, …}` inserted before its `]`, after `, ` unless it is empty;
- `waivers` with no value: a block list below the key, indented by two spaces;
- no `waivers`: `waivers:` and the block entry, indented by two spaces, appended at the end of the profile.

`drops` is how many diagnostics of the check before the waiver's rule and target match, and the check after no longer has.

**Rationale**: The checks of a waiver are those that the loader already runs on `waivers` (REQ-CFG-038); refusing them before the plan gives the messages REQ-EDT-017 names, and the check after catches anything else as a configuration error added.

## R11. Writing and reporting

**Decision**: After the decision, the pipeline writes created files (making their folders), then edited files, then views, each with `os.WriteFile` of its bytes; a file that cannot be written is an environment error (exit 3), and files written before stay. The report gains `Edit *diag.EditPart`: the changes (created, edited, written, in that order and each by path), `DryRun`, `Refused` and the part of the command (`Document`, `Status`, `Superseded`, `Moved`, `Kept`, `Waiver`). The outcome is set by the pipeline, not by the diagnostics: `ok` (0) when it wrote, or would with `--dry-run`, or nothing changed; `violations` (1) when it refused; `configuration` (2); `environment` (3). Text: the change lines, the command's line, the diagnostics, the summary; a refusal writes the diagnostics and the summary on standard output and `bondstone <command>: <message>` and `Hint: <hint>` on standard error. JSON: the shape of REQ-OUT-002 with the keys in the order of each reference's table ([contract](contracts/commands.md)).

**Rationale**: The shape follows the references, which the design wrote; a summary line on standard output for every refusal, also before any check, is what REQ-EDT-005 says, so the examples of the references that show only standard error are completed when the references are checked against the code.

## R12. The command line

**Decision**: `cli.Main` dispatches `new`, `status`, `supersede` and `waive` to `command`, which reads their options with the same `flag` set: `--set` (repeated, through `fs.Func`), `--status`, `--owner`, `--dry-run` (only `new`), `--node`, `--file`, `--all`, `--until`, `--reason` (only `waive`), and `--date`, `--format`, `-C` for all. Their arguments are positional: two for `new`, `status` and `supersede`, one for `waive`; another count is a command line that cannot be parsed (exit 3). `--date` and `--until` that are not dates `YYYY-MM-DD` are too. Whether a reason is empty, or a title holds a line break, is decided by `editing` (exit 1), as the requirements ask.

## R13. The fixes that `status` makes possible

**Decision**: `config.Commands` marks `new`, `status` and `supersede` built. `rules.fixOf` and the explanation of a rule's fix already ask `config.HasCommand`, so `change-capability/built-activated`, `change-cli/commands-built` and `cli/planned-untagged` offer their fixes, and `explain` shows them offered, with no other change. `documents.replaced` gives `supersession.status` the fix `["bondstone", "status", <id>, <trait's status>]` when `Lifecycle.Allows` the step and the status may change. `diag/checks.go` adds to the explanations of `supersession.status` and `history.immutable` the commands that resolve them. The scripts of REQ-RUL-018, REQ-RUL-020 and REQ-CFG-022 are rewritten after their scenarios, with `context`, `graph` and `init` as the commands not built yet; any `want.json` that held `fix` `null` for these fixes now holds the fix.

## R14. Tests

**Decision**:

- **Scripts**: one per scenario, `req-edt-<nnn>-<scenario>.txtar`, 61; and the new or changed scenarios of REQ-DOC-012 (2), REQ-RUL-018 (2), REQ-RUL-020 (2) and REQ-CFG-022 (1). A scenario that runs a fix reads it from `check --format json` and runs it. Times of modification with `settime` and `sametime`; line endings with `crlf`, `bom`, `noeol`, `mixedeol`, compared with `cmp` against files in the archive.
- **Acceptance**: `acceptance-6-supersede` (REQ-EDT-019 on the example), `acceptance-10-scaffolded` (REQ-EDT-010), `acceptance-13-nothing-forgotten` (REQ-EDT-020), `acceptance-17-history-stays-valid` and `acceptance-17-deleting-a-decision` (REQ-EDT-021), each comparing `check --format json` with its `want.json`.
- **Each kind of edit on three files** (Done When): unit tests of `text.Editor` and `yamlx` for every kind on LF, CRLF with a byte-order mark, and a last line without LF; scripts for each command on at least one of the last two.
- **Unit tests**: `text.Editor`, `yamlx.Span`, `LastLine`, `FlowEnd`, `Write`; `editing.Slug`, `NextID`; `repo.With`.
- **Go tests**: `TestEveryCheckIsExplained` for the two explanations; nothing else of this repository's Go tests changes.

## R15. Documents, companion and this repository

**Decision**: CAP-editing and every planned requirement under `delivers` become active, the four new commands experimental, each reference checked against the code (the examples of a refusal gain the summary line of R11). The companion's `by-hand.md` and its commands, in `companion/spec-kit/extension/` and its installed copy in `.specify/extensions/bondstone/`, say to run `new`, `status` and `supersede` instead of the steps by hand, and `waive` only when the user agrees to the waiver. AGENTS.md lists `git config user.name` among the git commands, the commands in *Build and run*, and the tags of REQ-EDT-010, 019, 020 and 021. The views of this repository and its example are written by `gen`. No component of `library/` changes, so no pin moves; were a fixture to need a change, the user decides first.
