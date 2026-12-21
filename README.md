# bondstone

bondstone checks that the documents of a repository, its code and its rules agree: that decisions, requirements and references are written as the repository says, link to each other, are tagged in the code that implements them, and change when that code changes. It is a command-line tool that runs offline on a git working tree, for people, for CI and for coding agents.

It comes as two packages:

- **The engine**, `bondstone`, with the general skill for agents.
- **The library**: packs, bridges, adapters and presets to start from, with the companion for [Spec Kit](https://github.com/github/spec-kit). A repository that brings all of its own components does not need it.

You also need git 2.25 or later.

## Install

**Until 1.0.0 is released, there are only release candidates, and the commands under *The latest release* find nothing.** Install the candidate 1.0.0-rc.1 by its version. On Linux and macOS:

```sh
curl -fsSLO https://github.com/bondstone/bondstone/releases/download/v1.0.0-rc.1/install.sh
sh install.sh --version 1.0.0-rc.1
sh install.sh library --version 1.0.0-rc.1
```

On Windows, in PowerShell:

```powershell
Invoke-WebRequest https://github.com/bondstone/bondstone/releases/download/v1.0.0-rc.1/install.ps1 -OutFile install.ps1
.\install.ps1 -Version 1.0.0-rc.1
.\install.ps1 library -Version 1.0.0-rc.1
```

In CI, change the workflow below in the same way: the address of the script, and `--version 1.0.0-rc.1` for both packages.

### The latest release

On Linux and macOS, with the install script of a [release](https://github.com/bondstone/bondstone/releases):

```sh
curl -fsSLO https://github.com/bondstone/bondstone/releases/latest/download/install.sh
sh install.sh
sh install.sh library
```

On Windows, in PowerShell:

```powershell
Invoke-WebRequest https://github.com/bondstone/bondstone/releases/latest/download/install.ps1 -OutFile install.ps1
.\install.ps1
.\install.ps1 library
```

The scripts install into `~/.local`, or `%LOCALAPPDATA%\Programs\bondstone` on Windows, and say how to add its `bin` to `PATH`. The library goes beside the engine that `PATH` finds, which is where the engine looks for it. Both scripts verify the archive against the release's `SHA256SUMS` before they change anything. They take `--version 1.0.0`, `--prefix <folder>` and `--from <folder>` (`-Version`, `-Prefix` and `-From` in PowerShell); run one again to update.

Below, `<prefix>` is the folder the packages are installed into, such as `~/.local`.

## Set a repository up

In the repository, see which presets and adapters are installed:

```sh
bondstone packs
```

A preset is a set of methods that work together, such as `starter`, with decisions and living specs, or `starter-cli`, which adds command references, bugs and releases. An adapter reads the change records of a tool that plans changes, such as `speckit` for Spec Kit.

Try the setup, which writes nothing, then run it:

```sh
bondstone init --preset starter-cli --code "src/**" --dry-run
bondstone init --preset starter-cli --code "src/**"
git add -A
git commit -m "chore: set bondstone up"
bondstone check
```

`bondstone init` writes `.bondstone/profile.yaml`, pins what the profile takes from the library in `.bondstone/pins.yaml`, and writes the generated files, such as the decision log. It never writes over a profile. `--code` names the files whose code tags count, and `--managed docs` makes every Markdown file in `docs/` a document; give either as often as needed, or leave it out. Add `--adapter speckit` when you plan changes with Spec Kit, and `--target <branch>` when changes are not merged into the branch that `origin/HEAD` names.

## Adopt bondstone in a repository that has documents

A repository that already has documents usually breaks some rules on the first day. `bondstone init` counts them, and `bondstone check` lists them. Fix them, or record them as known violations, which stay listed and fail nothing:

```sh
bondstone check
bondstone baseline
git add -A
git commit -m "chore: record the known violations"
```

Once the setup is merged into the target branch, record the commit it was merged at, so that checks against a base do not judge the history from before bondstone:

```sh
bondstone baseline --adopted=HEAD
```

As documents are fixed, `bondstone baseline --prune` removes the entries that match nothing any more.

## For agents

The engine's package carries one skill that teaches an agent when to run which command. Copy it to where your agent reads skills; for Claude Code, in the repository:

```sh
mkdir -p .claude/skills
cp -R <prefix>/share/bondstone/skill/bondstone .claude/skills/
```

With Spec Kit, install the companion from the library's package: an extension with commands for decisions, designs, bugs and releases, and a preset that makes Spec Kit's own commands work with bondstone:

```sh
specify extension add --dev <prefix>/share/bondstone/library/adapters/speckit/companion/extension
specify preset add --dev <prefix>/share/bondstone/library/adapters/speckit/companion/preset
```

## Hooks and CI

bondstone installs no hook, in git or in an agent. These are the ones we suggest; take the ones you want.

### Before a commit

Save as `.git/hooks/pre-commit`, without the first line, and make it executable:

```sh
# .git/hooks/pre-commit
#!/bin/sh
exec bondstone check
```

### Before a push

A check against a base also asks what the change as a whole must do, such as updating the spec of the code it touched. Save as `.git/hooks/pre-push`, without the first line, and make it executable:

```sh
# .git/hooks/pre-push
#!/bin/sh
exec bondstone check --base
```

### Before an agent stops

For Claude Code, in `.claude/settings.json`. Exit status 2 sends the diagnostics back to the agent and tells it to go on:

```json
{
  "hooks": {
    "Stop": [
      {
        "hooks": [
          {
            "type": "command",
            "command": "bondstone check --base >&2 || exit 2"
          }
        ]
      }
    ]
  }
}
```

### In CI

For GitHub Actions, in `.github/workflows/bondstone.yml`, in a repository whose target branch is `main`. A pull request is checked against the branch it goes to. A push, and a pull request from the target branch into another one, are checked without a base:

```yaml
name: bondstone

on:
  pull_request:
  push:
    branches: [main]

jobs:
  check:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
        with:
          fetch-depth: 0
      - name: Install bondstone
        run: |
          curl -fsSLO https://github.com/bondstone/bondstone/releases/latest/download/install.sh
          sh install.sh --prefix "$RUNNER_TEMP/bondstone"
          sh install.sh library --prefix "$RUNNER_TEMP/bondstone"
          echo "$RUNNER_TEMP/bondstone/bin" >> "$GITHUB_PATH"
          rm install.sh
      - name: Verify the pinned library
        run: bondstone update --restore
      - name: Check
        env:
          BASE: ${{ github.event_name == 'pull_request' && github.head_ref != 'main' && format('origin/{0}', github.base_ref) || '' }}
        run: |
          if [ -n "$BASE" ]; then
            bondstone check --base="$BASE"
          else
            bondstone check
          fi
```

## Write your own

Packs, bridges, adapters and presets are folders of YAML and Markdown, kept in a repository's `.bondstone/` or shared from a git repository. [The format reference](docs/format.md) says how to write them and how to test them with `bondstone pack test`.

## License

[MIT](LICENSE)
