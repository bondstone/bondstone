---
id: ADR-067
type: adr
title: Pair a node that the base lacks with its version at the adoption commit
status: proposed
owner: Adam Dworzyński
date: 2026-12-14
---
## Context

A branch that left the target branch before the repository adopted bondstone, and later merged it, has a base without the documents that adoption brought. Compared with that base alone, those documents look new, so the checks of history would treat an accepted decision as a new one in a status that new decisions may not take, and would miss that it was edited. Once the profile records the adoption commit, a node that the base lacks and that commit has must be compared with its version there, by every check that compares a node with its base version: start statuses, steps, deletions, immutability and the files that a derived status reads. The checks of history match nodes by id, read the files of a node's base version from one commit, and set aside what that commit cannot read.

## Decision

We pair, inside the matching of history, each node that the base does not have by its id and that the adoption commit has with its version at the adoption commit, read as the base is read, with the current configuration. Each pair carries the repository its base version comes from, so that the files of that version are read from the adoption commit. Every check of history then runs on the pairs unchanged. Nothing else of the adoption commit is matched: a node of the base is compared with the base alone, and only the base's nodes can be deleted.

## Consequences

The checks of history keep one matching and one set of pairs, and learn nothing about adoption but where a pair's files lie. A node moved or renamed before adoption is matched by id as any other. The adoption commit is read only when the base is older than it, so a check of a branch that left the target branch after adoption costs nothing more. A pair now names the commit it compares with, which every reader of a pair's files must respect; reading from the base repository directly would compare with the wrong commit.

## Alternatives

- **Merging the graphs of the base and the adoption commit into one base graph:** no change to the matching, but a pair's files would come from two commits that the checks could not tell apart.
- **Running the checks of history a second time against the adoption commit:** no change to history at all, but the second run would report deletions and steps of the nodes that the base has, and every problem of a node in both twice.
- **Comparing every node with the adoption commit instead of the base:** simpler, but a node that the base has would be compared with a version that the branch did not start from, so what the target branch changed after the base would count as the branch's change.
