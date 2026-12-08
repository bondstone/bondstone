---
id: ADR-007
type: adr
title: Make every document state its type
status: accepted
owner: Adam Dworzyński
date: 2026-12-04
---

## Context

Bondstone must know a document's type to check it. The type could follow from the document's place, from a statement in the document, or from both. Two types may share a folder. Files of other tools, such as a Spec Kit spec, belong to those tools: they decide what the files contain, may have no frontmatter, and may use the same key for something of their own, as BMAD does with `type`.

## Decision

Every document states its type in its frontmatter, and it must be where that type's documents live; both must hold. Files of other tools are recognised by their place alone, through an adapter, and need no frontmatter.

## Consequences

A reader or a tool can tell what a document is without knowing the folder layout, and two types can share a folder. A mistyped type, a misplaced document and an untyped one in a managed folder are errors, never skipped; a document in a type's place that states no type is still checked as that type, when only one type fits. Moving a document to another type means changing both its key and its place.

## Alternatives

Place only: the document does not describe itself, and two types could not share a folder. Statement only: a mistyped key silently removes a file from every check.
