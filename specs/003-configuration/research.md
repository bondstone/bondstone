# Research: Configuration

The requirements that the feature delivers fix the behaviour: REQ-CFG-006, 008 to 011, 021, 022, 025, 027 to 029 and 031 to 038 in CAP-configuration, REQ-CMP-001 to REQ-CMP-013 in CAP-components, REQ-DOC-001 in CAP-documents, and REQ-OUT-004 to REQ-OUT-006 in CAP-output, with the references CMD-check, CMD-profile-check, CMD-packs and CMD-update. This file records only how the engine is built to meet them. It builds on the choices of builds `load` and `check` (`specs/001-load/research.md`, `specs/002-check/research.md`): Go, `yamlx`, `text.Source`, the git file set, `diag`, `internal/documents`. None of them changes.

The rule for every choice below is the user's: as simple as the requirements allow. No new dependency is needed: SHA-256, file walking and dates come from the standard library.

## R1. Finding the library

**Decision**: `library.Find(started string)` gives the installed library, or none, and the folders it looked in.

- **The path as started** is `args[0]` of `cli.Main`, which already receives the program's name first. When it holds no path separator, as when a shell finds `bondstone` on `PATH`, it is looked up with `exec.LookPath`. It is then made absolute against the current folder. Its links are not resolved.
- **The path with links resolved** is `os.Executable()` passed through `filepath.EvalSymlinks`. On Linux `os.Executable` already resolves links, so the first path is the only one that can be the link.
- **Candidates.** For each path, `<parent of its folder>/share/bondstone/library`, in that order, without duplicates. The first that `os.Stat` finds as a folder is the library; `Stat` follows links, so the library's folder may lie behind one (REQ-CMP-003). The candidates are `looked-in` for `bondstone packs`.
- No environment variable is read (ADR-029).

**Rationale**: `args[0]` is the only record of the path as started that every platform keeps, and the test harness controls it (R11). `LookPath` gives what a shell would have run.

**Alternatives considered**: `os.Executable()` alone loses the link on Linux, so a Homebrew-style link in a shared `bin/` would not find a shared `share/`. Reading `/proc/self/cmdline` is Linux-only.

## R2. Reading the library

**Decision**: A new package `internal/library` lists and reads the installed library from disk, never through git (REQ-CMP-003).

- **Listing.** `library.Open(dir)` reads the folders `packs/`, `bridges/` and `presets/` with `os.ReadDir`, and for each component folder only its manifest `<kind>.yaml` and the tree below `templates/`, with `filepath.WalkDir`, which does not follow links. Entries are recorded like `repo.Entry` (path, symbolic link or not), keyed by `<library>/<kind>s/<name>/…` with `/`. `adapters/` and `fixtures/` are not listed: no build reads them yet, and ADR-012 says a check reads nothing else.
- **Exact names.** A component exists when its folder's name, as `ReadDir` gives it, equals the name byte for byte. `packs/Adr/` is therefore no pack `adr`, also where the file system ignores case.
- **Links.** A listed entry that is a symbolic link is reported, as the repository's are, at its `<library>/…` path, and is not read (REQ-CMP-003).
- **One reader for the loader.** The loader's `source` (build `load`, `files.go`) takes a path; a path that starts with `<library>/` is looked up and read in the library's listing, every other one in the git file set. Everything after reading, from UTF-8 and line endings to YAML, is shared, so the places of a library file are its own lines and columns, and CRLF and a byte-order mark count for nothing there too.

**Rationale**: One listing per run, of the few files that count, keeps reading, the template check of REQ-CFG-026 and the fingerprint on the same set of files.

**Alternatives considered**: `os.Stat` on `packs/adr`: finds `packs/Adr` on a file system that ignores case. Walking the whole library: reads fixtures that nothing uses.

## R3. Presets, and the copy of each component

**Decision**: The loader reads the configuration in this order:

1. **The profile**, its `engine` first, as in build `load`, then `.bondstone/pins.yaml` (R5).
2. **Presets.** A depth-first walk from the profile's `extends`: each preset is applied after the presets it extends, in the order named, and only the first time it is reached (REQ-CFG-032). A preset reached again while it is still being walked closes a circle, reported once at that entry with the presets on the path from it, or as extending itself when the circle has one preset.
3. **Packs and bridges.** Their entries are gathered from the profile and the presets in order; a component's ranges are those of every entry that names it.
4. **The copy.** For each component, the repository's copy `.bondstone/<kind>s/<name>/` is taken when its version is accepted by every range, then the library's (REQ-CMP-002). A copy whose manifest has no version that can be read counts as fitting, so that its own problems are reported instead of being passed over. Each manifest is parsed once into a scratch sink, and only the diagnostics of the copy taken are kept. When no copy fits, every entry that names the component gets one `config.invalid` that lists each copy found with its version and place, or says that neither place holds it and whether a library is installed.
5. **The choice of presets is settled by repetition.** The ranges of a preset are only known once the presets that name it are read, and those depend on which copies were taken. The walk of step 2 therefore runs again with each preset's copy chosen from the ranges of the walk before, until no choice changes; parsed manifests are reused. The number of rounds is capped at the number of presets plus one; a choice that still changes then is reported as no copy fitting.
6. Then everything of build `load` runs as before, on the components taken, with the rules of presets named `<preset>/<rule>` and resolved as the profile's own (REQ-CFG-021, REQ-CFG-029, REQ-CFG-031).

