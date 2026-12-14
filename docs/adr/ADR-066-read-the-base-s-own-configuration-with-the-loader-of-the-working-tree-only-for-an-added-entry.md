---
id: ADR-066
type: adr
title: Read the base's own configuration with the loader of the working tree, only for an added entry
status: proposed
owner: Adam Dworzyński
date: 2026-12-14
---
## Context

Against a base, an entry of the list of known violations that the base's list does not hold is an error unless the change newly adopts its rule there: a rule the base's own configuration does not use, or uses at `info` or `ignore`, or a rule or a node's type of a component that the change adds or moves to another version (ADR-064). Every other check against a base reads the base with the current configuration (ADR-041), so the engine has no reading of a configuration as a commit stores it. That reading must agree with how the working tree's configuration is read, CRLF, byte-order marks and invalid files included, or a change would be judged differently on two machines. A component from outside the repository is identified by its pin, and the library installed now may hold another version than the base used. Most checks against a base find no added entry at all, and a check must stay within its time limit on a large repository.

## Decision

We load the base's configuration with `config.Load`, the loader of the working tree, on the files of the base commit, and only when an added entry is left after comparing the lists at the base and, when it applies, at the adoption commit. After loading, a component taken from the installed library counts as in use at the base in the version in use now only when its pin at the base equals its pin now, one from the repository only when its manifest's version is the same, and an unreadable one as not in use; pins are not verified at the base. An environment error, such as an engine range that does not accept this engine, or a profile that is not a map, means that nothing is in use at the base. The model so loaded answers only whether a change newly adopts a rule, and nothing else of the check reads it.

## Consequences

The profile, presets, components and pins of the base are read by the same code as those of the working tree, so every rule of reading applies to both, and a change to the loader changes both. A check with no added entry costs nothing more. A component from outside the repository is never read at its base version: when its pin differs, it counts as newly adopted, so a change that moves a pin may record what the component's rules find, and when its pin is the same, the installed copy stands for the base's. Loading reports problems of the base's configuration that nobody sees; they only make parts of it count as not in use. A failure to read any part errs toward newly adopted, which lets an entry through rather than failing a change that could not have caused it.

## Alternatives

- **A reader of its own for the base's configuration, of the profile, manifests and pins only:** smaller, but a second parser of the same files that drifts from the first in line endings, byte-order marks, keys and references.
- **Loading the base's configuration in every check against a base:** simpler control flow, but a second loading on every change, for an answer that most changes never need.
- **Reading a component from outside at its pinned version at the base:** exact, but needs that version installed or fetched, and a check uses no network.
- **Judging added entries with the current configuration only:** no second reading, but no change could tell a newly adopted rule from a new problem.
