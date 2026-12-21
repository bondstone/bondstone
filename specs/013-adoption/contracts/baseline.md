# Contract: baseline

CMD-baseline fixes the synopsis, options, exit statuses and JSON. This file fixes the texts it leaves open.

## The file

```yaml
# Written by bondstone baseline. Do not edit: run bondstone baseline.
known:
  - rule: adr/alternatives
    node: ADR-002
    detail: Alternatives
  - rule: code.unknown-node
    file: src/a.go
    detail: REQ-X-9
```

Keys in the order `rule`, `node` or `file`, `detail`; entries indented by two spaces, keys by four; each value written by `yamlx.Write`. Sorted by rule, then by the text of node or file, then by detail, an entry without detail first, all in byte order.

## Text output

Standard output, the lines of the change first, as the editing commands write them, then one sentence, then the summary of the diagnostics listed:

| Case | Lines |
| --- | --- |
| Recorded | `created\|edited\|deleted .bondstone/known.yaml` (none when the bytes are the same), then `Recorded <n> known violation(s), <k> of them new; <e> error(s) and <w> warning(s) could not be recorded.`; with no entry: `Recorded no known violation; <e> error(s) and <w> warning(s) could not be recorded.` |
| Pruned | `edited\|deleted .bondstone/known.yaml` when something was removed, then `Removed <n> known violation(s) that match(es) nothing; <k> are left.`, or `Removed no known violation; <k> are left.` |
| Adopted | `edited .bondstone/profile.yaml` (none when the value is the same), then `Recorded the adoption commit <full id> in .bondstone/profile.yaml.` |

Plurals follow the count: `1 known violation`, `2 known violations`, `1 error`, `0 errors`, `1 is left`, `2 are left`. The diagnostics that could not be recorded are written before these lines, as `check` writes them.

## Refusals of --adopted

Exit status 1, the summary on standard output, the refusal on standard error as `waive` writes one:

| Case | Message | Hint |
| --- | --- | --- |
| no commit | `<rev> names no commit of this repository` | `Name a commit of the target branch <target>, such as --adopted=HEAD on <target>.` |
| not on the target branch | `<first 12 digits> is no commit of the target branch <target>` | `Record a commit that <target> reaches, after the change that adopted bondstone was merged into it.` |
| no profile | `<first 12 digits> holds no .bondstone/profile.yaml` | `Record the commit that added the profile to <target>, or a later one.` |

## Command line

`--prune` with `--adopted`, `--adopted` without `=<value>` or with an empty one, and `--adopted <rev>` with a space are command lines that cannot be parsed: exit status 3, nothing on standard output, and the hint `baseline takes --prune or --adopted=<rev>, --date YYYY-MM-DD, --format text|json and -C <dir>.`
