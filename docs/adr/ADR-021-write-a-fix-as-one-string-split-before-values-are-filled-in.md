---
id: ADR-021
type: adr
title: Write a fix as one string, split before values are filled in
status: accepted
owner: Adam Dworzyński
date: 2026-12-04
---

## Context

A rule may offer a fix: one bondstone command that resolves a violation, with placeholders such as `{node}` for its values. Agents run it without reading it, and components can come from other repositories, so a fix must never become a shell command, and a value must never turn into more than one argument.

## Decision

A fix is one string, `bondstone <command> <arguments>`. It is split at spaces first, and the placeholders are filled in afterwards. No shell is involved.

## Consequences

A fix is short to write, and a value that holds spaces or shell syntax stays one argument. An argument of the fix itself cannot contain a space.

## Alternatives

An argument list: placeholders such as `{node}` would need quotes in YAML. A shell command: agents run fixes without reading them, and a component from another repository could run anything.
