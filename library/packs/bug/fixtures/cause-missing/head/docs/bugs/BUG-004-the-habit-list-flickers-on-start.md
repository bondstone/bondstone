---
id: BUG-004
type: bug
title: The habit list flickers on start
status: fixed
date: 2026-11-15
cause: unclear
---

## Symptom

The habit list shows empty for a moment when the app starts, then fills.

## Reproduction

Start the app with three habits: the list is empty for about 200 ms. The test `test_list_on_start` reproduces it.
