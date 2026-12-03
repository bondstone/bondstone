---
id: CMD-log
type: command
title: log
status: experimental
summary: Logs that a habit was done today
---

## Synopsis

```text
habits log [--json]
```

Logs that a habit was done today.

## Options

`--json`: print the result as JSON instead of text.

## Exit codes

0: done. 1: the input is wrong, nothing changed. 2: the habit file cannot be read.

## Examples

```text
habits log --json
```

## Machine output

With `--json`, one object `{"version": 1, "habits": [...]}`; each habit has `name`, `usual_time` and `done`, a list of dates.
