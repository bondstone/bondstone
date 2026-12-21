---
id: ADR-045
type: adr
title: Verify that changes are folded into living docs, and do not merge them
status: accepted
owner: Adam Dworzyński
date: 2026-12-10
---

## Context

A change to behaviour must leave the living documents saying what is true afterwards: the capability whose code changed, the reference of the command whose options changed, the requirement that a fixed bug restores. Tools that plan changes write what a change adds or alters in records of their own, and some of them merge such deltas into the living specs with a command. Bondstone checks a repository; it does not run the work. Every type of document would need a delta format of its own to be merged, and a merge decides what the living document says, which is the author's work. Two machines must give the same result for the same change, without a model or the network.

## Decision

We verify that a change folded itself into the living documents it concerns, and never merge anything into them. Rules that compare a change with its base ask whether a document changed: a document counts as changed when its text, read with every line ending as LF and without a byte-order mark, or a file that its derived status reads differs from its base version, or when it is added or deleted, whatever the difference is. Moving a document alone does not change it, and an item changes when its document does.

## Consequences

The engine stays a checker, and works with any tool that plans changes or with none. The check is mechanical and repeatable: it sees that a spec was edited, not whether the edit is right, so the quality of the fold rests on the author and on review. An edit that changes nothing of substance satisfies a rule, and a change that needs no edit of its spec needs an exemption instead. Rewriting a file with other line endings or a byte-order mark is no edit.

## Alternatives

Delta files that a command merges into the living documents: a delta format for every type, and a merge that makes bondstone a workflow engine. Comparing fields by their values and the body by its structure: frontmatter written differently would count as unchanged, but the result would depend on how each type is read, for no gain, since any edit is the author's own.
