---
id: CMD-update
type: command
title: update
status: experimental
summary: Pins the components that the repository takes from outside itself, or verifies that they are installed as pinned.
implements: [CAP-components, CAP-output]
---

## Synopsis

```text
bondstone update [<name>...] [--format text|json] [-C <dir>]
bondstone update --restore [--format text|json] [-C <dir>]
```

Pins every pack, bridge, adapter and preset that the configuration takes from the library installed beside the engine: writes its kind, name, version and fingerprint to `.bondstone/pins.yaml`, moves a pin whose component is now installed at another version or with other content, and removes the pin of a component that is no longer taken from the library. With names, changes only the pins of the components with those names. Writes one line per pin it changes, and the file only when a pin changed.

With `--restore`, moves nothing and writes nothing: verifies that every pinned component is installed as it is pinned, for CI before `check`. An installed library is installed by its own package manager; bondstone only verifies it.

It is the only command that moves a pin. Run it when the user decides to take a new component or version from outside the repository, and commit `.bondstone/pins.yaml` with that change. When the rest of the configuration is wrong, it reports that, as `profile check` does, and leaves the pins alone; it judges whether a waiver has expired by today's date in UTC, as `profile check` does without `--date`. It uses no network. A rewritten `pins.yaml` keeps the line endings and the byte-order mark of the file it replaces.

## Options

- `<name>...`: change only the pins of the components with these names, of any kind. A name that is neither that of a component taken from the installed library nor that of a pin is refused. Without names, every pin may change.
- `--restore`: verify the pins instead of writing them. Takes no names.
- `--format text|json`: how the result is written. `text`, the default, writes one line per changed pin and a summary for people; `json` writes one JSON object for programs, as *Machine output* describes. The same option as for every command that reports.
- `-C <dir>`: run as if bondstone had started in `<dir>`, relative to the current folder. The repository is the git working tree that holds `<dir>`. Without it, the current folder counts.

## Exit codes

- `0`: the pins are written, or were up to date; with `--restore`, every pinned component is installed as pinned.
- `1`: refused: a name that no component from the installed library and no pin has. No file changed.
- `2`: the configuration is wrong, apart from what pins resolve: at least one `config.invalid` error, or a `config.unconnected` that the presets or the profile raise to `error`. No file changed. With `--restore`, also a component from the installed library that is not pinned.
- `3`: the command could not run: the command line cannot be parsed, such as names given with `--restore`, the folder is in no git working tree, `.bondstone/profile.yaml` is missing there, the profile's `engine` range does not accept the running engine, `.bondstone/pins.yaml` cannot be written, or, with `--restore`, a pinned component is not installed as it is pinned.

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

Verify in CI that the library installed there is the pinned one, before checking:

```text
$ bondstone update --restore
Every pinned component is installed as pinned: 4 components.
$ bondstone check
```

The file it writes:

```yaml
# Written by bondstone update. Do not edit: run bondstone update.
pins:
  - kind: pack
    name: adr
    version: 1.0.0
    source: library
    fingerprint: sha256:6f1ed002ab5595859014ebf0951522d9d4d9c1d7d0f4e8a7e2b1a4d3c5e6f708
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
| `changes` | One entry per pin that changed, in the order of the text output, each with `action` (`"pinned"`, `"moved"` or `"unpinned"`), `kind`, `name`, `version` (the version pinned now, or the one that was unpinned), `previous` (for a move, the version pinned before; else `null`) and `fingerprint` (the fingerprint pinned now, or `null` when unpinned). Empty with `--restore`. |
| `pins` | The counts `pinned`, `moved`, `unpinned` and `unchanged`. With `--restore`, every verified pin counts as unchanged. |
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
      "fingerprint": "sha256:6f1ed002ab5595859014ebf0951522d9d4d9c1d7d0f4e8a7e2b1a4d3c5e6f708"
    }
  ],
  "pins": {
    "pinned": 0,
    "moved": 1,
    "unpinned": 0,
    "unchanged": 3
  }
}
```

When the command line cannot be parsed, nothing is written to standard output, and the message goes to standard error.
