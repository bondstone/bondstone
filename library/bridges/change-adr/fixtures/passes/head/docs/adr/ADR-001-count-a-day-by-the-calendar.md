---
id: ADR-001
type: adr
title: Count a day by the calendar
status: superseded
owner: sam
date: 2026-09-01
---

## Context

The app counted days in UTC, so a habit logged after midnight in Europe counted for the day before.

## Decision

A habit's day is the calendar day in local time.

## Consequences

Simple to explain. A habit logged at 00:30 counts for the new day.

## Alternatives

A day from 04:00 to 04:00: harder to explain in the app.
