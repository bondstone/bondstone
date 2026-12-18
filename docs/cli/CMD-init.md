---
id: CMD-init
type: command
title: init
status: experimental
summary: "Sets bondstone up in a repository: writes a starting profile, pins what it takes from the installed library and writes the views, and never writes over a profile."
implements: [CAP-setup, CAP-components, CAP-output]
---
## Synopsis

```text
bondstone init [--preset <name>[@<range>]]... [--adapter <name>[@<range>]]... [--target <branch>] [--managed <folder>]... [--code <glob>]... [--dry-run] [--format text|json] [-C <dir>]
```

Sets bondstone up in the git working tree that holds the current folder: writes `.bondstone/profile.yaml` at its root from the options, pins what that profile takes from the installed library exactly as `bondstone update` would, and writes the views exactly as `bondstone gen` would. It never writes over a profile: when `.bondstone/profile.yaml` exists, whatever it holds, it refuses and changes nothing. Before it writes anything, it checks the configuration that it would write as `bondstone profile check` does, and refuses, writing nothing, when that reports an error.

The profile is exactly these lines, with LF line endings and no byte-order mark, each optional one only when its option is given:

```yaml
# The profile of this repository, written by bondstone init. bondstone check reads it.
engine: ^<major>.<minor>
target: <branch>
extends: [<preset>@<range>, …]
adapters: [<adapter>@<range>, …]
managed: ["<folder>", …]
code:
  include: ["<glob>", …]
```

`engine` accepts the major and minor version of the running engine. A component named without a range is written with `^<major>.<minor>` of the copy it takes: the repository's own in `.bondstone/`, else the installed library's, the highest version that fits; one named with a range is written as given, in double quotes when YAML needs them. Everything else, such as rules of the profile's own, severities, waivers and git sources, is added by hand or by the commands that do so.

Once its files are written, it checks the repository as `bondstone check` does without a base, says the target and the components it took, and counts the errors and warnings that the check reports, without listing them: in a repository that already has documents, these are what they break. It records no known violation; `bondstone baseline` does that when the user decides to. It fetches nothing, installs no hook, writes no file but the profile, `.bondstone/pins.yaml` and the files of views, and deletes none but a generated file that no view makes, as `bondstone gen` does, which it lists as `deleted <file> (view <view>)`. Commit what it wrote.

## Options

- `--preset <name>[@<range>]`: a preset that the profile extends, written under `extends`. Repeat it for several, in the order they are applied.
- `--adapter <name>[@<range>]`: an adapter that the profile names, written under `adapters`, such as the one that reads the change records of a tool that plans changes. Repeat it for several.
- `--target <branch>`: the target branch, the branch that changes are merged into and that `bondstone check --base` compares with. Without it, the branch that `refs/remotes/origin/HEAD` names, else the current branch; when neither exists, init refuses.
- `--managed <folder>`: a folder, relative to the root and with `/` between folders, in which every Markdown file must be a document, written under `managed`. Repeat it for several.
- `--code <glob>`: a glob of the files whose code tags count, such as `src/**`, written under `code.include`. Repeat it for several. Without it, no file is code.
- `--dry-run`: say everything that init would say, the text of the profile included, and write nothing.
- `--format text|json`: how the result is written, `text` by default; `json` as *Machine output* describes. The same option as for `check`.
- `-C <dir>`: run as if bondstone had started in `<dir>`, relative to the current folder. The repository is the git working tree that holds `<dir>`.

A command line that cannot be parsed, such as an option without its value, writes the message and `Hint: init takes --preset, --adapter, --target, --managed and --code with a value, --dry-run, --format text|json and -C <dir>.` to standard error.

init is refused, with the errors of the configuration it would write and the summary on standard output and, on standard error, `bondstone init: ` with one of these, and its hint:

