# Contract: report

CMD-report fixes the synopsis, options, exit statuses and JSON, and its examples the text. This file fixes what the examples leave open.

## Text output

Sections in this order, each a heading line and indented lines:

```text
Nodes:
  <type>: <n> (<status> <n>, …)          # "(…)" left out for a type without a lifecycle
Code coverage:
  <type>: <t> of <n> that need code tagged, <p>%   # ", <p>%" left out when n is 0
Waivers: <h> holding, <u> of them dropping nothing, <x> expiring within <days> days; <e> expired; <i> invalid
  <rule> on node <id>|in file <path>|on everything until <date>
Known violations: <n> entries, <m> matched, <u> matching nothing
  <rule>: <n>
Exemptions: <n> violation(s) exempted
  <key>: <n>, by commits <first 12 digits>, …, next commit
```

- A section with nothing under its heading keeps the heading: `Nodes: none`, `Code coverage: none`, `Waivers: none`, `Known violations: none`.
- Without `--base`: `Exemptions: none counted without --base`. With a base and no exempted violation: `Exemptions: 0 violations exempted`.
- With a base, `Compared with <ref> at <commit>.` comes first, as for `check`.
- `report` writes no summary line of diagnostics: it lists none while the configuration is valid. While it is wrong, it writes the diagnostics and the summary as `profile check` does, and no section.

## Command line

`--days` that is no whole number from 0: `--days takes a number of days, and was given "<value>"`, exit status 3. `--trailer` or `--no-exemptions` without `--base`, as for `check`. The hint: `report takes --base[=<rev>], --trailer <key>: <value> and --no-exemptions with --base, --days <n>, --date YYYY-MM-DD, --format text|json and -C <dir>.`
