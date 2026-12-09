---
id: ADR-039
type: adr
title: Read TOML with go-toml and keep the text of its values
status: accepted
owner: Adam Dworzyński
date: 2026-12-09
---

## Context

A `file` requirement reads a value at a key of a JSON, YAML or TOML file and compares it by its text as written (ADR-038), so that `1.10` stays `1.10`. It must also tell a valid file from one that cannot be parsed, since the latter breaks the rule. JSON and YAML can be read that way with what the engine already uses: the standard library keeps a number's text, and `go.yaml.in/yaml/v3` keeps a plain scalar as written. Neither reads TOML, and TOML 1.0 has enough syntax (tables, dotted keys, inline tables, multi-line strings, dates) that telling valid files from invalid ones is real work. ADR-027 names the libraries the engine uses, and TOML is not among them.

## Decision

We read TOML with `github.com/pelletier/go-toml/v2`. Its `Unmarshal` decides whether a file is valid TOML, and its `unstable` parser, which gives each value with its bytes, gives the text of the scalar at the key. A string is compared by its value, and any other scalar by those bytes.

## Consequences

The engine reads every valid TOML 1.0 file and refuses the others, as the library's own parser does, and a value keeps the text it is written with. The binary gains one dependency, pinned in `go.mod`. The `unstable` package may change between minor versions of the library, so an upgrade can need a change to the few lines that walk its parser. A file is parsed twice, which costs nothing at the size of a project file.

## Alternatives

- **A TOML reader of our own:** it needs no dependency, but it is far more code, and it would call some valid files invalid and some invalid ones valid.
- **`github.com/BurntSushi/toml`:** a widely used library, but it gives only typed values, so `1.10` would read as 1.1, against ADR-038.
