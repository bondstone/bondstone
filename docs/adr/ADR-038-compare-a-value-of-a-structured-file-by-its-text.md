---
id: ADR-038
type: adr
title: Compare a value of a structured file by its text
status: accepted
owner: Adam Dworzyński
date: 2026-12-09
---

## Context

A node rule can require that a value at a given key of a structured file, JSON, YAML or TOML, equals a field of the node or a fixed value, such as the version in `package.json` and the version of a release. The three formats type their values differently: YAML 1.1 and 1.2 read `1.10`, `no` and `2026-12-31` differently, JSON has one number type, TOML has dates of its own. The same file must give the same result on every machine and with every parser.

## Decision

A scalar at the key is compared by its text: a string by its value, any other scalar exactly as it is written in the file. The node's field is compared by its value written as text: a date as `YYYY-MM-DD`, an integer in decimal, a boolean as `true` or `false`, text and versions as they are. A list, a map, a null, a missing key, a missing file and a file that cannot be read never equal anything. Files are read as UTF-8, without a byte-order mark and with every line ending read as LF.

## Consequences

`version: 1.10` in YAML equals the field `1.10`, and `"enabled": true` in JSON equals the text `true`, whatever a parser would make of them. A value written as `1.0` does not equal one written as `1.00`. The rule needs no type for the key.

## Alternatives

Compare typed values: the result would depend on the YAML version and the parser, and a version `1.10` would equal `1.1`. Convert by the type of the node's field: a fixed value has no type, and one rule would behave in two ways.
