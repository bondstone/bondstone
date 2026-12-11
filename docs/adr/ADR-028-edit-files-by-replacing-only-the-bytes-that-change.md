---
id: ADR-028
type: adr
title: Edit files by replacing only the bytes that change
status: accepted
owner: Adam Dworzyński
date: 2026-12-04
---

## Context

Some commands edit files that people also edit. Scaffolding, status changes, supersession and waivers write frontmatter, the profile, and the status, fields and links that items write in the Markdown body. Such a command must keep comments, key order, quoting and every other byte it does not need to change. It must also keep the file's line endings and byte-order mark, so that a diff shows only the change and a review stays small. Parsers that write YAML or Markdown back from a tree normalise indentation, quoting and folded text, even those that keep comments.

## Decision

We edit by place. Parsers only read, and they give the exact place of each value in the text. An edit replaces only the bytes of the value it changes, or inserts whole lines, and leaves everything else as it was. Places found in the text as read, with LF and no byte-order mark, are mapped back to offsets in the original bytes. An inserted line ends as the line it follows does, LF or CRLF, so a file with mixed line endings keeps them line by line; a line inserted at the top of a file ends as the line below it. When lines are inserted after a last line that has no line ending, that line gets the ending of the line above it, LF in a file of one line, and the new last line has none, so the file still ends as it did. A file that a command creates is written as views are: UTF-8 with LF line endings, no byte-order mark, and an LF at its end, whatever the line endings of the template it comes from.

## Consequences

Comments, order, quoting, line endings and the byte-order mark stay as they are by construction, for YAML, Markdown and item field blocks alike, and no parser needs to write. The engine must find where each kind of value ends, such as a plain or quoted scalar, a flow list up to its `]`, or the last line of a block list, since the YAML library gives only where a value starts. Each kind of edit needs a test of its own, on a file with LF, one with CRLF and a byte-order mark, and one whose last line has no line ending. A new document on a machine that checks files out with CRLF has LF until git checks it out again, as a view does.

## Alternatives

- **Re-encoding a tree that holds comments:** less code per edit, but indentation, quoting and folded text would change, so the file would not keep its text.
- **Regular expressions on lines:** they break on values that span lines and on comments inside lists.
