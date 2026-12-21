---
id: ADR-053
type: adr
title: Find what caused a violation from the violation and its rule
status: accepted
owner: Adam Dworzyński
date: 2026-12-10
---

## Context

To exempt a violation of a diff rule by trailers that name no node, bondstone must know which commits caused it: those whose own changes trace to the document it lies on, those that changed a node that names it under the rule's link, or, for a violation on the change as a whole, those that changed a file that set the rule off (ADR-049). The diff rules already report the node, the files that caused the violation, and the rule. They do not say which requirement of the rule broke, and their code is traced to requirements of another capability, which would have to change with it although its behaviour does not.

## Decision

We find what caused a violation from the violation and its rule: on no node, the files it lists; on a node, the commits that trace to that node's document when the rule has a `traced` requirement, and the commits that changed a node that the rule's `linked` requirement takes and that names it, found again with the evaluator of the diff rules, when it has a `linked` requirement. A rule with both counts a commit that does either.

## Consequences

The diff rules stay as they are, and the exemption only calls their evaluator. Every rule of the library has one of the two requirements, so for them the cause is exact. A rule with both can only ask for more commits to carry a trailer, never fewer: it is never exempted by too little. The namers of a linked violation are found twice, once by the rule and once by the exemption, and only when a trailer without nodes could exempt it.

## Alternatives

- **The diff rules record the cause of each violation.** Exact for every rule and simpler to read, but it changes the code of every diff requirement, and the capability that it is traced to, for no change of what they report.
- **Telling the requirement by the message.** Messages are texts for people; tying the exemption to their words would break it with the next rewording.
