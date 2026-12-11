# Specification Quality Checklist: Views

**Purpose**: Validate specification completeness and quality before proceeding to planning
**Created**: 2026-12-11
**Feature**: [spec.md](../spec.md)

## Design

- [x] Every id in the frontmatter names a node that exists, of the type its link allows (`bondstone check --base=bondstone-v01`: 0 errors, 0 warnings, the spec read as one of 85 documents)
- [x] Every requirement under `delivers` is planned (REQ-VEW-001 to 014, REQ-CFG-041), or active and changed in this change (REQ-DOC-001, REQ-DOC-002, REQ-FXT-003, REQ-OUT-005, edited by commit c18ea5e), and is in exactly one user story; no story names another
- [x] No requirement's text or scenario is repeated in the spec
- [x] Out of Scope and Done When are filled in, and no `[NEEDS CLARIFICATION]` marker is left

## Notes

- Commands: CMD-gen is planned and must be experimental when the build is finished; CMD-check, CMD-pack-test and CMD-rules are experimental and their references were changed by the design. Each is under `delivers-commands`.
- Decisions: ADR-006, ADR-054 and ADR-055 are proposed and must be accepted before the build is finished; ADR-030, ADR-031 and ADR-037 are accepted.
- REQ-FXT-002 already reads the fixture key `gen`, unchanged by the design; only REQ-FXT-003, which uses it, is delivered.
