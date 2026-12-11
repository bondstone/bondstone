---
id: ADR-056
type: adr
title: Ask git on a temporary index whether .gitignore ignores a path
status: proposed
owner: Adam Dworzyński
date: 2026-12-11
---

## Context

Bondstone sees a repository's files as git does: a file that the repository's own `.gitignore` files ignore, and that git does not track, does not exist, and neither `.git/info/exclude` nor a user's global excludes count (ADR-030). It takes that file set from `git ls-files`, which lists only files that exist. A view must be told apart before its file exists, though: when its file is missing, `gen` writes it, unless `.gitignore` ignores that path, since the file would then never be seen and the view would be reported missing on every run. So the check must know whether `.gitignore` ignores a path that is not there, exactly as git would judge it once it is, with no setting of the user's machine counting, with commands that git 2.25 has, and without changing anything in the repository.

## Decision

We ask git itself, only for the files of views that are not in the file set. A temporary index outside the repository gets one entry per such path, written by `git update-index --add --index-info` with `GIT_INDEX_FILE` pointing at it and the id of the empty blob from `git hash-object --stdin`, which stores nothing; then `git ls-files -z -c -i --exclude-per-directory=.gitignore` on that index lists the paths that the `.gitignore` files of the working tree ignore. Like every git command of bondstone, each runs with `--no-replace-objects` and with `core.ignorecase=false`.

## Consequences

git's own rules decide, with escapes, `**`, classes, negations and ignored folders as git applies them, so a view that `gen` writes is always one that the file set then lists. Neither `.git/info/exclude` nor `core.excludesFile` is read, as `--exclude-standard` is not given. The repository's index, objects and files stay as they were; the temporary index is removed after the run. Three more git processes run, but only when a view's file is missing, so a repository whose views are current pays nothing. `update-index`, `hash-object` and `GIT_INDEX_FILE` join the git that bondstone uses, and the CI job on git 2.25 must show that they behave there as on newer versions; a git that someday refuses an index entry for an object it does not hold would break this.

## Alternatives

- **`git check-ignore`:** judges paths that do not exist, but reads `.git/info/exclude` and the user's `core.excludesFile` too, so two machines could disagree.
- **`git ls-files -o -i`:** reads only the repository's `.gitignore` files, but lists only files that exist.
- **A matcher of `.gitignore` files in the engine:** no extra process, but a second implementation of git's rules that can disagree with git; where it does, `gen` would write a file that git then does not list, and the view would be missing on every run.
- **Writing the file and listing it again:** exact, but `check` must change no file.
