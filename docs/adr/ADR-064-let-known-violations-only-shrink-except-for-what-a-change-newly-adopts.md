---
id: ADR-064
type: adr
title: Let known violations only shrink, except for what a change newly adopts
status: proposed
owner: Adam Dworzyński
date: 2026-12-14
---
## Context

The first check of a repository that has lived without bondstone can report hundreds of errors: documents without a section, links to nothing, requirements without code. Fixing them all first blocks adoption for weeks. Lowering the severities removes the gate for new work too. One waiver per violation needs a reason and a date for each, which people invent, and buries the few waivers that matter. What is needed is a record of the problems that exist, so that only new ones fail, and the record must not break on edits elsewhere in a document, must not grow without anyone seeing it, and must shrink as problems are fixed.

A change may also adopt more rules later: raise a rule from info to error, take a newer version of a pack, or add a component. Such a change finds old problems that it did not make. The checks against a base read the base with the current configuration, so they cannot tell what the base's own rules were, and could not tell such old problems from new ones.

## Decision

We record known violations in `.bondstone/known.yaml`, which only `bondstone baseline` writes. An entry names the rule, the node the violation lies on, or its file when it lies on no node, and its detail, such as the missing section or the target of a broken link; it holds no line number and no count, and violations that these do not tell apart are one entry. A violation that an entry matches is listed as info, marked as known, and fails nothing; every other violation fails, also in a document that has known ones. An entry that matches nothing is a warning, and `bondstone baseline --prune` removes such entries and adds none.

Against a base, an entry that the base's list does not hold is an error, except in the change that adopts bondstone, whose base has no profile, and, on nodes and files that the base has, for what the change newly adopts: a rule that the base's own configuration does not use, or uses at `info` or `ignore`, and a rule or a node's type of a component that the change adds or moves to another version. To tell that, and only for that, we read the base's own configuration: its profile, its components in the repository and its pins. A component from outside the repository whose pin at the base differs from its pin now is not read but counts as newly adopted, and any part that cannot be read counts as newly adopted too, so that local and CI results agree. A deliberate reset records the list again in a commit with the trailer `Known-Violations-Reset: <reason>`, a key that no rule may opt in to.

Never known are violations of diff rules, anything about a change, the configuration, views, waivers, exemptions and the list itself, and the violations of rules that refuse it, where they are declared or where a preset locks them.

## Consequences

A repository adopts bondstone in one commit and gates new work from there, without editing an old document. The list is a file under review, so a reviewer sees it grow only in a change that adopts something or says why it resets. Entries follow a document that moves, since they name nodes by id, and stay valid through edits elsewhere. The cost of identifying without lines and counts is that a second violation with the same rule, node and detail as a known one, such as a second placeholder in a document that has one, is known too. Reading the base's own configuration costs a second reading of the configuration in a check against a base, but only of what the list needs. A component from outside whose pin did not change is taken to be the one installed now.

## Alternatives

One waiver per violation: invented reasons and dates, and the waivers that matter are lost among them. Fixing everything first: blocks adoption. Lowering severities until the check passes: removes the gate for new work as well. Entries with line numbers: any edit above a problem breaks its entry. A count per rule and node: a new violation could silently take the place of a fixed one. A list that may grow freely: the gate erodes one entry at a time. Judging added entries with the current configuration only: no change could tell a newly adopted rule from a new problem, so every adoption of a rule would need a reset.
