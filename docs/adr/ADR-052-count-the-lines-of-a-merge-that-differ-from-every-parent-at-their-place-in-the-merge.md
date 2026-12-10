---
id: ADR-052
type: adr
title: Count the lines of a merge that differ from every parent, at their place in the merge
status: accepted
owner: Adam Dworzyński
date: 2026-12-10
---

## Context

A trailer that names no node exempts a violation only when every commit that changed what caused it carries one, and a merge commit counts only for what differs from each of its parents, so that a clean merge counts for nothing and a resolved conflict counts (ADR-049). For code, what a commit changed is the lines it adds or removes, traced to the tags whose region holds them (ADR-047, ADR-048). Against each parent a merge adds and removes other lines, numbered in the parent's version for a removal and in the merge's for an addition, so "a line removed compared with every parent" needs a place that both comparisons share. Two edits under one tag, one from each side of a clean merge, must not count; a conflict resolved with a line that neither side had must.

## Decision

We compare a merge with each parent with the line diff of ADR-048. A line counts when the merge adds it against every parent, by its number in the merge, and a removal counts when the merge removes lines at the same place against every parent, the place being the line of the merge before which they were removed. An added line touches the tags whose region in the merge holds it; a removal touches the tags whose region holds the removed lines in each parent. A parent without the file counts as an empty file.

## Consequences

A clean merge adds and removes nothing against both parents, whatever tags its two sides share, and a resolved conflict adds its own line against both. Both come from the diff that tracing already uses, so a merge costs one diff per parent and changed file. A conflict resolved by keeping one side's line unchanged adds nothing against that side, so it counts for nothing: the line is that side's, and its commit is judged.

## Alternatives

- **The ids that the merge touches against every parent.** Simple, but a clean merge of two edits under the same tag, one from each side, would count for that tag.
- **Lines compared by their text.** A removed line has a different text in each parent when both sides changed it, so a resolved conflict that only removes would not count.
- **A merge counts for everything that differs from its first parent.** It would count a clean merge for the whole side branch.
