---
id: ADR-037
type: adr
title: Accept a fix for any command, and offer it where the engine has it
status: accepted
owner: Adam Dworzyński
date: 2026-12-09
---

## Context

A fix is one bondstone command. Commands arrive one build at a time, and components are versioned apart from the engine: the library already offers fixes such as `bondstone status {target} active` while the engine has no `status` yet. A fix that names something other than a bondstone command, or a command that adds a waiver, moves a pin or records known violations, must stay a configuration error, since agents run fixes without asking.

## Decision

The configuration accepts a fix that names any command of bondstone, built or not, other than `waive`, `update` and `baseline`; a fix that names no such command is a configuration error. Output offers a fix only when the running engine has its command: otherwise the diagnostic's `fix` is `null` and its hint, which says the same in words, stays.

## Consequences

A component can be written once for the whole set of commands and keeps loading as the engine grows; a fix appears in output in the version of the engine that can run it. An agent never gets a fix that it cannot run. A misspelt command is still caught. `explain` says when a rule's fix is not offered yet.

## Alternatives

Accept only the commands that the running engine has: every component with a fix for a later command would be wrong until that command exists. Offer every fix: an agent would run commands that do not exist. Accept any word after `bondstone`: a misspelt command would never be offered and never be reported.
