---
id: ADR-002
type: adr
title: Refuse habits without a name
status: rejected
owner: sam
date: 2026-11-25
---

## Context

A habit without a name shows as an empty line that users cannot tell apart.

## Decision

The app refuses a habit whose name is empty or only spaces.

## Consequences

Every habit can be told apart by its name. Importing old data needs a name for each habit.

## Alternatives

A default name such as "Habit 1": users would not know which habit it is.
