# Specification Quality Checklist: Sources

**Purpose**: Validate specification completeness and quality before proceeding to planning
**Created**: 2026-12-14
**Feature**: [spec.md](../spec.md)

## Bondstone

- [x] Every id in the frontmatter names a node that exists, of the type its link allows (`bondstone check --base=bondstone-v01` reports nothing)
- [x] Every requirement under `delivers` is planned (REQ-CMP-014 to -017), or active and changed in this change (REQ-CMP-002, REQ-CMP-005 to -013, REQ-CFG-006, REQ-CFG-009, REQ-CFG-031, REQ-FXT-002), and is in exactly one user story; no story names another
- [x] No requirement's text or scenario is repeated in the spec
- [x] Out of scope and Done When are filled in, and no `[NEEDS CLARIFICATION]` marker is left

## Notes

- 18 requirements under `delivers`, 4 planned and 14 active, each in exactly one of seven stories, checked by comparing the frontmatter with the stories' **Delivers** lines.
- The active ones are those whose text or scenarios the design commit of this build (d617875) changed: the search order with git sources (REQ-CMP-002, REQ-CFG-009); `sources` and `source: git` in `pins.yaml` (REQ-CMP-005) and how update writes and keeps it (REQ-CMP-008, REQ-CMP-012); pins required and verified for sources (REQ-CMP-006, REQ-CMP-007); `update <name>`, `--restore` and an invalid configuration with sources (REQ-CMP-009 to -011); `packs` listing sources (REQ-CMP-013); `sources` in the profile and presets (REQ-CFG-006, REQ-CFG-031); a fixture with a git source (REQ-FXT-002). REQ-CMP-004 (fingerprint) did not change: story 2 uses it as it is.
- `delivers-commands` names the fifteen commands whose references the design changed: `update`, `packs` and `profile check` in substance, and the twelve others in exit status 3, where a pinned component may now also be "not fetched".
- ADR-068 to ADR-070 are proposed; ADR-010, ADR-012 and ADR-033 are accepted. The three are accepted only when the user agrees.
- No `[NEEDS CLARIFICATION]`: the design settles every choice of this build.
