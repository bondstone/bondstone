---
id: ADR-035
type: adr
title: Find code tags and their regions by lines and indentation
status: accepted
owner: Adam Dworzyński
date: 2026-12-09
---

## Context

Code says which nodes it implements with code tags: comments such as `// bondstone: REQ-HAB-001`. Each tag covers the code below it, its region. Whether a tag covers any code decides coverage: a node that needs code counts as covered only when a tag that covers code names it. Where a region ends decides tracing: a change to a line inside it touches the nodes that the tag names.

Repositories mix many languages, and some of them, such as configuration files, templates and scripts, have no parser at hand. The gate has to give the same result on every machine and in every implementation of the engine, it has to be fast enough for a commit hook on ten thousand files, and git, which shows what changed, counts lines by LF. Code is not always UTF-8; older files are often in Latin-1.

## Decision

We read lines and indentation, not languages. A tag is a line that holds nothing but indentation, comment marks from one fixed list and those the profile adds for some files, `bondstone:` and ids. A region starts at the line below the tag and ends before the next tag that is indented as deep or less, before a line that follows a blank line and is indented no deeper than the region's first line, or at the end of the file. A tag with a blank line below it covers the whole file when only blank lines and comments stand above it, and no code anywhere else. A line's indentation is the number of spaces and tabs before its first other character.

A code file is read as bytes, in any encoding that writes ASCII as ASCII. A line ends at LF; a CR before an LF belongs to the line ending, and a CR alone ends no line, as in git. A UTF-8 byte-order mark is ignored.

## Consequences

One small reader serves every language and every implementation alike, needs no parser, grammar or version of one, and is fast. Line numbers of regions are the line numbers that git compares, whatever the line endings. Files with CRLF line endings or a byte-order mark have the same tags and regions as their copies without.

The reader cannot tell a comment from the line of a string that spans several lines, so a test keeps tag text in a file that is not code. A neighbour that should not belong to a region needs a blank line or a tag of its own, and inside a block a line at the margin after a blank line, such as a preprocessor directive or a label, ends a region early. Comment marks outside the list, such as `'` or `REM`, are added by the profile. A file in UTF-16 holds no tag that the reader can see.

## Alternatives

- **A parser for each language.** Regions would follow functions and blocks exactly, but every language needs a grammar, and grammars and their versions differ between implementations and machines. Files without a parser could not be tagged at all.
- **An end mark for each region,** such as `bondstone: end`. Explicit, but noisy, and forgotten or unbalanced end marks would need checks of their own.
- **A tag covers the whole file only.** Simple, but too coarse: a change anywhere in a file would touch every node tagged in it.
- **A region runs to the next tag.** Simple too, but it takes in unrelated code after the tagged block until some other tag appears.
- **Every line ending, a CR alone included.** As documents are read; but then the lines of a region would not be the lines that git compares.