The order of `packs` and `bridges` still does not matter: components are loaded sorted by kind and name, whatever the lists say.

**Rationale**: REQ-CMP-002 asks for the copy accepted by every range that the profile and the presets give, and presets name presets. In the common case one round settles everything; the repetition only matters when two presets ask for different versions of a third.

**Alternatives considered**: Choosing a preset's copy when it is first reached: simpler, but a later preset's range could then reject a copy that another copy would have satisfied, which REQ-CMP-002 does not allow.

## R4. Fingerprints

**Decision**: `library.Fingerprint` hashes the files of R2's listing of one component, sorted by their path relative to the component (byte order, `/`), each as path, NUL, decimal length of its text, NUL, text, where text is the content without a byte-order mark and with CRLF and lone CR replaced by LF (REQ-CMP-004). It is written `sha256:` and 64 lowercase hex digits.

Checked against the scenario *The same on every platform*: the eight lines of `pack.yaml` and the line of `templates/note.md` give `sha256:c0df3923d3b9fed0a631299bede99631a102a9f7125b625021f7d05a2611a89c`.

**Rationale**: `text.NewSource` already normalises text this way; the fingerprint reuses that normalisation.

## R5. Pins: read, and verified

**Decision**:

- **Reading.** `config` reads `.bondstone/pins.yaml` through the git file set, with `yamlx`, as any configuration file: only `pins`, a list of maps with exactly `kind`, `name`, `version`, `source` and `fingerprint`, each value checked; a second entry with the same kind and name is reported there. A file that does not parse, as with the marks of a merge conflict, is reported with the hint of its own kind (`ProblemPinsUnreadable`): delete the file and run `bondstone update`. Like build `check`'s frontmatter (its R3), the YAML is parsed into a scratch sink and its diagnostics added again with that hint.
- **Verifying** is a step of its own, `config.VerifyPins(m)`, which `check`, `profile check` and `update --restore` run and `update` and `packs` do not. For each component in use that the repository does not hold a copy of that is taken:
  - no pin, and taken from the library: `config.invalid` at each entry naming it, not pinned, `fix` `null` (REQ-CMP-006);
  - a pin whose version some range naming it does not accept: `config.invalid` at those entries (REQ-CMP-006);
  - otherwise, a pin whose component the library does not hold, holds at another version, or holds with another fingerprint: one environment error that names each such component, its pin and what is installed (REQ-CMP-007).
  
  An environment error wins over every diagnostic of the configuration, which is then dropped (REQ-OUT-004). Pins of components that are not taken from the library are not looked at.
- A component that is named and found nowhere stays the `config.invalid` of step 4 of R3; when it is pinned, `VerifyPins` turns it into the environment error *pinned but not installed*, which wins.

**Rationale**: Keeping the verification out of `Load` lets `update` and `packs` use the same model: `update` resolves exactly what `VerifyPins` would report (REQ-CMP-011), and `packs` lists it (REQ-CMP-013).

**`packs` does not stop on pins.** REQ-CMP-007 asks every command but `update` to stop on a pin that does not hold. REQ-CMP-013 and CMD-packs ask `packs` to list such a pin and end with 0. The second is the more specific, so `packs` lists and does not stop.

## R6. `bondstone update`

**Decision**:

