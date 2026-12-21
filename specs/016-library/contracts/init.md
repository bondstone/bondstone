# Contract: what `bondstone init` writes

CMD-init fixes the synopsis, the profile, the text lines, the JSON shape, the refusals and the exit statuses. This file fixes only what it leaves open.

## The order of the text output

1. `created .bondstone/profile.yaml`, or `would create …` with `--dry-run`; with `--dry-run`, the text of the profile follows, each line indented by two spaces.
2. The lines of the pins, as `bondstone update` writes them, then `Pins: …`.
3. `created .bondstone/pins.yaml`, when there is a pin.
4. The lines of the views, as `bondstone gen` writes them, then `Views: …`.
5. `Set up bondstone for the target branch <branch>, with <the components and their versions>.`, the components joined as a sentence: `the preset starter-cli 1.0.0 and the adapter speckit 1.0.0`; without one, `Set up bondstone for the target branch <branch>.`
6. `bondstone check reports <n> error(s) and <m> warning(s).`, and, when either is not 0, `: bondstone check lists them, and bondstone baseline records them as known violations when you decide to.` in place of the period.
7. The summary of the diagnostics, `0 errors, 0 warnings`, as every command ends.

With `--dry-run`, every `created` and `wrote` reads `would create` and `would write`, as `new --dry-run` writes them.

## A component named without a range

When no copy of it is found, the profile written in the first pass holds `<name>@*`, and the refusal names that entry; the error is the loader's own (`the preset team has no manifest: …`). The example of CMD-init is corrected to this message.

## Refusal

As CMD-init's table: diagnostics and summary on standard output, `bondstone init: <message>` and `Hint: <hint>` on standard error, exit status 1. In JSON, `refused` holds `message` and `hint` without the prefix.
