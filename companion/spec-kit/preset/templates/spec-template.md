---
modifies: [CAP-xxx]
delivers: [REQ-XXX-001, REQ-XXX-002]
delivers-commands: [CMD-xxx]
decided-by: [ADR-001]
---

# Feature Specification: [FEATURE NAME]

**Feature Branch**: `[###-feature-name]`

**Created**: [DATE]

**Input**: User description: "$ARGUMENTS"

<!--
  The frontmatter holds the feature's links, as ids, which bondstone reads:
  - modifies: the capabilities whose text this feature edits
  - delivers: the requirements it builds, changes or removes in code
  - delivers-commands: the commands it builds or changes
  - decided-by: the decisions it rests on
  Keep only the keys of links that the bondstone profile uses, and only with ids.
  Behaviour is written once, in the capabilities. This spec names it and never repeats it.
-->

## Why

[Why this is built now: whose need it meets or which problem it solves, in two or three sentences.]

## User Stories *(mandatory)*

<!--
  One story per slice that can be built, tested and shown on its own, in priority order.
  Each names the requirements it delivers. Their scenarios, in their capability, are its
  acceptance tests. Every requirement under `delivers` is in exactly one story.
-->

### User Story 1 - [Brief Title] (Priority: P1)

**Delivers**: REQ-XXX-001 (CAP-xxx)

**Why this priority**: [The value of this slice, and why it comes first]

**Independent Test**: The scenarios of the requirements it delivers.

---

### User Story 2 - [Brief Title] (Priority: P2)

**Delivers**: REQ-XXX-002 (CAP-xxx)

**Why this priority**: [The value of this slice]

**Independent Test**: The scenarios of the requirements it delivers.

---

## Out of Scope

- [Behaviour a reader might expect of this feature that it does not build, and why, or which feature or requirement does]

## Done When

- Every requirement under `delivers` is active and tagged in code, or removed, and its capability says what was built.
- Every command under `delivers-commands` is experimental or later, and its reference matches the code.
- [Anything else that must hold, such as a test or a measure that the feature passes]
