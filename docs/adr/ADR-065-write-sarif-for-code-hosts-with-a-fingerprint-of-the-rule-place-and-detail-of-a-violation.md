---
id: ADR-065
type: adr
title: Write SARIF for code hosts, with a fingerprint of the rule, place and detail of a violation
status: accepted
owner: Adam Dworzyński
date: 2026-12-14
---
## Context

Code hosts show the results of a check beside the code under review when the check writes them in SARIF, the format that GitHub, GitLab and Azure DevOps read. A host keeps track of each result from one commit to the next: a result it cannot match with an earlier one is shown as new, and the earlier one as fixed. If the match depends on lines, an edit above a problem makes it look new. Known violations and exempted ones fail nothing, and must not be shown as open problems, yet must stay visible with their reason. Hosts accept a result only with a place in a file.

## Decision

We write SARIF 2.1.0 with `bondstone check --format sarif`: one log with one run, whose tool is `bondstone` with the engine's version and one entry for each rule or built-in check that reports. Each result gets a partial fingerprint `bondstone/v1`, the SHA-256 of its rule, its node, or its file when it lies on no node, and its detail: the identity of a known violation, without a line. A known violation and an exempted one carry a suppression of the kind `external`, accepted, whose justification names the list of known violations, or each trailer with its commit. A result that lies in no file is placed at the first file that caused it, or else at the profile.

## Consequences

A host follows a violation through edits elsewhere and through a document that moves, and marks known and exempted ones as suppressed with their reason, as the text and the JSON do. Two violations that share a rule, a node and a detail share a fingerprint, and a host may show them as one, as the list of known violations does. A violation on the change as a whole is shown at a file, though it concerns no single one. The output follows SARIF 2.1.0 alone, the only version the hosts read.

## Alternatives

Let the host fingerprint results by their lines: an edit above a problem would show it as new, and the old one as fixed. Leave known and exempted violations out: the host would no longer show what was accepted, and why. A format of one host, such as GitHub's workflow commands: the check would know a host, and others could not read it. JUnit XML: it has no places in files and no suppressions.
