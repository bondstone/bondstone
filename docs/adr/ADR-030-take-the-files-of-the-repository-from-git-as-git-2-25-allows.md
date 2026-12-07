---
id: ADR-030
type: adr
title: Take the files of the repository from git, as git 2.25 allows
status: accepted
owner: Adam Dworzyński
date: 2026-12-04
---

## Context

Bondstone runs with git 2.25 or later, and it sees a repository's files as git does. A file that the repository's own `.gitignore` files ignore, and that git does not track, does not exist for it. A user's global excludes file and `.git/info/exclude` do not count, so that every machine sees the same files. Paths are compared as git records them, case included, and symbolic links are never followed. git's standard exclusion, as in `git ls-files --exclude-standard` and `git check-ignore`, also reads the user's excludes. Newer options, such as `git log --diff-merges` (2.31), `ls-files --deduplicate` (2.31) and `ls-files --format` (2.38), are missing from 2.25.

## Decision

We take the file set from git itself, with a fixed number of git processes per run. It has two parts:

- tracked files, with their modes, from `git ls-files -z -s`;
- untracked files that only the repository's `.gitignore` files would ignore, from `git ls-files -z -o --exclude-per-directory=.gitignore`.

A file exists only when its exact path is in that set. A symbolic link is a path with mode `120000`, or an untracked path that `lstat` reports as a link. The engine uses only commands and options that git 2.25 has, and CI runs the tests with git 2.25.

## Consequences

The engine has no gitignore matcher of its own, so it cannot drift from git's rules. Case and Unicode form match alike on every platform, and process starts stay few, which matters on Windows. git must be on `PATH`. Every later use of git, such as reading a base, must be checked against 2.25, and conflict stages are deduplicated in code. A future git that changes the output of these commands would show up in the CI job with the newest git.

## Alternatives

- **`--exclude-standard` or `check-ignore`:** they read the user's global excludes and `.git/info/exclude` too.
- **Reading the index and matching `.gitignore` files in the engine:** a second implementation of git's rules that can disagree with git.
- **Walking the file system:** it would see ignored files, and would match case as the file system does.
