---
id: CAP-habits
type: capability
title: Habit tracking
status: draft
owner: sam
code: HAB
---

## Purpose

Users keep track of their habits: what they want to do, and when they did it.

## Requirements

### REQ-HAB-001: Create a habit

status: planned

The app SHALL let the user create a habit with a name and a usual time of day.

#### Scenario: New habit

- GIVEN no habits
- WHEN the user creates "Read" at 21:00
- THEN the habit list shows "Read" at 21:00

### Archive a habit

status: planned

The app SHALL let the user archive a habit.

#### Scenario: Archived

- GIVEN the habit "Read"
- WHEN the user archives "Read"
- THEN the habit list does not show "Read"

### REQ-REM-001: Log a completion

status: planned

The app SHALL let the user log that a habit was done today.

#### Scenario: Done today

- GIVEN the habit "Read"
- WHEN the user marks "Read" as done
- THEN "Read" shows as done for today
