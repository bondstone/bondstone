---
name: bondstone
description: Use whenever you edit code or documents in a repository that has .bondstone/profile.yaml, and when the user asks to set bondstone up in a repository that has none. Says what to run before and after the edit, how to set a repository up, and what never to do without the user.
---

# Editing a repository checked by bondstone

The configuration under `.bondstone/` says which documents the repository has, how they are linked and which rules hold. Do not work from memory or from a method you know: ask the commands, which read that configuration.

## Steps

1. **Before editing code or documents**, run `bondstone context <file>...` with the files you are about to change, the ones you are about to create included. It lists what to read first, marks the documents that may no longer be edited, gives the id of the next item of each listed document, and says which documents your change will have to update. Read what it lists before you edit. In the middle of a change, `bondstone context --base` answers the same for everything the change has touched. To see what lies around a node, run `bondstone graph <id>`: it shows the nodes within a step of it, their links, items and the code tagged for them, and only reads.
2. **Create a document** with `bondstone new <type> <title>`, never by hand, and replace every placeholder of the new file with real text. **Add an item** by hand, as a heading in its document with the id that `bondstone context` gives; never work out an id yourself and never use one again.
3. **Change a status** with `bondstone status <id> <status>`. **Replace a document that may no longer be edited** with `bondstone supersede <id> <title>`, instead of editing it.
4. **Write links as ids**, never as paths.
5. **Tag the code** that implements a node, with a comment `bondstone: <id>` on the line above the function or block. When you change tagged code, update the document of that node in the same change.
6. **After editing documents by hand**, run `bondstone gen`. Never edit a generated file: the line at its top says that it is generated.
7. **Before finishing**, run `bondstone check --base` and fix every error. When a diagnostic offers a fix, run that command. When it is unclear what a rule or a type asks, run `bondstone explain <name>` with its name.

## Never without the user

A check that fails is fixed in the documents or the code. Ask the user before you do any of these, and do not do it to make a check pass:

- **Weaken the configuration**, by lowering a severity or adding a waiver.
- **Create or extend the list of known violations.** Removing the fixed ones from it with `bondstone baseline --prune`, the fix that a check offers, is allowed.
- **Move a pin** of a component, which changes the rules that the repository is checked with.
- **Add an exemption to a commit**, unless the user asked for one.

## Setting a repository up

This part applies only when the repository has no `.bondstone/profile.yaml` and the user asks you to set bondstone up in it. Without that, set nothing up.

1. **See what is installed** with `bondstone packs`, which lists the presets and the adapters to choose from.
2. **Choose with the user**: a preset, an adapter if they plan changes with a tool that one reads, the folders in which every Markdown file is a document, and the globs of the files that are code.
3. **Try it** with `bondstone init --dry-run` and the options chosen, `--preset`, `--adapter`, `--managed` and `--code`. It says what it would write and writes nothing.
4. **Run it** with `bondstone init` and the same options, then commit what it wrote.
5. **Ask about what it found.** When the check then reports errors or warnings in documents that existed before, ask the user whether to fix them or to record them as known violations with `bondstone baseline`. Record nothing until they say so.
6. **Once the change that set bondstone up is merged**, the commit it was merged at can be recorded as the adoption commit with `bondstone baseline --adopted=<rev>`. Do that only when the user agrees.
