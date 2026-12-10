---
id: ADR-042
type: adr
title: Match a node with its base version by its id
status: proposed
owner: Adam Dworzyński
date: 2026-12-10
---

## Context

A check against a base asks, for each node, whether it is new, deleted, or the same node as at the base, so that it can check the step of its status or that an immutable document did not change. A document is often moved and edited in the same change: its title changes, and with it the slug in its file name. Git can tell that a file was renamed, but only by comparing contents, with a threshold of similarity and settings such as `diff.renames` that differ between machines and versions, so a file that is rewritten while it moves counts as deleted and added. An item, such as a requirement, has no file of its own.

## Decision

We match a node of the working tree with the node of the base that has the same id, wherever either file lies. Only documents that this leaves unmatched on both sides, because an id cannot be read or names no node on the other side, are matched by their path. An item is matched by its id alone. Git's rename detection is never used.

## Consequences

A document can be moved, renamed and rewritten in one change and stays the same node, and the result is the same on every machine and with every version of git. A document that keeps its path and gets another id is still recognised, so an immutable one cannot change its id unnoticed. A file of another tool, whose id is its folder's name, is a new node when that folder is renamed.

## Alternatives

Git's rename detection: it guesses from contents, depends on a threshold and on the user's settings, and loses a document that is rewritten while it moves. Matching by path alone: every rename of a slug would look like a deletion and a new document.
