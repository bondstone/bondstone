---
name: speckit-bondstone-bug
description: Reproduce, record and fix a bug, and sharpen the spec that let it through.
compatibility: Requires spec-kit project structure with .specify/ directory
metadata:
  author: bondstone
  source: bondstone:commands/speckit.bondstone.bug.md
  version: 1.0.0
user-invocable: true
disable-model-invocation: false
---

## User Input

```text
$ARGUMENTS
```

The input describes the bug: what goes wrong and what was expected. If it is empty, ask for it.

## Steps

1. **Setup.** Read `.specify/extensions/bondstone/by-hand.md`, which says how to do each bondstone step below. If `.bondstone/profile.yaml` does not exist, say so and stop: `bondstone init` sets one up when the user asks. If the profile does not use the `bug` pack, say so and stop.
2. **Find out what is there.** The requirements that cover the behaviour, the code tagged for them, and the bugs recorded already. A wish for behaviour that no requirement promises and users cannot rightly expect is no bug: say so, and go to `/speckit-bondstone-design`.
3. **Reproduce** it with a failing test, or say that it was not reproduced and what was tried.
4. **Record** it with `bondstone new bug <title>`, which creates it as `open`; then write its symptom and reproduction, as the template says.
5. **Find the requirement.** Was the spec silent, wrong or right?
   - Silent: no requirement covers the behaviour. Add one, active since this change builds it, with the scenario that would have caught the bug.
   - Wrong: a requirement asks for the wrong thing. Ask the user what is right, then change the requirement and its scenario in place.
   - Right: the code broke a requirement that is right. Add the scenario that would have caught the bug; if one exists already, ask the user whether the commit may carry the trailer `Spec-Impact: [<requirement id>] <reason>`. Only a trailer that the user agrees to exempts what a diff rule asks: until the commit that carries it exists, check with `bondstone check --base --trailer "<trailer>"`, which then lists the violation as info.
   Name the requirement under `delivers` in the bug, and its capability under `modifies` when its text changed.
6. **Fix** the code until the test passes; before editing it, run `bondstone context <files>` on the code of the bug, which lists the requirements to sharpen, and `bondstone graph <id>` on a requirement to see its capability and the code tagged for it. `bondstone check` reports a requirement that is active and not tagged, so tag the fixed code for the requirement, until it reports nothing about it.
7. **Close** the record: write `cause: silent`, `wrong` or `right` in it, then run `bondstone status <id> fixed`. **Check**: run `bondstone gen`, which writes the views, and then `bondstone check --base` where the `bondstone` command is available, and follow its hints until it reports nothing. When a violation offers a fix (` Fix:` in text, `fix` in JSON), run it instead of editing by hand; when a hint is not enough, run `bondstone explain <rule>`. When it stops with an environment error about pins, report it and ask the user before running `bondstone update`, which moves a pin; then check the rest as `by-hand.md` says. Then run `/speckit-bondstone-finish` for the bug.