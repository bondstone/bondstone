---
id: ADR-033
type: adr
title: Pin every component from outside the repository and verify it offline
status: accepted
owner: Adam Dworzyński
date: 2026-12-08
---

## Context

A repository takes some of its packs, bridges, adapters and presets from outside itself: from a library installed on the machine, or from a git repository that an organisation shares its presets in. The check is a gate for commit hooks, agents and CI, so it must give the same result on every machine with the same engine, and it must never use the network. Two machines with different versions of a library installed, or a git branch that moved since yesterday, would otherwise judge the same commit differently, and nothing in the repository would show why. Presets that an organisation shares are of little use when every repository has to copy them in by hand.

## Decision

Components can come from git repositories as well as from the repository's own folders and an installed library. Every component that comes from outside the repository is pinned in `.bondstone/pins.yaml`: its version, the exact commit when it comes from git, and a fingerprint of its content that is the same on every platform. Only `bondstone update` writes pins, and only it uses the network. Every other command works offline with the pinned content and verifies it: a component from outside that is not pinned is a configuration error, and pinned content that is not available here, or that differs from its pin, is an environment error. Each says which command helps. `bondstone update --restore` restores exactly what is pinned without moving a pin, for CI: it fetches git sources, and verifies an installed library, which its own package manager installs.

## Consequences

The same commit is judged the same way wherever it is checked, and a change of what is taken from outside shows in review as a change of `pins.yaml`. A repository has to run `bondstone update`, and commit the result, whenever it takes a new component from outside or accepts a new version of one; an agent never does so on its own, since moving a pin is a decision about what the repository trusts. CI restores or verifies the pinned content before it checks. Installing a newer library on a machine makes its checks stop with an environment error until the pins are moved or the pinned library is installed again.

## Alternatives

- **Local folders and installed libraries only:** no network at all, but a preset shared by an organisation would have to be copied into every repository by hand, and the copies drift apart.
- **Pins for git sources only:** an installed library would be trusted as it is, so two machines with different library versions would judge the same commit differently.
