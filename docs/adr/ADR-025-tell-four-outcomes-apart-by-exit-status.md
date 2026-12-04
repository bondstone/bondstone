---
id: ADR-025
type: adr
title: Tell four outcomes apart by exit status
status: proposed
owner: Adam Dworzyński
date: 2026-12-04
---

## Context

CI, git hooks and agents act on the exit status of a command without reading its output. They must tell "the work is wrong" from "the configuration is wrong" from "the checker could not run": the first is for the author to fix, the second for whoever owns the rules, the third for whoever runs the tool. Every command must use the same numbers, since scripts are written once for all of them. A command line that cannot be parsed, such as an unknown option, needs a place among them too.

## Decision

Every command ends with one of four exit statuses: 0 when nothing fails, warnings included; 1 when violations fail the run or a command refuses what it was asked; 2 when the configuration is wrong; 3 when the environment is, which includes a command line that cannot be parsed, a missing profile, a folder outside a git working tree and an engine version that the profile does not accept. When several hold, the higher number wins, since it is the one that stopped the work earlier.

## Consequences

A script can branch on four numbers that mean the same for every command. A wrong command line counts as "the checker could not run", which is what it is for the caller, so 2 never means a usage error, unlike in many tools; scripts that assume that convention read it as a wrong configuration. A violation never hides a configuration error, and a configuration error never hides an environment error.

## Alternatives

A usage error as 1, like a refusal: an agent would read it as "the work is wrong" and try to fix its documents. A fifth code for usage, such as 64 from sysexits: one more number for every script to know, for a case that a person fixes by reading the message. 2 for usage, as many tools do: the configuration error would need another number, and the four outcomes would no longer be in the order in which they stop the work.
