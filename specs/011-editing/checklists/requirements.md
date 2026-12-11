# Specification Quality Checklist: Editing

**Purpose**: Validate specification completeness and quality before proceeding to planning
**Created**: 2026-12-11
**Feature**: [spec.md](../spec.md)

## Bondstone

- [x] Every id in the frontmatter names a node that exists, of the type its link allows (`bondstone check --base=bondstone-v01` reports nothing)
- [x] Every requirement under `delivers` is planned (REQ-EDT-001 to -021), or active and changed in this change (REQ-DOC-012, REQ-OUT-005, REQ-RUL-018, REQ-RUL-020, REQ-CFG-022), and is in exactly one user story; no story names another
- [x] No requirement's text or scenario is repeated in the spec
- [x] Out of scope and Done When are filled in, and no `[NEEDS CLARIFICATION]` marker is left

## Notes

- 26 requirements under `delivers`, each in exactly one of six stories, checked by comparing the frontmatter with the stories' **Delivers** lines.
- REQ-CFG-022 changes only its scenario, which now names commands that the engine still lacks (`context`, `graph`, `init`); its script must change with it.
- Scenario 4 of section 17 needs `context`, so it stays with build `agents`; this build gives that agent the machine output of `new` and `status`.
