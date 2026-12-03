---
id: BUG-001
type: bug
title: A habit with an empty name can be created
status: fixed
date: 2026-11-25
cause: silent
delivers: REQ-HAB-001
delivers-commands: CMD-add
---

## Symptom

The app accepts a habit without a name, which then shows as an empty line in the habit list.

## Reproduction

Create a habit with the name "  " at 08:00: it is saved. The test `test_create_empty_name` reproduces it.
