---
id: ADR-005
type: adr
title: Make code coverage depend on status
status: proposed
owner: Adam Dworzyński
date: 2026-12-04
---

## Context

Bondstone checks that the nodes which need code are tagged in it. In spec-driven work a requirement is written before its code. A check that asked every node of a type for code would fail on each spec written first, and teams would switch coverage off or write their specs late. Requirements are items, headings inside a capability, so coverage must work for items too.

## Decision

Coverage depends on status. The `code-traceable` trait names the statuses in which a node needs a code tag, how severe a missing one is, and the retired statuses in which code must no longer be tagged. Items can have a status, written below their heading; an item that writes none has its type's default status.

## Consequences

A planned requirement passes without code, an active one needs its tag, and a removed one warns while its tag is still there. A status must be moved when the code is done; bridges remind of it, such as when a change delivers a planned requirement that is already tagged. The default status of an item should be the strict one, so that forgetting to write it never weakens the check.

## Alternatives

Coverage per type only: a spec written before its code fails.
