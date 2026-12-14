---
id: ADR-069
type: adr
title: Pin a git source by its commit and each of its components by version and fingerprint
status: proposed
owner: Adam Dworzyński
date: 2026-12-14
---
## Context

A git source is named by a URL, a ref that may be a tag, a branch or a commit, and optionally a folder inside it. Tags and branches move, so a check must not depend on where a ref points today. A source is searched before the installed library, so a check must also know, offline, which components a source holds, even those that it takes from elsewhere: otherwise a component added to a source's branch would silently replace the library's copy on the next machine. Components of one source come from one commit of it, and review should show plainly when that commit moves. A URL may carry a user name or a password, which bondstone must never store.

## Decision

We pin each git source in `.bondstone/pins.yaml`, in a list `sources` beside `pins`: its URL without user info, its ref, its folder when it names one, and the full id of the commit that the ref named when `bondstone update` last fetched it. A component taken from a source is pinned in `pins` as one from the library is, with its kind, name, version and fingerprint, and with `source: git` and the URL, ref and folder of its source in place of `source: library`; it has no commit of its own, since it is read at the commit of its source. A source moves as a whole: an update that names a component of a source fetches that source and moves every pin taken from it. A source that nothing lists any more loses its pin.

## Consequences

Every command reads a source at one commit, knows what it holds there, and finds the same copies on every machine until an update moves the commit. A moved source shows in review as one changed commit and the components whose version or fingerprint moved with it. An update cannot take one component of a source at a newer commit and keep another at the old one; a repository that needs that lists the source twice, with two refs. Two URLs that differ only in their user info are one source, and neither the pins nor the output ever hold the user info. The pins file holds two lists, and a component's source must be one of `sources`, which bondstone checks.

## Alternatives

- **A commit on each component's pin, without a list of sources:** flatter, but two components of one source could drift to different commits, and nothing would pin what a source holds where no component is taken from it.
- **The ref alone, read where it points:** no commit to move, but a moved tag or branch would change every check without a change in the repository.
- **A file of pins per source:** each small, but a change of what the repository takes from outside would be spread over several files.
