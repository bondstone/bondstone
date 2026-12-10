---
id: CMD-packs
type: command
title: packs
status: experimental
summary: Lists the packs, bridges, adapters and presets that are available, in the repository and in the installed library, and which of them are in use.
implements: [CAP-components, CAP-output]
---

## Synopsis

```text
bondstone packs [--format text|json] [-C <dir>]
```

Says which library is installed beside the engine, then lists every pack, bridge, adapter and preset in the repository's `.bondstone/packs/`, `.bondstone/bridges/`, `.bondstone/adapters/` and `.bondstone/presets/` and in the installed library, one line per copy: its kind, name, version, where it lies, and whether it is in use. For a copy in use from the library, it also says whether its pin in `.bondstone/pins.yaml` holds.

It is for finding out what a profile could extend or name, and which copy of a component a repository takes. It reports no problem of the configuration, which `profile check` does, needs no network and changes no file.

## Options

- `--format text|json`: how the result is written. `text`, the default, writes one line per component for people; `json` writes one JSON object for programs, as *Machine output* describes. The same option as for every command that reports.
- `-C <dir>`: run as if bondstone had started in `<dir>`, relative to the current folder. The repository is the git working tree that holds `<dir>`. Without it, the current folder counts.

## Exit codes

- `0`: the list was written, whatever it shows, also when the configuration has errors or a pin does not hold.
- `3`: the command could not run: the command line cannot be parsed, the folder is in no git working tree, `.bondstone/profile.yaml` is missing there, or the profile's `engine` range does not accept the running engine.

## Examples

See what a repository takes, and what else the library offers:

```text
$ bondstone packs
Library: /home/sam/.local/share/bondstone/library
pack     adr                  1.0.0  library     in use, pinned
pack     bug                  1.0.0  library     available
pack     capability           1.0.0  library     in use, pinned
pack     cli                  1.0.0  library     available
pack     discovery            1.0.0  repository  in use
pack     release              1.0.0  library     available
bridge   adr-capability       1.0.0  library     in use, pinned
bridge   discovery-capability 1.0.0  repository  in use
adapter  speckit              1.0.0  library     available
preset   starter              1.0.0  library     available
preset   starter-cli          1.0.0  library     available
```

Lines are sorted by kind, packs, then bridges, then adapters, then presets, then by name, the repository's copy before the library's. The columns are separated by at least two spaces and aligned.

A repository whose own copy of `adr` wins over the library's, and whose pins need `bondstone update`:

```text
$ bondstone packs
Library: /opt/homebrew/share/bondstone/library
pack     adr                  1.0.0  repository  in use
pack     adr                  1.0.0  library     available
pack     capability           1.1.0  library     in use, differs from its pin
pack     release              1.0.0  library     pinned, not installed
adapter  speckit              1.0.0  library     in use, pinned
preset   starter              1.0.0  library     in use, not pinned
```

Without an installed library, it says where it looked:

```text
$ bondstone packs
Library: none installed; looked in /home/sam/.local/share/bondstone/library
pack     discovery            1.0.0  repository  in use
```

## Machine output

`--format json` writes one JSON object to standard output, in UTF-8, ending in LF, indented by two spaces, with its keys in the order of the table:

| Field | Meaning |
| --- | --- |
| `version` | The version of this shape, the integer `1`. A field may be added without changing it; removing or changing one raises it. |
| `command` | `"packs"`. |
| `outcome` | `"ok"`, or `"environment"` when the command cannot run. |
| `diagnostics` | Always an empty list: this command reports no problem. |
| `summary` | The counts `errors`, `warnings` and `infos`, all 0. |
| `library` | The absolute path of the installed library's folder, with `/` between folders, or `null` when none is installed. |
| `looked-in` | The folders where the library was looked for, in order. |
| `components` | A list in the order of the text output. Each has `kind` (`"pack"`, `"bridge"`, `"adapter"` or `"preset"`), `name`, `version` (or `null` when the manifest cannot be read), `source` (`"repository"` or `"library"`), `description` (or `null`), `used` (`true` for the copy that is taken), `pin` (for a copy in use from the library, or one pinned but not installed: `"pinned"`, `"not pinned"`, `"differs"` or `"not installed"`; else `null`), and `named-by` (for a copy in use: `"profile"` and the names of the presets that name the component, in the order they are applied; else an empty list). |
| `error` | Only when the outcome is `"environment"`: `message` and `hint`. |

```json
{
  "version": 1,
  "command": "packs",
  "outcome": "ok",
  "diagnostics": [],
  "summary": {
    "errors": 0,
    "warnings": 0,
    "infos": 0
  },
  "library": "/home/sam/.local/share/bondstone/library",
  "looked-in": [
    "/home/sam/.local/share/bondstone/library"
  ],
  "components": [
    {
      "kind": "pack",
      "name": "adr",
      "version": "1.0.0",
      "source": "library",
      "description": "Decisions that shaped the system, one document each, with context, decision and consequences. A decided record is never edited; a new decision supersedes it.",
      "used": true,
      "pin": "pinned",
      "named-by": [
        "starter"
      ]
    }
  ]
}
```

When the command line cannot be parsed, nothing is written to standard output, and the message goes to standard error.
