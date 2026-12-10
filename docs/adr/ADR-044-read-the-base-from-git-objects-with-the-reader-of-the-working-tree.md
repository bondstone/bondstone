---
id: ADR-044
type: adr
title: Read the base from git objects with the reader of the working tree
status: proposed
owner: Adam Dworzyński
date: 2026-12-10
---

## Context

A check against a base compares each document with its version at the base commit. The base must be read exactly as the working tree is: the same managed folders, places and `not-documents`, without generated files, other repositories and symbolic links, as UTF-8 with every line ending read as LF, and with derived statuses computed from the files as they were there. Otherwise a document that did not change would look changed, or a file that is no document at the base would become one. It must also be read as git stores it, never through git's line-ending conversion, and fast enough for a commit hook on a repository of a thousand documents, where one git process per file costs seconds on Windows.

## Decision

We read the base as a second file set of the same kind as the working tree's: its paths and modes from `git ls-tree -r -z --full-tree <commit>`, and the bytes of each file from one `git cat-file --batch` process for the whole run. The reader of the working tree's documents then runs on that file set, with the configuration of the working tree, unchanged; what it reports about the base is used only to say why a base version cannot be read.

## Consequences

Every rule of finding and reading documents holds at the base by construction, and a change to that reader changes both sides at once. Blobs are the stored bytes, so no git setting or attribute alters them. A run against a base starts a fixed number of git processes, whatever the size of the change. The reader also runs its checks of links and supersession on the base, whose results are thrown away, which costs time on a large repository. Code files are never read at the base.

## Alternatives

Checking the base out into a temporary worktree: it writes a copy of the repository on every run, is slow on a large one, and applies the user's line-ending conversion. A smaller reader of its own for the base: it would drift from the reader of the working tree, and a document that did not change could then differ from itself. One `git show <commit>:<path>` per file: one process per document, too slow for a commit hook.
