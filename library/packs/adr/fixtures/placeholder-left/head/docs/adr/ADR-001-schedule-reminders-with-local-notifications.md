---
id: ADR-001
type: adr
title: Schedule reminders with local notifications
status: proposed
owner: sam
date: 2026-11-02
---

## Context

A reminder must arrive at a habit's usual time, also when the app is closed.

## Decision

We schedule reminders as local notifications of the operating system.

## Consequences

{{ What becomes easier and what becomes harder, including the costs and the risks
that are accepted. }}

## Alternatives

Push notifications from a server: needs a server and an account.
