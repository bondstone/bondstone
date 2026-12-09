# Research: Rules

The requirements that the feature delivers fix the behaviour: REQ-RUL-001 to 023 in CAP-rules, REQ-FXT-001 to 008 in CAP-fixtures, REQ-CFG-022, 033, 037, 039 and 040 in CAP-configuration, REQ-DOC-001 in CAP-documents and REQ-OUT-001, 002 and 005 in CAP-output, with the references CMD-check, CMD-profile-check, CMD-rules, CMD-explain and CMD-pack-test. This file records only how the engine is built to meet them. It builds on the builds before it (`specs/001-load/` to `specs/004-code/`): the git file set of `internal/repo`, the model of `internal/config`, which already reads every rule, selector and requirement and resolves the names in them, the graph of `internal/documents`, the regions of `internal/code`, `diag` and `gate`. None of them changes its behaviour; each gains what the rules need to read.

The rule for every choice below is the user's: as simple as the requirements allow. One dependency is added, for TOML (R7); nothing else needs more than the standard library and the two libraries already in use.

## R1. Two new packages and three commands

**Decision**:

- **`internal/rules`** runs node rules and existence rules on a graph: `rules.Check(r, m, g, tagged) []diag.Diagnostic`. It holds the evaluation of selectors (R5) and requirements (R6), structured files (R7), existence rules (R8), hints and fixes (R9), and `Concerns(m, rule, type)`, which `explain` uses (R12).
- **`internal/fixtures`** runs `pack test`: it finds component folders, reads fixtures, builds each fixture's repository, runs the check there and compares (R13).
- **`internal/cli`** gains `rules.go`, `explain.go` and `packtest.go`, and `check.go` splits the body of `runCheck` into `checkRepo(r, lib, source, date)`, which `check` and `pack test` both call, so that a fixture is checked exactly as `check` checks a repository.

`runCheck` then reads, in order: the configuration (stopping on an error), the documents, the code, which now also gives the set of ids that a tag covering code names, and the rules; all their diagnostics go through `gate.Apply` together, so effective severities, `ignore` and waivers apply to rules as to every built-in check, and a waiver of a node or existence rule is used when it drops one of its violations (REQ-CFG-033, REQ-CFG-037) with nothing new in `gate`.

**Rationale**: Rules read the graph, the code's tags and the repository's files, and know nothing of Markdown; keeping them out of `internal/documents` keeps each package about one thing, as build `code` did. Fixtures are a command of their own over the whole check, so they sit above it.

**Alternatives considered**: Evaluating rules inside `documents.Check`: one call fewer, but the rules need the tags, which come after the documents.

## R2. What the configuration keeps of a rule

**Decision**: `config.Requirement` stops keeping raw YAML nodes. While reading a requirement, the loader fills typed fields: `Asks`, `Place`, `Written` (the requirement as flow YAML, R11); `Link` (a `LinkRef`: the name as written, and once names are resolved the links it is the name of and those it is the inverse of), `All`, `Where` (`*Selector`), `Min` (1 unless given), `Max` (−1 unless given); `Field`; `Section`; `Text` (a `*regexp.Regexp` compiled with `(?m)`); `Items` (`*NameRef`, resolved to the item type); `Document` (`*Selector`); `Tagged`; `File`, `Key`, `Value` (`*string`); `Any`; and for an existence rule `Path` and `Type` (`*NameRef`). A `Selector` keeps `Written` too. `resolveLink` records on the `LinkRef` what it resolved instead of only checking it.

The configuration checks that the requirements add all run at load, where they are reported as `config.invalid`:

