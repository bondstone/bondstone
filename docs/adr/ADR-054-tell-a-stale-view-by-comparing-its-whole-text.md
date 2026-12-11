---
id: ADR-054
type: adr
title: Tell a stale view by comparing its whole text
status: accepted
owner: Adam Dworzyński
date: 2026-12-11
---

## Context

A view is generated Markdown that is committed, so that readers need no tool, and the check must fail when it no longer shows what the documents and the configuration say. It must also fail when someone edits a view by hand, since the next `gen` would silently undo that edit. The answer must be the same on every machine: git may check a view out with CRLF line endings, as `core.autocrlf` or `.gitattributes` ask on Windows, an editor may add a byte-order mark or drop the last LF, and none of that changes what a reader sees.

## Decision

The check computes the text of every view from the working tree, as `gen` would write it, and compares it with the file, both read as every other text is: without a byte-order mark, with every CRLF and every CR alone read as LF and a last line without LF read as if it had one. A file that differs in anything else is stale, whatever made it differ. `gen` writes only the views that are missing or stale, always with LF line endings and without a byte-order mark, and leaves a view that is current byte for byte as it is, also when its line endings are CRLF. Nothing but the first line, which names the view, marks a file as generated; it holds no fingerprint.

## Consequences

A hand edit of a view and a view that the documents left behind are both reported, and `gen` fixes both, so the check can offer `bondstone gen` as the fix. A checkout with CRLF passes on Windows and generating there changes nothing. The check computes every view on each run, which costs little next to reading the documents. A new engine version that lays a view out differently makes that view stale in every repository until `gen` runs once, in a change that a reviewer sees.

## Alternatives

A fingerprint of the inputs in the first line: a check would not have to lay views out, but a hand edit below the first line would never be reported, and the fingerprint would depend on how the engine reads its inputs. Comparing bytes exactly: a view checked out with CRLF would be stale on Windows and fresh on Linux, so local and CI results would disagree. Generating views in CI instead of committing them: readers of the repository would need the tool.
