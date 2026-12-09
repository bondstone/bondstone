---
id: ADR-002
type: adr
title: Allow only severities and names that YAML reads as text
status: accepted
owner: Adam Dworzyński
date: 2026-12-04
---

## Context

Severities are written in packs, presets and profiles, and so are the names of components, types, statuses, links and rules. YAML reads some bare words as something other than text: YAML 1.1 reads `off`, `no` and `on` as booleans, and parsers differ in which version they follow. A severity written `off`, as some linters spell it, could reach the engine as `false`, and a status named `no` could do the same. Whatever the engine then does, it guesses what the author meant.

## Decision

Severities are `error`, `warn`, `info` and `ignore`. No value of the configuration may be one that the configuration syntax can read as something else: a name that YAML 1.1 or 1.2 could read as a boolean, a null or a number, such as `yes`, `no`, `on`, `off`, `y`, `n`, `null` or `true`, is a configuration error.

## Consequences

A severity or a name means the same in every parser, and a mistake is reported instead of guessed. Authors who know `off` from other tools write `ignore`. A few natural words cannot be names, such as a status `no` or `on`, even where a parser would read them correctly.

## Alternatives

Accepting such values and guessing their meaning: the guess depends on the parser, and the same file could mean different things to different tools.
