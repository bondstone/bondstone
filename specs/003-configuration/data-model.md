# Data Model: Configuration

What each package holds after this build. Names are Go identifiers; only what is new or changed is listed. Behaviour is in the capabilities; see [research.md](research.md) for how.

## `internal/library` (new)

| Entity | Fields | Notes |
| --- | --- | --- |
| `Library` | `Dir` (absolute, `/`), `LookedIn []string`, `Files map[string]repo.Entry`, `Components map[Kind][]string` | `nil` when none is installed; `LookedIn` is kept apart for `packs`. Keys of `Files` are `<library>/<kind>s/<name>/…`. Only manifests and `templates/` are listed (R2). |
| `Find(started string)` | → `Dir`, `LookedIn` | R1. |
| `Open(dir)` | → `*Library` | Lists with `ReadDir` and `WalkDir`; no link is followed. |
| `Fingerprint(files, read)` | → `"sha256:<64 hex>"` | R4; usable on any listing. |

## `internal/pins` (new)

| Entity | Fields | Notes |
| --- | --- | --- |
| `Pin` | `Kind`, `Name`, `Version semver.Version`, `Source` (`library`), `Fingerprint`, `Place text.Place` | One entry of `.bondstone/pins.yaml`. |
| `Change` | `Action` (`pinned`, `moved`, `unpinned`), `Kind`, `Name`, `Version`, `Previous *Version`, `Fingerprint *string`, `ContentOnly bool` | One line of `update`'s output. |
| `Plan(current, wanted []Pin, names []string)` | → `changes`, `unchanged int`, `unknown []string`, `next []Pin` | R6; names limit what changes. |
| `Encode(pins, old []byte)` | → bytes, or nil to delete | Fixed form; CRLF and BOM of `old` kept (REQ-CMP-012). |

Sort order everywhere: kind (pack, bridge, preset), then name.

## `internal/config` (changed)

| Entity | Change |
| --- | --- |
| `Kind` | + `PresetKind`. |
| `Component` | + `Source` (`repository` or `library`), `NamedBy []Naming` (each entry that names it: the layer, `profile` or a preset, and its `semver.Ref`), `Extends`, `Packs`, `Bridges []semver.Ref` (presets), `Severities []SeverityEntry`, `Locks []LockEntry` (presets), `Fingerprint` (library copies), `Copies []Copy` (every copy found, for messages and `packs`). `Ref` gives way to `NamedBy`. |
| `Copy` | `Source`, `Dir`, `Version`, `HasVersion`, `Description` | A copy that was found, taken or not. |
| `Profile` | + `Extends []semver.Ref`, `ExtendsPlace`, `Severities []SeverityEntry`, `Waivers []Waiver`. |
| `SeverityEntry` | `Name`, `Severity`, `KeyPlace`, `Place` | One entry of `severities`. |
| `LockEntry` | `Name`, `Known *bool`, `Place` | One entry of `locks`. |
| `Waiver` | `Rule`, `Node`, `File`, `All *bool`, `Until` (date, may be unset), `Reason`, `Place` (the list entry), `Present map[string]bool` | Read as the configuration reads; judged by `gate`. |
| `Model` | + `Presets []*Component` (in order of application), `Library *library.Library`, `Pins []pins.Pin`, `PinsRead bool`, `severity map[string]effective`, `locked map[string]lockInfo`. + `Severity(name)`, `Locked(name)`, `RuleInUse(name)`, `IsDiffRule(name)`, `FromLibrary() []*Component`. |
| `Load(r, lib)` | Takes the library; reads presets, copies, pins, severities, locks and waivers (R3, R5, R8). Returns the model even with errors, as before. |
| `VerifyPins(m)` | → diagnostics (not pinned, pin not accepted) and an `*diag.EnvError` (not installed, other version, other content) (R5). |
| `PinState(c)` | → `pinned`, `not pinned`, `differs`, `not installed`, for `packs`. |

`Counts` (in `diag`) gains `Presets`, counted from `Model.Presets`; preset rules count among `Rules`.

### Order of application

`Model.Presets` is the depth-first order of REQ-CFG-032; the layers of severities are the rules' declarations, then each preset's `severities` and `locks` in that order, then the profile's `severities` (R8). Locks only rise along that order.

## `internal/gate` (new)

| Entity | Fields | Notes |
| --- | --- | --- |
| `Run` | `Date` (a calendar day), `Nodes map[string]bool` (nil for `profile check`), `Files func(string) bool` | What a run knows besides the model. |
| `Apply(m, diags, run)` | → diagnostics | Severity, then waivers, then checks on waivers when `Nodes` is set (R9). |

Waiver states, decided in `Apply`: *invalid* (drops nothing, `waiver.invalid`), *expired* (`until` before `Date`: drops nothing, `waiver.expired`), *in force* (drops; `waiver.unused` when it dropped nothing and its rule is not a diff rule).

## `internal/diag` (changed)

| Entity | Change |
| --- | --- |
| `Checks` | + `waiver.invalid`, `waiver.expired` (error), `waiver.unused` (warn). |
| `Problem` | + kinds for presets, circles, copies, pins (unreadable pins file with its own hint), severities, locks and waivers; each with a hint. |
| `Counts` | + `Presets` (first). |
| `Report` | + `Packs *PacksPart`, `Update *UpdatePart`; `NewReport` takes `strict`. |
| `PacksPart` | `Library *string`, `LookedIn []string`, `Components []ComponentLine` (kind, name, version, source, description, used, pin, named-by). |
| `UpdatePart` | `Changes []pins.Change`, `Pins` (counts pinned, moved, unpinned, unchanged), `Refused *EnvError`, `Restored *int`. |

## `internal/documents` (changed)

`Check` also gives the ids of the graph's nodes, for `gate.Run.Nodes`.

## `internal/cli` (changed)

`check` and `profile check` take `--strict` and `--date`; new `packs.go` and `update.go`. `Main` passes `args[0]` to `library.Find`.

## Files of a repository

| Path | Written by | Read by |
| --- | --- | --- |
| `.bondstone/presets/<name>/preset.yaml` | people | every command |
| `.bondstone/pins.yaml` | `bondstone update` only | every command |
| `<prefix>/share/bondstone/library/<kind>s/<name>/` | the library's installer; in tests, the harness | every command, from disk |
