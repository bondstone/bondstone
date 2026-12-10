---
id: ADR-050
type: adr
title: Record a bug as a small change whose fix adds a scenario
status: proposed
owner: Adam Dworzyński
date: 2026-12-10
---

## Context

Bugs are frequent and their fixes small. A change to code must come with a record of the change, so that every change of behaviour can be found, reviewed and released; a feature with its spec, plan and tasks costs too much for a fix of one line, and a bug kept only in an issue tracker is linked to no requirement, so the spec never learns from it. Every bug shows a place where the spec was silent, wrong, or right and broken by the code, and only the first two leave the spec to be sharpened.

## Decision

A bug is a short document of its own type: its symptom and how to reproduce it, open, fixed or rejected, and, once closed, whether the spec was silent, wrong or right about the behaviour. A bug takes the role of a change, so a fix needs no feature: the bug is the change record that a change to code asks for. A fixed bug delivers the requirement that holds again, and the change that fixes it changes that requirement's capability, adding the scenario that would have caught the bug. When the spec was right and a scenario already covers the bug, the change carries the commit trailer that exempts it from asking for a changed spec, with the user's agreement.

## Consequences

A fix costs one short record and, usually, one scenario, and leaves the spec sharper. Counting bugs by their cause shows where the spec is weak. The rules that ask a feature for its record and its changed spec ask a bug the same, so a fix is gated like any change. What turns out to be a wish for new behaviour is no bug and goes to design instead.

## Alternatives

A feature per fix: a spec, a plan and tasks for a change of one line. The bug extension of Spec Kit: three reports per bug that name no requirement. Bugs only in an issue tracker: tied to no requirement, so the spec never changes because of them.
