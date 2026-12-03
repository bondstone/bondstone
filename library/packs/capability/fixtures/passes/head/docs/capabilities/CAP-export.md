---
id: CAP-export
type: capability
title: Habit export
status: deprecated
owner: sam
code: EXP
---

## Purpose

Users take their habits and completions to a spreadsheet.

## Requirements

### REQ-EXP-001: Export to CSV

status: removed

The app SHALL export every completion as one line of a CSV file.

#### Scenario: Export

- GIVEN "Read" was done on 2026-11-02
- WHEN the user exports
- THEN the file has the line "Read,2026-11-02"
