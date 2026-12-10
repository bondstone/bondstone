---
id: ADR-048
type: adr
title: Compare lines with Myers' diff, taking a deletion first
status: accepted
owner: Adam Dworzyński
date: 2026-12-10
---

## Context

A diff rule traces a modified code file to the documents its tags name through the lines that changed: a removed line touches the tags whose region at the base holds it, an added line those whose region in the working tree holds it. Bondstone compares the two versions of the file with a line diff of its own, never git's, so that every machine and every version of git agrees (ADR-047). Two versions often have several shortest edit scripts: when a line that repeats, such as a closing brace or a blank line, is removed, any of its copies can be the one removed. Which one is chosen decides, at the edge of a region, whether a document is traced, so it is part of what a check reports, and every implementation of the engine must choose alike. Files of code can be thousands of lines long, and a check must stay fast on ten thousand of them.

## Decision

We compare the lines of two versions with Myers' diff: after the lines that both versions share at the start and at the end are set aside, the shortest edit script that Myers' algorithm finds, going forward from the start, taking a deletion before an insertion wherever both cost the same. Lines are compared as bytes, as the reader of code tags reads them: without a byte-order mark, without the CR before an LF, and with nothing decoded.

## Consequences

The same two versions give the same changed lines in every run, on every machine and in every implementation that follows this decision, which therefore fixes the algorithm and its tie-break, not only the length of the result. Myers' diff is what git shows by default in nearly every case, so what a reviewer sees in a diff and what bondstone traces rarely differ; where they do, it is at the edge of a region, between equally short scripts. A large file with a small change costs little, but the cost grows with the square of the number of lines changed, so a file rewritten throughout costs far more: one of twenty thousand lines takes a few seconds and about a hundred megabytes of memory. A moved block of code counts as removed and added, so both its old and its new place are traced.

## Alternatives

- **A table of the longest common subsequence.** Simple to state, but its memory grows with the product of the two lengths, too much for long files, and its ties need a rule of their own all the same.
- **Setting aside only the common start and end.** Fast and trivial, but an edit near the top and one near the bottom would make every line between them changed and trace every region there.
- **Patience or histogram diff.** They often match what a person would call the change better around moved blocks, but they are more code, still need Myers' diff for what they leave, and no requirement asks for what they add.