| Refused because | Message | Hint |
| --- | --- | --- |
| a profile exists | `.bondstone/profile.yaml exists already` | `Edit it, and run bondstone profile check; bondstone init never writes over a profile.` |
| the configuration would be wrong | `the profile it would write is wrong` | `Fix the options as the errors say; bondstone packs lists the presets and adapters that are installed.` |
| no target branch | `cannot tell the target branch: origin/HEAD names none and HEAD is detached` | `Give the branch that changes are merged into with --target <branch>.` |

## Exit codes

- `0`: the files were written, or with `--dry-run` would be, whatever the check then reports about documents that existed before.
- `1`: refused, and no file changed: `.bondstone/profile.yaml` exists, the configuration it would write is wrong, as `profile check` would report it, a component it would take is not installed, or the target branch cannot be told.
- `3`: the command could not run: the command line cannot be parsed, the folder is in no git working tree, or a file cannot be written. No file changed.

init never ends with `2`: a configuration that would be wrong is refused before it is written.

## Examples

Set up a new repository for a command-line tool, after trying it:

```text
$ git init -q tool && cd tool && git symbolic-ref HEAD refs/heads/main
$ bondstone init --preset starter-cli --code "src/**" --dry-run
...
$ bondstone init --preset starter-cli --code "src/**"
created .bondstone/profile.yaml
pinned pack adr 1.0.0
pinned pack bug 1.0.0
pinned pack capability 1.0.0
pinned pack cli 1.0.0
pinned pack release 1.0.0
pinned bridge adr-capability 1.0.0
pinned bridge bug-capability 1.0.0
pinned bridge change-adr 1.0.0
pinned bridge change-capability 1.0.0
pinned bridge change-cli 1.0.0
pinned bridge cli-capability 1.0.0
pinned bridge release-change 1.0.0
pinned preset starter 1.0.0
pinned preset starter-cli 1.0.0
Pins: 14 pinned, 0 moved, 0 unpinned, 0 unchanged.
created .bondstone/pins.yaml
wrote CHANGELOG.md (view release-change/changelog)
wrote docs/adr/changes.md (view change-adr/changes)
wrote docs/adr/README.md (view adr/decision-log)
...
wrote docs/releases/README.md (view release/releases)
Views: 11 written, 0 deleted, 0 unchanged, 0 not written.
Set up bondstone for the target branch main, with the preset starter-cli 1.0.0.
bondstone check reports 0 errors and 0 warnings.
0 errors, 0 warnings
$ git add -A && git commit -q -m "chore: adopt bondstone"
```

What it wrote:

```yaml
# The profile of this repository, written by bondstone init. bondstone check reads it.
engine: ^1.0
target: main
extends: [starter-cli@^1.0]
code:
  include: ["src/**"]
```

Adopt bondstone in a repository that already has decisions, with Spec Kit features:

```text
$ bondstone init --preset starter-cli --adapter speckit --managed docs --code "src/**"
created .bondstone/profile.yaml
...
Set up bondstone for the target branch main, with the preset starter-cli 1.0.0 and the adapter speckit 1.0.0.
bondstone check reports 3 errors and 1 warning: bondstone check lists them, and bondstone baseline records them as known violations when you decide to.
0 errors, 0 warnings
```

A profile that exists is never written over:

```text
$ bondstone init --preset starter
0 errors, 0 warnings
bondstone init: .bondstone/profile.yaml exists already
Hint: Edit it, and run bondstone profile check; bondstone init never writes over a profile.
```

A preset that is not installed:

```text
$ bondstone init --preset team
.bondstone/profile.yaml:4:11: error config.invalid: the preset team has no manifest: .bondstone/presets/team/preset.yaml is missing, and neither the repository nor the installed library holds the preset team Hint: Add the component's folder with its manifest under .bondstone/, or remove the entry.
1 error, 0 warnings
bondstone init: the profile it would write is wrong
Hint: Fix the options as the errors say; bondstone packs lists the presets and adapters that are installed.
```

## Machine output

`--format json` writes one JSON object to standard output, in UTF-8, ending in LF, indented by two spaces, with its keys in the order of the table:

