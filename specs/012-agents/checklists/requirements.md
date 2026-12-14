# Specification Quality Checklist: Agents

**Purpose**: Validate specification completeness and quality before proceeding to planning
**Created**: 2026-12-14
**Feature**: [spec.md](../spec.md)

## Bondstone

- [x] Every id in the frontmatter names a node that exists, of the type its link allows (`bondstone check --base=bondstone-v01` reports nothing)
- [x] Every requirement under `delivers` is planned (REQ-AGT-001 to -014, REQ-RUL-035), or active and changed in this change (REQ-RUL-018, REQ-RUL-020, REQ-CFG-022, REQ-OUT-005), and is in exactly one user story; no story names another
- [x] No requirement's text or scenario is repeated in the spec
- [x] Out of scope and Done When are filled in, and no `[NEEDS CLARIFICATION]` marker is left

## Notes

- 19 requirements under `delivers`, each in exactly one of seven stories, checked by comparing the frontmatter with the stories' **Delivers** lines.
- REQ-RUL-018, REQ-RUL-020 and REQ-CFG-022 change only their scenarios, which named `context` as a command the engine lacks and now name `graph`, `init` and `report`; their scripts must change with them, since `context` will exist.
- REQ-OUT-005 changes only *Every diagnostic has a hint*, which now covers the scripts of CAP-agents through `hintedScripts`.
- ADR-061 and ADR-062 are proposed; the others under `decided-by` are accepted. The two are accepted only when the user agrees.
- Scenario 19 of section 17, installing the skill from a built package, is left to the build that packages the engine.
