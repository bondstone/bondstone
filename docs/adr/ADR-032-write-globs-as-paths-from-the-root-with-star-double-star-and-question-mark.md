---
id: ADR-032
type: adr
title: Write globs as paths from the root with *, ** and ?
status: accepted
owner: Adam Dworzyński
date: 2026-12-08
---

## Context

The profile names files by glob in `not-documents` and in `code`, where `include` and `exclude` choose the files whose tags are read and `comments` gives the comment marks of some files. The capabilities say that these are globs and that they stay inside the repository, but not what a glob matches. Authors write them by hand and read them in review, and the gate must give the same answer on every machine and in every implementation of the engine.

Most authors know the globs of `.gitignore`, where a pattern without `/` matches at any depth, `[...]` is a class of characters, `!` negates an earlier pattern, and the order of patterns counts. Shells and other tools add braces and other forms. Each of these makes a glob harder to read on its own and gives more edges on which two implementations can disagree.

## Decision

We match a glob against the whole path of a file, relative to the root of the repository with `/` between folders, from its first character to its last. `*` stands for any characters but `/`, `**` for any number of whole folders, none included, and `?` for one character but `/`. Every other character stands for itself. Paths are compared as git records them, case and Unicode form included.

## Consequences

A glob means the same wherever it appears and whatever globs come before it, and a reader can tell what it matches from it alone. It is a few lines of code in any language, so another implementation gives the same result. Authors write more: a glob for every folder of a name needs `**/`, such as `**/fixtures/**`, and there is no class or negation, so a set of files that a glob cannot describe is listed as several globs. Someone used to `.gitignore` may expect `fixtures/` to match at any depth, and it does not.

## Alternatives

- **The globs of `.gitignore`.** Familiar, and git could match them. But a pattern without `/` matches at any depth, negation makes the result depend on order, and the rules for a trailing `/` and for `**` have edge cases; an implementation of its own would drift from git's, and asking git would bring in the user's own ignore settings.
- **Go's `path.Match`.** It is in the standard library, but it has no `**`, so a glob cannot reach every depth, and it has classes that other languages read differently.
- **Regular expressions.** Already in the format for patterns, but too heavy to write and read for a list of files.
