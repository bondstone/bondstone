---
id: ADR-002
type: adr
title: Store habits locally with SQLite
status: accepted
owner: sam
date: 2026-11-02
supersedes: ADR-001
---

## Context

Users open the app offline, and nobody asked for sync. Firebase made the first start slow and required an account.

## Decision

We store habits and completions in a local SQLite database.

## Consequences

The app works offline and starts fast. Sync, if it ever comes, needs a decision of its own.

## Alternatives

Firebase: needs a network and an account. Plain JSON files: no queries, and a write is not atomic.
