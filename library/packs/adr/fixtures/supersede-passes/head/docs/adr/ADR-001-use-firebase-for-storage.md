---
id: ADR-001
type: adr
title: Use Firebase for storage
status: superseded
owner: sam
date: 2026-09-14
---

## Context

The app stores habits and their completions. We expected to sync them between devices soon.

## Decision

We store all data in Firebase Firestore.

## Consequences

Sync comes almost for free. The app needs a network connection and an account before it can start.

## Alternatives

A local SQLite database: no sync. A server of our own: too much to run for one person.
