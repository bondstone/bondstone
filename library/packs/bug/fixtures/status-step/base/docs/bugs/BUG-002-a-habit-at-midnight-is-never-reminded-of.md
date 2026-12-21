---
id: BUG-002
type: bug
title: A habit at midnight is never reminded of
status: fixed
date: 2026-11-12
cause: silent
---

## Symptom

A habit whose usual time is 00:00 never gets a reminder; any other time does.

## Reproduction

Create "Stretch" at 00:00 and wait until midnight: no notification arrives. The test `test_remind_at_midnight` reproduces it.
