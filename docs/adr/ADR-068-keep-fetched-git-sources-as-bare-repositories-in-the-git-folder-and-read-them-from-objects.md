---
id: ADR-068
type: adr
title: Keep fetched git sources as bare repositories in the git folder and read them from objects
status: proposed
owner: Adam Dworzyński
date: 2026-12-14
---
## Context

A repository may take packs, bridges, adapters and presets from git repositories, named by a URL and a tag, a branch or a commit. Only `bondstone update` may use the network; every other command must read the pinned content offline, on every machine and in CI, and verify it. What is fetched must lie outside the working tree, so that it never counts as part of the repository, is never listed by git as a file of it, and is never committed by mistake. Several branches and worktrees of one clone may pin different commits of the same source, and switching between them should not need the network. The content must be read as git stores it: a checkout would pass it through the user's `core.autocrlf` and the source's `.gitattributes`. bondstone runs only git commands that git 2.25 has, keeps no credentials of its own, and never prompts.

## Decision

We keep each fetched source as a bare git repository, one for each URL without its user info, in the folder `bondstone/sources/` of the git folder that every worktree of the clone shares, the one that `git rev-parse --git-common-dir` names. `bondstone update` fetches a source's ref into it with `git fetch`, with its history, as git 2.25 does with any server; git runs without a terminal, with `GIT_TERMINAL_PROMPT=0` and without an askpass program, so that it uses only the credentials that git already has. Every command reads the components of a source from the objects of the pinned commit, with `ls-tree` and `cat-file --batch` and `--no-replace-objects`, as the base of a check is read, and never checks a file out. Nothing is removed from the folder, since another branch or worktree may pin another commit.

## Consequences

Fetched content lies where git never lists it, goes away with the clone, and is shared by every branch and worktree of it, so a branch that pins an older commit is checked offline after a newer one was fetched. Blobs are the stored bytes, so no git setting or attribute changes what a component holds, and the fingerprint sees line endings and byte-order marks only as it is told to. The reader of git objects that the base uses serves sources too. A fresh clone, or CI, has nothing fetched: `bondstone update --restore` must run first, and a check says so. A source's whole history is fetched, which costs disk space and time for a large repository; nothing removes a source that no branch pins any more, short of deleting the folder by hand. `git init --bare`, `git fetch` and `git rev-parse --git-common-dir` join the git commands that bondstone runs.

## Alternatives

- **A folder in the user's cache, shared by every repository on the machine:** fetches less, but needs locks between runs, differs between platforms, and outlives the clones that pinned it.
- **A checkout in a folder of the working tree that `.gitignore` ignores:** easy to look at, but it lies in the working tree, can be committed by mistake, and passes the content through git's line-ending conversion.
- **A shallow fetch of only the pinned commit:** less data, but fetching a commit by its id needs a server setting that git 2.25 cannot rely on, and every branch would fetch again.
- **A git library in the engine instead of the git program:** no git process, but it would not use the credentials and settings that git already has.
