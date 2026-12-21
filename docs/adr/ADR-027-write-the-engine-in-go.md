---
id: ADR-027
type: adr
title: Write the engine in Go
status: accepted
owner: Adam Dworzyński
date: 2026-12-04
---

## Context

Bondstone runs on Linux, macOS and Windows, in commit hooks, agent stop hooks and CI, so a check must be fast. On a repository with 1,000 documents and 10,000 code files it must take under 2 seconds without a base, and under 5 seconds against a base with 100 changed files, on every platform. Patterns in the configuration use the syntax that RE2, Go and Rust share (ADR-023), and the engine must refuse what any of them refuses. Users install the engine with one command, and it should need nothing else installed but git. The editing commands must change YAML and Markdown without disturbing the rest of a file.

## Decision

We write the engine in Go and ship it as one static binary per OS and architecture. It reads YAML with `go.yaml.in/yaml/v3` behind a strict layer of its own, and Markdown with goldmark. It checks patterns with the standard library's `regexp/syntax`, plus a short list of the constructs that Rust refuses or reads differently.

## Consequences

The binary starts in milliseconds and needs no runtime. It cross-compiles from one machine, and goroutines read many files in parallel. Patterns are checked by a parser of the RE2 family itself. The YAML library gives only the start of each value, so editing must find where a value ends by itself (ADR-028). Contributors need a Go toolchain. A Rust-only difference that the list misses goes unnoticed until a test finds it.

## Alternatives

- **Rust:** just as fast, but its regex crate checks only Rust's syntax, and its YAML parsers with spans are still at 0.x; more code and slower builds for no gain at this size.
- **TypeScript on Node:** the best YAML editing library, but it needs Node or a large bundled binary, its regular expressions are not RE2, and it starts and reads files more slowly on Windows.
- **Python:** startup and pure-Python parsing put the time limit at risk on Windows, and users would need Python.
