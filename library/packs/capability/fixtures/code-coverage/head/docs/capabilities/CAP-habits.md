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

### REQ-HAB-002: Log a completion

The app SHALL let the user log that a habit was done today.

#### Scenario: Done today

- GIVEN the habit "Read"
- WHEN the user marks "Read" as done
- THEN "Read" shows as done for today

### REQ-HAB-003: Archive a habit

status: planned

The app SHALL let the user archive a habit, which then no longer shows in the habit list.

#### Scenario: Archived

- GIVEN the habit "Read"
- WHEN the user archives "Read"
- THEN the habit list does not show "Read"

### REQ-HAB-004: Rename a habit

status: planned

The app SHALL let the user rename a habit.

#### Scenario: Renamed

- GIVEN the habit "Read"
- WHEN the user renames it to "Read a book"
- THEN the habit list shows "Read a book"

### REQ-HAB-005: Share a habit by link

status: removed

The app SHALL let the user share a habit with a friend by a link.

#### Scenario: Shared

- GIVEN the habit "Read"
- WHEN the user shares "Read"
- THEN the app shows a link that opens "Read" for a friend
