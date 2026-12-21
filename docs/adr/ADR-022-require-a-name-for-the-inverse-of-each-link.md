---
id: ADR-022
type: adr
title: Require a name for the inverse of each link
status: accepted
owner: Adam Dworzyński
date: 2026-12-04
---

## Context

A link is written once, in its source node, but rules and views often read it from the other end: an accepted decision constrains at least one capability, a view lists the capabilities a decision constrains.

## Decision

Every link declares `inverse`, the name of the link read backwards. Rules and views can use it like a link; documents never write it.

## Consequences

Rules read in the direction they mean, such as "an accepted decision *constrains* a capability". Each link needs a second name, which must differ from the type's fields and other links (ADR-014).

## Alternatives

A `backlink` requirement and a `direction` key: they say the same thing less readably.
