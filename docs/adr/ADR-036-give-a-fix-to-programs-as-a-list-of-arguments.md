---
id: ADR-036
type: adr
title: Give a fix to programs as a list of arguments
status: proposed
owner: Adam Dworzyński
date: 2026-12-09
---

## Context

A rule may offer a fix: one bondstone command that resolves a violation. It is written as one string and split at spaces before its placeholders are filled in, so that a value never becomes more than one argument and no shell is involved. Agents run a fix without reading it. Structured output has had a field `fix`, a string, which no command has filled so far: every diagnostic had `fix: null`. Once rules run, a value filled into a fix, such as a version or a field, may hold a space, a quote or shell syntax.

## Decision

Structured output gives a fix as a list of arguments, the first being `bondstone`, exactly as bondstone split and filled it. Text output for people writes it after the hint as ` Fix: ` and the arguments joined by spaces, with an argument that is empty or holds a space, a tab or a `"` written in double quotes. The shape keeps its `version` 1, since no run of that version ever wrote a fix other than `null`.

## Consequences

A program runs the fix as it is given, without a shell and without parsing quotes, so the boundaries that the split set survive. The text form is for reading, not for running. Programs written against version 1 that expected a string never saw one, so none breaks.

## Alternatives

A string, as before: a program would have to split it again, and a value that holds a space would become two arguments or need shell quoting, which the fix's design avoids. A string and a list side by side: two fields that say the same thing. A new `version` of the shape: nothing that programs saw changes, so the cost buys nothing.
