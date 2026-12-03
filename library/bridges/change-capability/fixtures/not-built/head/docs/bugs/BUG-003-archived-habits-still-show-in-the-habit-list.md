---
id: BUG-003
type: bug
title: Archived habits still show in the habit list
status: fixed
date: 2026-11-14
cause: silent
delivers: REQ-HAB-003
---

## Symptom

A habit that was archived still shows in the habit list after the app restarts.

## Reproduction

Archive "Read", restart the app and open the habit list: "Read" is there. The test `test_archived_after_restart` reproduces it.
