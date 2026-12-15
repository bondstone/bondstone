# Specification Quality Checklist: Graph

**Purpose**: Validate specification completeness and quality before proceeding to planning
**Created**: 2026-12-15
**Feature**: [spec.md](../spec.md)

## Bondstone

- [x] Every id in the frontmatter names a node that exists, of the type its link allows (`bondstone check --base=bondstone-v01` reports no error and no warning)
- [x] Every requirement under `delivers` is planned (REQ-GRA-001 to REQ-GRA-009), or active and changed in this change (REQ-OUT-005, REQ-CFG-022, REQ-RUL-018, REQ-RUL-020, REQ-AGT-011, edited by the design commit of `build/graph`), and is in exactly one user story; no story names another
- [x] No requirement's text or scenario is repeated in the spec
- [x] Out of Scope and Done When are filled in, and no `[NEEDS CLARIFICATION]` marker is left

## Notes

- The design in CAP-graph and CMD-graph leaves nothing open for this feature, so the spec asks no question.
- CMD-explain is under `delivers-commands` because its example of a fix that is not offered moves from `graph` to `init`, and `explain` offers `bondstone graph` once the command exists.
- Next: `/speckit-plan`.
