# Contract: the violations of rules

The reference is `docs/cli/CMD-check.md`; the behaviour is that of the requirements the feature delivers. This file adds only the messages, places and default texts that those leave to the implementation. Where it and the reference differ, the reference wins and this file is corrected. The texts that the reference's examples show are copied from them exactly.

## Every violation

| Field | Value |
| --- | --- |
| `rule` | The rule's full name: `<component>/<name>` or `profile/<name>`. |
| `severity` | The rule's effective severity (`gate`); nothing at `ignore`. |
| place | Node rules: the node's document without a line, or an item's heading, unless the table below says otherwise. Existence rules: the matched file without a line. |
| `node` | The node's id; `null` for an existence rule. |
| `detail` | As the table below says. |
| `hint` | The rule's `hint` filled in; without one, the default hint below. Never empty, never holds `{`. |
| `fix` | The rule's `fix`, split at spaces and filled in, when this engine has its command; else `null`. |

Every message ends without a full stop. `<subject>` is `<node> is <status> and` for a node with a status, and `<node>` for one without; `<sel>` is a selector as written, in flow YAML; `<pattern>` is a pattern in single quotes, a quote in it doubled.

## Node rules

| Requirement | Detail | Message |
| --- | --- | --- |
| `section`, absent | the section | `<subject> has no section "<section>"` |
| `section`, blank | the section | `<subject> has a section "<section>" that holds only blank lines` |
| `field` | the field | `<subject> does not set the field "<field>"` |
| `link` + `all` | the target's id | `<link> of <node> names <target>, which does not match <sel>`; for an inverse, `<link> of <node> holds <source>, which does not match <sel>`. At the target's id for a link, at the node for an inverse. |
| `link`, count | the link as written | `<subject> has <n> <link> links[ that match <sel>]; expected at least <min>`, `at most <max>`, or `from <min> to <max>` when both bound it |
| `text`, no match | the section, or `null` | `<subject> has no text that matches <pattern>`; with `section`, `<subject> has no text in its section "<section>" that matches <pattern>` |
| `text`, no section | the section | `<subject> has no section "<section>"` |
| `items` | the item type as written | `<subject> has <n> <items> items[ that match <sel>]; expected …` as for `link` |
| `document` | `null` | `<subject> lies in <document>, which does not match <sel>` |
| `tagged: true` | `null` | `<subject> is not tagged in code` |
| `tagged: false` | `null` | `<subject> is tagged in code` |
| `file`, a value | the path as filled in | `<subject> expects <value> at <key> of <path>, and it holds <found>` |
| `file`, no value | the path as filled in | `<subject> expects <value> at <key> of <path>, and <problem>` |
| `file`, field not set | the path as filled in | `<subject> does not set the field "<field>" that <path> is compared with` |
| `any` | `null` | `<subject> satisfies none of <require as written>` |

`<key>` is the keys joined by `.`. `<problem>` is one of: `the repository has no file at this path`; `it is a symbolic link`; `it is not valid UTF-8`; `it cannot be parsed as JSON: <error>` (or YAML, TOML); `it has no key <key>`; `it holds a list there`, `a map there` or `null there`.

## Existence rules

| Case | Detail | Message |
| --- | --- | --- |
| no file | the path as filled in | `<file> needs <path>, which the repository does not have` |
| with `type`, not a document of it | the path as filled in | `<file> needs a document of the type <type> at <path>, and it is <found>`, where `<found>` is `a document of the type <other>` or `no document that bondstone read` |

## The default hint

Without a `hint`, for a node rule:

`Make <node> satisfy <rule>: <description> Run bondstone explain <rule> to see what it asks.`

and for an existence rule, `<file>` in place of `<node>`. A description that does not end in a full stop gets one.

## The fix after the hint

In text, a violation whose `fix` is not `null` ends with ` Fix: ` and its arguments joined by spaces; an argument that is empty or holds a space, a tab or `"` is written in double quotes, with `"` and `\` escaped by `\`:

```text
docs/cli/CMD-add.md: error profile/machine-output: CMD-add has no section "Machine output" Hint: Add a section "## Machine output" to CMD-add. Fix: bondstone explain "Machine output"
```

In JSON, `fix` is the list: `["bondstone", "explain", "Machine output"]`.

## Order

Sorted as every diagnostic: by file, line, column, rule and message. A rule whose `require` is a list reports each requirement's violations; one node can carry several of one rule, told apart by `detail`.
