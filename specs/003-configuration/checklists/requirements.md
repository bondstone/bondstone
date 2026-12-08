# Specification Quality Checklist: Configuration

**Purpose**: Validate specification completeness and quality before proceeding to planning
**Created**: 2026-12-08
**Feature**: [spec.md](../spec.md)

## Bondstone

- [x] Every id in the frontmatter names a node that exists, of the type its link allows (4 capabilities, 36 requirements, 4 commands, 11 decisions)
- [x] Every requirement under `delivers` is planned (22), or active and changed in this change (14: REQ-CFG-006, 008, 009, 010, 011, 021, 022, 025, 027, 028, 029, REQ-DOC-001, REQ-OUT-004, 005, changed by commit fde5904), and is in exactly one user story; no story names another
- [x] No requirement's text or scenario is repeated in the spec
- [x] Out of scope and Done When are filled in, and no `[NEEDS CLARIFICATION]` marker is left

## Notes

- `bondstone check` on this repository: 0 errors, 0 warnings. `specs/` is outside the profile's `managed` folders, so it does not read the spec.
- Decisions under `decided-by` that are still proposed, and must be accepted before Done: ADR-002, ADR-003, ADR-029, ADR-033, ADR-034.
