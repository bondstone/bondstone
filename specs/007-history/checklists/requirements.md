# Specification Quality Checklist: History

**Purpose**: Validate specification completeness and quality before proceeding to planning
**Created**: 2026-12-10
**Feature**: [spec.md](../spec.md)

## Bondstone

- [x] Every id in the frontmatter names a node that exists, of the type its link allows: capabilities under `modifies`, requirements under `delivers`, commands under `delivers-commands`, decisions under `decided-by`
- [x] Every requirement under `delivers` is planned (REQ-HIS-001 to REQ-HIS-013), or active and changed in this change (REQ-CFG-037, REQ-DOC-001, REQ-FXT-001 to REQ-FXT-005, REQ-FXT-007, REQ-FXT-008, REQ-OUT-004 and REQ-OUT-005, edited by the design commit of this branch), and is in exactly one user story; no story names another
- [x] No requirement's text or scenario is repeated in the spec
- [x] Out of scope and Done When are filled in, and no `[NEEDS CLARIFICATION]` marker is left

## Notes

- No planned requirement outside CAP-history exists, so none was left out. REQ-FXT-006 was not changed by the design and is not delivered.
- `delivers-commands` names CMD-check, CMD-pack-test and CMD-rules, whose references the design commit changed; CMD-rules only lists the new checks in its example.
- `decided-by` holds the decisions CAP-history is constrained by (ADR-009, ADR-025, ADR-030, ADR-041, ADR-042, ADR-043) and ADR-018 for fixtures with a base. ADR-009, ADR-041, ADR-042 and ADR-043 are proposed; Done When asks for them to be accepted, which only the user does.
- `bondstone check` on this repository, with the spec: 0 errors, 0 warnings.
