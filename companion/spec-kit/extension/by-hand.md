# Bondstone by hand

The bondstone commands read this file. Of the `bondstone` commands, only `bondstone profile check`, `bondstone check`, `bondstone rules`, `bondstone explain`, `bondstone pack test`, `bondstone packs` and `bondstone update` exist yet: the first checks the configuration, the profile, the presets it extends and the packs, bridges and adapters they name; the second checks that too, and then the documents and the code tags, and runs the node and existence rules of the profile, its presets, packs and bridges, offering a fix where a command of this engine resolves a violation; with `--base`, it also compares the repository with the commit where the work left the target branch, or with `--base=<rev>`: a new node starts in a status that `new` allows, a status moves only along `steps`, a node deleted before its lifecycle ends is a warning, an immutable document and the files its derived status reads change only in the fields its type allows, and a node whose base the current configuration cannot read is listed as info; with a base it also runs the diff rules of the profile, its presets, packs and bridges on the change: files and nodes that changed set a rule off, and it asks that nodes changed or exist, that a node named by a changed node changed too, or that every document traced from the changed code changed, the violation lying on that node or on the change as a whole (`change`, with the files that set the rule off under `files`); it reads the trailers of the commits of the change, exempts the diff rules that opt in to their key, lists each exempted violation as info with its trailers and commits, and reports a malformed trailer as `exemption.malformed`; `--trailer` gives it the trailer of the commit not made yet, and `--no-exemptions` has it read none; where the profile names an adapter, it also reads the files of another tool through it, such as Spec Kit features through `speckit`, and checks their id, title, status and links with the rules of the bridges on the role `change`, and nothing else of them; `bondstone rules` lists every rule and built-in check with the severity in force; `bondstone explain` says what a rule, a type or a built-in check asks, and explains the type of an adapter, such as `feature`, as well; `bondstone pack test` runs every fixture of packs, bridges, adapters and presets, those with a base and their diff rules included, the message of such a fixture exempting as that of a commit does, and skips none; `bondstone packs` lists the components that are available and in use, adapters included; `bondstone update` pins them, adapters included. Each other step below says what its command will do and how to do it by hand until then. When a command exists, this file says so, and the command is used instead.

## Where things are

- **The profile** is `.bondstone/profile.yaml`; only this file counts. It names the components it uses under `packs`, `bridges`, `adapters` and `extends` (presets, whose components and rules count as well), and adds rules, severities and waivers of its own. `target` is the target branch.
- **A component** named `x` is the folder `.bondstone/packs/x/` (or `bridges`, `adapters`, `presets`) in the repository, else in the library it comes from. Its manifest is `pack.yaml`, `bridge.yaml`, `adapter.yaml` or `preset.yaml`. A component from the installed library is pinned in `.bondstone/pins.yaml`, which only `bondstone update` writes; `bondstone packs` lists what is available, what is in use and whether its pin holds.
- **A type** is declared in a pack or an adapter: its `description` says when to write one, `id` and `path` give the id and the place, then `fields`, `sections` and `traits`. A pack's template for type `t` is the file `t.md` in the `templates` folder of the pack. A type of an adapter has `path`, `id`, `title`, `status`, `links` and at most the traits `lifecycle`, `derived-status`, `finished` and `indexed`, and no fields, sections or template: its file is found by its place alone, whatever it states, and bondstone reads only its id, title, status and links.
- **A link** is declared in a pack or a bridge, with `from`, `to` and an `inverse`. A `{role: change}` end means any type that a bridge or adapter gives that role, such as a bug or a Spec Kit feature.
- **A rule** has `select` (the nodes it asks something of), `require`, a `severity` (error unless it says otherwise; the profile and presets may change it under `severities`) and a `hint`, which says how to satisfy it.
- **A pack is used** when the profile, or a preset it extends, names it. A bondstone command whose pack is not used says so and stops.
- **The profile reads a change** when a component it uses gives the change's type the role `change`: a Spec Kit feature only through the `speckit` adapter, a bug through the `bug` pack with the `bug-capability` bridge. Only then is the change a node. An id of a change that the profile does not read names no node, so it is a broken link: list it nowhere, not even in a release.

