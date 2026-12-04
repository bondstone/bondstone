---
id: ADR-026
type: adr
title: Find the profile at the root of the git working tree
status: proposed
owner: Adam Dworzyński
date: 2026-12-04
---

## Context

Commands run in any folder of a repository, and must find its profile without being told. A repository may hold folders with a profile of their own, such as an example or the fixtures of a component, which are repositories of their own for bondstone and never part of the one around them. A check compares the working tree with git history, and paths are compared as git records them, relative to the root of the working tree.

## Decision

A command reads `.bondstone/profile.yaml` at the root of the git working tree that holds the folder it runs in, and no other profile. An option `-C <dir>` runs it as if it had started in that folder. Outside a git working tree, and without that file, it cannot run.

## Consequences

The profile, the paths of files and the history that a check reads all start at the same root, so they agree on every machine. A folder with a profile of its own inside a repository cannot be checked in place: it is checked as a copy in a repository of its own, as fixtures are.

## Alternatives

The nearest folder upwards that holds a profile, up to the root of the working tree: a nested example could be checked in place, but its paths would no longer be those that git records, and running in the wrong folder would silently check another repository.
