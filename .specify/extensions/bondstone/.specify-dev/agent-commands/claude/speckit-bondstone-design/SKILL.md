---
name: speckit-bondstone-design
description: Design new or changed behaviour as requirements in the living specs, before it is built. Changes documents only.
compatibility: Requires spec-kit project structure with .specify/ directory
metadata:
  author: bondstone
  source: bondstone:commands/speckit.bondstone.design.md
  version: 1.0.0
user-invocable: true
disable-model-invocation: false
---

## User Input

```text
$ARGUMENTS
```

The input describes the behaviour to design. If it is empty, ask for it.

## Steps

1. **Setup.** Read `.specify/extensions/bondstone/by-hand.md`, which says how to do each bondstone step below. If `.bondstone/profile.yaml` does not exist, say so and stop: `bondstone init` sets one up when the user asks. If the profile does not use the `capability` pack, say so and stop.
2. **Find out what is there.** Run `bondstone context <files>` on the files that the behaviour concerns, and `bondstone graph <id>` on the capabilities concerned, and read what they list: the capabilities with their requirements, the decisions that constrain them and the command references that implement them. Read the descriptions of the types `capability` and `requirement`. Run `bondstone explain capability` and `bondstone explain requirement` before writing: they say what each type and the rules that concern it ask.
3. **Ask** at most three questions that only the user can answer, such as what is in scope. Make sensible choices for the rest and say which.
4. **Write.**
   - New behaviour: a requirement with `status: planned`, one SHALL sentence and at least one scenario that a test can check, as the template of `capability` says, in the capability it belongs to. When it belongs to none, create a capability with `bondstone new capability <title> --set code=<code>`, which creates it as `draft`. Requirements are items: add each by hand, as a heading in its capability, with the id that `next` of `bondstone context` gives.
   - A change to behaviour that exists: edit the active requirement in place; it stays active. Its code changes in the same change, so this design is that change's first commit, and the feature follows in the same branch. Behaviour that goes is marked `removed`, with `bondstone status <id> removed`, in the change that removes its code.
   - Each choice a later reader could not understand from the code: run `/speckit-bondstone-decide`, and name the decision under `constrained-by` in the capability it constrains.
   - Each command the design adds or changes, where the profile uses the `cli` pack: run `/speckit-bondstone-cli`.
   - Never touch code.
5. **Check**: run `bondstone gen`, which writes the views, and then `bondstone check --base` where the `bondstone` command is available, and follow its hints until it reports nothing. When a violation offers a fix (` Fix:` in text, `fix` in JSON), run it instead of editing by hand; when a hint is not enough, run `bondstone explain <rule>`. When it stops with an environment error about pins, report it and ask the user before running `bondstone update`, which moves a pin; then check the rest as `by-hand.md` says. Fix what the check reports for the documents written.
6. **Report** the ids written, the decisions still proposed, and the next step: `/speckit-specify` with the requirement ids, now or after the design is merged for review.