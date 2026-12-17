---
name: speckit-bondstone-release
description: Release the planned version and scaffold the next one.
compatibility: Requires spec-kit project structure with .specify/ directory
metadata:
  author: bondstone
  source: bondstone:commands/speckit.bondstone.release.md
  version: 1.0.0
user-invocable: true
disable-model-invocation: false
---

## User Input

```text
$ARGUMENTS
```

The input gives the version to release, and may say more about it. Without a version, release the planned one.

## Steps

1. **Setup.** Read `.specify/extensions/bondstone/by-hand.md`, which says how to do each bondstone step below. If `.bondstone/profile.yaml` does not exist, say so and stop: `bondstone init` sets one up when the user asks. If the profile does not use the `release` pack, say so and stop.
2. **Collect.** The planned release; if none is planned, scaffold one for the version first, with `bondstone new release <title> --set version=<version>`. The finished changes that the profile reads and that no release includes, where it uses the `release-change` bridge; open bugs; waivers of the profile that have expired or expire within 30 days, as `bondstone report` lists those that expire soon and counts the others, and `bondstone check` reports each expired one as `waiver.expired`; the known violations that `bondstone report` counts as left; experimental commands. Say which waivers expire and how many known violations are left. When the version differs from the planned release's, ask before renaming it: its id is its version.
3. **Ask** at most three questions that only the user can answer: which experimental commands become `stable`, whether open bugs or expiring waivers hold the release back, and whether the commit may carry the trailer `Spec-Impact: <reason>` where the version in the code changes.
4. **Write.**
   - Add the collected changes under `includes`.
   - Write the highlights for users, as the template says.
   - Move the commands the user named to `stable`; a stable one has a machine output section and implements only active capabilities.
   - Set the version where the code holds one. A release changes no behaviour, so this needs the trailer the user agreed to.
   - Give the release today's `date`, then run `bondstone status <version> released`, in this change: once merged it is never edited again.
   - Scaffold the next release with `bondstone new release <title> --set version=<version>`, which creates it as `planned`, with the next minor version unless the user names another.
5. **Check**: run `bondstone gen`, which writes the views, and then, where the profile or a preset lists a git source under `sources`, `bondstone update --restore`, which fetches what is pinned and moves no pin, and then `bondstone check --base` where the `bondstone` command is available, with `--trailer "<trailer>"` for a trailer that the user agreed to and no commit carries yet, and follow its hints until it reports nothing. When a violation offers a fix (` Fix:` in text, `fix` in JSON), run it instead of editing by hand; when a hint is not enough, run `bondstone explain <rule>`. When it stops with an environment error about pins, report it and ask the user before running `bondstone update`, which moves a pin; then check the rest as `by-hand.md` says. Then **report** what was released, the trailer for the commit, and what was held back. Never tag, push or publish.