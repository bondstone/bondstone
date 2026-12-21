# Specification Quality Checklist: Rules

**Purpose**: Validate specification completeness and quality before proceeding to planning
**Created**: 2026-12-09
**Feature**: [spec.md](../spec.md)

## Bondstone

- [x] Every id in the frontmatter names a node that exists, of the type its link allows
- [x] Every requirement under `delivers` is planned, or active and changed in this change, and is in exactly one user story; no story names another
- [x] No requirement's text or scenario is repeated in the spec
- [x] Out of scope and Done When are filled in, and no `[NEEDS CLARIFICATION]` marker is left

## Notes

- `delivers` holds 40 requirements: REQ-RUL-001 to 023 and REQ-FXT-001 to 008 (planned); REQ-CFG-039 and 040 (planned); REQ-CFG-022, 033, 037, REQ-DOC-001, REQ-OUT-001, 002 and 005 (active, changed by the design commit 5f06fd2 of this build).
- `delivers-commands`: CMD-check and CMD-profile-check (experimental, references changed), CMD-rules, CMD-explain and CMD-pack-test (planned).
- `decided-by` holds ADR-036, 037 and 038, still proposed; Done When asks for them to be accepted, which only the user does.
