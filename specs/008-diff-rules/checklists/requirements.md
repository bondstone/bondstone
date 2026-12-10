# Specification Quality Checklist: Diff rules

**Purpose**: Validate specification completeness and quality before proceeding to planning
**Created**: 2026-12-10
**Feature**: [spec.md](../spec.md)

## Bondstone

- [x] Every id in the frontmatter names a node that exists, of the type its link allows (`bondstone check --base=bondstone-v01` reports nothing)
- [x] Every requirement under `delivers` is planned, or active and changed in this change, and is in exactly one user story; no story names another
- [x] No requirement's text or scenario is repeated in the spec
- [x] Out of scope and Done When are filled in, and no `[NEEDS CLARIFICATION]` marker is left

## Notes

- Planned: REQ-RUL-024 to REQ-RUL-034. Active and changed by the design commit (b9f79e2): REQ-RUL-018, REQ-RUL-020, REQ-RUL-021, REQ-CFG-036, REQ-CFG-039, REQ-CFG-040, REQ-DOC-001, REQ-FXT-005, REQ-FXT-007, REQ-FXT-008, REQ-OUT-001, REQ-OUT-002.
- REQ-RUL-023 is not delivered: the design only appended new requirements after it and left its text unchanged.
