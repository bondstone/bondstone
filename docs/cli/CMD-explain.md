---
id: CMD-explain
type: command
title: explain
status: experimental
summary: Explains what one rule, built-in check or type asks, why, and how to satisfy it, with the severity in force.
implements: [CAP-rules, CAP-configuration, CAP-adapters, CAP-components, CAP-output]
---

## Synopsis

```text
bondstone explain <name> [--format text|json] [-C <dir>]
```

First checks the configuration as `bondstone profile check` does, and stops there when it is wrong. Otherwise explains what `<name>` names:

- **A rule** of a component in use or of the profile: its full name, kind and component, its description, what it selects, which files it takes, or, for a diff rule, what sets it off, what it requires, for a diff rule the trailer key it names under `exempt`, or that it names none, its effective severity and the layer that set it, its lock, whether its violations may be recorded as known violations, and when not, what says so, its hint as written, and its fix as written.
- **A built-in check**, by its id such as `link.broken`: when it fires, why it exists and how to fix it, its default and effective severity, the layer that set it, its lock, and whether its violations may be recorded as known violations.
- **A type** of a pack or an adapter in use: its description and component, its id and place, or for an item type the type, section and heading that hold it; for the type of an adapter, the tool and the versions it was tested with, and where the title, the status and the links of the tool's files are read; its fields, sections, traits and statuses with their steps, how a node of it is written: with `bondstone new` and the keys it must be given with `--set` for a document type of a pack, by hand as a heading with the id that `bondstone context` gives and the keys of its field block for an item type, and by the tool for the type of an adapter; its roles, the links from it and to it with their meaning, and the rules whose selectors can match it, diff rules included, through what sets them off, their requirements and the links of their `linked` requirements. In text, each field and each link is on a line of its own, indented by two spaces below its heading.

A rule is named by its full name, or by its short name when no other rule and no type has it; a type as the documents of the repository name it, with its pack where the short name is ambiguous. Only reads: it needs no network, changes no file and reads no document.

## Options

- `<name>`: the rule, built-in check or type to explain. Required.
- `--format text|json`: how the result is written. `text`, the default, writes the explanation for people; `json` writes one JSON object for programs, as *Machine output* describes. The same option as for every command that reports.
- `-C <dir>`: run as if bondstone had started in `<dir>`, relative to the current folder. The repository is the git working tree that holds `<dir>`. Without it, the current folder counts.

## Exit codes

- `0`: the name was explained.
- `1`: the command refuses: `<name>` names no rule, built-in check or type, and the closest names are given, or it names more than one, and each is named by its full name.
- `2`: the configuration is wrong: at least one `config.invalid` error, which is reported instead.
- `3`: the command could not run: the command line cannot be parsed or has no `<name>`, the folder is in no git working tree, `.bondstone/profile.yaml` is missing there, the profile's `engine` range does not accept the running engine, or a pinned component is not installed or fetched as it is pinned.

## Examples

What a rule of a bridge wants, and the fix that a check offers for it:

```text
$ bondstone explain change-capability/built-activated
change-capability/built-activated: a node rule of the bridge change-capability
A change that is not finished yet delivers no planned requirement whose code is already tagged: a requirement is activated in the change that builds it.
Selects: {role: change, finished: false}
Requires: {link: delivers, all: {not: {status: planned, tagged: true}}}
Severity: warn, by default
Known violations: may be recorded by bondstone baseline
Hint: Code is tagged for {target}, which {node} delivers. Once that code does what {target} says, activate it with bondstone status {target} active, together with its capability if that is still a draft.
Fix: bondstone status {target} active
```

A rule of the profile with a fix of `init`, which is offered like any other:

```text
$ bondstone explain profile/read-first
profile/read-first: a node rule of the profile
A decision is read first.
Selects: {type: adr}
Requires: {field: date}
Severity: error, by default
Known violations: may be recorded by bondstone baseline
Hint: See what bondstone init would write, then date {node}.
Fix: bondstone init --dry-run
```

What a diff rule asks, and what sets it off:

```text
$ bondstone explain starter/living-specs-updated
starter/living-specs-updated: a diff rule of the preset starter
A change to code updates the living specs whose items are tagged in that code, so that they still say what the code does.
Set off by: {code: true}
Requires: {traced: {role: living-spec}}
Exempted by the trailer: Spec-Impact
Severity: error, by default
Known violations: never, since a diff rule concerns a change
Hint: Code tagged for {node} changed. Update {node} in this change so that it says what the code does now. If the behaviour did not change, as in a rename, a move or a reformat, ask the user whether the commit may carry the trailer "Spec-Impact: <reason>".
```

What a type asks:

```text
$ bondstone explain adr
adr: a document type of the pack adr
One decision that a later reader could not understand from the code alone: ...
Id: ADR-{n:3}
Place: docs/adr/{id}-{slug}.md
Written: with bondstone new adr <title>; its fields and links are top-level keys of its frontmatter.
Fields:
  date (date, required, default today): The day the decision was proposed.
Sections: Context, Decision, Consequences
Statuses: proposed, accepted, rejected, deprecated, superseded; new ones proposed or accepted
Steps: proposed to accepted or rejected; accepted to deprecated or superseded; deprecated to superseded
Owned. Immutable when accepted, rejected, deprecated or superseded, except status and owner. Superseded through supersedes.
Links from it:
  supersedes, to adr (inverse superseded-by, at most 1): ...
Links to it:
  supersedes, from adr (inverse superseded-by, at most 1): ...
  constrained-by, from capability (inverse constrains): ...
  decided-by, from role change (inverse decides): ...
Rules: adr/alternatives (warn), adr-capability/accepted-constrains (warn)
```

