---
id: CMD-export
type: command
title: export
status: experimental
summary: Exports habits and completions as CSV
---

## Synopsis

```text
habits export [--json]
```

Exports habits and completions as CSV.

## Options

`--json`: print the result as JSON instead of text.

## Exit codes

0: done. 1: the input is wrong, nothing changed. 2: the habit file cannot be read.

## Examples

```text
habits export --json
```
