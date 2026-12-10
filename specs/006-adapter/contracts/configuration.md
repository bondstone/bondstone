# Contract: the configuration errors of adapters

The reference is `docs/cli/CMD-profile-check.md`. Every problem here is a `config.invalid` error at the place named, reported by `profile check` and by every command that checks the configuration first. Only what the requirements leave open is fixed here: the wording around what their scenarios say a message names. `<adapter>` is `the adapter <name>`, `<type>` `the type <name>`, as the loader names subjects today.

## The manifest (REQ-ADP-001, REQ-CFG-010)

| Case | Place | Message | Hint |
| --- | --- | --- | --- |
| `links` or `rules` | the key | `"<key>" in <adapter> is not allowed; expected no links or rules, since an adapter has none: bridges declare them on the role it gives` | `Remove the key, and declare the links and rules in a bridge, on the role that the adapter gives its type.` |
| no `tool`, no `types` | the manifest | the message of a missing required key, as for every manifest | as for every manifest |
| no `tool.name`, no `tool.tested` | `tool` | the message of a missing required key | as for every manifest |
| `tested` empty | `tested` | `"tested" in <adapter> is an empty list; expected the ranges of the tool's versions that the adapter was tried with` | `List the tool's versions that the adapter was tried with, as ranges such as =1.4.5 or ^1.4.` |
| a range in `tested` that cannot be read | the entry | the message of REQ-CFG-008 for a range | as REQ-CFG-008 |
| `types: {}` | `types` | `"types" in <adapter> holds no type; expected at least one type of the tool's files` | `Declare the type of the tool's files that the adapter reads.` |
| a role given to a type that is not its own | the type name | `"<name>" in "roles" of <adapter> is no type of the adapter; an adapter gives roles only to its own types, which are <types>` | `Give the role only to a type of this adapter; a bridge or the profile gives roles to other types.` |
| `engine` that does not accept this engine | `engine` | as for every manifest | as for every manifest |

## A type (REQ-ADP-002, REQ-CFG-024)

| Case | Place | Message | Hint |
| --- | --- | --- | --- |
| `path` without `{id}`, or with it twice | `path` | `"path" of <type> is "<path>", which holds {id} <never\|n times>; expected the place of an adapter's type to hold {id} once, since the id of a tool's file comes from its place` | `Write {id} exactly once in the path, where the tool puts the part of the path that names the file.` |
| a placeholder of the id that is not `{n}`, `{n:K}` or `{slug}` | `id` | `"id" of <type> holds {<p>}, which names no required field of the type, and a type of an adapter has no fields; expected {n}, {n:K} or {slug}` | `Use only {n}, {n:K} and {slug} in the id of an adapter's type.` |
| `title` neither `key` nor `heading` | the key | `"<key>" in "title" of <type> is not allowed; expected key or heading` | `Write title as {key: <key>}, the frontmatter key that holds it, or {heading: <level>, pattern: <pattern>}.` |
| `heading` not 1 to 6 | the level | `"heading" in "title" of <type> is <n>; expected a level from 1 to 6` | `Give the level of the heading that holds the title, from 1 to 6.` |
| a pattern without a group | the pattern | `"pattern" in "title" of <type> is "<p>", which has no group; expected a group around the title, such as (.+)` | `Put parentheses around the part of the heading that is the title.` |
| lookaround, a backreference, a syntax error | the pattern | as REQ-CFG-024 gives them for a field's pattern | as REQ-CFG-024 |
| `status` without `lifecycle` | `status` | `<type> has status and no lifecycle; expected traits.lifecycle with the statuses the tool writes` | `Add a lifecycle trait with the statuses that the tool writes, or remove status.` |
| `lifecycle` without `status` | `lifecycle` | `<type> has a lifecycle and no status; expected status: {key: <key>}, where the tool writes the status` | `Add status with the frontmatter key that holds the status, or remove the lifecycle.` |
| a key of `lifecycle` but `statuses` | the key | `"<key>" in the lifecycle of <type> is not allowed; expected statuses only, since the tool, not bondstone, moves a status` | `Remove the key; list only the statuses that the tool writes.` |
| `links` neither `frontmatter` nor a map with `key` | the value | `"links" of <type> is <found>; expected frontmatter or {key: <key>}` | `Write links: frontmatter when the links are top-level keys, or links: {key: <key>} when they are under one key.` |
| a key of a type that an adapter's type does not have, such as `fields`, `sections`, `item-of` | the key | `"<key>" of <type> is not allowed; a type of an adapter has only description, path, id, title, status, links and traits` | `Remove the key: bondstone reads only the id, title, status and links of a tool's file.` |
| a trait but `lifecycle`, `derived-status`, `finished` and `indexed` | the trait | `"<trait>" of <type> is not allowed; a type of an adapter has only the traits lifecycle, derived-status, finished and indexed` | `Remove the trait.` |
| a key with an empty text | the key | the message of empty text, as for every manifest | as for every manifest |

## Names (REQ-CFG-021, REQ-CFG-029, REQ-CFG-030)

- A short type name declared by a pack and an adapter: the ambiguity message of REQ-CFG-021, which names `<pack>/<type>` and `<adapter>/<type>`.
- A type that an adapter's view names and the adapter does not declare: `"<name>" names no type of the adapter <name>; an adapter names only its own types, which are <types>`.
- A link or an inverse in an adapter's view: `"<name>" in <view> names a link; an adapter names no link, since its types have only the links that bridges declare` with the hint `Remove the column or the name; show links in a view of the profile or a bridge.`
- Two views with one file: the message of REQ-CFG-030, unchanged; an adapter's view is named `<adapter>/<view>`.

## Components (REQ-CFG-008, 009, REQ-CMP-002, 006)

Unchanged messages, with `adapter` as the kind: `adapters: [speckit]` gives `expected speckit@<range>`; a missing one names `.bondstone/adapters/<name>/adapter.yaml`; a copy that does not fit lists `<library>/adapters/<name>/`; one that is not pinned says `the adapter <name> is not pinned` and names `bondstone update`.
