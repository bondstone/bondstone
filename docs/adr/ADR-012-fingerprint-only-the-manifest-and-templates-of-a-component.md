---
id: ADR-012
type: adr
title: Fingerprint only the manifest and templates of a component
status: accepted
owner: Adam Dworzyński
date: 2026-12-04
---

## Context

Every component from outside the repository is pinned with a fingerprint of its content and verified offline. The fingerprint must be the same on every platform, and it must not change when a tool adds files to a folder, such as caches, compiled code or editor files.

## Decision

A component's fingerprint covers its manifest and every file under `templates/`, and nothing else, by their paths relative to the component and their text read as if every line ended in LF and without a byte-order mark.

## Consequences

Caches, editor files, READMEs and fixtures never break a pin. A change to them is not detected either, which is harmless, since a check reads none of them; whatever a check reads must stay in the manifest or the templates.

## Alternatives

The whole folder: caches and editor files would break pins.
