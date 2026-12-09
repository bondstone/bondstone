# Contract: what `check` reports about a tool's file

The reference is `docs/cli/CMD-check.md`. About a file in the place of an adapter's type, `check` reports only what this table lists (REQ-ADP-008). Every one is a built-in check that exists; none is new. `<path>` is the file's path, `<types>` qualified type names joined as the checks join them today.

| Check | When | Place | Message | Hint |
| --- | --- | --- | --- | --- |
| `document.ambiguous-type` | the path fits the places of two or more adapters' types (REQ-ADP-003) | the file | `<path> lies in the place of <types>, of more than one adapter; expected the place of one type` | `Change the path of one of the types, so that no file lies in both places, or use only one of the adapters.` |
| `document.unreadable` | symbolic link, not UTF-8, frontmatter not closed or not readable (REQ-ADP-003, 008, REQ-DOC-004) | as for every document | unchanged | unchanged |
| `id.format` | the text of `{id}` does not fit the type's id pattern (REQ-ADP-004) | the file | as for every document: `<id> does not fit the id pattern <pattern>` | `Rename <path> with the tool's own commands so that the part of its path that is its id fits <pattern>, and correct the links to it.` |
| `id.duplicate` | as REQ-DOC-006 | unchanged | unchanged | unchanged |
| `field.invalid` | a status the lifecycle does not have (REQ-ADP-006) | the value | as REQ-DOC-007 gives a status that does not fit, naming the statuses of the type | `Set the status with the tool, to one of <statuses>, or add the status to the adapter's lifecycle.` |
| `field.unknown` | a key under `links: {key: …}` that names no link (REQ-ADP-007) | the key | as REQ-DOC-007 gives an unknown key, listing the links from the type | unchanged |
| `field.invalid` | the value under `links: {key: …}` is not a map (REQ-ADP-007) | the value | `<key> of <id> is <found>; expected a map from link names to ids` | `Write <key> as a map, such as <key>: {delivers: [REQ-…]}.` |
| `link.*`, `field.invalid` of a link | as REQ-DOC-011 | unchanged | unchanged | unchanged |
| `document.unreadable` of a file a derived status follows from | as REQ-DOC-013 | unchanged | unchanged | unchanged |

A hint never tells the user to edit a tool's file with bondstone: the tool owns it.

## Counted

A tool's file that is loaded counts as a document in `Checked N documents and M items.`; it has no items.
