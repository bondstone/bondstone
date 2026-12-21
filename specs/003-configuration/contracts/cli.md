# Contract: `check`, `profile check`, `packs` and `update`

The references are `docs/cli/CMD-check.md`, `CMD-profile-check.md`, `CMD-packs.md` and `CMD-update.md`; the behaviour is that of the requirements the feature delivers. This file adds only what those leave to the implementation. Where it and a reference differ, the reference wins and this file is corrected.

## Command line

| Command | Takes | Hint of a command line that cannot be parsed |
| --- | --- | --- |
| `check` | `--format`, `--strict`, `--date`, `-C` | `check takes --format text|json, --strict, --date YYYY-MM-DD and -C <dir>.` |
| `profile check` | the same | `profile check takes --format text|json, --strict, --date YYYY-MM-DD and -C <dir>.` |
| `packs` | `--format`, `-C` | `packs takes --format text|json and -C <dir>.` |
| `update` | names, `--restore`, `--format`, `-C`, in any order | `update takes <name>..., --restore, --format text|json and -C <dir>.` |

- No command, or an unknown one: `The commands are: check, profile check, packs, update.`
- `--date` that is not a date: `bondstone: "<value>" is not a valid date YYYY-MM-DD for --date`, exit 3, standard output empty.
- `update --restore` with names: `bondstone: --restore takes no names, and was given "<first name>"`, exit 3.

## Output of `update`

- **Text, when it ran.** One line per change, then `Pins: <p> pinned, <m> moved, <u> unpinned, <n> unchanged.` A change line is `pinned <kind> <name> <version>`, `moved <kind> <name> <old> -> <new>`, `moved <kind> <name> <version>, content changed`, or `unpinned <kind> <name> <version>`.
- **Text, when the configuration stops it.** The diagnostics and the summary line as `profile check` writes them, without `Configuration is valid: …`.
- **Text, refused.** Nothing on standard output; `bondstone: no component from the installed library and no pin is named "<name>"` and a hint that names `bondstone packs` on standard error. Several unknown names are listed in one message.
- **`--restore`.** `Every pinned component is installed as pinned: <n> component(s).`, singular for 1; when stopped, as `profile check` would be.
- **JSON.** Keys `version`, `command`, `outcome`, `diagnostics`, `summary`, `changes`, `pins`, `refused`, `error`; `refused` and `error` only when set. `changes` is `[]` when nothing changed.

## Output of `packs`

- **Text.** `Library: <dir>` or `Library: none installed; looked in <dir>[, <dir>]`, then one line per copy: kind, name, version (`?` when it cannot be read), source, state, each column but the last padded to its widest value plus two spaces. States: `in use`, `in use, pinned`, `in use, not pinned`, `in use, differs from its pin`, `available`, `pinned, not installed`.
- **JSON.** Keys `version`, `command`, `outcome`, `diagnostics`, `summary`, `library`, `looked-in`, `components`, `error`; `library` is `null` when none is installed, `error` only when set. Paths use `/`.

## Environment errors of pins

One error for all components that do not hold, in the order kind, name:

- message: `the installed library does not match the pins: ` followed by the components, separated by `; `, each one of `<kind> <name> <version> differs from its pin`, `<kind> <name> is pinned at <pinned> and installed at <installed>`, `<kind> <name> <version> is pinned but not installed`; with one component only, the sentence of that component, such as `pack adr 1.0.0 differs from its pin`;
- hint: `Install the library that holds the pinned versions, or, if the user agrees to move the pins, run bondstone update.`

## Places of `config.invalid` and of the checks on waivers

| Problem | Place |
| --- | --- |
| A preset in a circle | The entry that closes it, in the preset that names it |
| No copy fits; missing component; not pinned; pin not accepted | Each entry that names the component, in the profile or a preset, a library file named `<library>/…` |
| A pins file that does not parse | The YAML problem's line when it has one, else the file |
| An entry of `pins` that does not fit | The value, or the entry for a second one with the same kind and name |
| A name in `severities` or `locks` | The key |
| A value in `severities` or `locks`; a lowered lock | The value |
| `waiver.invalid`, `waiver.expired`, `waiver.unused` | The waiver's entry, the `-` of the list; `node` `null`, `detail` the waiver's rule (or `null` when it has none) |

## Messages fixed by the reference

The examples of the references are written exactly as shown: `waiver.expired` and its hint in CMD-check, the environment error of a pin and its hint in CMD-profile-check, the lines of CMD-packs and CMD-update.
