---
id: ADR-073
type: adr
title: Draw the graph as a Mermaid flowchart
status: accepted
owner: Adam Dworzyński
date: 2026-12-15
---
## Context

People want to see how the nodes of a repository hang together: which decisions constrain a capability, which requirements it holds, which features changed it and which code files implement them. The export of the graph as data serves programs, but a person needs a picture, and it should show where they already read the documents, in the code host and in Markdown previews, without installing anything. The picture is written to standard output and read once; it is not a view that the repository commits. Ids such as `REQ-HAB-001` or `001-snooze-reminder`, and titles with quotes, `#` or angle brackets, hold characters that a diagram language may read as its own syntax.

## Decision

We draw the graph as a Mermaid flowchart, `bondstone graph --format mermaid`, and as no other diagram language. Each node gets a key from its place in the natural order of ids, `n1`, `n2` and so on, and its id, title, type and status are shown only in its label, in double quotes, where `#`, `"`, `<` and `>` are written as Mermaid's entity codes; a target that names no node and a code file get keys of their own in the same way. A link is an arrow labelled with its name, an item hangs from its document by a dotted line, and a code file points to the nodes its tags name by a dotted arrow.

## Consequences

The diagram renders as it is in a Markdown code block on GitHub, GitLab and in most editors, and is plain text that a reviewer can read and compare. Since keys follow the order of ids, adding a node renumbers the keys after it, so two diagrams of different commits differ in more lines than the change; the diagram is not committed, so this costs little. Mermaid lays out large graphs poorly, which is why `graph` can export only the part around given nodes. A team that wants another language converts the JSON export.

## Alternatives

Graphviz DOT: lays out large graphs better, but no code host renders it, so a person needs a tool to see it. Both Mermaid and DOT: two formats to keep stable for one purpose. PlantUML: needs Java or a server to render. Keys made from the ids, with the characters Mermaid cannot take replaced: two ids could give the same key, and the rule of replacement would itself have to be kept stable. A view of the whole graph that `bondstone gen` writes: a repository of hundreds of nodes gives a picture that nobody can read, and every change of a document would make the view stale.
