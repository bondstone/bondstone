---
id: ADR-071
type: adr
title: Resolve a source's ref from the list of its refs, and fetch every branch and tag to find a commit
status: proposed
owner: Adam Dworzyński
date: 2026-12-14
---
## Context

A git source names a tag, a branch or a commit. `bondstone update` must take a tag before a branch of the same name, as `git fetch` does, and must tell a ref that names nothing apart from a source that cannot be reached: the first is a mistake in the profile, the second a problem of the network or of credentials, and each says something else to the user. `bondstone update --restore` must fetch a pinned commit that a new clone lacks, even after the source's ref has moved on, and an update must fetch a source whose ref is a commit that no branch or tag points at. bondstone runs only what git 2.25 has, against any server: git 2.25 cannot rely on a server letting it fetch a commit by its id. git's messages may be translated, and change wording between versions.

## Decision

We list the source's refs with `git ls-remote` and take the first that exists of `<ref>`, `refs/<ref>`, `refs/tags/<ref>`, `refs/heads/<ref>`, `refs/remotes/<ref>` and `refs/remotes/<ref>/HEAD`, which is the order in which `git fetch` matches a name against the refs of a server; then we fetch that full ref and pin the commit it gives, peeling an annotated tag. A name that the list does not hold names nothing; a failed `ls-remote` or `fetch` is a source that cannot be fetched. To find a commit by its id, for a ref that is a commit and for a pinned commit that is missing, we fetch every branch and every tag of the source into a namespace of our own, and then look for the commit; for a pinned commit that these do not hold, we then fetch the source's ref too, when it is a name, since a ref such as `refs/pull/1/head` is neither a branch nor a tag. When the commit is still missing, the source does not have it, or no longer does.

## Consequences

A ref is resolved exactly as git resolves it, and a ref that names nothing is told apart from an unreachable source without reading git's messages, so the result does not depend on git's language or wording. A fetch by name costs two round trips to the server instead of one. A commit id fetches every branch and tag of the source, which costs time and disk for a large repository; a fetch by name fetches only that ref. A commit that neither a branch, a tag nor the source's ref reaches any more cannot be restored, and only a user who agrees to move the pin can resolve it.

## Alternatives

- **Fetching the name and reading git's message when it fails:** one round trip, but it depends on the text `couldn't find remote ref`, which git may translate or reword.
- **Fetching a commit by its id:** less data, but it needs `uploadpack.allowReachableSHA1InWant` or protocol version 2 on the server, which git 2.25 cannot rely on.
- **Fetching every branch and tag on every update and resolving the ref locally:** one fetch shape for all, but it fetches far more than a tag needs, and it misses a ref outside `refs/heads/` and `refs/tags/` that `git fetch` would find.
