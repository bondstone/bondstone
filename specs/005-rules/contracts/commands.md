# Contract: rules, explain and pack test

The references are `docs/cli/CMD-rules.md`, `docs/cli/CMD-explain.md` and `docs/cli/CMD-pack-test.md`, which give the options, exit statuses, JSON shapes and examples. This file adds only what they leave open. Where it and a reference differ, the reference wins and this file is corrected. Every command checks the configuration first, except `pack test`, which reads no profile around its folders; a wrong configuration is written as `profile check` writes it, diagnostics and the summary line, and nothing else.

## rules

- One line per rule and built-in check, sorted by full name, in four or five columns: name, kind, severity (or `varies`), the layer (`default`, `preset <name>`, `profile`), and, when locked, `locked by <preset> at <severity>`, `locked where declared at <severity>` or `locked by the engine`. Each column is as wide as its widest entry and followed by two spaces; no line ends in a space.
- Last line: `<n> rules: <r> of components and the profile, <c> built-in checks`, with `rule` and `check` in the singular for 1.
- JSON: `description` of a built-in check is its `Fires` text; `default` is `null` for a check that `Varies`.

## explain

Text, one part per line, in this order, a part left out when it has nothing:

- **A rule**: `<name>: a <kind> rule of the <component kind> <component>` (`of the profile` for the profile's), the description, `Selects: ` (`Files: `, `On: `) as written, `Requires: ` as written (a list as `[…]`), `Severity: <severity>, by <layer>` (`by default`) and `, locked …` as in `rules`, `Hint: ` as written, and `Fix: ` as written, followed by ` (not offered: this engine has no command <command>)` when it has none.
- **A check**: `<id>: a built-in check`, `Fires: `, `Why: `, `Fix it: `, `Severity: <severity>, by <layer>; default <default>` and the lock. For `config.invalid`: `Severity: error; it cannot be changed or waived`.
- **A type**: as the reference's example: `<name>: a document type of the pack <pack>` (`an item type`), the description, `Id: `, `Place: ` or `Item of: <type>, in the section <section>, under headings <heading>`, `Fields: ` (each `name (type[, many][, required][, default <d>][, one of <values>]): <description>`, joined by `; `), `Sections: `, `Statuses: … ; new ones …`, `Steps: …`, `Default status: <s>`, one sentence per other trait (`Owned.`, `Immutable when … except ….`, `Superseded through <link>.`, `Code needed while <statuses>; retired when <statuses>.`, `Finished when <statuses>.`, `Indexed.`, `Status derived: …`), `Roles: `, `Links from it: `, `Links to it: ` (each `<name>, to|from <ends> (inverse <inverse>[, <count>]): <description>`, joined by `; `), and `Rules: ` (each `<full name> (<severity>)`, joined by `, `).
- **Refused** (exit status 1): one line on standard output, `bondstone explain: no rule, built-in check or type is named "<name>"; the closest is <n>` (`the closest are <a>, <b> and <c>`; `nothing is close` when none is), or `bondstone explain: "<name>" names more than one thing: <a> and <b>`. JSON: `outcome` `"violations"`, `refused` with `message` (the line without `bondstone explain: `) and `names`.

## pack test

- **Text**: first the diagnostics of wrong fixtures, as `check` writes them, with paths relative to the current folder; then one line per fixture, `<result>  <kind> <component>  <fixture>`, with `: <reason>` after a skipped one, and below a failed one `  expected, not reported: <entry>` for each missing entry, with the entry as written in flow YAML, and `  reported, not expected: <diagnostic line>` for each unexpected diagnostic; a component without fixtures writes `none  <kind> <component>: it has no fixtures`; then `<n> fixtures: <p> passed, <f> failed, <s> skipped`; then, only when there are diagnostics, the summary line of errors and warnings.
- **Skip reason**: `it has a base, and this engine does not check against a base yet`.
- **JSON**: `missing` holds each entry as an object of its keys as written, in the order written, every value a string. `unexpected` is in the shape of `diagnostics`, with paths in the fixture's repository.
- **A check that cannot run** in a fixture (R13): a `config.invalid` error at `<fixture>/head/.bondstone/profile.yaml`, without a line, with the message `the check of the fixture <fixture> cannot run: <message>` and the hint of that environment error; the fixture is listed neither as passed nor as failed.
- **Problems of fixtures** (REQ-FXT-002), at the place in `fixture.yaml`, or at the fixture's folder for a missing file or folder: `the fixture <name> has no fixture.yaml`, `… has no head/`, `… has no .bondstone/profile.yaml in head/`, `… has message without base/`, `the fixture <name> has waivers in its head profile and no date; expected date, the day of its check`, and for the keys of `fixture.yaml` and of each entry the messages of the configuration reader (unknown key, missing key, value not allowed). Hint: `Correct the fixture as the message says; none of the component's fixtures runs until then.`
