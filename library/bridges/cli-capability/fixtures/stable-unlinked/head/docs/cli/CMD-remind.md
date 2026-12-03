---
id: CMD-remind
type: command
title: remind
status: stable
summary: Sends the reminders that are due
implements: [CAP-habits, CAP-reminders]
---

## Synopsis

```text
habits remind [--json]
```

Sends the reminders that are due.

## Options

`--json`: print the result as JSON instead of text.

## Exit codes

0: done. 1: the input is wrong, nothing changed. 2: the habit file cannot be read.

## Examples

```text
habits remind --json
```

## Machine output

With `--json`, one object `{"version": 1, "habits": [...]}`; each habit has `name`, `usual_time` and `done`, a list of dates.
