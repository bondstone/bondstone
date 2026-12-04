---
id: ADR-006
type: adr
title: Let views show matrices and linked nodes
status: proposed
owner: Adam Dworzyński
date: 2026-12-04
---

## Context

Views are generated Markdown, committed so that readers need no tool. When people review coverage they ask which nodes relate to which: which requirements a feature delivers, which capabilities a decision constrains, which features a release includes. Fields alone do not answer that.

## Decision

Views have three layouts. A table has one row per selected node, and its columns may be fields, the document, or the nodes linked in either direction, by a link or its inverse. A tree follows links level by level. A matrix shows which row nodes lead to which column nodes along a path of links.

## Consequences

A reviewer sees relations and gaps in coverage in a committed file. An inverse, such as the decisions that a capability is constrained by seen from the decision, is shown without being written in the document. The engine must follow links in both directions and along paths when it generates, and a matrix over many nodes is wide.

## Alternatives

Tables and trees of fields only: the relations that a review asks about would not be visible.
