# Contract: how explain says a node is written

REQ-RUL-035 and [CMD-explain](../../../docs/cli/CMD-explain.md) fix the line `Written:` and the object `written`. This file fixes the sentences they leave open. `<type>` is the type's name as the first line of the explanation gives it; lists are joined as `a, b and c`, alternatives as `a, b or c`.

## Text

The line comes right after `Place: …` (a document type, of a pack or an adapter) or `Item of: …` (an item type).

| Type | Line |
| --- | --- |
| document type of a pack | `Written: with bondstone new <type> <title>[ --set <key>=<value>…]; its fields and links are top-level keys of its frontmatter.` |
| item type | `Written: by hand, as a heading "<heading>" in the section <section> of a <item-of>, with the id that bondstone context gives[; the paragraph directly below it <holds>].` |
| type of an adapter | `Written: by <tool>; bondstone reads its files and changes none of them.` |

`--set <key>=<value>` is written once for each key of `set`, in its order. `<holds>`, for an item type whose field block may hold keys:

- with a lifecycle: `holds "status: <new>" or "status: <new>"`, one for each status allowed for new ones; then, with fields or links, `, and may hold the keys <keys> as "key: value" lines`; then, with a default, `, and without it the status is <default>`, or without one `; an item without status is reported`;
- without a lifecycle: `may hold the keys <keys> as "key: value" lines`.

`<keys>` are the fields, then the links from the type, in their order of declaration. Without a lifecycle, fields and links, the line ends after `gives`.

## JSON

`written` comes after `section` and `heading` and before `fields`: `{"by": "new"|"hand"|"tool", "set": [...]|null, "keys": [...]|null, "tool": "<name>"|null}`. `set` lists the required fields without a `default`, then the links from the type with `min` of 1 or more, each in its order of declaration; `keys` is `status` when the type has a lifecycle, then its fields, then its links; `tool` is the adapter's tool, as `explained.tool.name` gives it.
