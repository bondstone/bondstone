---
id: ADR-057
type: adr
title: Refuse an edit that would add an error, judged by checking the result before writing
status: accepted
owner: Adam Dworzyński
date: 2026-12-11
---

## Context

The editing commands, `new`, `status`, `supersede` and `waive`, write the parts of documents and of the profile that the check judges mechanically: ids, places, statuses, links and waivers. An agent runs them, often as the fix that a check offers, without reading what they will do. Whatever a command writes must therefore not break the check: either the result passes as well as the repository did before, or nothing changes and the command says why. Most of what can go wrong is not known to the command itself. A capability may not become active without requirements, an active requirement may not stay in a draft capability, and a decision may not be accepted with a placeholder left in it; these are rules of packs and bridges, and a repository adds its own. Errors that were there before the command ran must not stop it either, so that several problems can be fixed one by one, and a command must work in the middle of a change, when only a check against a base could judge the change as a whole.

## Decision

We check the result before writing it. An editing command makes its edits in memory, regenerates there the views that the edit made stale, and runs on that state every check that `bondstone check` runs without a base, with the same configuration, severities, waivers and date. It compares the errors with those of the repository as it stands, each identified by its rule, its node, its file and its detail, and counted, never by line or message, since an edit moves lines. When the result has an error that the repository did not have, other than a placeholder in a document that the command creates, the command refuses, writes nothing, and lists the diagnostics that the edit would add. Otherwise it writes, and lists the warnings that the edit adds. Checks that need a base, and diff rules, are left to the check against a base.

## Consequences

Every rule of every component in use protects every editing command, with no list of preconditions in the commands to keep in step with the rules. A refusal shows the diagnostics, with their hints, so an agent learns what to do first, such as activating a capability before its requirement. A command costs one more check, which is fast enough for a commit hook. An error that an edit only moves, such as a broken link that is now written in another document, counts as added, since it lies on another node; an edit that changes the detail of an existing error is refused too. A command can never make a repository fail a check without a base that passed before, apart from the placeholders it leaves to be filled in.

## Alternatives

- **Preconditions in each command**, such as "a capability with no requirement cannot become active": each rule of a pack or of the repository would need a copy in the engine, which knows no method, and a repository's own rules would not count.
- **Checking only the nodes that the command edits:** misses errors on other nodes, such as an item that an edit of its document's status leaves in the wrong status, or a decision that a moved link no longer names.
- **Writing, checking and restoring the files when the check fails:** leaves files touched, and a crash between the two leaves the repository half edited.
- **Never refusing, and leaving the errors to the next check:** a fix that an agent runs without reading could then make the check fail in a new way, and following one hint would run into another rule.
