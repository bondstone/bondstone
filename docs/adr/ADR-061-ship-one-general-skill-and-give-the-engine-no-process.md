---
id: ADR-061
type: adr
title: Ship one general skill and give the engine no process
status: proposed
owner: Adam Dworzyński
date: 2026-12-14
---

## Context

Agents edit repositories that bondstone checks, and they fail the check less often when they know before they write what a type, a link or a rule asks. That knowledge depends on the repository: on the components its profile takes, on the severities its presets and its profile set, and on its waivers. The process by which work is done, such as which document comes first or when a change is planned, belongs to the tool that plans changes, or to the team, and differs between them. Text that an agent reads elsewhere than in the configuration can disagree with what the check does.

## Decision

We ship one general skill with the engine. It names no method, no component and no rule of any repository, so it fits every profile: it says to run `bondstone context` before editing, to create documents with `bondstone new`, to change statuses and replace documents with the commands that do so, to write links as ids, to tag code, to run `bondstone gen` after editing documents and `bondstone check` against the target branch before finishing, to run the fix that a check offers and to ask `bondstone explain` what a rule or a type wants, and never to weaken the configuration, record known violations, move a pin or add an exemption without the user. Everything about types, links and rules is in their descriptions, the placeholders of their templates and their hints, and the commands show it when it is needed: `explain` the description of a type and of a link, `new` the template, `check`, `context` and `explain` the hint of a rule. The engine generates no instructions and gives no advice about process.

## Consequences

What an agent reads about a repository comes from the configuration that the check uses, overrides included, so it cannot disagree with the gate. One skill serves every profile and needs no update when a pack changes. A pack that wants to guide agents does so through its descriptions, placeholders and hints, which must therefore be written for an agent to act on, and following a hint must not run into another rule. A repository's house rules and its process stay in its own agent instructions and in the tool that plans changes.

## Alternatives

A skill per pack or per preset: it cannot know a repository's overrides and waivers, and would compete with the tool that owns the process. Agent instructions generated from the configuration: one more generated file to keep current, and a second text beside the descriptions and hints that the commands already show. Guidance tied to the stages of a process, or workflows generated for each tool: the engine would become a workflow engine, which it is not.