How a requirement, an item, is added:

```text
$ bondstone explain requirement
requirement: an item type of the pack capability
...
Id: REQ-{document.code}-{n:3}
Item of: capability, in the section Requirements, under headings ### {id}: {title}
Written: by hand, as a heading "### {id}: {title}" in the section Requirements of a capability, with the id that bondstone context gives; the paragraph directly below it holds "status: planned" or "status: active", and without it the status is active.
...
```

What the type of an adapter reads of a tool's files:

```text
$ bondstone explain feature
feature: a document type of the adapter speckit, for the tool spec-kit, tested with =1.4.5
One Spec Kit feature: a folder under specs/ with its spec, plan and task list, ...
Id: {n:3}-{slug}
Place: specs/{id}/spec.md, recognised by its place alone
Written: by spec-kit; bondstone reads its files and changes none of them.
Title: the first group of ^Feature Specification: (.+)$ in the first level-1 heading it matches
Status: derived: implemented when every task of tasks.md is ticked; planned when plan.md exists; specified when spec.md exists
Finished when implemented.
Links: top-level keys of the frontmatter
Roles: change
Links from it:
  decided-by, to adr (inverse decides): ...
  modifies, to capability (inverse modified-by): ...
  delivers, to requirement (inverse delivered-by): ...
  delivers-commands, to command (inverse delivered-by): ...
Links to it:
  includes, from release (inverse included-in): ...
Rules: change-adr/decided (error), change-capability/built-activated (warn), change-capability/capabilities-updated (warn), change-capability/delivered-built (error), change-capability/names-something (warn), change-cli/built-moved-on (warn), change-cli/commands-built (error), release-change/change-released (warn), starter-cli/change-recorded (warn)
```

A name that names nothing:

```text
$ bondstone explain alternative
bondstone explain: no rule, built-in check or type is named "alternative"; the closest is adr/alternatives
```

The line `Known violations:`, after the severity, says `may be recorded by bondstone baseline`, or `never, since` and why: `its declaration says known: false`, `the preset <name> locks it so`, `a diff rule concerns a change`, or `a check on <area> must always be seen`, the area being the configuration, history, exemptions, views, waivers or the list of known violations.

## Machine output

`--format json` writes one JSON object to standard output, in UTF-8, ending in LF, indented by two spaces, with its keys in the order of the table:

| Field | Meaning |
| --- | --- |
| `version` | The version of this shape, the integer `1`. A field may be added without changing it; removing or changing one raises it. |
| `command` | `"explain"`. |
| `outcome` | `"ok"`, `"violations"` (the command refused), `"configuration"` or `"environment"`, matching the exit statuses 0 to 3. |
| `diagnostics` | The problems of the configuration, as `profile check` gives them; an empty list when it is valid. |
| `summary` | The counts `errors`, `warnings` and `infos` of `diagnostics`. |
| `explained` | Only with exit status 0. `what` is `"rule"`, `"check"` or `"type"`, and `name` its full name. A rule adds `kind`, `component`, `description`, `select` (or `files` or `on`, as written), `require` (as written), `severity`, `default`, `set-by`, `locked` and `known` as `rules` gives them, `hint` (or `null`), `fix` (as written, or `null`) and `exempt` (the trailer key of a diff rule, or `null`). A check adds `fires`, `why`, `how`, `severity`, `default`, `set-by`, `locked` and `known`. A type adds `component`, `description`, `id`, `path` or `item-of`, `section` and `heading`, `written` (`by`: `"new"`, `"hand"` or `"tool"`; `set`: the keys that `new` must be given, or `null`; `keys`: the keys of an item's field block, or `null`; `tool`: the tool's name, or `null`), `fields`, `sections`, `traits`, `roles`, `links-from`, `links-to` and `rules` (full names); the type of an adapter also adds `tool`, with `name` and `tested`, and `title`, `status` and `links` as the adapter writes them, or `null`. |
| `refused` | Only when the command refused: `message`, and `names`, the full names that are closest or that `<name>` could mean. |
| `error` | Only when the outcome is `"environment"`: `message` and `hint`. |

```json
{
  "version": 1,
  "command": "explain",
  "outcome": "ok",
  "diagnostics": [],
  "summary": {
    "errors": 0,
    "warnings": 0,
    "infos": 0
  },
  "explained": {
    "what": "check",
    "name": "link.broken",
    "fires": "A link names an id that no node has.",
    "why": "Links join the nodes into one graph, which rules, views and code tags follow; a link that leads nowhere or to the wrong node misleads.",
    "how": "Write the id of an existing node, never a path, or remove the target.",
    "severity": "warn",
    "default": "error",
    "set-by": {
      "layer": "profile"
    },
    "locked": null,
    "known": true
  }
}
```

When the command line cannot be parsed, nothing is written to standard output, and the message goes to standard error.
