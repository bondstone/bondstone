---
id: ADR-074
type: adr
title: Publish each package from a tag that the user pushes, to a GitHub release and a Homebrew tap
status: accepted
owner: Adam Dworzyński
date: 2026-12-17
---
## Context

The engine and the library are separate packages with versions of their own, and each installs with one command into one prefix, as archives, Homebrew formulae and install scripts for sh and PowerShell. Someone has to decide when a version is published, and what is published must be exactly what was reviewed and tested at one commit, whatever the line endings of the machine that builds it. The engine carries its own version in its code, which the ranges of profiles and components accept, so a package whose name says another version would mislead. The library has no version of its own in the code: each component has one. Homebrew installs a formula only from a tap or from its core repository. Publishing is the one step of a release that cannot be taken back, and it needs credentials that tests and pull requests must never use.

## Decision

We publish a package when the user pushes a tag: `v<version>` publishes the engine and `library-v<version>` the library, from the tagged commit. A workflow of this repository runs on those tags only. For the engine, it first fails, publishing nothing, unless the version of the tag is the engine's own. It builds the archives from the git objects of the tagged commit, never from a checkout, writes `SHA256SUMS`, installs the archives in a clean environment and runs `init` and `check` there, and only then creates the GitHub release of this repository with the archives, `SHA256SUMS` and the install scripts, and writes the formula, `bondstone` or `bondstone-library`, into the tap repository `bondstone/homebrew-tap` with a token that only this workflow has. The engine's archives carry the general skill, and the library's archive carries the Spec Kit companion beside the adapter `speckit`, as folders that Spec Kit installs.

## Consequences

Nothing is published by accident: a push of a branch, a pull request or a failed test publishes nothing, and the tag in history says what each published version holds. The same commit gives the same archives on every machine, since git's blobs, not the files of a checkout, are packed. A version of the engine needs the version in the code raised before it is tagged. A second repository, the tap, has to exist and a token that can write to it has to be kept as a secret; the push to the tap comes after the release, so a failure there leaves a release without formulae, which running the workflow again for the same tag repairs. Users install with `brew install bondstone/tap/bondstone bondstone/tap/bondstone-library`, or with the scripts, from the release's assets.

## Alternatives

- **A workflow started by hand that tags the commit itself:** one step for the user, but the tag would be written by the workflow, and a run on the wrong branch would tag it.
- **A tap in this repository:** no second repository and no token, but each publication would commit formulae to the target branch after the tag, into the history that bondstone checks, and users would have to tap it with its full URL.
- **Homebrew core:** the shortest command to install, but a new project does not meet its requirements, every update waits for its maintainers, and a second formula that only adds files to the engine's prefix would hardly be accepted.
- **No Homebrew:** nothing more to keep, but no `brew upgrade` on macOS, against what the installation of the two packages into one prefix decided.
- **Formulae as assets of the release:** Homebrew no longer installs a formula from a URL without a tap.
- **Archives built from the checkout:** a checkout with CRLF line endings would pack other bytes than the commit holds.
