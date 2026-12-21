# Research: Code

The requirements that the feature delivers fix the behaviour: REQ-TAG-001 to REQ-TAG-007 in CAP-code, REQ-DOC-001 in CAP-documents and REQ-OUT-005 in CAP-output, with the reference CMD-check. This file records only how the engine is built to meet them. It builds on the choices of the builds before it (`specs/001-load/` to `specs/003-configuration/`): Go, the git file set of `internal/repo`, `config.PathGlob`, the graph of `internal/documents`, `diag`, and `gate`. None of them changes.

The rule for every choice below is the user's: as simple as the requirements allow. No dependency is added; nothing needs more than the standard library.

## R1. One new package, `internal/code`

**Decision**: Everything about code lives in a new package `internal/code`, in two layers:

- **A pure reader.** `code.Parse(b []byte, marks []string) *File` turns the bytes of one file into its lines, its tags and the region of each tag. It knows no repository, no configuration and no graph, so the scenarios of REQ-TAG-004 test it directly (R8).
- **The check.** `code.Check(r *repo.Repo, m *config.Model, g *documents.Graph) []diag.Diagnostic` finds the code files (R2), parses each with its marks (R4), and reports the five checks against the graph (R6, R7).

`documents.Check` returns its `*Graph` instead of the set of ids it gives today; the set becomes `Graph.IDs()`. `runCheck` calls `code.Check` after `documents.Check`, only when the configuration has no error (REQ-DOC-001), and passes both lists of diagnostics to `gate.Apply` together, so severities and waivers apply to code checks as to every other.

**Rationale**: Regions are needed later by tracing (builds `rules`, `diff-rules`, `history`), which will call the same reader on the files of a diff. Keeping it apart from the graph makes that reuse free and keeps `internal/documents` about documents.

**Alternatives considered**: Checking code inside `documents.Check`: one call fewer, but the reader would then sit with the Markdown reading it shares nothing with.

## R2. Finding the code files

**Decision**: `code.Files(r, m)` takes the paths of `r.Files`, sorted, and keeps a path when:

- it is no gitlink and no symbolic link (neither is followed nor read, and neither is reported),
- it lies below no folder that is another repository (`r.InOther`),
- it is still in the working tree (`r.Present`),
- a glob of `code.include` matches it, and no glob of `code.exclude` does, through `config.PathGlob.Match` as for documents.

Without `code.include` the list is empty. The file set is that of ADR-030, so ignored and untracked files, `.git/info/exclude` and `core.excludesFile` behave as REQ-TAG-001 asks with nothing added. A code file that cannot be read is skipped silently: REQ-TAG-003 says to report nothing about a code file's content, and the file set already holds only files git sees.

**Rationale**: The same rules as for documents (REQ-DOC-002), minus the Markdown suffix and the managed folders.

## R3. Lines: bytes, LF, and a byte-order mark

**Decision**: The reader does not use `text.Source`, which refuses bytes that are not UTF-8 and ends a line at a CR alone. It reads the file's bytes as they are:

- a UTF-8 byte-order mark at the start is dropped;
- a line ends at each LF, and a CR directly before that LF is dropped with it; a CR anywhere else stays in the line;
- the last line counts when it has no LF; a file that ends in LF has no empty line after it;
- a line is **blank** when it holds only spaces and tabs; its **indentation** is the number of spaces and tabs before its first other byte, each counting one;
- a **column** is the byte offset in the line, after the byte-order mark, plus one.

No byte is decoded, so Latin-1 and UTF-8 read alike, and a UTF-16 file never shows the bytes of a comment mark followed by `bondstone:` and so holds no tag, with nothing to detect (REQ-TAG-003).

**Rationale**: ADR-035: lines are those git compares. Documents keep their own reading.

## R4. Tags

