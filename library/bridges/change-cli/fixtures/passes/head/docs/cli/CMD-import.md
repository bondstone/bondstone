---
id: CMD-import
type: command
title: import
status: planned
summary: Imports habits from a CSV file
---

## Synopsis

```text
habits import [--json]
```

Imports habits from a CSV file.

## Options

`--json`: print the result as JSON instead of text.

## Exit codes

0: done. 1: the input is wrong, nothing changed. 2: the habit file cannot be read.

## Examples

```text
habits import --json
```
