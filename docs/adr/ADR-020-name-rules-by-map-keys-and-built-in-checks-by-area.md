---
id: ADR-020
type: adr
title: Name rules by map keys and built-in checks by area
status: proposed
owner: Adam Dworzyński
date: 2026-12-04
---

## Context

Severities, locks, waivers, known violations and fixtures name rules, and two components may declare rules of the same name. The engine's built-in checks need names too, which must never clash with a component's rule.

## Decision

A component's rules are the keys of its `rules` map, and their full name is `component/rule`; the profile's own are `profile/rule`. Built-in checks are named `area.check`, such as `link.broken`.

## Consequences

A rule is named once, by its key, and a duplicate is a duplicate key, which YAML reading already refuses (ADR-010). A component named like an area cannot clash with a built-in check, since the separators differ.

## Alternatives

A list of rules with `id:`: more verbose, and duplicates are just as detectable. One separator for both: a component named like an area would clash with a built-in check.
