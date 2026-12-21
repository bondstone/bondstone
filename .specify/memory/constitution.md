# Bondstone Constitution

## Core Principles

They decide the cases this document does not cover.

1. **The engine knows no methodology.** It never mentions a specific method such as ADR. It sees typed documents, links and rules.
2. **Methods are packs, and packs know neither each other nor any tool.** Everything that connects two packs (links, hand-off rules, views across packs) lives in a **bridge**. Everything that concerns another tool lives in an **adapter**.
3. **No shared ontology.** Mechanical behaviour comes from engine-defined **traits**. Generic meaning comes from **roles**, which bridges, adapters and profiles assign to concrete types.
4. **The repository owns its rules.** Packs, bridges, adapters, presets, overrides and waivers are in the repository, or pinned by it. They are reviewed like code.
5. **The gate is deterministic.** The same commit gives the same result on every machine with the same engine version. A check uses no network and no model. Besides the repository it depends on the base it is compared with and on today's date in UTC, which decides whether a waiver has expired. A run can be given both. Line endings never count: bondstone reads, compares and fingerprints text as if every line ended in LF, writes views with LF, and keeps the line endings of a file it edits. A byte-order mark never counts either, and a file it edits keeps it. Documents and configuration are UTF-8; a file in another encoding cannot be read.
6. **Living docs are edited in place; git is the history.** Per-change records are optional: one method among others, not part of the engine.
7. **Derived content is generated, never written.** Views come from the documents and the configuration, and the check fails on a stale one.
8. **Every diagnostic is actionable.** It names a rule and a location, with a hint, and with a command when one command fixes it.
9. **Exemptions are explicit and visible.** A waiver has a reason and an expiry date, an exemption sits in the commit history, and a known violation stays listed in every run.
10. **Strict by default, loosened by the profile.** Unknown fields and untyped documents in managed folders are errors until the profile lowers those rules. A reference to something that does not exist is an error in the configuration too.

## Governance

- Accepted decisions bind every plan. A plan that needs another choice proposes a decision that supersedes the old one.
- Behaviour is written in capabilities only. Features name requirements and never repeat them.
- Where a capability or a decision disagrees with docs/design.md, the capability or the decision wins.

**Version**: 1.0.0 | **Ratified**: 2026-12-03 | **Last Amended**: 2026-12-03
