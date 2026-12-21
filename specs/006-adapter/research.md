# Research: Adapter

The requirements under `delivers` fix the behaviour; this file records only how the build meets them with the least new code. Each entry says what was chosen, why, and what else was weighed. The code named is the code as it stands on `build/adapter`.

## R1. An adapter is a fourth kind of component, loaded by the code that loads the others

**Decision**: `config.Kind` gains `AdapterKind` (`adapter`, folder `adapters`, manifest `adapter.yaml`). Everything that walks the kinds learns the fourth one, in the order packs, bridges, adapters, presets: the profile's and a preset's key `adapters` (read with `refs` as `packs` is), `settle` and `loadPacksAndBridges` in `copies.go`, `library.Kinds`, the pins' `kindOrder` and accepted `kind` values, the catalogue of `packs`, the component folders of `pack test`, and the harness's `library` command and `TestFixturesOfTheLibrary`. The model keeps adapters in `Model.Adapters`, beside `Packs` and `Bridges`, and `components()` lists packs, bridges, then adapters, so that the index of names, link and rule resolution, views, view files and counts take them in without code of their own.

**Rationale**: REQ-CFG-009, REQ-CMP-002, 004, 005, 006, 008 and 013 and REQ-FXT-001 and 003 already hold for every kind: the requirements only name the fourth one. The fingerprint (REQ-CMP-004) reads the manifest and `templates/`, whatever the kind, so it needs only the manifest's name.

**Alternatives**: An adapter read as a pack with extra keys: it would count as a pack, list as one and accept a pack's keys, which REQ-ADP-001, REQ-CFG-028 and REQ-CMP-013 rule out.

## R2. The manifest of an adapter

**Decision**: `manifest` reads `version`, `engine` and `description` as for every kind; an adapter adds `tool` (required, a map with `name`, non-empty text, and `tested`, a non-empty list of ranges read with the reader of a reference's range), `types` (required, a non-empty map), `roles` and `views`. `links` and `rules` are read as keys that are present but not allowed, as `presetForbidden` does for a preset, with a message that an adapter has none; any other key is the usual unknown key. An adapter's `roles` are read with the bridge's `roles` reader; each type they name must be one of the adapter's own, else `config.invalid` at the name, listing the adapter's types (REQ-ADP-001 *Roles of its own types only*). They are added to `RoleHolders` in `resolveRoles` with those of bridges and the profile, so a bridge's required role is satisfied by them (REQ-CFG-020).

**Rationale**: REQ-ADP-001. Reusing the range reader gives the message for `2.x` that REQ-CFG-008 already gives.

**Alternatives**: None weighed.

## R3. A type of an adapter is a `config.Type` with a reading

**Decision**: An adapter's type is a `config.Type` of kind `DocumentType`, with `Pack` pointing at the adapter (the field already means "the component that declares it"; `QualifiedName` stays `adapter/type`), no fields, sections or items, and one new field, `Reading`, which says where its title, status and links are read (see the [data model](data-model.md)). `Type.Adapted()` tells such a type apart. It is read by its own function, `readAdapterType`, with the keys of REQ-ADP-002 only, and reuses the readers that exist:

- `path` with `pathPattern`, plus one check: `{id}` occurs exactly once;
- `id` with `idPattern`, which already refuses a placeholder that names no field; since the type has no fields, any placeholder but `{n}`, `{n:K}` and `{slug}` fails there, with a message that names the adapter case (see [contracts/configuration.md](contracts/configuration.md));
- `title.pattern` with the pattern reader of REQ-CFG-024, plus one check: at least one group (`regexp.NumSubexp`); `title.heading` an integer from 1 to 6;
- `traits` with `readTraits`, after a first pass that refuses any trait but `lifecycle`, `derived-status`, `finished` and `indexed`, and any key of `lifecycle` but `statuses`;
- the pairing of `status` and `lifecycle`, checked once both are read.

**Rationale**: Rules, selectors, explain, link checks and derived statuses all work on `*config.Type`. Keeping the adapter's type that same struct, with the parts it lacks simply empty, lets every one of them take it as is; only the reader and the document reader need to know the difference.

**Alternatives**: A separate `AdapterType` behind an interface: every consumer of `*config.Type` would change, for no behaviour that requires it.

## R4. Names: adapters share the namespace of types, and name only their own

**Decision**: The packs whose types a name may refer to (`scopeOf`) become the components that declare types, packs and adapters: an adapter's scope is itself, a pack's itself, a bridge's the packs it requires, a preset's and the profile's every pack and adapter in use. Lookups that read `m.Packs[name]` for types (`resolveType`, `resolveQualified`, `notInScope`, `typesIn`, `Model.DocumentType`, `Model.Types`, explain's `typesNamed`) read a helper that finds a type's owner among packs and adapters. The link scope of an adapter is empty, so a `link` requirement, a tree's `follow`, a matrix's `path` and a column that is a link, in an adapter's view, is `config.invalid` saying that an adapter names no link (REQ-CFG-029). Messages keep their words where packs are concerned, so that no existing scenario changes; where the component is an adapter, they call it one.

