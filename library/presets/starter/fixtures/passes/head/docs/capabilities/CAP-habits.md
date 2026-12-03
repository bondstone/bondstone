---
id: CAP-habits
type: capability
title: Habit tracking
status: active
owner: sam
code: HAB
constrained-by: [ADR-001]
---

## Purpose

Users keep track of their habits: what they want to do, and when they did it.

## Requirements

### REQ-HAB-001: Create a habit

The app SHALL let the user create a habit with a name, a usual time and a colour. Without a colour, the habit is grey.

#### Scenario: New habit

- GIVEN no habits
- WHEN the user creates "Read" at 21:00 in blue
- THEN the habit list shows "Read" at 21:00 in blue

### REQ-HAB-002: Log a completion

The app SHALL let the user log that a habit was done today.

#### Scenario: Done today

- GIVEN the habit "Read"
- WHEN the user marks "Read" as done
- THEN "Read" shows as done for today
