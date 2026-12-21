---
id: CAP-reminders
type: capability
title: Habit reminders
status: active
owner: sam
code: REM
depends-on: CAP-habits
constrained-by: [ADR-002, ADR-003]
---

## Purpose

Users get reminded of a habit at its usual time, so that they neither forget to do it nor forget to log it.

## Requirements

### REQ-REM-001: Remind at the usual time

The app SHALL send a notification for each habit at its usual time every day.

#### Scenario: Reminder fires

- GIVEN the habit "Read" at 21:00
- WHEN it is 21:00
- THEN the user gets the notification "Time to Read"

### REQ-REM-002: Skip reminders for completed habits

The app SHALL NOT send the reminder of a habit that is already logged as done that day.

#### Scenario: Already done

- GIVEN "Read" at 21:00 is done today
- WHEN it is 21:00
- THEN the user gets no notification for "Read"
