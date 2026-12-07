---
id: ADR-010
type: adr
title: Write configuration in YAML, read as each key expects
status: accepted
owner: Adam Dworzyński
date: 2026-12-04
---

## Context

Packs, bridges, adapters, presets and the profile need a syntax. It must express nested selectors and lists, keep comments, since `waive` edits the profile that people also edit, and sit well next to documents, whose frontmatter is YAML. Plain YAML typing changes values silently: `no` becomes a boolean, `1.0` a number, and a version or a status written that way is no longer what its author wrote.

## Decision

All configuration is YAML 1.2: one document per file, with the extension `.yaml`, in UTF-8. Values are read as the key expects them: where text is expected, a value without quotes is taken exactly as written. A boolean is `true` or `false` only. Unknown and duplicate keys, anchors, aliases, merge keys and tags are configuration errors.

## Consequences

Configuration and frontmatter share one syntax, and `1.0`, `no` or `2026-12-31` stay text where text is expected. A YAML library alone is not enough: the engine reads each value against what its key expects. Values that YAML would read as structure, such as one that starts with `{` or contains `: `, still need quotes. Names that YAML could read as something else are refused (ADR-002).

## Alternatives

TOML: nested selectors are awkward, and frontmatter would use a second syntax. JSON: has no comments, and `waive` edits the profile. Plain YAML typing: `no` and `1.0` would silently change type.