**Rationale**: REQ-CFG-021 and REQ-CFG-029. The index of names is built from `components()` already, so a short name declared by a pack and an adapter is found ambiguous by the code that finds it ambiguous between two packs.

**Alternatives**: None weighed. A pack and an adapter of the same name would make a qualified name such as `x/feature` look in the pack first; no requirement covers two components of different kinds with one name, which is already so for a pack and a bridge, and this build adds nothing for it.

## R5. A tool's file is found by its whole path

**Decision**: `PathPattern` gains `Match(path) (id string, ok bool)`: the whole path against the pattern, with `{id}` as `([^/]+)` and `{slug}` as the slug expression, giving the text of `{id}`. `documents.find` keeps a file that `Match`es the place of an adapter's type, whether or not it lies in a managed folder or a pack type's place. `read` asks first which adapter types a path matches: two or more is `document.ambiguous-type` naming them, and the file is not loaded; exactly one sends the file to the tool reader (R6), never to `load`, so none of REQ-DOC-004's `document.no-frontmatter`, REQ-DOC-005's type checks or REQ-DOC-007's and REQ-DOC-010's checks reach it. The symbolic-link, read-error, generated-file and UTF-8 checks before it stay where they are and apply to both.

**Rationale**: REQ-ADP-003 says the place of an adapter's type is its pattern alone, unlike a pack type's place, which is every folder its pattern allows (`InPlace`). Matching before `load` is the one branch that keeps every check of a pack's document away from a tool's file (REQ-ADP-008), and REQ-DOC-002, 004, 005, 007 and 010 are delivered by that branch.

**Alternatives**: Marking a tool's document and skipping each check one by one: many guards, each one a chance to report about a file the tool owns.

## R6. The tool reader reads id, title, status and links, and nothing else

**Decision**: `readTool` reads the source with the reader every document uses (UTF-8, no byte-order mark, LF) and, only when line 1 is `---`, the frontmatter with the reader of REQ-DOC-004, whose problems are `document.unreadable` and leave the file unloaded; a file without that line simply has no frontmatter. The node it adds has:

- **id**: the text of `{id}` from `Match`, whatever the frontmatter says; when the type's id pattern does not match it, `id.format` at the file naming the pattern, and the node keeps the id (REQ-ADP-004). Uniqueness is the existing `ids()` (REQ-DOC-006).
- **title**: with `key`, the text of that top-level key; with `heading`, the first group of the pattern in the first top-level heading block of that level, in order, whose text matches. `markdown.Parse` lists only top-level blocks, so headings in code blocks, block quotes and lists are not among them, and its heading text is already the content without marks and surrounding spaces (REQ-ADP-005).
- **status**: with `key`, the text of that key, checked against the lifecycle's statuses (`field.invalid` at the value, naming them; no status then); with a derived status, the existing `derive()`, which already runs on every loaded document whose type has one (REQ-ADP-006, REQ-DOC-013).
- **links**: the pairs the link checker reads (`Node.written`): with `frontmatter`, the top-level keys that `linksNamed` finds for the type, and no other; with `{key: k}`, every pair of the map under `k`, a pair whose key names no link being `field.unknown` and a value that is not a map `field.invalid` (REQ-ADP-007). The checks of REQ-DOC-011 then run as for every node.

`fill`, which reads fields, sections, placeholders and items, is not called for a tool's document. `notLoaded` also notes the id that a tool's place gives, so a link to an unreadable feature is not reported as broken, as for a pack's document (REQ-DOC-014).

**Rationale**: REQ-ADP-004 to 008. Every part reuses a reader that exists; the new code is the choice of where to read.

