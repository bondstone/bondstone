---
id: BUG-001
type: bug
title: Logging after midnight counts for the day before
status: fixed
date: 2026-09-01
cause: right
decided-by: ADR-001
---

## Symptom

A habit logged after midnight counts for the day before, so its streak breaks.

## Reproduction

Create "Read" at 21:00, log it at 00:30 and open the habit list: "Read" is done yesterday, not today. The test `test_log_after_midnight` reproduces it.
