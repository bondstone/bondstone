---
id: ADR-043
type: adr
title: Check the start status of a new node only where its type can say it
status: proposed
owner: Adam Dworzyński
date: 2026-12-10
---

## Context

A lifecycle may name the statuses a new node may have under `new`, so that a decision can be accepted in the change that proposes it while a command cannot appear as stable (ADR-009). Some lifecycles do not name them. A lifecycle that a pack declares can always add `new`, but the lifecycle of an adapter's type only lists the statuses of another tool's files, and cannot say which of them a new file may have: the tool decides that, and bondstone never changes its files.

## Decision

We check a new node of a pack's type against the statuses that its lifecycle names under `new`, or against its first status when it names none, which is the status that a new document is scaffolded in. We never check the start status of a file of another tool.

## Consequences

A pack that says nothing about new nodes is strict: its documents start where they are scaffolded, and the pack adds `new` to allow more. A file of another tool may appear in any status of its lifecycle, so the steps that the tool's own process takes, such as a feature that is specified, planned and built in one change, never fail a check.

## Alternatives

Check the start status only where the lifecycle names `new`: a pack that forgets `new` would let a node appear in its final status. Check every lifecycle, a tool's files included, against its first status: an adapter could not prevent a failure that only the other tool can cause.
