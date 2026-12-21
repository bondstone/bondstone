---
id: ADR-060
type: adr
title: Decompose letters for a slug with golang.org/x/text
status: accepted
owner: Adam Dworzyński
date: 2026-12-11
---

## Context

`bondstone new` and `bondstone supersede` make the slug of a title for the id or the place of a new document, such as `CAP-zahlt-gewohnheiten-taglich` for "Zählt Gewohnheiten — täglich!": every letter is decomposed and its marks are dropped, then everything but ASCII letters and digits becomes `-`. A title may hold any letter, and a slug becomes part of an id that other documents name, so the same title must give the same slug on every machine and with every engine version that reads the same Unicode tables. Go's standard library has the categories of characters, which tell a mark, but not their decompositions, which tell that `ä` is `a` followed by a mark. The engine has depended so far only on a YAML reader, a Markdown parser, a TOML reader and, for tests, the harness of its scripts.

## Decision

We decompose a title with `golang.org/x/text/unicode/norm` (NFD), drop the characters of the category `Mn` (non-spacing marks) with the standard library's `unicode`, and then lowercase and join what is left as the slug. The module is pinned in `go.mod` like every other dependency, and nothing else of it is used.

## Consequences

Every letter that Unicode decomposes into a base letter and marks gives its base letter, `é`, `ü`, `ñ`, `ø` excepted, which has no decomposition and becomes `-` like other characters without an ASCII form. The engine gains one module, maintained by the Go project, pure Go, with no command, file or network use at run time. The decompositions follow the version of Unicode of the module, and the marks that are dropped that of Go's standard library, so a slug may change only when the pin of the module or the version of Go moves, both of which a review sees in `go.mod`. A check never makes a slug: it matches the `{slug}` of an id or a place by its pattern, so its result depends on neither. A title of letters without a decomposition into ASCII, such as `日本`, gives no slug and is refused.

## Alternatives

- **A table of our own** of letters and their base letters: a partial copy of Unicode's decompositions, kept by hand, that would miss letters a user writes, and would differ from the standard where it is wrong.
- **Dropping every character that is not an ASCII letter or digit, without decomposing:** `Zählt` would give `z-hlt`, so a title in most languages but English would give a slug that reads wrongly.
- **Transliteration**, such as `ä` to `ae` or `日本` to `nihon`: depends on the language, which a title does not state, and needs far larger tables.
