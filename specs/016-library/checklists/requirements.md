# Specification Quality Checklist: Library

**Purpose**: Validate specification completeness and quality before proceeding to planning
**Created**: 2026-12-17
**Feature**: [spec.md](../spec.md)

## Bondstone

- [x] Every id in the frontmatter names a node that exists, of the type its link allows (`bondstone check --base=bondstone-v01` reports no error and no warning, after `bondstone gen` wrote the views that the new feature made stale)
- [x] Every requirement under `delivers` is planned (REQ-SET-001 to REQ-SET-016, REQ-ADP-010, REQ-CFG-042, REQ-FXT-010), or active and changed in this change (REQ-CFG-022, REQ-RUL-018, REQ-RUL-020, REQ-AGT-011, edited by the design commit of `build/library`), and is in exactly one user story; no story names another
- [x] No requirement's text or scenario is repeated in the spec
- [x] Out of Scope and Done When are filled in, and no `[NEEDS CLARIFICATION]` marker is left

## Notes

- CMD-check, CMD-profile-check and CMD-explain are under `delivers-commands` because the design commit changed their references: a fix is now always offered, and `explain` drops `fix-offered`.
- ADR-074 and ADR-075 are proposed; the others under `decided-by` are accepted.
- CAP-setup has its heading `## Purpose` twice (lines 11 and 12), which the check does not report; it is for the design to fix, not for this spec.
- The one question, how publishing is shown, is answered: tests without credentials, then real tags pushed to a scratch repository and tap of the user's own; nothing is published under `bondstone/` in this build.
- Next: `/speckit-plan`.
