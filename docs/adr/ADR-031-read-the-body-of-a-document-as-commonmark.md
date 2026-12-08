---
id: ADR-031
type: adr
title: Read the body of a document as CommonMark
status: proposed
owner: Adam Dworzyński
date: 2026-12-08
---

## Context

Several checks look into the Markdown body of a document: a required section is a level-2 heading, an item is a heading in that section, an item's field block is the first paragraph below its heading, a placeholder runs from `{{` to `}}`, and a derived status counts the tasks of a file. Each of them must leave out what sits in a code block or in inline code, so that a document can show an example of a heading, a placeholder or a task without being checked as one.

Markdown has many readers that disagree at the edges: whether `~~~` opens a code block, whether a line indented by four spaces is code, whether a `#` inside a block quote or a list item is a heading, where a paragraph ends. The gate must give the same result on every machine and in every implementation, and what it counts as a heading should be what a reader sees as one where the document is rendered.

## Decision

We read the body of a document, and every other Markdown file a check reads, as the CommonMark specification says. What is a heading, a paragraph, a code block (fenced or indented), an HTML block and inline code follows from it. A heading counts for sections and items only at the top level of the body, not inside a block quote, a list item or an HTML block; a placeholder or a task line counts only outside code blocks and inline code.

## Consequences

The rules are those of a published specification with a test suite, so two implementations, or two versions of one, can be compared against it, and the documents are read as the code hosts that render them show them: the extensions of GitHub Flavored Markdown, such as tables and task lists, change nothing about headings, code blocks or inline code. The engine needs a CommonMark parser that reports the line and column of each block, or one of its own, and it must not add the extensions of a parser that does more. A heading that an author indents by four spaces, or puts in a list, is not a section or an item, and is reported as missing where one is required.

## Alternatives

A scanner of lines that knows only fenced code blocks: simpler, but it reads indented code, HTML blocks and headings inside lists differently from every renderer, so a document could pass while it shows something else, or the other way round. GitHub Flavored Markdown as the reference: for headings, code and inline code it reads the same as CommonMark, and naming it would tie the format to one code host.
