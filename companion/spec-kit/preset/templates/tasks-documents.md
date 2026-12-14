
**Purpose**: Improvements that affect multiple user stories

- [ ] TXXX [P] Documentation updates in docs/
- [ ] TXXX Code cleanup and refactoring
- [ ] TXXX Performance optimization across all stories
- [ ] TXXX [P] Additional unit tests (if requested) in tests/unit/
- [ ] TXXX Security hardening
- [ ] TXXX Run quickstart.md validation

---

## Phase N+1: Documents (always last)

**Purpose**: The living docs say what was built. One task per node that the frontmatter of spec.md names; the bondstone finish command runs after the last task and is no task itself. Move a status with `bondstone status <id> <status>`, which writes the views that the step made stale; after other edits of these tasks, run `bondstone gen`.

- [ ] TXXX Tag the code that implements REQ-XXX-001, the id that `bondstone context` gave for it, with a comment `bondstone: REQ-XXX-001` above it, in src/[file]
- [ ] TXXX Activate REQ-XXX-001 in docs/capabilities/CAP-xxx.md, and CAP-xxx if it is a draft; once its code is tagged, `bondstone check --base` reports no `code.uncovered` for it, and no `history.step`, which it reports for a status that does not move along the steps of its lifecycle
- [ ] TXXX Update CAP-xxx so that it says what was built: requirements and scenarios changed in this feature; `bondstone check --base` reports a living spec whose tagged code changed and that this change did not update, and a capability that a finished change names under `modifies` and that did not change
- [ ] TXXX Update the reference docs/cli/CMD-xxx.md to match the code, and move CMD-xxx to experimental; `bondstone check --base` reports a reference whose tagged code changed and that this change did not update

---

