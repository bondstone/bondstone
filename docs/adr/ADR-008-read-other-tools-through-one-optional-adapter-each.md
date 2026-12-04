---
id: ADR-008
type: adr
title: Read other tools through one optional adapter each
status: proposed
owner: Adam Dworzyński
date: 2026-12-04
---

## Context

Teams plan changes with different tools, such as Spec Kit, OpenSpec or BMAD, or with none. Rules about changes are the same whatever the tool: a finished change delivered what it names, rests on no open decision, and is listed in a release. Written for one tool, each such rule would be written again for the next one: a pack, three bridges and a preset for each tool.

## Decision

Other tools are optional, and each is read through one adapter. An adapter recognises the tool's files by their place, reads their id, title, status and links, and gives their type a role, usually *change*. Links and rules about changes name the role *change*, never a tool. Spec Kit is the first adapter.

## Consequences

A new tool needs one adapter and nothing else, and every bridge about changes works with it. The `bug` pack takes the role *change* too, so a repository works without any adapter. No component but the adapter, and no engine code, names Spec Kit. Rules about changes can ask only what an adapter reads from every tool's files: id, title, status and links. A tool that fits that shape badly, such as one without frontmatter, needs an adapter that bridges the difference, and each adapter states the tool versions it was tested with.

## Alternatives

Packs, bridges and presets per tool: repeated for each tool. Spec Kit as a requirement: teams use different tools, or none. An own pack for change records first: left for after v1, for teams without such a tool.
