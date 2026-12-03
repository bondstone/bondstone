---
id: ADR-003
type: adr
title: Schedule reminders with local notifications
status: proposed
owner: sam
date: 2026-11-20
---

## Context

A reminder must arrive at a habit's usual time, also when the app is closed.

## Decision

We schedule reminders as local notifications of the operating system.

## Consequences

No server is needed. A scheduled reminder cannot change, so completing a habit must cancel its reminder.
