---
id: ADR-018
type: adr
title: Write fixtures as full base and head trees
status: accepted
owner: Adam Dworzyński
date: 2026-12-04
---

## Context

Every component has fixtures: small repositories with the violations they must produce, some with a base to check against. They are written before the engine exists, are read and reviewed by people, and must be runnable on their own.

## Decision

A fixture is a folder with `fixture.yaml`, a full `head/` tree with its own profile, and optionally a full `base/` tree. `pack test` generates views before it commits each state, unless the fixture sets `gen: false`, so fixtures hold no views.

## Consequences

Each tree is a repository that can be run and read on its own, and Markdown stays Markdown. A fixture with a base repeats the files that the change does not touch. The exact text of views is not fixed by fixtures; tests of the view checks set `gen: false`.

## Alternatives

`head/` as an overlay on `base/`: less duplication, but it cannot be run on its own. One YAML file with the files inline: Markdown in YAML is hard to edit and review. Views committed in fixtures: their exact text would fix the engine's output before it exists.
