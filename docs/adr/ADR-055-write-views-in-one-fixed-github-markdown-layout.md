---
id: ADR-055
type: adr
title: Write views in one fixed GitHub Markdown layout
status: proposed
owner: Adam Dworzyński
date: 2026-12-11
---

## Context

A view is read on a code host and in an editor, and compared byte for byte, apart from line endings, by every check. Two runs, on two machines or after two edits elsewhere in the repository, must write the same bytes, or views would be stale for no reason and merge conflicts in them would never end. A component author decides what a view selects and shows: its rows, columns, links and order. How the Markdown looks could be decided by the component too, through a template, or by the engine alone.

## Decision

The engine writes every view in one layout of its own, in GitHub Flavored Markdown, which no component can change: the first line that names the view, a level-1 heading with the view's title, then a table with a header row, a nested list two spaces deep per level for a tree, or a table with a mark `x` for a matrix. Every id is a link by a path relative to the view, percent-encoded, to an item by the anchor that GitHub gives its heading. Ids sort naturally, and a value is written as it reads, with each `|` escaped. A component chooses only the keys of the view: its file, title, layout, selection, columns, links and order.

## Consequences

Every view of every component looks alike and is repeatable, so a test can compare it with a fixed text, and a stale view tells that something it shows changed. GitHub and editors that follow GitHub's anchors open an item where it is; elsewhere the link still opens its document. A component cannot add prose, a summary or a layout of its own to a view; such text belongs in a document beside it. Changing the layout is a change of the engine that makes views stale (ADR-054).

## Alternatives

Templates of components, such as Go or Mustache templates: a component could write anything, but its output would depend on the template engine, whitespace would be hard to keep repeatable, and the engine would no longer know what a view holds. HTML tables: wider choice of layout, but harder to read as text and in a diff. Anchors of every host at once: hosts differ, and no single anchor can match them all.
