# Data model: Sources

What each package gains. Behaviour is in the requirements; the choices are in [research.md](research.md).

## sources (new)

| Name | What it holds or does |
| --- | --- |
| `Source` | `Git` (the URL as written, user info included; never shown), `URL` (without user info), `Ref`, `Path` (`""` for the root). |
| `(Source).ID()` | URL, NUL, ref, NUL, path: two entries with the same ID are one source (REQ-CMP-014). |
| `(Source).Name()` | `<URL>@<ref>`, then `:<path>` when there is one: how output and pins name it (REQ-CMP-008). |
| `(Source).Prefix()` | `<<URL>@<ref>>/`, then `<path>/`: how its files are named (REQ-CMP-016). |
| `CheckURL(s) (url, problem string)` | The URL without user info, or why it is no URL of `https`, `http`, `ssh`, `git` or `file`, or `[<user>@]<host>:<path>` with a host of two characters or more, or starts with `-`. Runs no git. |
| `CheckRef(s) string`, `CheckPath(s) string` | Why a ref is neither a full commit id nor a name that git allows, `refs/` included; why a path is not relative with `/` and no `.` or `..`. |
| `IsCommit(ref) bool` | 40 or 64 lowercase hexadecimal digits. |
| `Store` | `Dir`: `<git common dir>/bondstone/sources`; `Found` false when git names no common folder. `OpenStore(root)` asks `rev-parse --git-common-dir` once. |
| `(Store).Has(url, commit) bool` | The bare repository of the URL holds the commit. |
| `(Store).Fetch(src) (commit string, env *diag.EnvError)` | Resolves and fetches the ref (R5); a commit id fetches every branch and tag. |
| `(Store).FetchPinned(src, commit) *diag.EnvError` | Fetches a pinned commit that is missing (REQ-CMP-010). |
| `(Store).Open(src, commit) (lib *library.Library, hasPath bool)` | The source at the commit as a library named by `Prefix()`, or `hasPath` false when the commit has no folder `Path`. |
| `Redact(src, text) string` | Git's text without the source's user info (REQ-CMP-017). |

## library

| Name | What it gains |
| --- | --- |
| `Library.reader` | A function that gives the bytes of a listed file; `Read` uses it, and the disk only without one. |
| `FromFiles(prefix, files, read)` | A library from a listing that is not a folder: what `sources.Open` builds. Its `Dir` is the source's `Name()`, never a path of the machine. |
| `ErrSubmodule` | `Read` of a submodule's entry. |

## repo

| Name | What it gains |
| --- | --- |
| `AtTree(gitDir, commit, under string)` | The files of a commit of a bare repository, below a folder, read with `--git-dir` and git's local environment variables removed; the twin of `AtCommit`. |

## pins

| Name | What it holds |
| --- | --- |
| `Pin.Source` | `library` or `git`; `Pin.Git`, `Pin.Ref`, `Pin.Path` with `git`. `Pin.Place()` names where it is pinned from: `library` or a source's `Name()`. |
| `SourcePin` | `Git`, `Ref`, `Path`, `Commit`, `Place` (where the entry starts). |
| `Change.MovedFrom *string` | For a move whose place changed: `library` or the source's name. `Change.Source`, `Git`, `Ref`, `Path`: where it is pinned from now, or was. |
| `SourceChange` | `Action` (`pinned`, `moved`, `unpinned`), the source, `Commit`, `Previous`. |
| `Encode(pins, sources, old)` | The file (REQ-CMP-008, REQ-CMP-012); nil when nothing is pinned. |
| `Plan(current, wanted, touched)` | As now, with the place compared; `touched` says which pins may change. |
| `PlanSources(current, wanted, moving)` | The lines and counts of sources; `moving` says which sources may move. |

## config

| Name | What it holds |
| --- | --- |
| `Profile.Sources`, `Component.Sources` | `[]SourceEntry`: a `sources.Source` and the places of the entry and of its `git`, `ref` and `path` (REQ-CFG-006, REQ-CFG-031). |
| `Model.Sources []*GitSource` | Each source searched, in order (ADR-070): `Source`, `Entries` (every entry that names it), `Pin *pins.SourcePin`, `Commit`, `State` (`read`, `not pinned`, `not fetched`, `no path`), `Lib *library.Library`. |
| `Model.SourcePins []pins.SourcePin` | The pins of `sources`, in the order of the file. |
| `Policy` | `func(src sources.Source, pin *pins.SourcePin) (commit string, state SourceState, env *diag.EnvError)`: the commit a source is read at. `Offline(store)` is the default; `NeverFetched` is that of fixtures. |
| `LoadWith(r, lib, source, policy)` | `Load` with another policy; `Load` is `LoadWith` with `Offline`. |
| `FromGit` | The third place a component is taken from, beside `FromRepository` and `FromLibrary`; `Component.Git *GitSource` names it. |
| `(*Model).FromOutside()` | The components taken from the library or a git source, sorted as pins are; replaces `FromLibrary`. |
| `(*Model).VerifyPins()` | Sources first, then components (R8). |
| `(*Model).PinState(c)` | `pinned`, `not pinned`, `differs`, and now for a copy of a git source too. |

## diag

| Name | What it gains |
| --- | --- |
| `UpdatePart.SourceChanges`, `.Sources` (`PinCounts`), `.Fetched`, `.ShowSources` | What CMD-update's text and JSON need. |
| `PacksPart.Sources []SourceLine` | `Git`, `Ref`, `Path`, `Commit` (`""` without a pin), `Fetched`. |
| `ComponentLine.Git`, `.Ref`, `.Path` | For a copy from a git source; `Source` is `git` then. |
| Problems | `ProblemSourceEntry` (a source that does not fit, or is listed twice), `ProblemSourcePath` (a folder the commit lacks), `ProblemPinnedElsewhere`, `ProblemSubmodule`, each with a hint (REQ-OUT-005). The hint of a source that is not pinned is that of `ProblemNotPinned`. |

## cli

| Name | What it gains |
| --- | --- |
| `runUpdate` | The three modes of R9, the fetched lines, the plans of sources and components. |
| `runPacks` | The lines of sources. |
| `packtest` closures | Load with `NeverFetched`. |

## Lifecycle of a source in one clone

| State | How it comes about | What every command but `update` does | What leaves it |
| --- | --- | --- | --- |
| listed, not pinned | a source added to the profile or a preset, or its `ref` or `path` changed | `config.invalid` at each entry that names it; no component reported missing | `update` fetches and pins it |
| pinned, fetched | `update`, or `update --restore` | reads it at the pinned commit, offline | `update` moves its pin when its ref names another commit |
| pinned, not fetched | a clone, or a store deleted by hand | environment error, nothing else reported | `update --restore` fetches the pinned commit |
| pinned, nothing lists it | the source removed from the configuration | nothing | `update` removes the pin |

The commits fetched stay in the store whatever happens to the pins.
