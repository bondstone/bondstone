---
id: ADR-070
type: adr
title: Search the git sources in the order that the profile and its presets list them
status: proposed
owner: Adam Dworzyński
date: 2026-12-14
---
## Context

A repository looks for each component first in its own folders, then in its git sources, then in the installed library, and takes the first copy whose version every range accepts. The profile and each preset may list git sources, and two sources may hold copies of the same component, such as a team's preset and a fork of it. Among the git sources an order is needed, the same on every machine, that lets a repository replace what a preset brings, and that gives each component one copy, however many presets name it. A preset found in a git source must find the components beside it there without listing its own source.

## Decision

We search the git sources in one order for every component: those that the profile lists, in its order, then those that each preset lists, in the order in which the presets are applied, each source once, where a source is its URL without user info, its ref and its folder. A preset finds the components that lie beside it in its own source without listing it, since a source is listed before anything is taken from it. Sources are collected as presets are found, and the list only grows, so that the result does not depend on the order of the search.

## Consequences

A repository replaces a component of a shared preset by listing a source of its own, which comes first, or by holding a copy in its own folders. A preset cannot put its sources before the profile's. Two sources that hold the same component are not an error: the first copy that fits is taken, and `bondstone packs` lists the others as available. A source that a preset lists is searched for every component, not only for that preset's, which keeps one copy per component.

## Alternatives

- **Each preset's sources only for the components that it names:** a component named by two presets could then come in two copies, and a repository could not replace what a preset fetches.
- **An error when two sources hold the same component:** safe, but a repository could not replace a component of a shared source with its own fork.
- **The presets' sources before the profile's:** a preset would decide over the repository that uses it, which the layers of severities never allow either.
