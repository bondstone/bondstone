---
id: ADR-011
type: adr
title: Give each component a folder with a manifest
status: accepted
owner: Adam Dworzyński
date: 2026-12-04
---

## Context

A component has a manifest, and a pack also has a template for each of its document types; every component has fixtures. These files must be found without a second declaration of what the manifest already says.

## Decision

A component is a folder named after it. Its manifest is `<kind>.yaml`: `pack.yaml`, `bridge.yaml`, `adapter.yaml` or `preset.yaml`. A pack's template for type `t` is `templates/t.md`, found by convention, and fixtures are in `fixtures/`. Anything else in the folder is ignored.

## Consequences

Templates and fixtures sit next to the manifest, and a small pack is one manifest and its templates. A README or other notes can live in the folder without being read. A template cannot be shared by two types or be named freely.

## Alternatives

One file per component: leaves no place for templates and fixtures. Files per concern, such as `rules.yaml` and `views.yaml`: more files to find for small packs. A `template` key: a second declaration of what the type's name already says (ADR-004).
