# Contract: the texts of exemptions

The requirements fix when `exemption.malformed` is reported, where and with which detail, and how an exempted violation is written; the references show some texts. This file fixes the words they leave open. No text names a methodology: keys come from `exempt` in the configuration, ids from the documents.

## `exemption.malformed`

Built-in check, default `error`. One diagnostic per malformed trailer, on the change as a whole: `file`, `line`, `column`, `node` and `files` `null`, `detail` the trailer as written.

### As written

`<written>` is `<key>: <value>` with the key as the message spells it and the value with its continuation lines joined by one space; `<key>:` when the value is empty. A byte that is not part of UTF-8 is written as U+FFFD, in the message and in `detail` alike, so that every output stays UTF-8.

### Message

```text
the trailer "<written>" of commit <first 12 digits of its id> <problems>
the trailer "<written>" given with --trailer <problems>
```

`<problems>` joins the problems that apply, in this order, as a sentence does (`a`, `a and b`, `a, b and c`):

| Value | Problem |
| --- | --- |
| starts with `[` and has no `]` | `has a [ and no ]` (nothing else is judged then) |
| `[]`, or brackets with only spaces | `names no node in its brackets` |
| an empty id between commas, such as `[REQ-HAB-001, ]` | `has an empty id in its brackets` |
| an id that no node of the working tree has, once per id | `names <id> in its brackets, which is no node` |
| nothing after the brackets, or no value at all | `has no reason` |
| bytes that are not UTF-8 | `is not UTF-8` (nothing else is judged then) |

The six trailers of *Malformed trailers* of REQ-EXM-002 give, after `the trailer "…" of commit <id>`:

```text
has a [ and no ]
names no node in its brackets
has an empty id in its brackets
names REQ-HAB-009 in its brackets, which is no node
has no reason
has no reason
```

`--trailer "Spec-Impact: []"` gives `the trailer "Spec-Impact: []" given with --trailer names no node in its brackets and has no reason`.

### Hint

```text
Write the trailer as "<key>: <reason>", or as "<key>: [<ids>] <reason>" with the ids of existing nodes, and reword the commit's message, such as with git commit --amend for the last commit.
```

`<key>` is the key as the trailer writes it. No fix: no bondstone command rewords a commit.

### Explanation (`bondstone explain exemption.malformed`)

- **Fires**: In a check against a base, a trailer of a commit of the change, or one given with `--trailer`, has a key that a diff rule names under `exempt` and a value that is neither `<reason>` nor `[<ids>] <reason>`: a `[` without `]`, no id or an empty one in its brackets, an id that names no node, no reason, or bytes that are not UTF-8. It runs only in a check against a base, and not with `--no-exemptions`.
- **Why**: A typo must neither exempt a change silently nor fail to exempt it silently, so a malformed trailer exempts nothing and is an error. No waiver covers it, since a waiver would let a typo exempt a change.
- **Fix**: Write the trailer as `<key>: <reason>`, or as `<key>: [<ids>] <reason>` with the ids of existing nodes, and reword the commit's message, such as with `git commit --amend` for the last commit; a trailer given with `--trailer` is given again.

## An exempted violation

Its message, hint, fix, place, node, detail and files are those of the violation; only its severity, `suppressed` and `exemptions` change. In text, after the message:

```text
 Exempted: <written> (commit <first 12 digits>); <written> (next commit)
```

## Configuration and waivers

| Requirement | Place | Message |
| --- | --- | --- |
| REQ-CFG-022 | the value of `exempt` | `<value> is kept for resetting known violations, so no diff rule may name it under exempt` (`config.invalid`, with the hint of invalid rules) |
| REQ-CFG-035 | the waiver's entry | `waiver.invalid`: `the waiver is invalid: exemption.malformed is a check that no waiver covers, since a waiver would let a typo exempt a change` |
