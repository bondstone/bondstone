# Contract: `bondstone check`

The reference is `docs/cli/CMD-check.md`; the behaviour is that of the requirements the feature delivers. This file adds only what those leave to the implementation. Where it and the reference differ, the reference wins and this file is corrected.

## Command line

- `bondstone check [--format text|json] [-C <dir>]`, parsed exactly as `profile check` is. A command line that cannot be parsed writes `bondstone: <message>` and `Hint: check takes --format text|json and -C <dir>.` to standard error.
- `bondstone` with no command, or an unknown one, gives the hint `The commands are: check, profile check.`

## Output

- **Text.** One line per diagnostic as for `profile check`. When the configuration has no error: `Checked <n> document(s) and <m> item(s).`, singular for 1, then the summary. `check` never writes `Configuration is valid: …`.
- **JSON.** Keys in the order `version`, `command`, `outcome`, `diagnostics`, `summary`, `checked`, `error`. Each diagnostic: `rule`, `severity`, `file`, `line`, `column`, `message`, `hint`, `fix`, `node`, `detail`. `profile check` writes `node` and `detail` too, always `null`, and `loaded` after `summary` as before.
- **Messages and hints** of the examples in the reference are written exactly as shown there, for `section.missing`, `link.broken` and `document.placeholder`.

## Places, nodes and details

REQ-DOC-014 fixes the place for keys, values, field-block lines, item headings and placeholders, and the detail of most checks. These are the places it leaves open:

| Check | Place | Node |
| --- | --- | --- |
| `document.unreadable` | The line of the YAML problem when there is one; the opening `---` for frontmatter that is not closed; otherwise the file | `null` |
| `document.no-frontmatter` | The file | `null` |
| `document.no-type`, `document.untyped`, `document.misplaced` | The file | `document.no-type`: the node it is checked as, or `null` when it is not loaded; the others `null` |
| `document.unknown-type`, `document.ambiguous-type` | The value of `type` | `null` |
| `id.missing` | The file | `null`, or the id that the place names |
| `id.format`, `id.place`, `id.duplicate` | The value of `id`; for an item, its heading | The node |
| `link.count` | The key of the link; the file, or the item's heading, when the key is absent | The node |
| `supersession.status`, `supersession.final`, `supersession.dangling` | The value of `status`; the file when the status is derived | The node |
| `supersession.multiple` | The value of `id` of the replaced document | The replaced node |
| `supersession.cycle` | The target, in each node of the cycle, that names the next one | Each node |

`detail` is `null` for every check that REQ-DOC-014 does not give one. For `field.invalid` at a field-block line that is not `key: value`, the detail is that line's text.
