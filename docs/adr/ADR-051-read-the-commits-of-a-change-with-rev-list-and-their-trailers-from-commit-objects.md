---
id: ADR-051
type: adr
title: Read the commits of a change with rev-list, and their trailers from commit objects
status: accepted
owner: Adam Dworzyński
date: 2026-12-10
---

## Context

A diff rule may be exempted by a trailer in the message of a commit of the change, the commits that HEAD reaches and the base does not (ADR-049). A check must give the same result on every machine: no git setting, replace ref or local habit may change which commits are read, what their messages say, or which lines count as trailers. Bondstone already reads the base from git objects through one `cat-file --batch` process, with `--no-replace-objects` on every git command, and runs only what git 2.25 has (ADR-030, ADR-044). Telling which commits the base reaches is the costly part: a long history has many thousands of commits.

## Decision

We take the ids of the commits of the change from `git --no-replace-objects rev-list HEAD ^<base>`, and read each commit object, its parents and its message as stored, through the `cat-file --batch` process that reads the base. The message is read without a byte-order mark at its start and with every CRLF as LF, and its trailers are found by a grammar of our own: the lines of the last paragraph, when it is not the first, that start with a key that a rule names, then `:` and a space or the end of the line, a line that starts with a space or a tab continuing the one above.

## Consequences

One process lists the commits, however long the history, and the messages cost one read each through a process that is already running. No setting of git or of the user changes a message: no re-encoding, no mailmap, no signature shown, no trailer settings. The parents compared are those that the commit object lists. `rev-list` joins the git commands that a check against a base runs. A grafts file, which git has deprecated, could make `rev-list` see other parents than the objects list; it is not supported. What counts as a trailer is bondstone's rule, not git's, so `git interpret-trailers` may read a message differently, such as one whose last paragraph also holds lines that are no trailers.

## Alternatives

- **`git log --format=%B`.** One command for ids and messages, but it re-encodes messages and reads settings, such as `i18n.logOutputEncoding` and `log.showSignature`, that change its output.
- **Walking the parents with `cat-file` alone.** No new command, but telling which commits the base reaches needs a walk of the base's whole history, or one `merge-base --is-ancestor` process per commit.
- **`git interpret-trailers --parse`.** Git's own notion of a trailer, but it reads `trailer.*` settings, needs one process per message, and its rules for a trailer block are not those that a typo needs to be caught.
