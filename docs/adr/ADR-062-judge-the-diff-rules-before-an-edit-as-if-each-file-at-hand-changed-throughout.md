---
id: ADR-062
type: adr
title: Judge the diff rules before an edit as if each file at hand changed throughout
status: proposed
owner: Adam Dworzyński
date: 2026-12-14
---

## Context

Before an agent edits files, `bondstone context` says which diff rules the change will set off and which documents those rules will ask to change, so that the agent updates them in the same change instead of learning it from a failed check. A check against a base knows which lines a change added or removed, and traces a modified code file only through the tags whose regions those lines touch. Before the edit no line has changed yet, and the files at hand may not exist yet. The answer must not depend on guesses about what the agent will write, and an agent must be able to repeat it.

## Decision

`bondstone context` judges the diff rules as if each file at hand changed throughout: a file that exists counts as modified, one that does not exist yet as added, and, with a base, one that the change deleted as deleted. Every tag of a code file at hand traces the nodes it names, as for a file that is added or deleted, and a document at hand counts as a changed node. Every other file counts as unchanged. With a base and no files given, the files at hand are those that the change added, modified or deleted since the base, judged in the same way. A document that already changed since the base is marked so.

## Consequences

The answer is deterministic and needs no description of the edit, only the files. It can ask more than the check will: a document traced from a tag whose region the edit does not touch is listed although the check would not ask about it. An agent that reads the list updates at most a document too many, never one too few for the files it named. The check against the base remains the judge.

## Alternatives

Asking for line ranges of the edit: agents rarely know them before they write, and a range that turns out wrong gives an answer that misleads. Tracing nothing until the change exists: the agent learns which documents must change only from a failed check. Listing every document traced from any tag in the repository: far more than the files at hand concern.
