---
id: ADR-023
type: adr
title: Write patterns in the syntax that RE2, Go and Rust share
status: accepted
owner: Adam Dworzyński
date: 2026-12-04
---

## Context

Fields may require a pattern, and rules may require that text matches one. A check must give the same result on every machine, and the engine's language is left open, so a pattern must give the same result in whatever implementation reads it. Regular expression dialects differ: some have lookaround and backreferences, others do not.

## Decision

Patterns are regular expressions in the syntax that RE2, Go and Rust share: no lookaround and no backreferences. They are matched against text read as if every line ended in LF, with `^` and `$` matching at the start and end of each line.

## Consequences

Every implementation gives the same result, and the engines of that family match in linear time. Some patterns cannot be written, such as one that needs a backreference.

## Alternatives

The full syntax of one dialect, such as PCRE: more expressive, but other implementations would give other results, so the format would tie the engine to one library.
