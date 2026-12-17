---
id: ADR-075
type: adr
title: Let init write a whole starting profile and leave what exists to baseline
status: accepted
owner: Adam Dworzyński
date: 2026-12-17
---
## Context

A repository starts with bondstone by writing a profile, pinning what it takes from the installed library and writing the views, and every one of these must be right before the first check passes. People and agents set repositories up, often in repositories that already hold documents and code, where the first check reports what those documents break. What to do about that is a decision of the user: fix the documents, lower a rule, or record known violations. An agent must be able to set a repository up from machine output, without answering prompts, and a profile that exists holds decisions that must never be lost.

## Decision

We let `bondstone init` write a whole starting profile from its options: the presets and adapters it names, each referenced at the caret range of the version it finds, the target branch from `--target`, else the branch that `origin/HEAD` names, else the current branch, the managed folders and the globs of code. It pins what it takes from the installed library exactly as `bondstone update` would, and writes the views as `bondstone gen` would. It never writes over an existing profile, and it refuses, writing nothing, when the configuration it would write is wrong. Once written, it checks the repository as `bondstone check` does without a base and only counts what it finds: it succeeds whatever existing documents break, and records no known violation, which only `bondstone baseline` does when the user decides to.

## Consequences

One command, with no questions asked, leaves a new repository passing its check and an old one with a profile whose problems are counted, so that the user decides with the numbers in hand. An agent can run it from the skill, with the options the user chose. The options cover only what a starting profile needs; everything else, such as rules of the profile's own, severities, waivers or git sources, is added by hand or with the commands that do so. A target guessed from `origin/HEAD` or the current branch may be wrong on a branch made to adopt bondstone, so the output names it.

## Alternatives

- **An interactive init that asks questions:** easy for a person at a terminal, but an agent and a script cannot answer prompts.
- **An init that fails while the check reports violations:** every existing repository would see the command that set it up fail, though it did what it was asked.
- **An init that records known violations itself:** it would put off every existing problem without the user deciding to, which only `bondstone baseline` may do.
- **A profile with only the engine and the target:** the user would still have to write the presets, the managed folders and the code by hand, and pin with `bondstone update`.
