---
id: ADR-003
type: adr
title: Share standards across repositories through presets
status: accepted
owner: Adam Dworzyński
date: 2026-12-04
---

## Context

An organisation wants many repositories to use the same packs and rules, and some of its rules must not be loosened by a single repository. A profile belongs to one repository. Packs know neither each other nor what they are combined with, so a combination cannot live in a pack.

## Decision

We share standards through presets: partial profiles that a profile or another preset extends. A preset names packs, bridges, adapters, rules, severities and locks, but no types, links, roles or views. Severities come in layers, a later one winning: the rule's default, then each preset in the order it is applied, then the profile. A rule can be locked where it is declared or by a preset; a later layer may raise a locked rule but not lower it, and no waiver covers it.

## Consequences

A standard is changed in one place and reaches each repository that extends it. A repository cannot quietly loosen a locked rule. The effective severity of a rule depends on several files, so bondstone must say which layer set it (`rules`, `explain`). The order of `extends` matters, and a preset that extends itself is a configuration error.

## Alternatives

Named profiles inside packs: a pack would know what it is combined with. Copying profiles from one repository to the next: the copies drift apart, and nothing keeps a repository from loosening a rule.
