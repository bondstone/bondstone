---
id: ADR-046
type: adr
title: Show a violation on the change as a whole at no file
status: proposed
owner: Adam Dworzyński
date: 2026-12-10
---

## Context

Most violations lie somewhere: a document, an item, a line of a file. A rule that compares a change with its base can also break where nothing lies, such as "code changed and no change record did": the violation belongs to the change as a whole, and several files may have set the rule off, from one to hundreds. Every diagnostic is written on one line that starts with its place, is sorted by file, and in structured output has `file`, `node` and `detail`. Fixtures expect such a violation without a node and a file, and waivers drop the violations that lie on a node, in a file, or all of them.

## Decision

We report a violation on the change as a whole once, at no file. In text its place is the word `change`, and it is sorted before every diagnostic that has a file; its message names the first files that set the rule off and how many others did. In structured output its `file`, `line`, `column`, `node` and `detail` are `null`, and a new key `files` lists every file that caused it, sorted; a violation of a diff rule on a node lists there the files that caused it too, and every other diagnostic has `null`.

## Consequences

One violation stays one line and one entry, however large the change, so counts, fixtures and exit statuses do not grow with the number of files. Programs and agents read every file that caused it. A waiver on a file never drops it, since it lies in none; only a waiver of the rule for all does. A file at the root named `change` would be told apart only by the rest of the line.

## Alternatives

The first file that set the rule off as its place: a waiver on that file would seem to cover it, and the place would change with unrelated files of the change. One diagnostic per file that set the rule off: a change of a hundred files gives a hundred identical lines, and a fixture must expect as many entries as its change has files.
