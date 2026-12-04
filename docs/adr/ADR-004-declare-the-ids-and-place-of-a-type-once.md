---
id: ADR-004
type: adr
title: Declare the ids and place of a type once
status: proposed
owner: Adam Dworzyński
date: 2026-12-04
---

## Context

Several parts of bondstone need to know how a type's ids look and where its documents live: numbering picks the next id, `new` scaffolds a document, loading finds the documents, and the check validates their ids and places. If each read a setting of its own, the settings could disagree, and a document that `new` scaffolded could fail the check.

## Decision

A type declares its ids and its place once, as two patterns: `id`, such as `ADR-{n:3}`, and `path`, such as `docs/adr/{id}-{slug}.md`. Numbering, scaffolding, finding documents and checking them all follow from these. Where the place names the id, the two must agree; a slug in the place is not checked, so a title can change without moving the file.

## Consequences

A scaffolded document is always in the right place with a valid id, and a pack author writes two patterns. The pattern language must express every layout a pack needs: numbers, slugs, fields and, for items, fields of their document; a layout it cannot express is not possible. For the same reason a type's template is found by its name, not declared (ADR-011).

## Alternatives

Separate settings for format, pattern, folder and file name: more to write, and they can contradict each other.