- **Check first.** It runs what `profile check` runs (R9), without `VerifyPins`. When an error remains, it writes that report as `profile check` does, changes no file, and ends with 2 (REQ-CMP-011).
- **Changes.** The wanted pins are the components taken from the library, each with its installed version and fingerprint. Against the pins read: a wanted pin that is absent is *pinned*; one whose version or fingerprint differs is *moved* (`1.0.0 -> 1.1.0`, or `1.0.0, content changed` when only the fingerprint differs); a pin that is not wanted is *unpinned*; the rest are unchanged. Change lines and the file are sorted by kind (pack, bridge, preset) and name.
- **Names.** With names, only pins whose name is one of them change. A name that is no component taken from the library and no pin refuses the whole run before anything is written: exit 1, outcome `violations`, `refused` (REQ-CMP-009).
- **Writing.** Only when something changed (REQ-CMP-008). The text is built with LF in the fixed form of REQ-CMP-008, then given CRLF when the first line of the file it replaces ended in CRLF and a byte-order mark when that file had one (REQ-CMP-012). No pin left deletes the file. A file that cannot be written or deleted is an environment error.
- **`--restore`** runs what `profile check` runs, with `VerifyPins`, writes nothing, and when nothing fails says `Every pinned component is installed as pinned: <n> components.`, where `n` counts the components taken from the library. It takes no names: a name is an error of the command line (REQ-CMP-010).

## R7. `bondstone packs`

**Decision**: It runs `Load` only, so an environment error of the profile still ends it with 3, and lists:

- the copies of every component in `.bondstone/packs/`, `.bondstone/bridges/` and `.bondstone/presets/` of the git file set, and in the library's listing, each with the `version` and `description` of its manifest, read quietly into a scratch sink (`null` when they cannot be read);
- the state from the model: *in use* for the copy taken, with its pin state when it comes from the library (`pinned`, `not pinned`, `differs`), else *available*;
- a line *pinned, not installed* for each pin whose kind and name the library does not hold.

`named-by` is `profile` and the presets whose own lists name the component, in the order they are applied. Lines sort by kind, name, and the repository's copy before the library's; text columns are padded to the widest value plus two spaces.

## R8. Severities and locks

**Decision**:

- **Reading.** `severities` of a preset or the profile is a map from a full name to `error`, `warn`, `info` or `ignore`; `locks` of a preset a map from a full name to `{}` or `{known: false}`. A name must be a built-in check of `diag.Checks` other than `config.invalid`, or the full name of a rule in use: `<component>/<rule>`, `<preset>/<rule>` or `profile/<rule>`. A short name that some rule in use has is reported as needing its full name, which is listed; any other name as no rule in use. `off` and other values are reported with the four values allowed (ADR-002).
- **Layers.** One pass in the order of application: each rule starts at its declared severity, locked there when it says `lock: true`; each built-in check at its default. Each preset applies its `severities`, then its `locks`, which lock each name at the severity it has then; then the profile applies its `severities`. A severity below the lock in force, in the order `ignore`, `info`, `warn`, `error`, is `config.invalid` at that entry, naming where the rule was locked and at which severity, and is not applied (REQ-CFG-034).
- **Result.** `Model.Severity(name)` gives the effective severity of a rule or check, and whether a layer set it. A built-in check that no layer sets keeps the severity its diagnostic was reported with, so the default that depends on the node, of `document.placeholder`, stays (REQ-CFG-033). `Model.Locked(name)` tells whether a rule or check is locked.

## R9. What a run reports: a new package `internal/gate`

**Decision**: One function, `gate.Apply(m, diags, run)`, turns what the checks found into what a command reports, in the order the requirements give:

1. **Severity.** Each diagnostic but `config.invalid` takes the effective severity of its rule; `ignore` drops it (REQ-CFG-033).
2. **Waivers.** Each waiver is judged: `rule`, `until` and a `reason` that is not empty; exactly one of `node`, `file` and `all: true`; a rule in use or a built-in check, by its full name; not locked; not `config.invalid` or a `waiver.*` check; a node that the graph has, and a file of the git file set; not a repeat of the same rule and target. A valid waiver whose `until` is not before the date of the run drops every diagnostic of its rule on its node, in its file, or everywhere (REQ-CFG-035, REQ-CFG-036).
3. **Checks on waivers**, only when `run.Nodes` is given, which `check` does and `profile check` does not: `waiver.invalid` at each invalid waiver, `waiver.expired` at each valid one past its date, `waiver.unused` at each valid one in force that dropped nothing and whose rule is not a diff rule; each at the waiver's entry in the profile, with no node and the waiver's rule as its detail, and each at its effective severity (REQ-CFG-035, REQ-CFG-037).

`profile check` cannot tell a node from a missing one, so a waiver on a node is taken as valid there as far as the rest goes; since no diagnostic of the configuration lies on a node, it drops nothing there either way.

**`check`** runs `Load` and `VerifyPins`, applies the gate to the diagnostics of the configuration as `profile check` does, and stops there while an error remains (REQ-DOC-001). Otherwise it checks the documents and applies the gate once more to all diagnostics, configuration and documents together, with the graph's ids as `run.Nodes`. `documents.Check` therefore also gives the ids of the graph.