- **REQ-CFG-022.** A fix starts with `bondstone` and one of the commands of `config.Commands`, two words for `profile check` and `pack test`; `waive`, `update` and `baseline` keep their own message. The list is the one the requirement names, each with whether this engine has it (`check`, `profile check`, `packs`, `update` and, after this build, `rules`, `explain`, `pack test`); `update` is a command of the engine that no fix may name.
- **REQ-CFG-039.** After `require` is read, a node or existence rule computes what each requirement gives (`{node}`, `{document}`, `{file}`, `{status}` for every node requirement; `{link}`, and `{target}` with `all`; `{field}` for `field` and `file` with `field`; `{section}` for `section` and `text` with `section`; nothing more for `any`; `{file}` only for an existence rule's `document`), takes the intersection, and reports each known placeholder of the hint and of the fix that is outside it, naming the first requirement that does not give it. The existing check of unknown placeholders stays first, so a placeholder is reported once. Diff rules keep only that existing check.
- **REQ-CFG-040.** `min` above `max` (with the default 1), a `file` without `key` or with an empty one or a path whose extension is none of `.json`, `.yaml`, `.yml`, `.toml`, a path of `file` or of an existence rule's `document` with a placeholder other than `{dir}` and `{stem}` or a brace that opens or closes none, an existence `document` with `type` whose path does not end in `.md`, a `document` requirement whose rule's `select` does not name only item types under its own `type`, and an `items` requirement whose item type no type of the rule's own `select.type` holds. The last two are judged once names are resolved, with the select's resolved types; a requirement inside `any` is judged against the same `select`.

**Rationale**: Typed fields make evaluation a switch over `Asks` with no YAML in `internal/rules`, and every check that the requirements make of the configuration sits beside the one it extends.

## R3. What the graph gives the rules

**Decision**: `internal/documents` keeps the reading of Markdown and gives the rules what they ask through the graph:

- `Node.Title` (a document's `title`, an item's title from its heading) and `Node.Owner`, so that `fields` compares `id`, `title`, `status` and `owner` as text (REQ-RUL-005);
- `(*Node).Text() string`: a document's body below its frontmatter, or an item's lines below its heading up to its end, from the normalised source (every line ends in LF, no CR before it, no byte-order mark) (REQ-RUL-011);
- `(*Node).Section(name) (text string, found bool)`: for a document, a level-2 heading of exactly that text up to the next heading of level 2 or higher; for an item, a heading deeper than the item's own and inside it, up to the next heading of the same level or higher. Only top-level blocks of the body are headings, so headings in code, block quotes and lists do not count, as REQ-DOC-008 already reads them. A section that holds only blank lines is found with empty text; the requirement asks for more than blank lines (REQ-RUL-010). REQ-DOC-008 is moved onto the same function, with no change to what it reports;
- an item's range in its document's body, which `items` already knows while reading and now keeps on the node;
- `Graph.Path`, the loaded documents by path (REQ-RUL-017 with `type`).

`code.Check` also gives the set of ids that a tag covering code names, which it already builds for `code.uncovered` (REQ-RUL-004).

## R4. Effective severities, and who set them

**Decision**: The severity layers record, besides `set`, which layer set the severity (`preset <name>` or `profile`). `Model.SetBy(name)` and `Model.Locked` give what `rules` and `explain` show. `diag.Check` gets `Varies bool` for the checks whose default depends on the node (`document.placeholder`, `code.uncovered`), which `rules` shows as `varies` while no layer sets them.

Rule violations are created at the rule's declared severity; `gate.applySeverities` replaces it when a layer set one and drops `ignore`, as for every built-in check.

## R5. Selectors

**Decision**: `rules.Match(sel, node) bool`, all keys of one selector together:

- `type`: the node's type is one of the types the names resolved to (a qualified name already resolves to one type);
- `role`: the node's type is among `m.RoleHolders[role]` for one of the roles;
- `trait`: the node's type has one of the traits (`Traits.Has(name)`, new in `config`);
- `status`: the node's status is one of the names; an empty status matches none. `Node.Status` already holds the written status, an item's default and a derived status;
- `finished`: the status is in the type's `finished` list; a type without the trait has none;
- `tagged`: the id is in the set of R3;
- `fields`: for each field, the node sets it and one of its values equals one of the selector's. Both sides are compared as the field's type reads them: a boolean by its truth, an integer by its value, a date, a version and text by their text, a quoted and a plain scalar alike. `id`, `title`, `status` and `owner` compare as text. A field written as a list matches when one item does;
- `all`, `any`, `not`: as REQ-RUL-006 says; an empty selector holds.

## R6. Requirements of node rules

**Decision**: `rules.Check` takes each node rule, each node that its `select` matches, and each requirement of its `require` in order; each requirement gives zero or more violations, each with a place, a node, a detail and the values its placeholders need (R9).

| Requirement | Breaks when | Place | Detail |
| --- | --- | --- | --- |
| `link` + `all` | once per existing target (or source, for an inverse) that does not match `all` | the target's id in the frontmatter or field block; the node for an inverse | the target's id |
| `link` | the number of distinct existing targets or sources matching `where` is below `min` or above `max` | the node | the link as written |
| `field` | the node does not write it, or writes null, empty text or an empty list | the node | the field |
| `section` | no section of that text holds more than blank lines | the node | the section |
| `text` | the pattern matches nowhere in `Text()`, or in the section, which breaks when absent | the node | the section, or none |
| `items` | the items of that type in the node matching `where` number below `min` or above `max` | the node | the item type as written |
| `document` | the item's document does not match | the item | none |
| `tagged` | its value differs from whether the node is tagged | the node | none |
| `file` | R7 | the node | the path as filled in |
| `any` | none of its requirements holds; reported once | the node | none |

"The node" is the document without a line, or an item's heading. Targets and sources are the links of the graph: a node's `Links` whose link is one the name resolved to, or, for an inverse, every node whose `Links` hold a link whose inverse it names and list the node as a target. The inverse index is built once per check. A target id that no node has is no target (`link.broken` reports it); a repeated id counts once.

## R7. Structured files

**Decision**: `{dir}` is the folder of the node's document and `{stem}` its name without the extension; a `/` that follows an empty `{dir}` at the start is dropped. The file is looked up in the git file set: a path that is not there (ignored and untracked included), a symbolic link and a gitlink give "the repository has no file at this path" or "is a symbolic link". Its bytes go through `text.NewSource`, which refuses what is not UTF-8 and removes the byte-order mark and every CR before LF, and are then parsed by the extension:

- **JSON** with `encoding/json` and `UseNumber`, so that a number keeps its text;
- **YAML** with `go.yaml.in/yaml/v3` as a `yaml.Node`, so that a plain scalar keeps its text and a quoted one its value; aliases are followed. The strict reader of `yamlx` is not used, since a project file is no configuration of bondstone;
- **TOML** with `github.com/pelletier/go-toml/v2`: `toml.Unmarshal` into a map decides whether the file is valid, and its `unstable` parser gives the raw text of the scalar found at the key, so that `1.10` stays `1.10`. A string compares by its value.

The keys are followed map by map; a list, a map, a null, a missing key and a file that cannot be parsed each break the rule with a message that says which (contract). The node's side is its field's value as text by its field type (ADR-038): a date as `YYYY-MM-DD`, an integer in decimal, a boolean as `true` or `false`, text and versions as written; or the fixed `value`.

**Rationale**: ADR-038 compares text as written, which no TOML library that types values can give. go-toml v2 is the TOML library of the Go ecosystem that exposes its parser with byte ranges; writing a TOML parser of our own to tell valid files from invalid ones is far more code. ADR-027 lists the libraries the engine uses; ADR-039, proposed, adds this one.

**Alternatives considered**: `BurntSushi/toml`: typed values only, so `1.10` would be `1.1`. A TOML subset read by hand: smaller, but it would call valid files invalid and the other way round.

## R8. Existence rules

**Decision**: For each path of the file set, sorted, that is not a gitlink, lies below no other repository (`r.InOther`) and that a glob of `files` matches (`config.PathGlob.Match`, as for documents and code), fill `{dir}` and `{stem}` from that path and look the result up in the file set, case and all. With `type`, the path must also be a loaded document of that type (`Graph.Path`). A violation lies on the matched file without a line, with no node and the filled path as its detail.

## R9. Hints and fixes

**Decision**:

- **Hint.** The rule's `hint`, with every placeholder replaced by the violation's value: `{node}` its id, `{document}` the id of its document (its own for a document), `{file}` the file of the violation, `{target}`, `{link}`, `{field}`, `{section}` from the requirement, `{status}` the node's status or `none`. REQ-CFG-039 guarantees that each is given. Without a `hint`, the default text of the contract, which names the node or the file, holds the rule's description and names `bondstone explain <rule>`.
- **Fix.** The rule's `fix` is split at runs of spaces, then each argument is filled in, so that `Machine output` stays one argument (ADR-021, ADR-036). It is offered only when `config.Commands` says this engine has its command; otherwise `fix` is `null` and the hint stays (ADR-037).
- **Output.** `diag.Diagnostic.Fix` becomes `[]string` (nil is `null`). JSON writes the list. Text writes ` Fix: ` after the hint, the arguments joined by spaces, each that is empty or holds a space, a tab or `"` in double quotes with `"` and `\` escaped by `\` (REQ-OUT-001). No built-in check has a fix, so every other diagnostic is unchanged.

## R10. bondstone rules

**Decision**: After the configuration is checked as `profile check` checks it (`loadVerified` and `gate.Apply`; any error stops it with exit status 2), the command lists `m.RuleNames()` and `diag.Checks` together, sorted by full name, each with its kind, effective severity (or `varies`, R4), default, the layer that set it, and its lock: a rule locked where it is declared, a preset's lock, and `config.invalid`, locked by the engine. The text columns are aligned to the widest entry with two spaces between them, and a last line counts them (contract). It reads no document and no code.

## R11. Rules as written

**Decision**: `explain` shows a selector, `files`, `on` and a requirement as written, in flow YAML: `yamlx.Flow(node)` writes a map as `{k: v, …}` in the order written, a list as `[a, b]`, and a scalar as it was written, quoted when the YAML reader would read it otherwise. The configuration keeps that text on the rule when it reads it (R2), so no YAML node outlives loading. JSON gives the same parts as objects, lists and strings, in the order written; a scalar is a string as written.

## R12. bondstone explain

**Decision**:

- **Names.** After the configuration is checked, `<name>` is looked up: a built-in check by its id; a type by its name or `pack/name`; a rule by its full name, or by its short name when no type has that name (REQ-RUL-023). One match is explained; none or several refuse, exit status 1. Several are named by full name, sorted. For none, the closest are the full names of rules and checks and the names of types whose edit distance (Levenshtein, by bytes) to `<name>`, or to their short name, is smallest, at most 3 and at most a third of the longer name, up to five.
- **A rule**: R10's fields, its parts as written (R11), its hint as written, and its fix with `(not offered: this engine has no command <command>)` when `config.Commands` says so.
- **A check**: `diag.Checks`' text, its default, effective severity, layer and lock; `config.invalid` says that its severity is `error` and cannot be changed or waived.
- **A type**: from the model, in the order of the reference's example: description and pack; id pattern and path, or the type, section and heading that hold an item; fields; sections; statuses, those allowed for new nodes, steps, default; the other traits as one sentence each; roles; links from and to it with their ends, inverse, description and count; and the rules that concern it.
- **Concerns.** `rules.Concerns` judges a node rule's `select` against a type in three values: `type`, `role` and `trait` are true or false for the type; `status` is possible when one of its statuses is among the type's statuses, false otherwise; every other key is possible; `all` and `any` combine them, `not` swaps true and false and keeps possible. A rule concerns the type unless its selector is false. A diff rule concerns it when a `nodes` trigger's selector does; an existence rule when its requirement's `type` is the type.

## R13. bondstone pack test

**Decision**:

- **Components.** Each folder given, relative to the current folder, must hold `<kind>.yaml` and lie in a folder `<kind>s`; otherwise the command cannot run (exit status 3), as for every environment error. Without folders, the folders of `.bondstone/packs`, `bridges` and `presets` at the root of the git working tree, sorted by kind and name. The source is the folder above `<kind>s/`.
- **The source as a library.** `library.Open(source)` already lists a folder of `packs/`, `bridges/` and `presets/` with their manifests and templates. `config.Load` takes it as a second library, between the repository's own `.bondstone/` and the installed one, whose copies need no pin; its files are named `<source>/…` in output, as the installed library's are `<library>/…`.
- **Reading fixtures.** Each folder of `fixtures/`, sorted. `fixture.yaml` is read with `yamlx` as configuration is, and checked as REQ-FXT-002 says; whether the head profile has waivers is read from `head/.bondstone/profile.yaml` with the same reader. Every problem is a `config.invalid` diagnostic at its place, with the path relative to the current folder; a component with one runs none of its fixtures. A fixture with `base/` is skipped with the reason of REQ-FXT-005.
- **The fixture's repository.** `os.MkdirTemp` outside the repository; `head/` copied byte for byte, symbolic links as links; then `git init --template=<empty folder>`, `git add -A` and `git commit --no-verify`, run with a clean environment: no `GIT_*` variable of the user, `HOME` and `XDG_CONFIG_HOME` set to an empty temporary folder, `GIT_CONFIG_NOSYSTEM=1`, author and committer names, e-mails and dates fixed, and `-c commit.gpgsign=false -c core.autocrlf=false -c core.hooksPath=<empty folder>`. Every one of these exists in git 2.25. The folders are removed when the fixture is done, after making every file writable, since git writes its objects read-only and Windows refuses to delete those.
- **The check.** `checkRepo` on that repository, with the fixture's `date` or today, the installed library and the source. Every diagnostic it lists, whatever its severity, is compared.
- **Comparing.** Entries with `detail` are paired first, then those without, each with the first unpaired diagnostic of the same rule, node or file, severity and suppression (in this build no diagnostic is suppressed, so an entry with `suppressed` never pairs). Pairing the narrower entries first always finds a pairing when one exists, since an entry without `detail` pairs with every diagnostic that one with `detail` and the same keys pairs with.
- **Exit status.** 2 when a fixture is wrong, else 1 when one failed, else 0.

**Not covered by a requirement**: a fixture whose check cannot run at all, such as a head profile whose `engine` range does not accept this engine, or a pin of a component that the installed library does not hold. This build reports it as a `config.invalid` error at the fixture's `head/.bondstone/profile.yaml`, with the check's message, so that the fixture is wrong and the command ends with exit status 2, as for any other wrong fixture. The user agreed: the plan's last tasks write it into REQ-FXT-002 and CMD-pack-test.

## R14. Tests

**Decision**:

- **Scripts.** One testscript per scenario of CAP-rules (78) and CAP-fixtures (20; REQ-FXT-008 is a Go test), and per scenario added or changed in REQ-CFG-022, 037, 039 and 040 and REQ-OUT-001 and 002 by the design of this build. The harness gains one command, `source PATH DIR`, which copies a folder of this repository's `library/`, fixtures included, into the script, for the scenarios that test the library's own components (REQ-FXT-001, REQ-FXT-005); `library PREFIX` keeps copying only manifests and templates. The scenarios of REQ-FXT-006 set `HOME` to a folder with their `.gitconfig` and `TMPDIR`, `TMP` and `TEMP` to a folder they check is empty afterwards. Symbolic links skip where the platform has none, as before.
- **Go tests.** `TestFixturesOfTheLibrary` in `cmd/bondstone/repository_test.go` runs `pack test` on every folder of `library/packs`, `library/bridges` and `library/presets` with the library installed beside the engine (REQ-FXT-008). `TestEveryDiagnosticHasAHint` also runs `req-rul-*` and `req-fxt-*`, and reruns `rules`, `explain` and `pack test` with `--format json`. `TestEveryCheckIsExplained` checks `Varies` on its two checks. `TestThisRepository`, `TestDocumentsOfThisRepository` and the example's copy in `TestPinsOfThisRepository` now run the rules too, and must report no error and no warning.
- **Units.** Small table tests where a script would be heavy: `Match` and `Concerns` in `internal/rules`, the quoting of a fix in `internal/diag`, and the pairing of `internal/fixtures`.

## R15. This repository and its example

The library's node rules now run here and in `example/`. The build expects, and fixes in the documents, never by a severity or a waiver: `cli/planned-untagged` on CMD-rules, CMD-explain and CMD-pack-test once their code is tagged, until they become experimental; and the example's waiver of `discovery-capability/realised`, which drops a violation and is no longer unused. A fixture of `library/` that fails is fixed in the library, which moves its pins; that is the user's decision (AGENTS.md).
