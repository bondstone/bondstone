# Contract: git for sources

What the requirements and ADR-068 leave open about how git runs for a source. Every command exists in git 2.25; AGENTS.md lists them once built.

## The store

| What | Where |
| --- | --- |
| Folder of fetched sources | `<git rev-parse --git-common-dir>/bondstone/sources/`, made absolute against the root of the working tree |
| One source URL | `<folder>/<first 24 hex digits of SHA-256 of the URL without user info>/`, a bare repository |
| A fetched commit | kept by `refs/bondstone/<full id>` |
| Branches and tags fetched to find a commit | `refs/bondstone/heads/*`, `refs/bondstone/tags/*` |

## Commands

On the repository (any command, only when a source is listed):

```text
git --no-replace-objects -C <root> rev-parse --git-common-dir
```

On a bare repository of the store, every command as `git -c core.longpaths=true --no-replace-objects --git-dir=<bare> …`, since Git for Windows reaches no file of that deep folder beyond 260 characters without `core.longpaths`, which every other git ignores:

| Command | Run by | Reaches the URL |
| --- | --- | --- |
| `rev-parse --verify --quiet <commit>^{commit}` | every command: is the pinned commit fetched | no |
| `ls-tree -r -z --full-tree <commit> [-- <path>]` | every command that reads the source | no |
| `cat-file --batch` | every command that reads the source | no |
| `init --bare -q` (as `git -c core.longpaths=true init --bare -q <bare>`) | `update` | no |
| `ls-remote <git>` | `update`, for a ref that is a name | yes |
| `-c gc.auto=0 fetch --no-tags -q <git> <full ref>` | `update` | yes |
| `rev-parse --verify FETCH_HEAD^{commit}` | `update` | no |
| `-c gc.auto=0 fetch --no-tags -q <git> +refs/heads/*:refs/bondstone/heads/* +refs/tags/*:refs/bondstone/tags/*` | `update` for a commit id; `update --restore` and a named update for a pinned commit that is missing | yes |
| `update-ref refs/bondstone/<commit> <commit>` | `update` | no |

No other command reaches a URL; `profile check`, `check`, `gen`, `packs`, `rules`, `explain`, `context`, `report`, `new`, `status`, `supersede`, `waive`, `baseline` and `pack test` never run `ls-remote`, `fetch` or `init`.

## Environment of every command on a bare repository

| Variable | Value |
| --- | --- |
| `GIT_DIR`, `GIT_WORK_TREE`, `GIT_INDEX_FILE`, `GIT_OBJECT_DIRECTORY`, `GIT_ALTERNATE_OBJECT_DIRECTORIES`, `GIT_COMMON_DIR`, `GIT_PREFIX`, `GIT_SHALLOW_FILE`, `GIT_GRAFT_FILE`, `GIT_IMPLICIT_WORK_TREE`, `GIT_REPLACE_REF_BASE`, `GIT_NO_REPLACE_OBJECTS`, `GIT_INTERNAL_SUPER_PREFIX` | removed |
| `GIT_TERMINAL_PROMPT` | `0` |
| `GIT_ASKPASS` | set, empty |
| `SSH_ASKPASS` | removed |
| `SSH_ASKPASS_REQUIRE` | `never` |
| `GIT_ALLOW_PROTOCOL` | `https:http:ssh:git:file` |
| `GCM_INTERACTIVE` | `never`, so that Git Credential Manager opens no window |
| `LC_ALL` | `C` |

Standard input is empty; on Unix the process starts a session of its own (no controlling terminal). Everything else of the user's environment and git configuration, credential helpers, `url.<base>.insteadOf`, proxies and the ssh agent included, applies.

## Resolving a name

`ls-remote <git>` lists the refs; the ref fetched is the first of these that the list holds, as `git fetch` chooses on the server:

1. `<ref>`
2. `refs/<ref>`
3. `refs/tags/<ref>`
4. `refs/heads/<ref>`
5. `refs/remotes/<ref>`
6. `refs/remotes/<ref>/HEAD`

None: the ref names nothing. The commit is that of `FETCH_HEAD`, peeled, so an annotated tag gives its commit.

A pinned commit that the branches and tags do not hold, such as that of `refs/pull/1/head`, is looked for by fetching the source's ref too.
