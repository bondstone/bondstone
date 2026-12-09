# Data Model: Adapter

What this build adds to the entities that exist, by package. Everything not named here is unchanged. The behaviour of each entity is that of the requirement named; this file says only where it lives.

## `internal/config`

### Kind

`AdapterKind` (`"adapter"`) beside `PackKind`, `BridgeKind` and `PresetKind`. Folder `adapters`, manifest `adapter.yaml`. Order wherever kinds are listed: pack, bridge, adapter, preset.

### Component (an adapter)

The existing `Component`, with:

| Field | Of an adapter | Requirement |
| --- | --- | --- |
| `Kind` | `AdapterKind` | REQ-ADP-001 |
| `Tool` | new: `*Tool`, nil for other kinds | REQ-ADP-001 |
| `Types`, `TypeOrder` | its types, each `Adapted()` | REQ-ADP-002 |
| `Roles` | its role assignments, to its own types only | REQ-ADP-001, REQ-CFG-020 |
| `Views` | its views | REQ-CFG-023, 029, 030 |
| `Links`, `Rules` | always empty | REQ-ADP-001 |

`Tool`: `Name string`, `Tested []semver.Range` (each with its text, for explain).

### Profile and preset

`Profile.Adapters []semver.Ref` and `Component.Adapters []semver.Ref` (presets), read as `Packs` and `Bridges` are (REQ-CFG-006, 008, 031).

### Model

`Adapters map[string]*Component`, beside `Packs` and `Bridges` (REQ-CFG-009). `Types()` lists the types of packs, then of adapters, each by component name. `DocumentType(name)` finds a qualified or short name among both.

### Type (of an adapter)

The existing `Type`, `Kind: DocumentType`, `Pack` the adapter, `Path` its place, `ID` its id pattern or nil, `Traits` with at most `lifecycle` (statuses only), `derived-status`, `finished` and `indexed`; no `Fields`, `Sections`, `ItemOf`. One new field:

`Reading *Reading`, nil for a pack's type; `Adapted()` is `Reading != nil`.

| `Reading` field | Meaning | From |
| --- | --- | --- |
| `TitleKey string` | the top-level frontmatter key that holds the title | `title: {key: …}` |
| `TitleLevel int`, `TitlePattern *regexp.Regexp`, `TitleText string` | the level of the heading, and the pattern whose first group is the title, with its text as written | `title: {heading: …, pattern: …}` |
| `StatusKey string` | the top-level key that holds the status | `status: {key: …}` |
| `LinksInFront bool` | links are top-level keys | `links: frontmatter` |
| `LinksKey string` | links are the keys of the map under this key | `links: {key: …}` |

All empty means the type reads no title, status or links (REQ-ADP-002, 005, 006, 007).

### PathPattern

`Match(path string) (id string, ok bool)`: the whole path against the pattern, `{id}` one or more characters but `/`, `{slug}` a slug; `id` is the text of `{id}` (REQ-ADP-003, 004). `InPlace`, `Fits` and `IDFrom` are unchanged and stay those of a pack's type.

## `internal/documents`

### Document and Node (of a tool's file)

The existing `Document` and `Node`. A tool's document has `Front` nil when the file has no frontmatter, and its body is parsed only when its title comes from a heading. Its node has `ID` from the place, `Title`, `Status` and `StatusKnown` as its type's `Reading` says, `written` the link pairs, and no `Fields`, `Set` keys, items or owner. Rules, the code checks and the link checks read these fields as they read those of every node.

### Reading order in `Check`

`find` → `read` (a tool's file goes to `readTool`, every other to `load`) → `fill` for documents of packs' types only → `derive` → `ids` → `links` → `supersession`. Nothing else changes order.

## `internal/diag`

- `Counts.Adapters` (`adapters` in JSON), between `Bridges` and `Types` (REQ-CFG-028).
- New `Problem` values for the new `config.invalid` messages, each with a hint (see [contracts/configuration.md](contracts/configuration.md)).
- `ExplainPart` of a type: `tool`, `title`, `status`, `links` for an adapter's type (REQ-RUL-021).
- `ComponentLine.Kind` may be `adapter` (REQ-CMP-013).

## `internal/library`, `internal/pins`, `internal/fixtures`

- `library.Kinds` gains `adapter`; the manifest of a kind is `<kind>.yaml` as now (REQ-CMP-002, 004).
- `pins`: `adapter` is an accepted `kind`, ordered after `bridge` (REQ-CMP-005, 008).
- `fixtures`: a component folder may hold `adapter.yaml` in a folder `adapters` (REQ-FXT-001, 003).

## State transitions

None in bondstone. The status of a tool's file is what its frontmatter or its files say at the commit checked; the tool moves it.
