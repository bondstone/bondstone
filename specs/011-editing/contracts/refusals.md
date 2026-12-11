# Contract: refusals and explanations

The requirements say when each command refuses and what the refusal names; this file fixes the words. Every refusal exits with 1, changes no file, and is written as [commands.md](commands.md#text) says. No text names a methodology: `<type>`, `<status>`, `<link>`, `<field>` and the rest come from the configuration.

`<id>` is a node's id; `<file>` a path relative to the root with `/`; `<a>, <b> and <c>` a list as the summary line writes one; `<cmd>` the command.

## Values (REQ-EDT-002)

| When | Message | Hint |
| --- | --- | --- |
| a value is not UTF-8 | `the <option> is not UTF-8` | `Give <option> in UTF-8; documents and the profile are UTF-8.` |
| a value holds a line break | `the <option> holds a line break` | `Give <option> on one line; a value is written into one line of YAML.` |
| a value holds another control character | `the <option> holds the control character U+<XXXX>` | `Remove it from <option>.` |

`<option>` is `title`, `--set <key>`, `--owner` or `--reason`.

## new and supersede: the type, the values, the place (REQ-EDT-007, REQ-EDT-008)

| When | Message | Hint |
| --- | --- | --- |
| unknown type | `no document type is named <name>; the document types in use are <a>, <b> and <c>` | `Give one of them, by its short name or as <component>/<type>.` |
| ambiguous short name | `<name> names the document types <a> and <b>` | `Give it as <component>/<type>.` |
| item type | `<type> is an item type: its items are added by hand as headings <heading pattern> in the section <section> of a <document type>` | `Add the heading in the document, then give the item its first status with bondstone status if it needs another.` |
| type of an adapter | `<type> is a type of the adapter <adapter>, whose files are written by their tool, not by bondstone` | `Create it with the tool that owns those files.` |
| empty title | `the title is empty` | `Give the title as the second argument.` |
| no slug | `the title <title> gives no slug of ASCII letters and digits, which the <id or path> of <type> needs` | `Give a title that holds a letter or a digit from A to Z or 0 to 9.` |
| `--status` not for new ones | `<type> may start only as <a> or <b>, not as <status>` | `Leave out --status, or give one of them.` |
| no owner | `<type> is owned, and no owner was given and git config user.name is not set` | `Give --owner <name>.` |
| `--set` without `=` | `--set <arg> is not <key>=<value>` | `Write it as --set <key>=<value>.` |
| reserved key | `<key> is not given with --set` | `Give the title as an argument, and the status and the owner with --status and --owner; the id and the type are filled in.` |
| unknown key | `<key> is no field and no link of <type>; its fields are <…> and its links <…>` | `Give one of them, or bondstone explain <type> says what each means.` |
| one value given twice | `the field <field> of <type> holds one value, and --set <field> was given <n> times` | `Give --set <field> once.` |
| required field not given | `the type <type> needs the field <field>, which has no default` | `Give it with --set <field>=<value>; bondstone explain <type> says what it means.` |
| link not given | `the type <type> needs at least <n> targets under <link>` | `Give it with --set <link>=<id>, once per target.` |
| id names no node | `<id>, given under <link>, names no node` | `Give the id of an existing node; bondstone check lists what is there.` |
| `new` names under the supersedable link a document without the trait's status | `<id> is not <status> yet, so bondstone supersede replaces it, not bondstone new` | `Run bondstone supersede <id> <title> instead: it creates the successor, names <id> under <link>, gives it the status <status> and moves the links to it.` |
| id taken | `<id> is the id of <id> in <file> already` | `Give another value to the field it comes from, or change <id> instead.` |
| place taken | `the place of the new document, <path>, holds a file` / `a symbolic link` / `a folder` / `lies below the symbolic link <dir>` / `lies below the file <dir>` / `lies in <dir>, another repository` | `Move what stands there, or give another title.` |

`supersede` refuses also when `--set` gives the supersedable link: `<link> names the replaced document, and bondstone supersede writes it` / `Leave out --set <link>.`

## status (REQ-EDT-012)

| When | Message | Hint |
| --- | --- | --- |
| no node | `<id> names no node` | `Give the id of a document or an item; bondstone check lists what is there.` |
| no lifecycle | `<type> has no lifecycle, so <id> has no status to change` | `Only nodes of a type with a lifecycle have a status.` |
| derived status | `the status of <id> is derived from its files` | `Change the files that it is derived from.` |
| file of another tool | `<id> is a file of <tool>, which bondstone does not write` | `Change it with that tool.` (with a derived status too, both messages joined by `, and`) |
| unknown status | `<status> is no status of <type>; its statuses are <a>, <b> and <c>` | `Give one of them.` |
| step not allowed | `<id> is <from>, and its lifecycle allows only <a> and <b> from there` (`allows no step from there` for a final status) | one step `<s>` from which `<to>` can be reached: `Move it with bondstone status <id> <s> first; <to> comes after <s>.`; else `The steps from <from> are <a> and <b>; one run takes one step.` |
| immutable | `<id> is immutable while <status>, and its status may not change` | `Replace it with bondstone supersede <id> <title> if its type allows it.` (only for a supersedable type); else `Leave it as it is; its status is history.` |
| item in an immutable document | as above, with `<id>` the document's id: `<item> lies in <id>, which is immutable while <status>, and its status may not change` | as above |

`status` on a node in that status already is no refusal: `<id> is <status> already.`, exit 0.

## supersede (REQ-EDT-014)

| When | Message | Hint |
| --- | --- | --- |
| no node | `<id> names no node` | as for `status` |
| item | `<id> is an item; only documents are replaced` | `Change the item in place, or remove it with bondstone status.` |
| other tool | `<id> is a file of <tool>, which bondstone does not write` | `Replace it with that tool.` |
| not supersedable | `<type> is not supersedable` | `Edit <id> in place, or change its status with bondstone status.` |
| replaced already | `<id> is replaced by <successor> already` | `Replace <successor> instead.` |
| step not allowed | `<id> is <from>, and its lifecycle allows no step from there to <status>; the steps from there are <a> and <b>` | `Move it with bondstone status <id> <a>, or scaffold another with bondstone new <type>.` |
| immutable status | as for `status` | as for `status` |

## waive (REQ-EDT-017)

| When | Message | Hint |
| --- | --- | --- |
| unknown rule | `no rule or built-in check is named <name>; the closest is <x>` (`the closest are <a> and <b>`, `nothing is close`) | `Give a rule by its full name; bondstone rules lists them.` |
| ambiguous | `<name> names the rules <a> and <b>` | `Give it by its full name.` |
| locked | `<rule> is locked by <the declaration of <component> \| the preset <name>>, so no waiver covers it` | `Fix what it reports, or ask whoever owns <component or preset>.` |
| not waivable | `no waiver covers <check>` (`config.invalid`, `waiver.invalid`, `waiver.expired`, `waiver.unused`, `exemption.malformed`) | `Fix what it reports.` |
| target | `give exactly one of --node, --file and --all` | `Give --node <id>, --file <path> or --all.` |
| node | `<id> names no node` | `Give the id of a node; bondstone check lists what is there.` |
| file | `<path> is no file of the repository` | `Give a path relative to the root of the repository, with /.` |
| reason | `the reason is missing` / `the reason is empty` | `Give --reason <why the exception is right>.` |
| date | `--until <date> is before the date of the run, <date>` | `Give the last day the waiver holds, from <date> on.` |
| exists | `the profile has a waiver of <rule> on <target> already, until <date>, at line <n>` | `Change that waiver in .bondstone/profile.yaml instead.` |

## A check that the edit would fail (REQ-EDT-003)

| Command | Message | Hint |
| --- | --- | --- |
| `new` | `the new document would add <n> errors; nothing was written` | with `--status`: `Start it as <first status>, or fix what is listed first.`; else `Fix what is listed first, then run the command again.` |
| `status` | `the step would add <n> errors; nothing was changed` | `Fix what is listed first, then run the command again.` |
| `supersede` | `the replacement would add <n> errors; nothing was changed` | `Fix what is listed first, then run the command again.` |
| `waive` | `the waiver would add <n> errors; nothing was changed` | `Fix what is listed first, then run the command again.` |

`<n> errors` takes `1 error` for one. The diagnostics listed carry their own hints, such as the one that says to activate a capability first.

## Explanations

Added to the existing explanations (REQ-OUT-005):

- `supersession.status`, how to fix: `Run bondstone status <id> <status>, which the check offers as the fix where the lifecycle allows the step from the document's status and its status may still change; otherwise remove the document from the successor's link.`
- `history.immutable`, how to fix: `Revert the edit; to change what the document says, replace it with bondstone supersede <id> <title>, where its type is supersedable.`

## The examples of the references

When the references are checked against the code, the examples of a refusal gain the summary line on standard output, and these hints change to the ones above: *A step that the lifecycle does not allow* of CMD-status keeps its hint; *A decision that is only proposed* of CMD-supersede takes `Move it with bondstone status ADR-005 accepted, or scaffold another with bondstone new adr.`; *A locked rule* of CMD-waive takes `Fix what it reports, or ask whoever owns the preset team.`