| Field | Meaning |
| --- | --- |
| `version` | The version of this shape, the integer `1`. A field may be added without changing it; removing or changing one raises it. |
| `command` | `"init"`. |
| `outcome` | `"ok"`, `"violations"` (refused) or `"environment"`, matching the exit statuses 0, 1 and 3. |
| `dry-run` | Whether `--dry-run` was given. |
| `diagnostics` | When it refused because the configuration would be wrong, its errors, as `profile check` gives them; else empty. The check after setup is only counted, under `check`. |
| `summary` | The counts `errors`, `warnings` and `infos` of `diagnostics`. |
| `target` | `{"branch", "from": "option" \| "origin" \| "current"}`: the target branch written, and whether `--target`, `origin/HEAD` or the current branch gave it. `null` when refused. |
| `components` | One entry per preset and adapter of the options, in the order of the profile, each `{"kind": "preset" \| "adapter", "name", "range", "version", "source": "repository" \| "library"}`: the range written and the version taken. |
| `profile` | `{"file": ".bondstone/profile.yaml", "text"}`: the text written, or that would be. `null` when refused. |
| `changes` | One entry per file written or deleted, or that would be, in the order of the text output, `{"action": "created" \| "written" \| "deleted", "file", "nodes": [], "view"}`, `view` the view's full name for the file of a view, else `null`. Empty when refused. |
| `pin-changes` | The pins it wrote, as the entries of `changes` of `bondstone update`. |
| `pins` | The counts `pinned`, `moved`, `unpinned` and `unchanged`, as `bondstone update` gives them. |
| `views` | The counts `written`, `deleted`, `unchanged` and `unwritten`, as `bondstone gen` gives them; `null` when refused. |
| `check` | The counts `errors` and `warnings` that a check without a base reports after setup, or would. `null` when refused. |
| `refused` | Only when the outcome is `"violations"`: `message` and `hint`. |
| `error` | Only when the outcome is `"environment"`: `message` and `hint`. |

```json
{
  "version": 1,
  "command": "init",
  "outcome": "ok",
  "dry-run": false,
  "diagnostics": [],
  "summary": {
    "errors": 0,
    "warnings": 0,
    "infos": 0
  },
  "target": {
    "branch": "main",
    "from": "current"
  },
  "components": [
    {
      "kind": "preset",
      "name": "starter",
      "range": "^1.0",
      "version": "1.0.0",
      "source": "library"
    }
  ],
  "profile": {
    "file": ".bondstone/profile.yaml",
    "text": "# The profile of this repository, written by bondstone init. bondstone check reads it.\nengine: ^1.0\ntarget: main\nextends: [starter@^1.0]\n"
  },
  "changes": [
    {
      "action": "created",
      "file": ".bondstone/profile.yaml",
      "nodes": [],
      "view": null
    },
    {
      "action": "created",
      "file": ".bondstone/pins.yaml",
      "nodes": [],
      "view": null
    },
    {
      "action": "written",
      "file": "docs/adr/README.md",
      "nodes": [],
      "view": "adr/decision-log"
    }
  ],
  "pin-changes": [
    {
      "action": "pinned",
      "kind": "pack",
      "name": "adr",
      "version": "1.0.0",
      "previous": null,
      "fingerprint": "sha256:<64 hexadecimal digits>",
      "source": "library",
      "git": null,
      "ref": null,
      "path": null,
      "moved-from": null
    }
  ],
  "pins": {
    "pinned": 4,
    "moved": 0,
    "unpinned": 0,
    "unchanged": 0
  },
  "views": {
    "written": 4,
    "deleted": 0,
    "unchanged": 0,
    "unwritten": 0
  },
  "check": {
    "errors": 0,
    "warnings": 0
  }
}
```

The example leaves out all but the first entries of `changes` and of `pin-changes`.

When the command line cannot be parsed, nothing is written to standard output, and the message goes to standard error.
