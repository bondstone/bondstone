---
id: ADR-019
type: adr
title: Reference components as name@range in lists
status: proposed
owner: Adam Dworzyński
date: 2026-12-04
---

## Context

Profiles, presets and bridges name the components they use, each with the versions it accepts. `extends` is ordered, since presets are applied in the order they are named (ADR-003).

## Decision

A reference is written `name@range`, in a list, such as `packs: [adr@^1.0]`. A range is one or more comparators separated by commas.

## Consequences

Every reference has one form, ordered or not. A range with a comma inside a flow list needs quotes.

## Alternatives

Maps such as `{adr: ^1.0}`: `extends` would still need a list for its order, so the profile would use two forms.