**Decision**: The marks of a file are the ten built-in ones followed by the `marks` of every entry of `code.comments` whose `files` glob matches it. A run of bytes is **marks alone** when it can be cut, from its start to its end, into marks of that list (a small table over the run's positions; runs are short).

A line is a tag when:

1. it holds `bondstone:`; the first occurrence counts;
2. the text between its indentation and that occurrence, split at spaces and tabs, is one run or more, each marks alone, so that `#bondstone:` and ` * bondstone:` are tags, and `x = 1  # bondstone:` and `# Bondstone:` are not;
3. after `bondstone:`, split at spaces, tabs, commas and CR, the runs that are left once the runs at the end that are marks alone are dropped are one or more: these are the ids, each with the column of its first byte.

A CR can only stand in a line alone (R3); it is a separator so that it is never part of an id. Ids are compared with node ids byte for byte.

A tag's place is its line and the column of `bondstone:` (for `code.empty-region`) or of each id (for the checks on ids).

## R5. Regions

**Decision**: `Parse` gives each tag a region, a first and a last line, empty when the last is before the first:

1. **Groups.** Tags on consecutive lines form a group; every tag of a group gets the region of the group's last tag, at line `t` with indentation `d`.
2. **Blank below.** When line `t+1` does not exist, the region is empty. When it is blank: the region is the **whole file**, lines 1 to the last line that is not blank, when every line above the group's first tag is blank or starts with a mark of the file after its indentation and a line below the group is not blank; otherwise it is empty. A group with nothing but blank lines below it covers no code, as one on the last line does (found in the audit of the build).
3. **Otherwise** it starts at `t+1`, whose indentation is `f`, and ends before the first later line that is a tag with indentation `≤ d`, or that is not blank, follows a blank line and has indentation `≤ f`; or at the end of the file. Blank lines at its end are then dropped.

A tag inside a region is found by the same loop and has its own region; the outer region does not stop at it unless it is indented no deeper than the outer tag. Each tag's region is found by one forward walk from it, so a file costs at most the number of tags times its lines, which is small in practice.

Checked by hand against every scenario of REQ-TAG-004 and REQ-TAG-006: *A block* gives 2–5 and 8–9; *A tag inside a block* 5 and 2–8; *A neighbour* 2–3; *A line at the margin* 2–3; *The whole file* 1–9 and 8–9; *No code* two empty regions; *A tab counts as one* 2–4.

**The whole file and its tags.** The whole-file region ends at the last line that is not blank, as other regions do; that is the only reading of "without the blank lines at its end" that also applies to it.

## R6. Checks of the ids a tag names

**Decision**: For each id of each tag, whether or not the tag covers code (REQ-TAG-005):

- `g.ByID[id]` is empty: no diagnostic when `g.Known[id]` (the ids of documents that are not loaded and of their items, as `link.broken` already uses), else `code.unknown-node`;
- otherwise, against the first node with that id in path order (a second one is already an `id.duplicate` error): `code.not-traceable` when its type has no `code-traceable`, else `code.retired` when its status is under `retired`.

Each is at the tag's line and the id's column, on the code file, with `Node` nil and `Detail` the id. `Fix` is nil: no bondstone command fixes a tag.

A tag whose region is empty gets `code.empty-region` at the column of `bondstone:`, with `Detail` its ids joined by `, ` (REQ-TAG-006).

## R7. Coverage

**Decision**: The covered ids are the ids of every tag whose region is not empty. For each node of `g.Nodes` that has an id and a type with `code-traceable` (REQ-TAG-007):

- it needs code when its status is in `needs-code`, or, when `needs-code` is empty, when its status (empty included) is not in `retired`; an item already carries its type's default status (build `check`);
- it is reported as `code.uncovered` when it needs code and its id is not covered, at `FileOnly(document path)` for a document and at its heading for an item, with `Node` its id and `Detail` nil.

**Severity.** The diagnostic is created with the trait's `severity`, or `warn`. `gate.applySeverities` already replaces it only when a preset or the profile sets `code.uncovered` (`Model.Severity` reports `set`), and drops it at `ignore` after that. So a type at `ignore` is silent unless the profile sets another severity, and a profile's severity holds for every type, with nothing new in `gate`.

A tag names one node: a document's id and an item's id are different ids, so neither covers the other without anything added.

## R8. Tests

**Decision**:

- **Scripts.** One testscript per scenario of REQ-TAG-001, 002, 003, 005, 006 and 007 (35 scripts), named `req-tag-<nnn>-<scenario>.txtar`. The harness already has all they need: `crlf`, `mixedeol`, `bom`, `utf16le`, `latin1`, `gitlink`, `symlink` with `[!symlink] skip`, and `cmp` of two outputs.
- **Regions.** The scenarios of REQ-TAG-004 say "bondstone reads its tags", and no command shows a region's lines yet. They are a Go test, `TestRegions` in `internal/code`, whose comments name the scenarios. Each file is a fixture in `internal/code/testdata/regions/<scenario>.txtar` holding the code and the expected regions, so that no tag text sits in a Go file. *Line endings do not move a region* builds its CRLF, byte-order-mark and lone-CR copies of the fixture of *The whole file* in the test.
- **Existing Go tests.** `TestEveryCheckIsExplained` lists the five new checks and asks that `code.uncovered` say its default comes from the type. `TestEveryDiagnosticHasAHint` also runs `req-tag-*.txtar`. `TestDocumentsOfThisRepository` now covers code, since `check` reads it; the example's copy in `TestPinsOfThisRepository` also runs `check` and must report nothing (Done When).

**Rationale**: AGENTS.md makes a scenario that no repository can show a Go test, and keeps tag text out of Go files.

## R9. This repository and its example

The profile's `code` section is already written (build `configuration`). A count with the reader's rules, before the build, finds every active requirement and every experimental command of this repository tagged, no tag naming an id that does not exist, no tag followed by a blank line, and no tag text in a test file. The seven requirements of CAP-code are planned, so they pass untagged until they are built. The example's four requirements are tagged in `example/src/`. The build therefore expects no change to either profile; any diagnostic `check` reports on them is fixed in the code or the documents, never by widening `code.exclude` to hide a real tag.
