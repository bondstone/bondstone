---
id: CMD-update
type: command
title: update
status: experimental
summary: Fetches the git sources and pins them and the components that the repository takes from outside itself, or fetches and verifies what is pinned.
implements: [CAP-components, CAP-output]
---

## Synopsis

```text
bondstone update [<name>...] [--format text|json] [-C <dir>]
bondstone update --restore [--format text|json] [-C <dir>]
```

Fetches every git source that the profile and its presets list under `sources`, with git, into the repository's git folder, outside the working tree, and pins it at the commit that its ref names now. Then pins every pack, bridge, adapter and preset that the configuration takes from a git source or from the library installed beside the engine: writes its kind, name, version, place and fingerprint to `.bondstone/pins.yaml`, moves a pin whose source now names another commit, or whose component is now found at another version, with other content or in another place, and removes the pin of a component that is no longer taken from outside the repository and of a source that nothing lists any more. With names, changes only the pins of the components with those names; a git source moves as a whole, so a name of a component taken from one moves that source and every component taken from it. Writes one line per pin it changes, and the file only when a pin changed.

With `--restore`, moves nothing: fetches the pinned commit of each git source that this clone has not fetched yet, even when its ref has moved on since, and verifies that every pinned component is there as it is pinned, for CI and a new clone before `check`. When everything pinned is there, it fetches nothing. An installed library is installed by its own package manager; bondstone only verifies it.

It is the only command that moves a pin, and the only one that uses the network, only to fetch git sources. Run it when the user decides to take a new component, version or commit from outside the repository, and commit `.bondstone/pins.yaml` with that change. git runs without a terminal and never asks for credentials: it uses those it already has, such as a credential helper or an ssh agent. A user name or password in a source's URL is never shown or written to `pins.yaml`. When the rest of the configuration is wrong, also in a component of a git source, it reports that, as `profile check` does, and leaves the pins alone; it judges whether a waiver has expired by today's date in UTC, as `profile check` does without `--date`. Files of a git source are read from git's objects, never checked out, so git's line-ending conversion never changes a fingerprint. A rewritten `pins.yaml` keeps the line endings and the byte-order mark of the file it replaces.

## Options

- `<name>...`: change only the pins of the components with these names, of any kind, and of the git sources they are taken from, with every other component of those sources. A name that is neither that of a component taken from outside the repository nor that of a pin is refused. Without names, every pin may change.
- `--restore`: fetch what is pinned and not fetched yet, and verify the pins, instead of writing them. Takes no names.
- `--format text|json`: how the result is written. `text`, the default, writes one line per changed pin and a summary for people; `json` writes one JSON object for programs, as *Machine output* describes. The same option as for every command that reports.
- `-C <dir>`: run as if bondstone had started in `<dir>`, relative to the current folder. The repository is the git working tree that holds `<dir>`. Without it, the current folder counts.

## Exit codes

- `0`: the pins are written, or were up to date; with `--restore`, every pinned component is installed or fetched as pinned.
- `1`: refused: a name that no component from outside the repository and no pin has. No file changed.
- `2`: the configuration is wrong, apart from what pins resolve: at least one `config.invalid` error, also in a component of a git source, or a `config.unconnected` that the presets or the profile raise to `error`. No pin changed. With `--restore`, also a git source, or a component from a git source or the installed library, that is not pinned.
- `3`: the command could not run: the command line cannot be parsed, such as names given with `--restore`, the folder is in no git working tree, `.bondstone/profile.yaml` is missing there, the profile's `engine` range does not accept the running engine, `.bondstone/pins.yaml` cannot be written, a git source cannot be fetched or its ref names no tag, branch or commit of it; with `--restore`, a pinned commit cannot be fetched, or a pinned component is not installed or fetched as it is pinned.

When several hold, the highest number wins.

## Examples

Pin what a new profile takes from the library:

```text
$ bondstone update
pinned pack adr 1.0.0
pinned pack capability 1.0.0
pinned bridge adr-capability 1.0.0
pinned preset starter 1.0.0
Pins: 4 pinned, 0 moved, 0 unpinned, 0 unchanged.
```

Pin a repository that also takes an adapter from the library; the lines, and the entries of `.bondstone/pins.yaml`, stand by kind, packs, then bridges, then adapters, then presets, and by name within a kind:

```text
$ bondstone update
pinned pack adr 1.0.0
pinned pack capability 1.0.0
pinned bridge adr-capability 1.0.0
pinned adapter speckit 1.0.0
pinned preset starter 1.0.0
Pins: 5 pinned, 0 moved, 0 unpinned, 0 unchanged.
```

Move the pins after a newer library was installed, once the user agreed to take it:

```text
$ bondstone update
moved pack adr 1.0.0 -> 1.1.0
moved preset starter 1.0.0, content changed
Pins: 0 pinned, 2 moved, 0 unpinned, 2 unchanged.
```

Take a team's preset from a git repository at its tag `v1`; the sources' lines come first, and a last line counts their pins:

```text
$ bondstone update
pinned source https://example.com/team.git@v1 at 3f9c2a71b0de
pinned pack decisions 1.2.0
pinned preset team 1.2.0
Pins: 2 pinned, 0 moved, 0 unpinned, 0 unchanged.
Sources: 1 pinned, 0 moved, 0 unpinned, 0 unchanged.
```

