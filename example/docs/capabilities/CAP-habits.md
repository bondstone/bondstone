---
id: CAP-habits
type: capability
title: Habit tracking
status: active
owner: sam
code: HAB
constrained-by: ADR-002
---

## Purpose

Users keep track of their habits: what they want to do, at which time of day, and on which days they did it.

## Requirements

### REQ-HAB-001: Create a habit

The app SHALL let the user create a habit with a name and a usual time of day.

#### Scenario: New habit

- GIVEN no habits
- WHEN the user creates "Read" at 21:00
- THEN the habit list shows "Read" at 21:00

### REQ-HAB-002: Log a completion

The app SHALL let the user log that a habit was done today, at most once a day.

#### Scenario: Done today

- GIVEN the habit "Read"
- WHEN the user marks "Read" as done
- THEN "Read" shows as done for today

#### Scenario: Done twice

- GIVEN "Read" is done today
- WHEN the user marks "Read" as done again
- THEN "Read" is logged once for today
