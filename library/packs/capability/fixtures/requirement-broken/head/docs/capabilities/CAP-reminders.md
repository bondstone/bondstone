---
id: CAP-reminders
type: capability
title: Habit reminders
status: draft
owner: sam
code: REM
---

## Purpose

Users get reminded of a habit at its usual time, so that they neither forget it nor forget to log it.

## Requirements

### REQ-REM-001: Remind at the usual time

status: planned

Every habit gets a notification at its usual time, every day.

#### Scenario: Reminder fires

- GIVEN the habit "Read" at 21:00
- WHEN it is 21:00
- THEN the user gets the notification "Time to Read"

### REQ-REM-002: Skip reminders for completed habits

status: planned

The app SHALL NOT remind of a habit that is already done today.

##### Scenario: Already done

- GIVEN "Read" at 21:00 is done today
- WHEN it is 21:00
- THEN the user gets no notification