Move a source whose branch moved on, and a component that the repository now takes from it instead of the library:

```text
$ bondstone update
moved source https://example.com/team.git@main 3f9c2a71b0de -> 8d04e6b5c217
moved pack adr 1.0.0 -> 1.1.0, now from https://example.com/team.git@main
moved preset team 1.2.0, content changed
Pins: 0 pinned, 2 moved, 0 unpinned, 1 unchanged.
Sources: 0 pinned, 1 moved, 0 unpinned, 0 unchanged.
```

Restore in CI, or in a new clone, what is pinned, and verify it, before checking:

```text
$ bondstone update --restore
fetched https://example.com/team.git@v1 3f9c2a71b0de
Every pinned component is installed as pinned: 6 components.
$ bondstone check
```

A source is named by its URL without user info, `@` and its ref, followed by `:` and its `path` when it has one, and a commit by its first 12 digits.

The file it writes, with a git source; a component from the library has `source: library` and neither `git` nor `ref`, and `sources` is left out when nothing comes from git:

```yaml
# Written by bondstone update. Do not edit: run bondstone update.
pins:
  - kind: pack
    name: adr
    version: 1.0.0
    source: library
    fingerprint: sha256:6f1ed002ab5595859014ebf0951522d9d4d9c1d7d0f4e8a7e2b1a4d3c5e6f708
  - kind: preset
    name: team
    version: 1.2.0
    source: git
    git: https://example.com/team.git
    ref: v1
    path: bondstone
    fingerprint: sha256:0b7d4c1e9a3f5e2d8c6b4a29170f3e5d7c9b1a3e5f7092b4d6e8f0a1c3e5b7d9
sources:
  - git: https://example.com/team.git
    ref: v1
    path: bondstone
    commit: 3f9c2a71b0de4c58a9e1f27d6b30c8e5f4a7192d
```

## Machine output

`--format json` writes one JSON object to standard output, in UTF-8, ending in LF, indented by two spaces, with its keys in the order of the table:

| Field | Meaning |
| --- | --- |
| `version` | The version of this shape, the integer `1`. A field may be added without changing it; removing or changing one raises it. |
| `command` | `"update"`. |
| `outcome` | `"ok"`, `"violations"` (a name was refused), `"configuration"` or `"environment"`, matching the exit statuses 0 to 3. |
| `diagnostics` | The problems of the configuration that stop the update, as `profile check` writes them; else an empty list. |
| `summary` | The counts `errors`, `warnings` and `infos`. |
| `changes` | One entry per pin of a component that changed, in the order of the text output, each with `action` (`"pinned"`, `"moved"` or `"unpinned"`), `kind`, `name`, `version` (the version pinned now, or the one that was unpinned), `previous` (for a move, the version pinned before; else `null`), `fingerprint` (the fingerprint pinned now, or `null` when unpinned), `source` (`"library"` or `"git"`, where it is pinned from now, or was when unpinned), `git`, `ref` and `path` (of that git source, each `null` for the library, and `path` `null` when the source has none) and `moved-from` (for a move whose place changed, `"library"` or the source named as in text; else `null`). Empty with `--restore`. |
| `pins` | The counts `pinned`, `moved`, `unpinned` and `unchanged`. With `--restore`, every verified pin counts as unchanged. |
| `source-changes` | One entry per pin of a git source that changed, in the order of the text output, each with `action`, `git`, `ref`, `path` (or `null`), `commit` (the full id pinned now, or `null` when unpinned) and `previous` (for a move, the full id pinned before; else `null`). Empty with `--restore`. |
| `sources` | The counts `pinned`, `moved`, `unpinned` and `unchanged` of the pins of git sources. With `--restore`, every verified source counts as unchanged. |
| `fetched` | With `--restore`, one entry per pinned commit that it fetched, each with `git`, `ref`, `path` (or `null`) and `commit`; else an empty list. |
| `refused` | Only when the outcome is `"violations"`: `message` and `hint`. |
| `error` | Only when the outcome is `"environment"`: `message` and `hint`. |

```json
{
  "version": 1,
  "command": "update",
  "outcome": "ok",
  "diagnostics": [],
  "summary": {
    "errors": 0,
    "warnings": 0,
    "infos": 0
  },
  "changes": [
    {
      "action": "moved",
      "kind": "pack",
      "name": "adr",
      "version": "1.1.0",
      "previous": "1.0.0",
      "fingerprint": "sha256:6f1ed002ab5595859014ebf0951522d9d4d9c1d7d0f4e8a7e2b1a4d3c5e6f708",
      "source": "library",
      "git": null,
      "ref": null,
      "path": null,
      "moved-from": null
    }
  ],
  "pins": {
    "pinned": 0,
    "moved": 1,
    "unpinned": 0,
    "unchanged": 3
  },
  "source-changes": [],
  "sources": {
    "pinned": 0,
    "moved": 0,
    "unpinned": 0,
    "unchanged": 0
  },
  "fetched": []
}
```

When the command line cannot be parsed, nothing is written to standard output, and the message goes to standard error.
