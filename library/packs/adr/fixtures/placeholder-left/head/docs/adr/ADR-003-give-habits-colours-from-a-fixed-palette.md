---
id: ADR-003
type: adr
title: Give habits colours from a fixed palette
status: accepted
owner: sam
date: 2026-11-02
---

## Context

Users want to tell habits apart at a glance.

## Decision

A habit has one of eight colours. Templates of the theme name one as `{{ colour }}`,
and the theme file lists them:

```text
{{ colours: grey, red, orange, yellow, green, teal, blue, purple }}
```

## Consequences

Colours look good in light and dark mode. Users cannot pick any colour.

## Alternatives

Any colour from a picker: unreadable combinations in dark mode.
