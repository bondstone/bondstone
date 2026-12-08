# Specification Quality Checklist: Check

**Purpose**: Validate specification completeness and quality before proceeding to planning
**Created**: 2026-12-08
**Feature**: [spec.md](../spec.md)

## Bondstone

- [x] Every id in the frontmatter names a node that exists, of the type its link allows (2 capabilities, 17 requirements, 2 commands, 12 decisions)
- [x] Every requirement under `delivers` is planned, or active and changed in this change, and is in exactly one user story; no story names another (REQ-DOC-001 to REQ-DOC-014 are planned; REQ-OUT-002, REQ-OUT-004 and REQ-OUT-005 are active and changed since `bondstone-v01`, while REQ-OUT-001 and REQ-OUT-003 are unchanged and left out)
- [x] No requirement's text or scenario is repeated in the spec
- [x] Out of scope and Done When are filled in, and no `[NEEDS CLARIFICATION]` marker is left

## Notes

- `delivers-commands` names CMD-profile-check as well as CMD-check: its machine output gains `node` and `detail` (always `null`), as REQ-OUT-002 now asks.
- `decided-by` holds the decisions that CAP-documents is constrained by, plus ADR-024 and ADR-025 for the changed REQ-OUT-005 and REQ-OUT-004. Three are still proposed and this build accepts them: ADR-004 (D7), ADR-007 (D12) and ADR-031.
- Some scenarios of REQ-DOC-001 (story 1) need checks from stories 5, 6 and 9. The spec's test note for story 1 says so. Its other scenarios run on their own.
- The profile reads no Spec Kit feature until build `adapter`, so this spec is no node yet. Its links are checked here by hand.
