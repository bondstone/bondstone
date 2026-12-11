# Specification Quality Checklist: Exemptions

**Purpose**: Validate specification completeness and quality before proceeding to planning
**Created**: 2026-12-10
**Feature**: [spec.md](../spec.md)

## Design

- [x] Every id in the frontmatter names a node that exists, of the type its link allows (`bondstone check --base=bondstone-v01`: 0 errors, 0 warnings)
- [x] Every requirement under `delivers` is planned (REQ-EXM-001 to 007), or active and changed in this change (REQ-CFG-022, REQ-CFG-035, REQ-OUT-001, REQ-OUT-002, REQ-OUT-005, REQ-FXT-005, REQ-FXT-007, REQ-FXT-008, edited by commit d5246e6), and is in exactly one user story; no story names another
- [x] No requirement's text or scenario is repeated in the spec
- [x] Out of Scope and Done When are filled in, and no `[NEEDS CLARIFICATION]` marker is left

## Notes

- Commands: CMD-check, CMD-pack-test and CMD-rules are experimental and their references were changed by the design; each is under `delivers-commands`.
- Decisions: ADR-049 and ADR-050 are proposed and must be accepted before the build is finished; ADR-017 is accepted.
