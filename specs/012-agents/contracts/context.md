# Contract: bondstone context

The command line, exit statuses, the text lines and the JSON keys are those of [CMD-context](../../../docs/cli/CMD-context.md) and of REQ-AGT-001 to REQ-AGT-010. This file fixes only what they leave open, and gathers the order in which the command works. No text names a methodology: ids, types, statuses, links, fields and sections come from the configuration.

## Order of work

1. Parse the command line; no file and no `--base`: exit 3 (`context needs files or --base`, hint `Name the files at hand, or give --base to take those that the change touched since the base.`).
2. Open the repository and resolve each path given ([R3](../research.md#r3-the-paths-given)); the first path refused ends the run with exit 1 and nothing listed.
3. Load and verify the configuration (`loadVerified`); an environment error: exit 3.
4. With `--base`, find the base (`repo.FindBase`); an environment error: exit 3, even when the configuration is wrong.
5. The configuration has an error: report its diagnostics only, exit 2.
6. Read the documents, the code tags and, with a base, the base and the change. Every diagnostic of these is dropped.
7. List the files, the nodes and the rules; exit 0.

## Refusals (exit 1)

| When | Message | Hint |
| --- | --- | --- |
| outside the working tree | `<path> lies outside the working tree` | `Name files of this repository, relative to the current folder.` |
| inside a folder `.git` | `<path> lies inside a folder .git, which bondstone never reads` | `Name files of the working tree, relative to the current folder.` |
| a folder | `<path> is a folder` | `Name the files in it that are at hand, one by one.` |

`<path>` is the argument as given. In text: `bondstone context: <message>` then `Hint: <hint>` on standard error, as the editing commands refuse; in JSON, `outcome` `"violations"` and `refused` `{message, hint}`, with `base`, `files`, `nodes` and `rules` left out.

## Text

The lines of REQ-AGT-008, in this order, each ending in LF:

```text
[Compared with <ref> at <commit>.]
<file>: <change>[, code][, document <id>][, view <name>][, tags <id> at line <n>, <id> at line <n>…]
<id> <title> (<type>, <status|none>) in <file>[:<line>]: <reason>[; <reason>…]
  immutable while <status>: only <fields> may change; replace it with bondstone supersede <id> <title>
  immutable while <status>: only <fields> may change; it may no longer be edited
  next <item type>: <id> as "<heading>" in the section <section>
  next <item type>: an id of the pattern <pattern> as "<heading>" in the section <section>
  changed since the base
<rule> (<severity>): set off by <file>, <file>…
  <id> must change[, changed already]. Hint: <hint>
  Hint: <hint>
<n> nodes for <m> files; <k> diff rules ask about <j> nodes.
```

- `<fields>` are joined as `status and owner`, `a, b and c`.
- A tag that names several ids gives `<id> at line <n>` for each, in the order of the tag. A tag whose id names no node is still listed on the line of its file.
- The second `next` form is for an id that needs the item's title or fields (`id` `null`).
- `<k> diff rules ask about <j> nodes`: `<j>` counts each node named by any rule once; a count of 1 takes the singular (`1 node`, `1 file`, `1 diff rule asks`).
- With a base and no file touched, the only lines are `Compared with …` and `The change touches no file since the base.`
- The configuration's diagnostics, when there are any (warnings and infos only, since an error stops the run), come before the summary line, written as `profile check` writes them.

## JSON

The keys of REQ-AGT-009 and CMD-context, in this order: `version`, `command`, `outcome`, `diagnostics`, `summary`, `base`, `files`, `nodes`, `rules`, then `refused` or `error` when they apply. With exit status 2, `base`, `files`, `nodes` and `rules` are left out, as `explained` is for `explain`; with exit status 0, the lists are present and empty when there is nothing.

- `reasons[].reason`: `"file"`, `"tagged"`, `"document"` or `"link"`; `items` is a list of ids for `"document"`, else `null`; `link` is the key as the source writes it, `target` the id as written there.
- `immutable`: `{"status": "<status>", "fields": [...], "supersede": true|false}` or `null`.
- `next[]`: `{"type": "<full item type>", "id": "<id>"|null, "pattern": "<pattern>", "section": "<section>", "heading": "<heading>"}`.
- `rules[]`: `{"rule", "severity", "files", "require", "hint", "nodes"}`; `require` as `explain` writes it (a flow mapping read as JSON, a list when the rule has several); `hint` is the change-wide hint, or `null` when the rule names only nodes; `nodes[]` is `{"id", "changed", "hint"}`.