## Steps

| Step | Later | By hand, until then |
| --- | --- | --- |
| What to read before editing | `bondstone context <files>` | The documents among the files; the nodes whose ids the code tags in the files name (`bondstone: <ids>` comments); the documents of those items; everything one link away in either direction. A document that is immutable at the target branch must be superseded, not edited. |
| What a type or a rule asks | `bondstone explain <name>`, which exists | Nothing by hand: it says what a rule, a type or a built-in check asks, for this configuration, with the links from and to a type and the rules that concern it. `bondstone explain feature` says what a Spec Kit feature reads, where the profile names `speckit`, and which links its spec may have. |
| List the rules in force | `bondstone rules`, which exists | Nothing by hand: it lists every rule and built-in check with its kind, effective severity, the layer that set it and its lock. |
| Test a component | `bondstone pack test`, which exists | Run it after changing a pack, bridge, adapter or preset in `.bondstone/`: it runs the fixtures of each component there, or of the folders given, and says which pass. Fixtures with a base run too, with their diff rules, and the trailers of their message exempt as those of a commit do. |
| Create a document | `bondstone new <type>` | See *New document*. |
| Add an item | by hand | A heading in the item type's `section`, as its `heading` pattern says, such as `### REQ-REM-003: Snooze a reminder`. The id is the next one: after the highest in use in the repository with the same prefix, removed items included; ids are never reused. Its status goes in the first line below the heading, `status: planned`; without it the item has the type's `default` status. |
| Change a status | `bondstone status <id> <status>` | Only to a status that `steps` allows from the current one. Never in a file of another tool, such as a Spec Kit spec: its status is derived from its files. |
| Replace a document | `bondstone supersede <id>` | Create the successor as a new document, with the replaced id under the supersedable link (`supersedes` for decisions). Give the old one the superseded status. Move every link to the old id over to the successor, except in finished nodes, immutable documents and files of other tools, which keep it as history. |
| Write views | `bondstone gen` | Write no view. A file whose first line says that bondstone generated it is never edited. |
| List the components | `bondstone packs`, which exists | It changes nothing: run it to see what a profile could extend or name, and which copy of a component is in use. |
| Pin components | `bondstone update`, which exists | Only when the user agrees: it pins what the repository takes from the installed library, and moves a pin when a newer or changed component is installed. Never run it to make a check pass. |
| Verify the pins | `bondstone update --restore`, which exists | It moves nothing: it verifies that the installed library is the one pinned, as CI does before `bondstone check`. |
| Check the configuration | `bondstone profile check`, which exists; `bondstone check` runs it too | Nothing by hand: run it after any change under `.bondstone/`, and follow its hints until it reports nothing. |
| Check | `bondstone check --base`, which exists, runs the diff rules and reads trailers | Nothing by hand but agreeing to a trailer: see *Check*. |

## New document

