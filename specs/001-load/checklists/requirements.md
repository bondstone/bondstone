# Specification Quality Checklist: Load

**Purpose**: Validate specification completeness and quality before proceeding to planning
**Created**: 2026-12-04
**Feature**: [spec.md](../spec.md)

## Bondstone

- [x] Every id in the frontmatter names a node that exists, of the type its link allows (2 capabilities, 33 requirements, 1 command, 18 decisions)
- [x] Every requirement under `delivers` is planned, or active and changed in this change, and is in exactly one user story; no story names another (all 33 are planned; none is active)
- [x] No requirement's text or scenario is repeated in the spec
- [x] Out of scope and Done When are filled in, and no `[NEEDS CLARIFICATION]` marker is left

## Notes

- The §4.7 errors without a requirement yet are under Out of Scope, each with the later build that `scripts/build-v1.sh` gives it: rules, diff-rules, views, exemptions, adoption, configuration.
- One §4.7 case has no requirement and no later build that names it: a short type name in the profile's `roles` that no pack in use declares. REQ-CFG-021 covers only ambiguous names and qualified ones.
