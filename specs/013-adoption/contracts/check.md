# Contract: check, rules and explain

CMD-check, CMD-rules and CMD-explain fix the shapes; this file fixes only the texts they leave open. `<entry>` is `<rule> on <node>` or `<rule> in <file>`, followed by `: <detail>` when the entry has one (REQ-ADO-010).

## A known violation

Text, between the message and ` Hint: ` (REQ-OUT-001):

```text
docs/adr/ADR-001-x.md: info section.missing: ADR-001 has no section "Consequences" Known: .bondstone/known.yaml:3 Hint: …
```

JSON (REQ-OUT-002): `"severity": "info"`, `"suppressed": "known"`, `"known": 3`; the key `known` stands between `suppressed` and `exemptions` in every diagnostic, `null` but for a known violation.

## The new checks

| Check | Place, node, detail | Message | Hint | Fix |
| --- | --- | --- | --- | --- |
| `known.unmatched` (warn) | the entry's start; no node; `<entry>` | `the known violation <entry> matches nothing, since <why>` | `Run bondstone baseline --prune, which removes the entries that match nothing.` | `bondstone baseline --prune` |
| `known.added` (error) | the entry's start; the entry's node, or none; `<entry>` | `the list of known violations holds <entry>, which it did not hold at the base` | `Fix the violation that the entry records and run bondstone baseline --prune. If the list must grow, ask the user whether the commit may carry the trailer "Known-Violations-Reset: <reason>".` | none |
| `history.adoption-commit` (error) | the value of `adopted`; no node; the id | `adopted names the commit <id>, which this repository does not have` | `Fetch the history of the target branch, such as with git fetch --unshallow, or record the adoption commit again with bondstone baseline --adopted=<rev>.` | none |

`<why>`, the first that holds (research R3):

1. `<rule> is no rule in use and no built-in check`
2. `<rule> may never be known`
3. `it repeats the entry on line <n>`
4. `a waiver drops the violation`
5. `no such violation is reported any more`

Their explanations (`bondstone explain`, REQ-OUT-005) say: of `known.added`, that it runs only in a check against a base and that a trailer `Known-Violations-Reset` that the user agreed to exempts it; of `known.unmatched`, that `bondstone baseline --prune` resolves it; of `history.adoption-commit`, that it runs only in a check against a base.

## A waiver of a check on known violations

`waiver.invalid` reason, and the refusal of `waive` (REQ-CFG-035, REQ-EDT-017):

```text
<rule> is a check on known violations, which no waiver covers, since a waiver would let the list grow or keep entries that match nothing
```

## rules and explain

`rules` adds the column `never known` after the lock, padded as the others, and `"known": true|false` after `locked` (REQ-RUL-019). `explain` adds, after the severity line, one line (REQ-RUL-020, REQ-RUL-022):

| `NeverKnown` | Line |
| --- | --- |
| `""` | `Known violations: may be recorded by bondstone baseline` |
| `declaration` | `Known violations: never, since its declaration says known: false` |
| `preset <name>` | `Known violations: never, since the preset <name> locks it so` |
| `kind` of a diff rule | `Known violations: never, since a diff rule concerns a change` |
| `kind` of a check | `Known violations: never, since a check on <area> must always be seen` |

where `<area>` is `the configuration`, `history`, `exemptions`, `views`, `waivers` or `the list of known violations`. JSON: `"known"` after `"locked"`.

## SARIF

As REQ-OUT-007 and CMD-check *SARIF* say, with research R10's choices: `message.text` is the text line after `<rule>: `; a URI segment percent-encodes every byte that is not an RFC 3986 `pchar` in uppercase hexadecimal; a check whose default varies and that no layer sets has `defaultConfiguration.level` `"warning"`; an environment error gives no rule and no result, and a notification `{"level": "error", "message": {"text": "<message> Hint: <hint>"}}`. A command other than `check` given `--format sarif` writes to standard error:

```text
bondstone <command>: unknown format "sarif" for --format
Hint: <the command's hint, which names --format text|json>
```