**Alternatives**: Parsing headings again with a walk over goldmark's whole tree: the top-level blocks already exclude what the requirement excludes.

## R7. Nothing writes a tool's file

**Decision**: No change. `check`, `profile check`, `packs`, `explain` and `pack test` write no file of the repository; `update` writes only `.bondstone/pins.yaml`. The scenario *Left as they are* is a script that checks with `sametime` that the spec was not written.

**Rationale**: REQ-ADP-008. `new`, `status` and `supersede` do not exist yet; when they do, they must refuse an adapter's type, which their own builds will say.

## R8. Counts and listings

**Decision**: `diag.Counts` gains `Adapters` (JSON `adapters`, between `bridges` and `types`), counted in `count()`; an adapter's types and views are counted by the loop over `components()`. The text line becomes `… N bridges, N adapters, N types …`. The 12 scripts that hold `Configuration is valid:` and the one that holds `loaded` gain `0 adapters`. `packs` sorts by the new kind order; its column widths are already computed from the rows.

**Rationale**: REQ-CFG-028, REQ-CMP-013.

## R9. `explain` of an adapter's type

**Decision**: `explainType` adds, for an adapted type, the lines that CMD-explain shows: the first line names the adapter, the tool and its tested ranges; `Place:` says it is recognised by its place alone; `Title:`, `Status:` and `Links:` say where each is read (a derived status as now); fields and sections are left out since there are none. JSON adds `tool` (`name`, `tested`) and `title`, `status` and `links` as the adapter writes them, or `null`. `kindOf` and `byComponent` learn the kind `adapter`, ranked after bridges. Which rules concern the type is `rules.Concerns` as it is: it judges by type, role, trait and status, and the adapter's role makes the bridges' rules on `{role: change}` concern `feature`.

**Rationale**: REQ-RUL-021 and the reference CMD-explain, whose example fixes the text.

## R10. `pack test` and the library's fixtures

**Decision**: `fixtures.find` accepts `adapter.yaml` in a folder `adapters`, and the source under test is a `library.Library` whose kinds include adapters, so a bridge's fixture can use an adapter beside it (REQ-FXT-003). `TestFixturesOfTheLibrary` walks `library/adapters/` too, which runs the `speckit` fixture `passes` (REQ-FXT-008). No component of `library/` changes, so no pin moves in `example/`; this repository gains the pin of `speckit` (R11).

**Rationale**: REQ-FXT-001, 003, 008.

## R11. This repository moves onto the adapter

**Decision**: Once the adapter works, `.bondstone/profile.yaml` takes `adapters: [speckit@^1.0]` from `.bondstone/profile.full.yaml`, whose header comment it adapts, and `profile.full.yaml` is deleted. The pin of `speckit` is written by `bondstone update` only after the user agrees, as AGENTS.md requires. Then every folder of `specs/` is a feature: 001 to 005 are implemented, so `release-change/change-released` warns on each until a planned release includes them. That listing is the finish step's work (`/speckit-bondstone-finish`), which scaffolds the planned release when none exists; this plan only names it, so that a warning at that point is expected and not a defect. Violations that the move reveals in `specs/*/spec.md`, such as a link to a node that does not exist, are fixed in those files, never by a severity or a waiver (spec, *Done When*).

**Rationale**: REQ-ADP-009 *This repository*, REQ-CFG-028 *This repository*, and the spec's *Done When*.

**Alternatives**: Keeping two profiles until a release: the spec asks that `profile.full.yaml` go.

## R12. Tests

**Decision**: One testscript per new scenario, as AGENTS.md says, using `library PREFIX` for the scenarios that name `speckit`, and a repository-local adapter `tracker` written in the archive for the others. The harness's `library` command copies `adapter.yaml` and `templates/` too. *This repository* of REQ-ADP-009 and REQ-CFG-028 are held by `TestThisRepository` and `TestDocumentsOfThisRepository`, which run with the moved profile; REQ-FXT-008 by `TestFixturesOfTheLibrary`. Unit tests: `PathPattern.Match`, the title from a heading (code block, quote, list, setext, closing marks), and the reading of the adapter manifest's keys. `TestEveryDiagnosticHasAHint` covers the new scripts as it covers every `req-*` script; no built-in check is new.

**Rationale**: AGENTS.md, and the scenarios that the requirements write.
