# Contract: what the commands say about adapters

The references in `docs/cli/` already say this build's output; this file lists only where the code must follow them and fixes the one text they leave open.

## `profile check` (CMD-profile-check, REQ-CFG-028)

- Text: `Configuration is valid: <n> preset(s), <n> pack(s), <n> bridge(s), <n> adapter(s), <n> type(s), <n> link(s), <n> rule(s), <n> view(s).`, singular for 1, as the other counts are.
- JSON: `loaded` gains `adapters`, between `bridges` and `types`.
- The types and views of adapters count among `types` and `views`.

## `packs` (CMD-packs, REQ-CMP-013)

- `kind` may be `adapter`; lines are sorted packs, bridges, adapters, presets, then by name, the repository's copy first.
- Columns stay aligned to the widest entry, as now.

## `update` (CMD-update, REQ-CMP-008)

- `pinned adapter <name> <version>`, `moved adapter …`, `unpinned adapter …`, as for the other kinds.
- In `pins.yaml`, entries with `kind: adapter` stand after bridges and before presets.

## `explain <type>` (CMD-explain, REQ-RUL-021)

For a type of an adapter, the text is that of the reference's example, line by line:

| Line | Text |
| --- | --- |
| first | `<type>: a document type of the adapter <adapter>, for the tool <tool>, tested with <ranges joined by ", ">` |
| description | as for every type |
| `Id:` | the id pattern, or the line left out when the type has none |
| `Place:` | `<path>, recognised by its place alone` |
| `Title:` | `the first group of <pattern> in the first level-<n> heading it matches`, or `the frontmatter key <key>`, or `none` |
| `Status:` | for a derived status, as for every type with one; for a key, `the frontmatter key <key>, one of <statuses>`; or `none` |
| finished | as for every type |
| `Links:` | `top-level keys of the frontmatter`, or `the keys of the map under the frontmatter key <key>`, or `none` |
| `Roles:`, `Links from it:`, `Links to it:`, `Rules:` | as for every type |

There is no `Fields:` and no `Sections:` line for an adapter's type. JSON adds `tool` (`{"name": …, "tested": [<range texts>]}`) and `title`, `status` and `links` as the adapter writes them, or `null`; `fields` and `sections` are empty lists.

In `Rules:` and wherever rules are ordered by component, an adapter's kind ranks after bridges and before presets; an adapter has no rules of its own, so this only orders its name where a component is listed.

## `pack test` (CMD-pack-test, REQ-FXT-001)

- A component folder may hold `adapter.yaml` in a folder `adapters`; a refusal names the four manifests and the four folders: `Name a folder that holds pack.yaml, bridge.yaml, adapter.yaml or preset.yaml and lies in a folder packs, bridges, adapters or presets to match.`
- A fixture's line names the kind: `pass  adapter speckit  passes`.

## `check` (CMD-check)

See [documents.md](documents.md). Nothing else changes in its output.
