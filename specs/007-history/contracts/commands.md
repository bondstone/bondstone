# Contract: what the commands say about a base

The references `docs/cli/CMD-check.md`, `CMD-pack-test.md` and `CMD-rules.md` already say this build's output; this file lists where the code must follow them and fixes the texts they leave open. Where a text below differs from an example of a reference, the build updates the example, so that the reference matches the code.

## `check --base[=<rev>]` (CMD-check, REQ-HIS-001 to 003)

### Command line

| Given | Taken as |
| --- | --- |
| `--base` or `-base` | the profile's target branch |
| `--base=<rev>` or `-base=<rev>` | the revision `<rev>` |
| `--base <word>` | refused, exit 3, standard output empty |

Refusal on standard error:

```text
bondstone: check takes no argument "main"; write --base=main
Hint: Write the value of --base after =, as --base=main.
```

The hint of every other bad command line of `check` becomes `check takes --base[=<rev>], --format text|json, --strict, --date YYYY-MM-DD and -C <dir>.`

### Output

- Text: `Compared with <ref> at <commit>.` on the line before `Checked …`, only when `Checked` is written.
- JSON: `"base": {"ref": "<ref>", "commit": "<commit>"}`, or `"base": null` without `--base`, only when `checked` is written.
- `<ref>`: `main` for a local copy, `<remote>/<branch>` for a remote one, the revision exactly as given for `--base=<rev>`. `<commit>`: 40 hexadecimal digits.

### Environment errors (exit 3)

| When | Message | Hint |
| --- | --- | --- |
| HEAD has no commit | `the repository has no commit to compare with` | `Commit the work first, or run bondstone check without --base.` |
| `<rev>` names no commit | `<rev> names no commit of this repository` | `Name a branch, a tag or a commit that this repository has, such as --base=HEAD.` |
| no common commit | `<head> and <ref> have no commit in common` | `Name a base that shares history with <head>, or run bondstone check without --base.` |
| no common commit, shallow clone | `<head> and <ref> have no commit in common in this clone` | `Fetch the full history, such as with git fetch --unshallow, and run again.` |
| on the target branch, no remote copy | `the target branch <target> has no remote copy to compare with, and this is <target>` | `Name a base with --base=<rev>, or run bondstone check without --base.` |
| no copy of the target branch | `the target branch <target> has neither a local nor a remote copy` | `Fetch or create <target>, name a base with --base=<rev>, or correct target in .bondstone/profile.yaml.` |

`<head>` is HEAD's branch, or `HEAD` when it is detached. With `--format json`, the same message and hint are `error.message` and `error.hint`, with `outcome` `"environment"`.

## `pack test` (CMD-pack-test, REQ-FXT-002, 003, 005, 007)

- A fixture with a base whose head configuration has a diff rule at a severity other than `ignore`: `skip  <kind> <name>  <fixture>: it needs diff rules, which this engine does not run yet`; in JSON, `result` `"skip"` and that `reason`.
- Every other fixture with a base runs, and its line is `pass` or `fail` as for one without.
- A `base/` without `.bondstone/profile.yaml`: `config.invalid` at `<fixture>/base`, message `the base of the fixture <name> holds no .bondstone/profile.yaml`, hint `Add .bondstone/profile.yaml to base/, as the profile of the repository before the change.`

## `rules` (CMD-rules, REQ-OUT-005)

The five checks of [diagnostics.md](diagnostics.md) are listed as built-in checks at their default severities, sorted with the others; the example's count of 46 rules, 42 of them built-in checks, holds for the library's `starter-cli`.
