# Specification Quality Checklist: Adapter

**Purpose**: Validate specification completeness and quality before proceeding to planning
**Created**: 2026-12-09
**Feature**: [spec.md](../spec.md)

## Bondstone

- [x] Every id in the frontmatter names a node that exists, of the type its link allows: capabilities under `modifies`, requirements under `delivers`, commands under `delivers-commands`, decisions under `decided-by`
- [x] Every requirement under `delivers` is planned (REQ-ADP-001 to REQ-ADP-009), or active and changed in this change (the others, edited by the design commit of this branch), and is in exactly one user story; no story names another
- [x] No requirement's text or scenario is repeated in the spec
- [x] Out of scope and Done When are filled in, and no `[NEEDS CLARIFICATION]` marker is left

## Notes

- No planned requirement outside CAP-adapters exists, so none was left out.
- ADR-008 and ADR-040 are proposed; Done When asks for them to be accepted, which only the user does.
- `bondstone check` on this repository: 0 errors, 0 warnings. It does not read the spec yet, since the active profile names no adapter until story 7.
