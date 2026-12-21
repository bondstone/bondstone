---
id: BUG-001
type: bug
title: log --json prints no format version
status: fixed
date: 2026-11-10
cause: silent
delivers-commands: CMD-log
---

## Symptom

The JSON output of log has no version field, so scripts cannot tell its format.

## Reproduction

Run `habits log Read --json`: the object has no "version". The test `test_log_json_version` reproduces it.
