---
id: ADR-009
type: adr
title: Let a new document start in any status allowed for new ones
status: proposed
owner: Adam Dworzyński
date: 2026-12-04
---

## Context

A lifecycle says which status steps are allowed, and a check against a base sees each step. A new document has no base. If it always had to start in the first status, a decision could not be accepted in the change that proposes it: a finished feature that rests on a new decision would fail until a second change, made only to move statuses, accepted it. Without any check of new documents, on the other hand, a command could appear as stable, or a decision as superseded.

## Decision

A lifecycle names the statuses a new node may have (`new`), and a new document may start in any of them. A decision may be accepted in the change that proposes it.

## Consequences

The review of the change is the review of its decisions, and design, decision and build can pass as one change. A status outside `new` is still refused for a new node, so nothing appears in a final status it never reached. Each lifecycle must choose its new statuses with care, and a reviewer must look at new decisions as closely as at code.

## Alternatives

One first status for every new document: a second change only to move statuses. No check of new documents: a command could appear as stable.
