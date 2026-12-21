# Specification Quality Checklist: Adoption

**Purpose**: Validate specification completeness and quality before proceeding to planning
**Created**: 2026-12-14
**Feature**: [spec.md](../spec.md)

## Bondstone

- [x] Every id in the frontmatter names a node that exists, of the type its link allows (`bondstone check --base=bondstone-v01` reports nothing)
- [x] Every requirement under `delivers` is planned (REQ-ADO-001 to -015, REQ-FXT-009, REQ-OUT-007, REQ-REP-001 to -005), or active and changed in this change (REQ-OUT-001, REQ-OUT-002, REQ-OUT-005, REQ-CFG-006, REQ-CFG-022, REQ-CFG-035, REQ-EDT-017, REQ-EXM-001, REQ-HIS-001, REQ-RUL-019, REQ-RUL-020, REQ-RUL-022, REQ-AGT-011), and is in exactly one user story; no story names another
- [x] No requirement's text or scenario is repeated in the spec
- [x] Out of scope and Done When are filled in, and no `[NEEDS CLARIFICATION]` marker is left

## Notes

- 35 requirements under `delivers`, 22 planned and 13 active, each in exactly one of nine stories, checked by comparing the frontmatter with the stories' **Delivers** lines.
- The active ones are those whose text or scenarios the design commit of this build changed: `adopted` in the profile (REQ-CFG-006); `report` no longer a command that comes later (REQ-CFG-022); no waiver for `known.*` (REQ-CFG-035, REQ-EDT-017); the key `Known-Violations-Reset` read as a trailer (REQ-EXM-001); the checks of history as adoption lets them (REQ-HIS-001); `Known:` and `suppressed: "known"` in text and JSON, the new built-in checks and the hinted scripts (REQ-OUT-001, -002, -005); `never known` in `rules` and `explain` (REQ-RUL-019, -020, -022); `baseline --prune` in the skill (REQ-AGT-011).
- The configuration error of section 4.7 for a rule that opts in to `Known-Violations-Reset` is already built (`testdata/scripts/req-cfg-022-the-key-kept-for-known-violations.txtar`), and so is reading `known: false` and `{known: false}`; the spec says so under Out of Scope.
- `delivers-commands` names the two planned commands, `baseline` and `report`, and the six experimental ones whose references the design changed: `check`, `profile check`, `rules`, `explain`, `waive` and `pack test`.
- ADR-064 and ADR-065 are proposed; the others under `decided-by` are accepted. The two are accepted only when the user agrees.
