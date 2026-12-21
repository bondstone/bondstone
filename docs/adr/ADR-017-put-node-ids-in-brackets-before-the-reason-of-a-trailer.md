---
id: ADR-017
type: adr
title: Put node ids in brackets before the reason of a trailer
status: accepted
owner: Adam Dworzyński
date: 2026-12-04
---

## Context

A commit trailer exempts a change from a diff rule that opts in to it. It needs a reason, and it may name nodes, so that it exempts violations on them for the whole change. A malformed trailer is an error, so the ids and the reason must be told apart without guessing, and a refactoring that touches many nodes must not need a long message.

## Decision

A trailer is `Key: [ids] reason`, with the ids in square brackets, separated by commas, and optional: `Spec-Impact: [REQ-REM-001, CAP-habits] rename of an internal helper`. Without brackets it exempts its own commit only.

## Consequences

The ids are found reliably, and one trailer names many nodes. A missing `]`, empty brackets, an id that names no node or a missing reason make the trailer malformed. A reason that itself starts with `[` cannot be written without ids.

## Alternatives

`Key: ids (reason)`: the ids cannot be told apart from the reason reliably. One trailer per node: long messages for a refactoring.
