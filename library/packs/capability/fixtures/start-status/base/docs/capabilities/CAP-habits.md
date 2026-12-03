---
id: CAP-habits
type: capability
title: Habit tracking
status: active
owner: sam
code: HAB
---

## Purpose

Users keep track of their habits: what they want to do, and when they did it.

## Requirements

### REQ-HAB-001: Create a habit

The app SHALL let the user create a habit with a name and a usual time of day.

#### Scenario: New habit

- GIVEN no habits
- WHEN the user creates "Read" at 21:00
- THEN the habit list shows "Read" at 21:00
