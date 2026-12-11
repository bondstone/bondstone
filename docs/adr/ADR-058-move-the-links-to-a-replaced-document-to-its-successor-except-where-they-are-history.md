---
id: ADR-058
type: adr
title: Move the links to a replaced document to its successor, except where they are history
status: accepted
owner: Adam Dworzyński
date: 2026-12-11
---

## Context

When a document is replaced, such as a decision by a later one, other documents still name it: a capability is constrained by it, a change rests on it. Some of these links say what holds today, and must name the successor, or rules such as "a capability is constrained only by decisions that are proposed or accepted" fail as soon as the old document is superseded. Others say what was true when they were written: a finished change rested on the decision that was in force then, a decided record may not be edited any more, and the files of another tool belong to that tool. Rewriting those would change history, break the immutability of a decided record, and touch files that bondstone never writes. Leaving every link in place, on the other hand, makes the author find and edit each current one by hand.

## Decision

We move every link that names the replaced document over to its successor, in place, in the frontmatter of documents and in the field blocks of items, except in nodes whose work is finished, in documents that are immutable in their status and their items, and in the files of other tools. Those keep the old id, and the command lists each one with the reason it stayed. The successor names the replaced document under the type's supersedable link, and the replaced document gets the superseded status. Rules about finished changes treat superseded and deprecated documents as history, so the links that stay remain valid.

## Consequences

One command replaces a document and leaves the repository passing: the living documents name the successor, and a finished change, a decided record or a Spec Kit feature stays byte for byte as it was. A reader of the command's output sees which links stayed and why, and can decide to move one by hand. A link in a node that is not finished now but was meant as history is moved; an author who disagrees edits it back. The command must know which nodes are finished and which documents are immutable now, without a base, so a document that becomes immutable only once its change merges is treated by its current status.

## Alternatives

- **Moving every link:** a finished change would claim to rest on a decision taken after it, an accepted decision would be edited, and the files of other tools would be written.
- **Moving no link:** every capability constrained by the old document would fail as soon as it is superseded, and the author would have to find each link by hand.
- **Asking which links to move:** an agent cannot answer interactively, and the rule for history is the same in every repository.
