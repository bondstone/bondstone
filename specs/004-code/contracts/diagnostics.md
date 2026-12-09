# Contract: the diagnostics of code

The reference is `docs/cli/CMD-check.md`; the behaviour is that of the requirements the feature delivers. `check` gets no new option, no new output field and no new exit status: a code check is one more diagnostic in the list. This file adds only the texts and places that those leave to the implementation. Where it and the reference differ, the reference wins and this file is corrected. The two texts that the reference's example already shows are copied from it exactly.

## The five checks

`<id>` is an id as the tag writes it, `<ids>` the tag's ids joined by `, `, `<type>` a type's name, `<status>` a node's status. Every message ends without a full stop and every hint with one. `fix` is always `null`.

| Check | Default | Place | `node` | `detail` | Message | Hint |
| --- | --- | --- | --- | --- | --- | --- |
| `code.unknown-node` | error | code file, tag line, column of the id | `null` | `<id>` | `the tag names <id>, which is no node` | `Write the id of an existing node in the tag, or remove <id> from it.` |
| `code.not-traceable` | error | as above | `null` | `<id>` | `the tag names <id>, whose type <type> is not code-traceable` | `Tag code only for nodes of a code-traceable type; remove <id> from the tag.` |
| `code.retired` | warn | as above | `null` | `<id>` | `the tag names <id>, which is <status> and no longer needs code` | `Remove <id> from the tag, and remove the code it covers if nothing else needs it.` |
| `code.empty-region` | warn | code file, tag line, column of `bondstone:` | `null` | `<ids>` | `the tag of <ids> covers no code` | `Put the tag directly above the code it names, with no blank line between them, or, to cover the whole file, above everything but comments, followed by a blank line.` |
| `code.uncovered` | the type's `severity`, else warn | the document without a line, or the item's heading | the node's id | `null` | `<id> is <status>, which needs code, and no tag that covers code names it`; for a node without a status, `<id> needs code, and no tag that covers code names it` | `Tag the code that implements <id> with a comment line "bondstone: <id>" directly above it; a file is read for tags only when code.include in the profile names it.` followed, when the type lists `needs-code`, by ` If <id> is not built yet, give it a status that needs no code.` |

## Order

Diagnostics are sorted as every other: by file, line, column, rule and message. A tag with several ids gives one diagnostic per id that fails, in column order; a tag that covers no code and names an unknown id gives both.

## Explanations

Each of the five has an entry in the engine's list of checks, with when it fires, why it exists and how to fix it. That of `code.uncovered` says, in when it fires, that its default severity is the one that the node's type gives under `code-traceable`, and `warn` when the type gives none.
