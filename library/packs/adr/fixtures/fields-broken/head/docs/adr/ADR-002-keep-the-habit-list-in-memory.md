---
id: ADR-002
type: adr
title: Keep the habit list in memory
status: proposed
owner: sam
date: 2026-11-02
supersede: ADR-001
---

## Context

Opening the habit list reads the database every time, which is slow on old phones.

## Decision

We keep the habit list in memory while the app runs.

## Consequences

The list opens at once. Every write must update the cache too.

## Alternatives

An index in SQLite: helps less, because the whole list is read.
