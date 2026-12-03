---
id: ADR-003
type: adr
title: Schedule reminders with local notifications
status: accepted
owner: sam
date: 2026-11-05
---

## Context

A reminder must arrive at a habit's usual time, also when the app is closed and the phone is offline.

## Decision

We schedule reminders as local notifications of the operating system, one per habit and day.

## Consequences

Reminders work offline and need no server. The app must schedule them again whenever a habit or its usual time changes.

## Alternatives

Push notifications from a server: needs a server and an account, which ADR-002 avoids. An alarm inside the app: does not fire while the app is closed.
