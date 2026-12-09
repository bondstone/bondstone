---
id: ADR-040
type: adr
title: Write behaviour once, in the capability
status: proposed
owner: Adam Dworzyński
date: 2026-12-09
---

## Context

A change to a system is planned in a change record, such as a Spec Kit feature or a bug, and what the system does is described in its capabilities, the living specs. Tools that plan changes write the requirements into the change record itself and expect someone to copy them into the living specs once the change is done. Two texts about one behaviour then drift apart: the copy is forgotten, shortened or reworded, and a reader no longer knows which one is true. A capability must say what is true today, so it cannot hold a plan for behaviour that exists, and yet new behaviour must be written down before it is built so that it can be reviewed.

## Decision

Behaviour is written once, in the requirement of its capability. A change record names the requirements it builds, changes or removes, by their ids, and never repeats them. New behaviour is designed ahead, as a planned requirement in its capability. A change to behaviour that exists edits the active requirement in place, in the change that changes its code, so that the requirement stays true at every commit.

## Consequences

There is one text per behaviour, and links tie the change records to it, so rules can ask whether a finished change built what it names. A tool's change record needs only its links to be read, which is why an adapter reads a file's id, title, status and links and nothing else. A designed change to existing behaviour cannot be merged ahead of its code: the design is the first commit of the change that builds it. Readers of a change record follow its links to learn what it does, and authors used to writing requirements in the record must unlearn that.

## Alternatives

- **Requirements in the change record, copied into the capability later:** the copy is forgotten or drifts, and the record says something different from the living spec.
- **Planned texts for existing requirements**, beside the active ones: the capability would hold two versions of one behaviour, and a reader could not tell which holds today.
