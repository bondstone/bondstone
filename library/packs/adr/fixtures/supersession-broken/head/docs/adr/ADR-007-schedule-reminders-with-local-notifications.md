---
id: ADR-007
type: adr
title: Schedule reminders with local notifications
status: superseded
owner: sam
date: 2026-11-02
---

## Context

A reminder must arrive at a habit's usual time, also when the app is closed.

## Decision

We schedule reminders as local notifications of the operating system.

## Consequences

No server is needed. A scheduled reminder cannot change, so completing a habit must cancel its reminder.

## Alternatives

Push notifications from a server: needs a server and an account.
