---
id: ADR-049
type: adr
title: Exempt a change from a diff rule by a commit trailer
status: proposed
owner: Adam Dworzyński
date: 2026-12-10
---

## Context

A diff rule that asks for a changed spec fires on any edit in a tagged region of code, and many edits change no behaviour: a rename, a move, a reformat, a new version number. Without a way to say so, the author either edits the spec for nothing, which buries the edits that matter, or lowers the rule in the profile, which removes the gate for every later change too. The way to say so must sit next to the change it excuses, be visible to whoever reviews that change, and be read without a network or a code host, so that a check on a laptop and one in CI give the same result. It must also not excuse more than the change it was written for: a branch of several commits may hold a refactoring and a change of behaviour side by side.

## Decision

A diff rule opts in to a commit trailer by naming its key under `exempt`; rules that name the same key share one trailer. A trailer of that key in the last paragraph of a commit message of the change exempts violations of those rules: `Key: [ids] reason` exempts the violations on the nodes it names, and on the items of a document it names, for the whole change; `Key: reason` exempts a violation only when every commit that changed what caused it carries such a trailer, each commit compared with its parent, and a merge commit only for what differs from each of its parents, so that a clean merge counts for nothing. Only a trailer that names no node exempts a violation that lies on the change as a whole. Work that is not committed has no trailer, unless the run is given the one that the next commit will have, and a run can ignore every exemption. An exempted violation stays listed, as info, with its commit, its trailer and its reason. A malformed trailer exempts nothing and is an error until the message is corrected; no waiver covers that error. The key that resets known violations is kept for that alone, so that no trailer for a refactoring ever resets them.

## Consequences

An exemption is recorded in history next to the change, seen in review, and read offline from git objects, so local and CI results agree. It cannot outlive its change, and one commit's trailer cannot excuse what another commit of the same branch did. Telling which commit changed what costs a comparison of each commit with its parent, but only when a commit carries a trailer that names no node. Correcting a malformed trailer, or adding a forgotten one, rewrites the commit's message. A squash merge keeps only the trailers that its own message carries.

## Alternatives

Waivers only: a waiver is not tied to one change, needs an expiry date, and keeps hiding the next violation of its rule until then. A label on the pull request: needs the code host's API, so the check is no longer offline, and a local run cannot see it. An ignore comment in the code: it outlives the change and stays in the code. Trivial edits of the spec: the noise that the exemption is there to avoid. A trailer that exempts the whole branch whichever commit carries it: one commit of a refactoring would excuse a change of behaviour in another.
