---
name: speckit-bondstone-decide
description: Record a choice worth keeping as a decision, link it, and accept it when the user agrees.
compatibility: Requires spec-kit project structure with .specify/ directory
metadata:
  author: bondstone
  source: bondstone:commands/speckit.bondstone.decide.md
  version: 1.0.0
user-invocable: true
disable-model-invocation: false
---

## User Input

```text
$ARGUMENTS
```

The input names one or more choices. Run after `/speckit-plan`, the choices are those the plan made: read `plan.md` and `research.md` in the feature folder that `.specify/feature.json` names.

## Steps

1. **Setup.** Read `.specify/extensions/bondstone/by-hand.md`, which says how to do each bondstone step below. If `.bondstone/profile.yaml` does not exist, say so and stop: `bondstone init` sets one up when the user asks. If the profile does not use the `adr` pack, say so and stop.
2. **Sort out the choices.** Read the description of the type `adr` and the decisions that exist, and run `bondstone context <files>` on the documents and code that a choice concerns, and `bondstone graph <id>` on the decisions and capabilities it concerns. Keep a choice only when a later reader could not understand it from the code alone: a choice between real alternatives, with a cost. Drop one that an accepted decision already records. When a choice goes against an accepted decision, it replaces that decision: ask the user, and on yes run `bondstone supersede <id> <title>`, as `bondstone context` says of a decision that may no longer be edited. Run `bondstone explain adr` before writing: it says what the type and the rules that concern it ask.
3. **Ask** at most three questions that only the user can answer, such as which alternative was really considered.
4. **Record** each kept choice with `bondstone new adr <title>`, which creates it as `proposed`; then write its context, the decision, its consequences and the alternatives not taken, as the template says.
5. **Link it,** where the profile uses those links: under `decided-by` in the spec's frontmatter of the feature it was made for, if there is one, and under `constrained-by` in each capability it constrains.
6. **Accept it only when the user agrees**, in this change or later, with its alternatives written: `bondstone status <id> accepted`. Once accepted it is immutable except for its status and owner. A decision that stays proposed is asked about again by `/speckit-bondstone-finish`.
7. **Check**: run `bondstone gen`, which writes the views, and then `bondstone check --base` where the `bondstone` command is available, and follow its hints until it reports nothing. When a violation offers a fix (` Fix:` in text, `fix` in JSON), run it instead of editing by hand; when a hint is not enough, run `bondstone explain <rule>`. When it stops with an environment error about pins, report it and ask the user before running `bondstone update`, which moves a pin; then check the rest as `by-hand.md` says. Then **report** the decisions recorded, dropped and still proposed. After a plan, the next step is `/speckit-tasks`.