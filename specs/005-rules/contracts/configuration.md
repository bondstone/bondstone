# Contract: the configuration errors of rules

The reference is `docs/cli/CMD-profile-check.md`. Every problem here is a `config.invalid` error at the place named, reported by `profile check` and by every command that checks the configuration first. Its two examples are copied exactly. `<rule>` is the rule's full name, `<subject>` the requirement as the loader names it today (such as `"require" in the rule profile/x`, or `requirement 2 of …`).

## Fixes (REQ-CFG-022)

| Case | Place | Message | Hint |
| --- | --- | --- | --- |
| no command of bondstone | the fix | `fix of the rule <rule> is "<fix>", which names no command of bondstone; expected one of check, gen, profile check, init, new, status, supersede, context, rules, explain, graph, packs, pack test, report` | `Name a bondstone command in the fix, or remove the fix and say in the hint what to do.` |
| `waive`, `update`, `baseline` | the fix | unchanged from build `configuration` | unchanged |

A fix that names a command of the list that this engine does not have is no problem.

## Placeholders (REQ-CFG-039)

Place: the hint or the fix. One error per placeholder that is not given, after the check of unknown placeholders.

`the <hint|fix> of <rule> uses <placeholder>, which <why>; expected no placeholders but <allowed>`

- `<why>`, for a rule with one requirement: `only <givers> gives`, with `<givers>` `a link requirement with all` for `{target}`, `a link requirement` for `{link}`, `a field requirement, or a file requirement with field,` for `{field}`, and `a section requirement, or a text requirement with section,` for `{section}`;
- for a rule with a list: `the requirement <asks> does not give`, naming the first that does not;
- for an existence rule: `an existence rule does not give`.

`<allowed>` lists what every requirement gives, in the order `{node}`, `{document}`, `{file}`, `{status}`, `{link}`, `{target}`, `{field}`, `{section}`, joined by `, ` and a last ` and `.

Hint: `Remove the placeholder, or change the requirement to one that gives it.`

Example (from the reference): `the hint of profile/implemented uses {target}, which only a link requirement with all gives; expected no placeholders but {node}, {document}, {file}, {status} and {link}`

## Parts that do not fit (REQ-CFG-040)

| Case | Place | Message |
| --- | --- | --- |
| `max` below the default `min` | `max` | `<subject> has max <max> and no min, which is 1 unless given; expected max at least 1, or min: 0, which allows none` |
| `min` above `max` | `min` | `<subject> has min <min> above max <max>; expected min at most max` |
| `file` without `key` | `file` | `<subject> has no key; expected key, the list of map keys to follow in the file` |
| empty `key` | `key` | `"key" in <subject> is empty; expected at least one map key` |
| extension | `file` | `"file" in <subject> is "<path>", which ends in none of .json, .yaml, .yml and .toml; expected a path that ends in one of them` |
| a placeholder in a path | the path | `"<file\|document>" in <subject> holds the placeholder <p>; expected no placeholders but {dir} and {stem}` |
| a lone brace | the path | `"<file\|document>" in <subject> is "<path>", whose <opening\|closing> brace <closes\|opens> none; expected braces only around {dir} and {stem}` |
| `type` and not `.md` | `document` | `"document" in <subject> is "<path>", which does not end in .md; expected the path of a document, since it has a type` |
| `document` of no item | `document` | `<subject> asks for the document of the node, and the rule <rule> selects <what>; expected a select whose type names only item types, since only an item has a document`, `<what>` being `the types <types>` or `nodes of any type` |
| `items` not held | `items` | `<subject> asks for items of <type>, which are items of <holder>, and the rule <rule> selects only <types>; expected items that one of those types holds` |

Hint for every row: `Change the requirement so that a node or a file can satisfy it, as the message says.`