1. The id from the type's `id` pattern: `{n:3}` is the next number after the highest in use for that type, with at least three digits; `{slug}` is the title in lowercase ASCII letters and digits, joined by `-`; `{field}` is that field's value.
2. The place from `path`, with `{id}` filled in.
3. Frontmatter, in this order: `id`, `type`, `title`; `status` when the type has a lifecycle: the first of its statuses, or one that `new` allows; `owner` when it is owned: the one given, else `git config user.name`; then its fields in the order they are declared, with their `default` (`today` is today's date, `YYYY-MM-DD`), and the links that are given. A required field or link that is not given: ask for it.
4. The body is the pack's template. Replace each placeholder, `{{ … }}`, with what it asks for. A placeholder left is a warning in the first status and an error after it.

## What traits ask

| Trait | What it asks |
| --- | --- |
| `lifecycle` | `status` is one of `statuses`; a new node starts in one that `new` allows; it moves only along `steps`. |
| `owned` | A required `owner`: who answers for the document. |
| `immutable` | In the listed `statuses`, nothing but the listed `fields` (by default only `status`) may change any more, compared with the target branch. Change it with a successor instead. |
| `supersedable` | A successor names the document it replaces under `link`; the replaced one gets `status`. |
| `finished` | In these statuses the work is finished; rules about finished changes apply. |
| `code-traceable` | In `needs-code` statuses, code is tagged for the node; in `retired` statuses, no code is. |
| `derived-status` | The status follows from the files and is never written. |

## Links, tags and trailers

- A link is a top-level frontmatter key named after the link, with one id or a list of ids, `[A, B]`, written only in the source node and never under the inverse name. Links are ids, never paths.
- A code tag is a comment line directly above the code that implements a node, with no blank line between them: `# bondstone: REQ-REM-001, REQ-REM-002`, with the comment marks of the language. To cover the whole file, it stands above everything but comments and is followed by a blank line. A tag is read only in the files that `code.include` in the profile names.
- A diff rule that names `exempt: Spec-Impact` is exempted by a trailer in the last paragraph of a commit message. `Spec-Impact: <reason>` exempts what only commits that carry such a trailer changed. `Spec-Impact: [<ids>] <reason>` exempts the violations on those nodes, and on the items of a document it names, for the whole change. A malformed trailer is an error and exempts nothing.

## Check

First run `bondstone check --base` where the `bondstone` command is available, and follow its hints until it reports nothing. It checks the configuration and every document: types, places, ids, fields, sections, placeholders, items, links and supersession, and the code tags of the files that `code` in the profile names: ids that name no node, nodes that are not code-traceable or retired, tags that cover no code, and nodes whose status needs code and that no tag names; it runs every node and existence rule of the profile, its presets, packs and bridges, at the severity that the presets and the profile give each rule and check, without what a valid waiver drops, and it reports waivers that are invalid, expired or unused. Against its base it also checks that a new node starts in a status that `new` allows, that a status moved along `steps`, that no node was deleted before its lifecycle ended, and that an immutable document, with the files its derived status reads, changed only in the fields it allows; and it runs the diff rules on the change, so follow their hints too. When a violation offers a fix (` Fix:` in text, `fix` in JSON), run it instead of editing by hand, since a fix never adds a waiver, moves a pin or records known violations; when a hint is not enough, run `bondstone explain <rule>`. When it stops with an environment error about pins, report it and ask the user before running `bondstone update`. Where the profile names `speckit`, it checks each feature's spec too: the links in its frontmatter, its id from the folder's name, its title from its heading and its status from its files; what it reports about a feature is fixed in the spec with Spec Kit, never with a bondstone command. Without the command, check these by hand, for each document this change touched and each node one link away:

- its frontmatter: `id`, `type`, `title`, the type's required fields and their values, no unknown key, its place and id as the type says;
- its required sections, not empty, and no placeholder left;
- every link: the target exists and has the type the link allows.

Nothing stays by hand for an exemption. When the user agrees that a change needs no edit of a spec, run `bondstone check --base --trailer "<trailer>"` before the commit exists, see the violation listed as info, and report the trailer that the commit must carry. Never add a trailer that the user has not agreed to.

When `bondstone check --base` stops because the target branch has no copy to compare with, or no commit in common, report it, run `bondstone check`, and compare by hand as before: `git merge-base HEAD <target>` is the base, `git diff <base>` shows the change, and `git show <base>:<file>` shows a document as it was. For each document this change touched, and each node one link away, a new node starts in a status that `new` allows, a changed status moved along `steps`, and an immutable document changed only in the fields it allows; and see every diff rule that the change sets off, unless the commit carries a trailer that the user agreed to, which is then honoured by hand.

Report each violation as a check would: place, severity, rule and hint. Fix each one as its hint says, and check again until nothing is left but what the user agreed to exempt.

## Always

- Never weaken the configuration to make a check pass, by a severity or a waiver: ask the user instead.
- Never move a pin: never run `bondstone update` without the user. `bondstone update --restore` moves nothing. Never add a known violation.
- Never accept a decision, make a command stable or add a trailer unless the user agrees.
- Never edit code in design, decide, cli or release, except a version number in release.
