---
name: speckit-bondstone-finish
description: 'Finish a feature or a bug: list it in the planned release where the profile reads it, and check until nothing is left.'
compatibility: Requires spec-kit project structure with .specify/ directory
metadata:
  author: bondstone
  source: bondstone:commands/speckit.bondstone.finish.md
  version: 1.0.0
user-invocable: true
disable-model-invocation: false
---

## User Input

```text
$ARGUMENTS
```

The input names the change: a feature folder or a bug id. Without one, it is the feature that `.specify/feature.json` names, as after `/speckit-implement`.

## Steps

1. **Setup.** Read `.specify/extensions/bondstone/by-hand.md`, which says how to do each bondstone step below.
2. **Tasks.** For a feature, see that every task in its `tasks.md` is ticked. If one is open, name it and stop. Where the profile names `speckit`, `bondstone check` derives the feature's status from its `tasks.md`, so an open task leaves it `planned`.
3. **Release.** Where the profile reads the change and uses the `release-change` bridge, add the change's id under `includes` in the planned release, and a line for it under its highlights. When no release is planned, scaffold the next one first, with `bondstone new release <title> --set version=<version>`. Where the profile names `speckit`, the feature is a node, and `bondstone check` reports a finished feature in no release as `release-change/change-released`: list it then. Where the profile does not read the change, list it nowhere, and say that it is no node yet.
4. **Check** against the target branch: run `bondstone context --base` to see what each diff rule still asks, then run `bondstone gen`, which writes the views, and then, where the profile or a preset lists a git source under `sources`, `bondstone update --restore`, which fetches what is pinned and moves no pin, and then `bondstone check --base` where the `bondstone` command is available, and follow its hints until it reports nothing. Move a status with `bondstone status`. When a violation offers a fix (` Fix:` in text, `fix` in JSON), run it instead of editing by hand, such as `bondstone baseline --prune` for `known.unmatched`; when a hint is not enough, run `bondstone explain <rule>`. When it stops with an environment error about pins, report it and ask the user before running `bondstone update`, which moves a pin; then check the rest as `by-hand.md` says. Follow the hints until nothing is left. A violation of a diff rule on the change as a whole (`change:`) is fixed in this change, such as by a change record or an updated capability; only a trailer that the user agrees to exempts it. Until the commit that carries it exists, give it to the check with `--trailer "<trailer>"`, which then lists the violation as info. Accept nothing and exempt nothing without the user: ask before accepting a proposed decision, giving it its alternatives first, before a trailer such as `Spec-Impact`, and before a waiver, which is added only with `bondstone waive` once the user agrees.
5. **Report** what changed, the exemptions that the change uses and the waivers that expire soon, as `bondstone report --base` counts them, what the user agreed to, any trailer the commit needs, and the next step: commit and merge, or `/speckit-bondstone-release` when the version is due.