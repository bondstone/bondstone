---
id: CMD-add
type: command
title: add
status: stable
summary: Adds a habit
implements: CAP-habits
---

## Synopsis

```text
habits add [--json]
```

Adds a habit.

## Options

`--json`: print the result as JSON instead of text.

## Exit codes

0: done. 1: the input is wrong, nothing changed. 2: the habit file cannot be read.

## Examples

```text
habits add --json
```

## Machine output

With `--json`, one object `{"version": 1, "habits": [...]}`; each habit has `name`, `usual_time` and `done`, a list of dates.
