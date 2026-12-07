---
id: ADR-024
type: adr
title: Let the tool itself explain its rules and types
status: accepted
owner: Adam Dworzyński
date: 2026-12-04
---

## Context

Every diagnostic must say how to fix it, and people and agents ask what a rule or a type wants before they write. The engine has checks of its own, such as `config.invalid`, which belong to no component, so there is no manifest to hold their explanation. Rules and types of components already describe themselves in their manifests, with a description and a hint. An explanation that lives somewhere else than the tool can be missing where the tool runs, such as in CI or in another repository, and two copies of it drift apart.

## Decision

The tool itself explains every rule and every type. Each built-in check carries, in the engine, its id, its default severity and an explanation of when it fires, why it exists and how to fix it; the hint of each of its diagnostics comes from there. Rules and types of components are explained from their manifests. Built-in checks are therefore not documents of a type.

## Consequences

The explanation is available wherever the tool is, offline, and for the version of the engine that runs, so it cannot disagree with what the check does. Adding a built-in check means writing its explanation in the same change. A repository cannot read the built-in checks as documents, link to them or trace code to them; it reads them through the tool.

## Alternatives

A hand-written document as the source, such as a page per built-in check: it can be missing where the tool runs, and it drifts from the engine that the repository actually uses.
