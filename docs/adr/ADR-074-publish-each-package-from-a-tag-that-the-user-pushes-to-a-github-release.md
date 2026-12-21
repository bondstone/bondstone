---
id: ADR-074
type: adr
title: Publish each package from a tag that the user pushes, to a GitHub release
status: accepted
owner: Adam Dworzyński
date: 2026-12-17
---
## Context

The engine and the library are separate packages with versions of their own, and each installs with one command into one prefix, from archives, with install scripts for sh and PowerShell. Someone has to decide when a version is published, and what is published must be exactly what was reviewed and tested at one commit, whatever the line endings of the machine that builds it. The engine carries its own version in its code, which the ranges of profiles and components accept, so a package whose name says another version would mislead. The library has no version of its own in the code: each component has one. Publishing is the one step of a release that cannot be taken back, and it needs credentials that tests and pull requests must never use.

## Decision

We publish a package when the user pushes a tag: `v<version>` publishes the engine and `library-v<version>` the library, from the tagged commit. A workflow of this repository runs on those tags only. For the engine, it first fails, publishing nothing, unless the version of the tag is the engine's own. It builds the archives from the git objects of the tagged commit, never from a checkout, writes `SHA256SUMS`, installs the archives in a clean environment and runs `init` and `check` there, and only then creates the GitHub release of this repository with the archives, `SHA256SUMS` and the install scripts. It writes no Homebrew formulae for now, which ADR-029 names beside the scripts; the one prefix that ADR-029 decides holds without them. The engine's archives carry the general skill, and the library's archive carries the Spec Kit companion beside the adapter `speckit`, as folders that Spec Kit installs.

## Consequences

Nothing is published by accident: a push of a branch, a pull request or a failed test publishes nothing, and the tag in history says what each published version holds. The same commit gives the same archives on every machine, since git's blobs, not the files of a checkout, are packed. A version of the engine needs the version in the code raised before it is tagged. Publishing needs no second repository and no token that has to be kept as a secret. Users install with the scripts, from the release's assets, and run them again to update: no package manager tells them of a new version.

## Alternatives

- **A workflow started by hand that tags the commit itself:** one step for the user, but the tag would be written by the workflow, and a run on the wrong branch would tag it.
- **A Homebrew tap as well:** `brew install` and `brew upgrade` on macOS and Linux, but a second repository and a token to keep, a push to the tap that can fail once the release is public, and one more macOS job in every run of CI. It can be added later without changing what a release holds.
- **Homebrew core:** the shortest command to install, but a new project does not meet its requirements, every update waits for its maintainers, and a second formula that only adds files to the engine's prefix would hardly be accepted.
- **Archives built from the checkout:** a checkout with CRLF line endings would pack other bytes than the commit holds.
