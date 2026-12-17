---
id: ADR-077
type: adr
title: Ship a companion beside the adapter whose tool name its folder has
status: accepted
owner: Adam Dworzyński
date: 2026-12-17
---
## Context

The library's package carries the Spec Kit companion beside the adapter `speckit`, so that one installation brings both. The companion's sources live in `companion/spec-kit/`, from where the script that builds bondstone installs them into this repository during development. The program that builds the packages is Go code of the engine's repository, and no Go file but a test may name Spec Kit, so that the engine and its tools stay free of any tool that plans changes and another tool needs only an adapter and, if it likes, a companion.

## Decision

We pair a companion with its adapter by the name of the adapter's tool: for each adapter whose manifest gives `tool.name`, the folder `companion/<tool.name>/` of the commit, when it exists, goes into the library's package below `share/bondstone/library/adapters/<adapter>/companion/`. The companion's sources stay in `companion/spec-kit/`, and the adapter `speckit` names the tool `spec-kit`.

## Consequences

No Go code names Spec Kit, the companion keeps one source that development and the package both read, and a companion for another tool needs only a folder named after its adapter's tool. The name of a companion's folder now has a meaning: renaming it, or the adapter's `tool.name`, drops the companion from the package silently, so the tests of the package check that the companion is there.

## Alternatives

- **The mapping in the packaging program:** one line, but it names Spec Kit in Go code, against what the library's independence asks.
- **The mapping on the command line of the packaging program:** no convention, but every build, test and workflow would have to repeat it, and a build without it would lack the companion.
- **Moving the companion into `library/adapters/speckit/companion/`:** no mapping at all, but its files would then be part of the adapter's folder, read and tested as the adapter's own, and the development script would install it from another place.
