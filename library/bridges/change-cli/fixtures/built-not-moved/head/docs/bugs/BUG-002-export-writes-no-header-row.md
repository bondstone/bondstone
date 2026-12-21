---
id: BUG-002
type: bug
title: export writes no header row
status: open
date: 2026-11-12
delivers-commands: CMD-export
---

## Symptom

The CSV file that export writes has no header row, so spreadsheets take the first habit for one.

## Reproduction

Run `habits export` with one habit and open the file: its first line is "Read,2026-11-02". The test `test_export_header` reproduces it.
