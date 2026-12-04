---
id: ADR-013
type: adr
title: Take the title of a document from its frontmatter
status: proposed
owner: Adam Dworzyński
date: 2026-12-04
---

## Context

Every document has a title, which views show and `new` turns into a slug. Markdown has a natural place for a title, the first level-1 heading, and frontmatter has another.

## Decision

A document's title is its frontmatter key `title`. Adapters may read a title from a heading, since they read files they do not own.

## Consequences

`new` and renames write the frontmatter only and never edit the body, and the title that views show is the one in the frontmatter. A document that also has a level-1 heading holds its title twice, and the two can differ.

## Alternatives

The first level-1 heading: more natural Markdown, but `new` and renames would edit the body, and it could drift from what views show.
