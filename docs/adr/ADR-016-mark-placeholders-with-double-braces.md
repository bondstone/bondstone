---
id: ADR-016
type: adr
title: Mark placeholders with double braces
status: proposed
owner: Adam Dworzyński
date: 2026-12-04
---

## Context

A template holds placeholders that say how to write each part of a new document well. The check reports a placeholder left behind, so placeholders must be easy to see for people and certain to find for the engine.

## Decision

A placeholder runs from `{{` to the next `}}`, and it may span lines. Inside code blocks and inline code it does not count.

## Consequences

A placeholder is visible in the rendered document and does not clash with Markdown syntax. A document that needs a literal `{{` outside code must put it in inline code.

## Alternatives

`<!-- … -->`: invisible when rendered, so easy to miss. `[…]`, as Spec Kit uses it: clashes with Markdown links.
