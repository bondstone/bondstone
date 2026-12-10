---
id: ADR-047
type: adr
title: Trace only the code files that set a rule off, with a diff of our own
status: proposed
owner: Adam Dworzyński
date: 2026-12-10
---

## Context

A rule can ask that every document traced from the changed code changed too: a requirement is tagged above the code that implements it, and a changed line inside that code's region means that its capability may no longer say what the code does. Which lines changed depends on how two versions of a file are compared, and git's diff depends on settings such as `diff.algorithm`, attributes and the version of git, which differ between machines. A rule may also be set off by only some files, such as code below one folder, or only added files.

## Decision

A rule traces only the code files that set it off: for a code file that was modified, the lines that bondstone's own line-by-line diff of its base version and its working-tree version removes or adds, both read with every line ending as LF and without a byte-order mark; for a file that was added or deleted, all its tags. Git is asked only for the files of each version, never for a diff. A rule that only nodes set off traces nothing.

## Consequences

The same change gives the same traced documents on every machine and with every version of git, whatever its settings. A rule limited to some paths or kinds of change asks only about the documents that those files trace. Where two diffs of the same versions are equally short, bondstone's own choice decides which lines changed, and that may differ from what git shows a reviewer, which matters only at the edge of a region.

## Alternatives

Tracing from every code file of the change, whatever set the rule off: a rule limited to a folder would ask about specs that the folder's code does not implement. Git's diff: its result depends on the settings and the version of git on each machine, so local and CI results could disagree.
