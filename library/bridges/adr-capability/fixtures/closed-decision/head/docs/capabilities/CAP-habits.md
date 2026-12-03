---
id: CAP-habits
type: capability
title: Habit tracking
status: draft
owner: sam
code: HAB
constrained-by: [ADR-001, ADR-002, ADR-003, ADR-004]
---

## Purpose

Users keep track of their habits: what they want to do, and when they did it.

## Requirements

### REQ-HAB-001: Create a habit

status: planned

The app SHALL let the user create a habit with a name and a usual time.

#### Scenario: New habit

- GIVEN no habits
- WHEN the user creates "Read" at 21:00
- THEN the habit list shows "Read" at 21:00
