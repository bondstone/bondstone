---
id: BUG-003
type: bug
title: Late logs break the streak
status: fixed
date: 2026-11-18
cause: wrong
decided-by: ADR-002
---

## Symptom

A habit done at 23:30 but logged at 00:30 counts for the new day, so the evening before shows as missed and the streak breaks.

## Reproduction

Do "Read" at 23:30, log it at 00:30 and open the streak: the day before shows as missed. The test `test_late_log_streak` reproduces it.
