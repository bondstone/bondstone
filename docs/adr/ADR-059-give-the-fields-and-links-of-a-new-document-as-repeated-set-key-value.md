---
id: ADR-059
type: adr
title: Give the fields and links of a new document as repeated --set key=value
status: accepted
owner: Adam Dworzyński
date: 2026-12-11
---

## Context

`new` and `supersede` scaffold a document whose frontmatter holds fields and links that the type declares, such as a decision's date, a command's summary, a release's version or a capability's dependencies. Each type has its own, and packs, bridges and repositories add more, so the command line cannot have an option per field. Some values hold a list, such as the ids of a link with several targets, and text values, such as a summary, may hold commas, spaces, colons and quotes. Agents call these commands with arguments, not through a shell, and the values must reach the document exactly as given.

## Decision

We take every field and link as `--set <key>=<value>`, split at the first `=`, one value per option. A key given more than once gives a list, in the order given, and is refused for a field that holds one value. `status` and `owner`, which the command fills in itself when they are not given, have their own options, `--status` and `--owner`, and the title is an argument of its own. Each value is read as its key expects, as everywhere in the configuration, so `--set version=1.0.0` is text and `--set date=2027-01-01` a date.

## Consequences

One option covers every field and link of every type, including those a repository declares. A value never needs quoting beyond what the caller's own argument list needs, and a comma in a value stays in it. A list of five ids takes five options, which is longer to type than one comma-separated value. A key that is neither a field nor a link of the type is refused before anything is written.

## Alternatives

- **Separate `--field` and `--link` options:** the author must know which a key is, while the frontmatter writes both as top-level keys, and the type already tells them apart.
- **Comma-separated lists, such as `--set depends-on=CAP-a,CAP-b`:** a text value with a comma would be split, or would need an escape.
- **A YAML or JSON document on standard input:** every value would need quoting by the rules of another syntax, and a short call would need a here-document.
