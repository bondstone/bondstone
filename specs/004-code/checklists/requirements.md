# Specification Quality Checklist: Code

**Purpose**: Validate specification completeness and quality before proceeding to planning
**Created**: 2026-12-09
**Feature**: [spec.md](../spec.md)

## Bondstone

- [x] Every id in the frontmatter names a node that exists, of the type its link allows (3 capabilities, 9 requirements, 1 command, 5 decisions)
- [x] Every requirement under `delivers` is planned (7: REQ-TAG-001 to 007), or active and changed in this change (2: REQ-DOC-001, REQ-OUT-005, changed by commit 62a89d1), and is in exactly one user story; no story names another
- [x] No requirement's text or scenario is repeated in the spec
- [x] Out of scope and Done When are filled in, and no `[NEEDS CLARIFICATION]` marker is left

## Notes

- `bondstone check` on this repository: 0 errors, 0 warnings. `specs/` is outside the profile's `managed` folders, so it does not read the spec.
- Decisions under `decided-by` that are still proposed, and must be accepted before Done: ADR-005, ADR-035.
- CMD-check was changed by commit 62a89d1 (code tags join the check); it stays experimental.
