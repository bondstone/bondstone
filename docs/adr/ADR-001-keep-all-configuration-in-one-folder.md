---
id: ADR-001
type: adr
title: Keep all configuration in one folder
status: accepted
owner: Adam Dworzyński
date: 2026-12-04
---

## Context

The repository owns its rules: the profile, the packs, bridges, adapters and presets of its own, and the files that bondstone writes itself, pins and known violations. They are reviewed like code, and a change to them can loosen the gate for every later change, so who may change them matters. A component of the repository is more than one file: it has templates and fixtures next to its manifest, so it needs a folder of its own anyway.

## Decision

We keep all configuration of a repository in one folder, `.bondstone/` at its root: `profile.yaml`, `pins.yaml`, `known.yaml`, and the repository's own components under `packs/`, `bridges/`, `adapters/` and `presets/`.

## Consequences

One path holds everything that decides what the gate asks, so it is easy to review and to protect with an ownership rule, such as a CODEOWNERS entry. Components of the repository, of a git source and of an installed library use the same four folders, so a component can move between them unchanged.

The folder's name starts with a dot, so some file listings hide it, and the profile is less visible than a file in the root would be.

## Alternatives

Configuration files in the root, such as a `bondstone.yaml`: more visible, but local packs still need a folder, so the configuration would be split over two places.
