---
id: ADR-063
type: adr
title: Ask the diff rules what they name through the evaluator of the check
status: accepted
owner: Adam Dworzyński
date: 2026-12-14
---

## Context

`bondstone context` says, before an edit, which diff rules a change of the files at hand sets off and which documents each will ask to change, with the rule's hint, its effective severity, and without what a waiver in force drops. It judges as if each file at hand changed throughout, and a file that does not exist yet counts as added. `bondstone check --base` judges the same rules on a real change, through an evaluator that matches triggers, reads code tags, traces nodes to their documents, follows links and their inverses, judges `base` selectors and fills hints. If the two answer differently about the same rule, an agent that follows `context` still fails the check, which is what `context` exists to prevent. Unlike the check, `context` must list every node a rule names, whether it changed already or not, and never report a violation.

## Decision

We build, from the files at hand, a change of the same type that the check compares with (`history.AtHand`): those files with their kinds, and as changed nodes the documents among them, sharing the matching of the real change with a base and with an empty base without one. We then run the diff rules on it through the evaluator of the check, with two settings that only `context` uses: every tag of a code file traces, as for an added file, and the code files are those that the profile's globs and `.gitignore` give, so that a file not written yet can be code. A new function of the rules, `Asks`, lists what each rule set off names instead of what it finds broken: every traced document that matches, every node named under the link, and the change-wide hint for a requirement that names no node. Each entry becomes the diagnostic a violation would give, and the gate applies severities and waivers to it as in the check.

## Consequences

Triggers, tracing, selectors, hints, severities and waivers are the check's own, so a change to any of them changes both commands at once, and `context` cannot ask for a document that the check would not trace or miss one that it would. The evaluator carries two settings that the check never sets, and a change to it must keep both meanings in mind; the tests of `context` hold them. A requirement of a new kind needs a line in `Asks` as well as in the check, or `context` says nothing about it. `context` depends on the type of a change, so it is judged on exactly the files at hand and no other.

## Alternatives

- **A second implementation of triggers and tracing for `context`:** simpler to read alone, but two answers that drift apart with every change to the rules, and every selector, link and hint written twice.
- **Running the check's diff rules and listing their violations:** no new function, but a document that already changed gives no violation, so `context` could not list it with `changed` `true`; and the messages say what is broken, not what to change.
- **Describing the edit to the rules by line ranges:** see ADR-062; agents rarely know them before they write.
