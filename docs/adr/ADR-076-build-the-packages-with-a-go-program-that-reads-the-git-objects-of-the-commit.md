---
id: ADR-076
type: adr
title: Build the packages with a Go program that reads the git objects of the commit
status: proposed
owner: Adam Dworzyński
date: 2026-12-17
---
## Context

Each package must hold exactly the bytes that git stores at the tagged commit, whatever line endings, byte-order marks or untracked files the machine that builds it has, and two builds of the same commit must give the same archives. The engine's archives hold a binary for six platforms; the library's archive holds `library/` and the companion under other paths than they have in the repository. The archives must be built the same way on a developer's machine, in tests and in the release workflow, and building them is code whose requirements must be tagged where this repository's profile reads code.

## Decision

We build the packages with a Go program of this repository, `go run ./cmd/dist`, which reads the commit through the same reader of git objects as a check against a base (`ls-tree` and `cat-file --batch`), writes the engine's sources of that commit into a temporary folder and builds each platform there with `-trimpath`, an empty build id and no cgo, and writes the archives with Go's standard library: entries sorted by path, the commit's time as every entry's time, no owner, gzip without a name or time. The release workflow only calls it; the rules of a tag are in it too.

## Consequences

Line endings and untracked files of a checkout change nothing, and two builds with the same Go toolchain give the same bytes, which tests check on this repository. Building and judging a tag are tested by `go test` without credentials, and the workflow stays a few lines. The program is one more thing to keep, and a reproducible engine needs the same Go toolchain, which `go.mod` pins. Building six binaries makes the tests of packaging slower than the others, though a second build hits Go's cache.

## Alternatives

- **`git archive` in a shell script:** no program to keep, but it converts line endings by `core.autocrlf` and `.gitattributes`, cannot move `library/` and the companion to other paths or add the binary, writes `root` as owner, and the tar and zip tools differ between GNU, BSD and Windows.
- **GoReleaser:** archives, checksums and formulae from one configuration, but it packs files of the checkout, not git objects, needs its layout bent to the prefix, and is a tool outside the module that tests would have to install.
- **Building in the checkout:** simplest, but a checkout with CRLF line endings or untracked files would build and pack other bytes than the commit holds.
