---
name: speckit-bondstone-cli
description: Write or update a command's reference before its code.
compatibility: Requires spec-kit project structure with .specify/ directory
metadata:
  author: bondstone
  source: bondstone:commands/speckit.bondstone.cli.md
  version: 1.0.0
user-invocable: true
disable-model-invocation: false
---

## User Input

```text
$ARGUMENTS
```

The input names the command, as users type it after the program's name, and what it is for. If it is empty, ask for it.

## Steps

1. **Setup.** Read `.specify/extensions/bondstone/by-hand.md`, which says how to do each bondstone step below. If `.bondstone/profile.yaml` does not exist, say so and stop: `bondstone init` sets one up when the user asks. If the profile does not use the `cli` pack, say so and stop.
2. **Find out what is there.** Read the description of the type `command`, the command's reference if it exists, the other references, and the capabilities whose behaviour users reach through the command. Run `bondstone context <files>` on the reference and the code of the command, where they exist, and `bondstone graph <id>` on the command and its capabilities. Run `bondstone explain command` before writing: it says what the type and the rules that concern it ask.
3. **Ask** at most three questions that only the user can answer, such as a name or a default that users will rely on.
4. **Write** the reference before the code: create a new one with `bondstone new command <name> --set summary=<text>`, which creates it as `planned`; one that exists is edited in the change that changes its code. Fill in the synopsis, options, exit codes, examples and machine output as the template says. Give an option the name and meaning that other commands already use for the same thing, and the exit codes they use. Name the capabilities under `implements`, where the profile uses that link. A command becomes `stable` only at a release, when the user says so.
5. **Check**: run `bondstone gen`, which writes the views, and then `bondstone check --base` where the `bondstone` command is available, and follow its hints until it reports nothing. When a violation offers a fix (` Fix:` in text, `fix` in JSON), run it instead of editing by hand; when a hint is not enough, run `bondstone explain <rule>`. When it stops with an environment error about pins, report it and ask the user before running `bondstone update`, which moves a pin; then check the rest as `by-hand.md` says. Then **report** the reference written, what it still leaves open, and the next step: back to `/speckit-bondstone-design` when a design called this, else `/speckit-specify` to build the command.