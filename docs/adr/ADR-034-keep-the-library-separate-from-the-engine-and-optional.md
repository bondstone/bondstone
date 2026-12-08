---
id: ADR-034
type: adr
title: Keep the library separate from the engine and optional
status: proposed
owner: Adam Dworzyński
date: 2026-12-08
---

## Context

Bondstone ships ready-made packs, bridges, adapters and presets, such as decisions, capabilities and a preset for command-line tools. The engine itself knows no method: it reads typed documents, links and rules, whatever pack declares them. Packs change at their own pace, and a repository may want a newer engine with the packs it already uses, or a newer pack without changing its engine. A repository must also be able to work with packs of its own only.

## Decision

The engine ships no packs. The library is a package of its own, with versions of its own, that is installed beside the engine and that a repository may use or not. Its components use nothing that a repository's own components cannot use: the engine treats them as it treats any other component from outside the repository, pinned like those.

## Consequences

The engine stays free of methods, and the engine and the library are released and versioned apart. A repository that uses no component of the library needs no library installed. Installing bondstone takes two packages when the library is used. Every feature that the library needs is a feature of the format that every author of packs can use, so the library is also a complete example of that format.

## Alternatives

- **Packs bundled in the engine:** one package to install, but every change of a pack would need a release of the engine, the engine would know methods, and the library's components would be special in ways that a repository's own could not be.
