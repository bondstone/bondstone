---
id: ADR-002
type: adr
title: Count a day from 04:00 to 04:00
status: accepted
owner: sam
date: 2026-11-20
supersedes: ADR-001
---

## Context

Users who log a habit shortly after midnight mean the evening before.

## Decision

A habit's day runs from 04:00 to 04:00 local time.

## Consequences

Late logs count for the evening they belong to. A habit done between midnight and 04:00 counts for the day before.

## Alternatives

Calendar days: late logs break streaks. A day per user: one more setting to explain.
