---
id: ADR-072
type: adr
title: Leave links between repositories until after v1, and found them on the exported graph
status: proposed
owner: Adam Dworzyński
date: 2026-12-15
---
## Context

Teams that keep several repositories want to link a requirement in one to a decision in another, and to see a portfolio of capabilities across them. A link that names a node of another repository needs a way to name that repository, to fetch it, to pin the version it was checked against, and to decide what a check does when the other repository is not there. Each of these choices touches the format of links, the pins, the gate and its promise to run offline. The model of a single repository, its types, links, roles and code tags, is still settling, and a format for links across repositories fixed now would have to follow every change to it.

What can be done now is to let other programs read one repository's model, so that a portal, a report across repositories or a later version of bondstone can build on it without parsing documents themselves.

## Decision

We leave links between repositories until after v1, and we found them on the export of one repository's graph. `bondstone graph` exports the nodes, links, roles and code regions that `bondstone check` reads, as versioned data, and nothing more: an id that names no node of the repository is exported as written and marked as broken, not dropped, since a later link across repositories is such an id resolved elsewhere. The export names nodes only by their ids and files only by their paths from the root of the repository, and holds nothing of the machine, the clone or its remote, so that the same commit gives the same export everywhere and a program that gathers exports names each repository itself.

## Consequences

A portal or a report across repositories can be built today on the exports, outside bondstone, and a later design of links across repositories can start from data that already exists. Until then, a link to a node of another repository is a broken link, which the check reports and only a waiver or a known violation can put off. The export's shape becomes something that programs rely on: a field is only added while its version stays the same, and any other change raises the version.

## Alternatives

Links between repositories in v1: they would fix the format of a link, the fetching and pinning of other repositories and the behaviour of the gate without them, before one repository's model has settled. Gathering the exports of several repositories in a portfolio repository now: that is a second product, with views and rules of its own, built on a model that may still change. No export, and programs that read the documents themselves: each would repeat the reading of documents, items, links and code tags, and differ from the check in what it finds.