**Date** (REQ-CFG-038). `--date` is parsed with `time.Parse("2006-01-02", …)`, which refuses `2026-02-30`; without it, `time.Now().UTC()` gives the date. A waiver's `until` is compared as a date, inclusive.

**Strict** (REQ-OUT-006). `diag.NewReport` takes `strict`: a warning then raises the outcome to at least `violations`; an info never does.

## R10. Output and command line

**Decision**:

- **New checks.** `waiver.invalid` and `waiver.expired` (error) and `waiver.unused` (warn) join `diag.Checks`, each explained; `waiver.unused` says that a waiver of a diff rule is not reported for dropping nothing (REQ-OUT-005). The new problem kinds of `config.invalid` (presets, circles, copies, pins, severities, locks, waivers) each get a hint of their own in `diag.HintFor`.
- **Counts.** `diag.Counts` gains `Presets`, written first (REQ-CFG-028).
- **Reports of the new commands.** `diag.Report` gains two optional parts, `Packs` and `Update`. In JSON they are embedded pointers in the output struct, so `encoding/json` writes their keys in place, between `summary` and `error`, and leaves them out when nil; `library` is written as `null` when no library is installed. `diag.WriteText` writes them as CMD-packs and CMD-update show.
- **Environment errors of pins** are `diag.EnvError`s like the others, written to standard error in text, and as `error` in JSON (REQ-OUT-004).
- **Command line.** `check` and `profile check` add `--strict` and `--date`; `packs` takes `--format` and `-C`; `update` takes names, `--restore`, `--format` and `-C`, with names and options in any order: the flag set is parsed again after each name. The hint of a command line error lists the options of its command; the hint for an unknown command lists all four commands.

## R11. Tests that install the library

**Decision**:

- **Scenario scripts.** Two harness commands in `cmd/bondstone/script_test.go`:
  - `engine PREFIX` places a copy of the test binary at `PREFIX/bin/bondstone` (`.exe` on Windows), as `testscript` places its own (a hard link, or a copy), and puts `PREFIX/bin` first on the script's `PATH`, so that `exec bondstone` runs that copy;
  - `library PREFIX` copies the manifests and templates of this repository's `library/` to `PREFIX/share/bondstone/library/`. A script that needs another library edits that copy with `cp`, `rm`, `crlf` and `bom`, or writes one of its own under `PREFIX/share/bondstone/library/` from its archive.
  
  Scripts install under `$WORK/.home/`, where the harness already keeps its files, so that the repository at `$WORK` holds nothing of the installation that it would read. A third command, `expand FILE...`, replaces `$NAME` in files with the script's variables; the harness sets `$TODAY` and `$YESTERDAY` in UTC for *Today in UTC*. Scenarios with symbolic links start with `[!symlink] skip`.
- **The path as started.** `testscript.Main` overwrites `os.Args[0]` with the bare command name before it runs the command, so `TestMain` keeps the original first and `bondstoneMain` passes it to `cli.Main`. `exec` always starts a command by its full path, so the copy in `PREFIX/bin` is what `args[0]` names. Scripts that install nothing still run the binary of `testscript`, whose prefix has no `share/`: no library, as before.
- **Go tests about this repository** call `cli.Main` in the test process with `args[0]` set to `<tmp>/bin/bondstone`, after copying the library to `<tmp>/share/bondstone/library/`; R1 finds it by that path alone. `TestRulesOfThisRepository` reads a `<library>/…` file from `library/`. The scenario *This repository and its example* of REQ-CMP-010 is a Go test, `TestPinsOfThisRepository`, that runs `update --restore` here and in a copy of `example/` given a `git init` of its own, since inside this repository `example/` is no repository.
- **Hints.** `TestEveryDiagnosticHasAHint` also runs `req-cmp-*`, and `checkHints` runs `update` again as JSON as it does `check`: a second `update` changes nothing (REQ-CMP-008), and `--restore` never writes.

## R12. This repository and its example take the library

**Decision**: The last tasks, once every requirement passes:

- `.bondstone/profile.yaml` takes `extends: [starter-cli@^1.0]` and the `severities` of the full profile instead of its packs and bridges; `.bondstone/profile.full.yaml` keeps only what build `adapter` moves; the copies in `.bondstone/packs/` and `.bondstone/bridges/` are deleted; `bondstone update` writes `.bondstone/pins.yaml`, here and in `example/`.
- `scripts/verify.sh` builds the binary into `$tmp/bin/`, copies `library/` to `$tmp/share/bondstone/library/`, and runs `update --restore` and then `check` with it. CI runs `verify.sh` as before, so no workflow changes.
- `AGENTS.md` describes the harness commands `engine`, `library` and `expand`, and how to pin again after a library change: run `bondstone update` with the library of `library/` installed, here and in `example/`.
