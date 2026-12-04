# Contract: `bondstone profile check`

The command's interface is fixed by its reference, [CMD-profile-check](../../../docs/cli/CMD-profile-check.md): synopsis, options, exit codes, text and machine output. The requirements of CAP-output (REQ-OUT-001 to REQ-OUT-005) and REQ-CFG-028 fix the rest. This file adds only the details that the reference leaves to the implementation. Tests hold them byte for byte on every platform.

## Text output (standard output)

```text
<file>[:<line>:<column>]: <severity> <rule>: <message> Hint: <hint>
...
Configuration is valid: <n> pack(s), <n> bridge(s), <n> type(s), <n> link(s), <n> rule(s), <n> view(s).
<n> error(s), <n> warning(s)
```

- The `Configuration is valid` line appears only when there is no error, after the diagnostics and before the summary.
- A noun is singular when its count is 1, and plural otherwise: `0 errors`, `1 error`, `1 pack`, `0 bridges`.
- The summary counts errors and warnings only. Infos are counted in JSON.
- `message` ends without a full stop, and `hint` ends with one.
- A place without a line is the file alone. This is the case for: a file that is not UTF-8, a manifest or component folder that is a symbolic link, and a file in `templates/` that belongs to no document type.
- A place at a missing required key is the place of the mapping that lacks it.
- A YAML syntax error is placed at the line the parser reports, column 1 (research R2).

## Environment errors (exit status 3)

- **Text.** Nothing goes to standard output. Standard error gets:

  ```text
  bondstone: <message>
  Hint: <hint>
  ```

- **JSON.** Standard output gets the object of the reference, with `diagnostics: []`, `summary` all zeros, and `error: {message, hint}`.
- **A command line that cannot be parsed.** Text goes to standard error in both formats, and standard output stays empty:

  ```text
  bondstone: unknown option "--frmat" for "profile check"
  Hint: profile check takes --format text|json and -C <dir>.
  ```

## JSON output

- **Order and layout.** Keys come in the order of the reference's table: `version`, `command`, `outcome`, `diagnostics`, `summary`, then `loaded` or `error` when present. Two-space indentation, a final LF, and no HTML escaping (`<` stays `<`).
- **`line` and `column`.** `null` together, when the place has no line.
- **`fix`.** Always `null`.
- **`loaded`.** Present only when there is no error. It holds `packs`, `bridges`, `types` (document and item types together), `links`, `rules` and `views`. The profile's own rules and views are included.

## Exit status

The status is the highest outcome present: 0 for `ok`, 2 for `configuration`, 3 for `environment`. This command never gives 1.

## Messages

Each `config.invalid` message says what was found and what was expected, and names the key or value, as the scenarios ask:

- an unknown key lists the keys allowed there;
- a wrong value lists the values allowed;
- a qualified name that cannot be resolved names the missing component.

`config.unconnected` names each group as `[a, b]`, joined by `, `, in the order of research R12.

The built-in checks' explanations live in `internal/diag`, and every hint is taken from there or written for the specific kind of problem (REQ-OUT-005).
