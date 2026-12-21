---
id: ADR-015
type: adr
title: Write the fields of an item in a paragraph below its heading
status: accepted
owner: Adam Dworzyński
date: 2026-12-04
---

## Context

Items, such as requirements, are headings inside a document, and they have a status and may have fields and links (ADR-005). Frontmatter belongs to the document, so an item's values must be written in the body, where readers see them and the heading stays as it is.

## Decision

An item's status, fields and links are its field block: the first paragraph after its heading, when its first line starts with a lowercase key followed by `: `. Every line of the block is then `key: value`, and an unknown key is an error.

## Consequences

Readers see an item's status in the rendered document, there is room for any number of fields and links, and the heading and its anchor do not change when the status does. A first paragraph of prose that happens to start with a lowercase word and `: ` is read as a field block.

## Alternatives

An HTML comment: readers would not see an item's status. A suffix on the heading, such as `[planned]`: leaves no room for fields and links, and changes the heading's anchor.
