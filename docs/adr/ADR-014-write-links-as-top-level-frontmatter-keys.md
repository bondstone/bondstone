---
id: ADR-014
type: adr
title: Write links as top-level frontmatter keys
status: proposed
owner: Adam Dworzyński
date: 2026-12-04
---

## Context

A document writes its links as ids in its frontmatter, next to its fields. They could stand next to the fields or in a map of their own.

## Decision

A link is a top-level frontmatter key named after the link, such as `constrained-by: [ADR-002, ADR-003]`, or `component/link` when several components define a link of that name for the type.

## Consequences

Links are short to write and read like fields. So within one type the names of fields, of links from it and of the inverses of links to it must all differ, and a name that two components share must be qualified. Adapters can still name a key of their own under which a tool's files hold links.

## Alternatives

A `links:` map: separated more clearly, but more verbose, and adapters can still choose a key of their own.
