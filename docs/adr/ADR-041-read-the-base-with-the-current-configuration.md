---
id: ADR-041
type: adr
title: Read the base with the current configuration
status: accepted
owner: Adam Dworzyński
date: 2026-12-10
---

## Context

A check against a base compares each document with its version at the commit where the work left the target branch: whether a new node starts in a status allowed for new ones, whether a status moved along the steps of its lifecycle, and whether a document that was immutable stayed unchanged. To do that, bondstone must know what the documents at the base were: which files were documents, of which type, in which status, and which traits that type had. The base holds a configuration of its own, and a change may alter the configuration: add a trait, rename a status, adopt a pack, or move a pin. Two machines must give the same result for the same commit and the same base, without the network.

## Decision

We read the documents of the base with the configuration of the working tree: its profile, presets, packs, bridges and adapters, and the pins it holds. The configuration that the base holds is never read for these checks. A node whose base version that configuration cannot read, or whose type or status there it does not know, as after a pack renamed a status, is listed, and its status steps and immutability are not checked.

## Consequences

A change to the rules is reviewed like code and applies to the change that makes it, as an override does: a change that makes a type immutable is judged as immutable already, and one that drops a trait is no longer held to it. A change that renames a status passes, with its nodes listed instead of reported. The base needs neither the components nor the engine it was written for, so an old base whose pins name versions that are no longer installed is still read. A change can loosen the rules for itself, so a change to the configuration needs a reviewer's eye as much as a change to code. Telling what a change newly adopts, which is a question about the base's own rules, is left to the reading of known violations.

## Alternatives

Read the base with its own configuration for every check: it needs the components and the engine version that the base was written for, which may no longer be installed, and a change that renames a status could never pass, since its base and its working tree would speak of different statuses. Read the base with both configurations and report what either finds: twice the work, and the same contradictions.
