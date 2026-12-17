# Data model: Library

What each package gains. The JSON of `init` is CMD-init's *Machine output*; this file names the Go types that hold it, and the data of packaging ([research.md](research.md)).

## `internal/diag` (`init.go`)

```text
InitPart             on Report.Init, set on every report of init (R5)
  DryRun      bool
  Target      *InitTarget      nil when refused
  Components  []InitComponent  in the order of the profile
  Profile     *InitProfile     nil when refused
  Changes     []EditChange     profile, pins, then views; empty when refused
  Update      *UpdatePart      the pins, as update gives them (pin-changes, pins)
  Gen         *GenPart         the views, as gen gives them (views)
  Check       *CheckCounts     errors, warnings of the check after setup; nil when refused
  Refused     *EnvError        message and hint of a refusal, or nil

InitTarget      Branch string; From string   "option" | "origin" | "current"
InitComponent   Kind ("preset" | "adapter"), Name, Range, Version, Source ("repository" | "library")
InitProfile     File string (".bondstone/profile.yaml"); Text string
CheckCounts     Errors, Warnings int
```

## `internal/cli` (`init.go`)

```text
initOptions     Presets, Adapters []string   "<name>" or "<name>@<range>", as given
                Target string; Managed, Code []string; DryRun bool
```

The states of a run, each step on a `repo.With` copy (R1):

```text
start ─ profile on disk ──────────────────────────────▶ refused (1)
  │
  ├─ no target branch ───────────────────────────────▶ refused (1)
  ├─ pass 1: ranges * ─ error ───────────────────────▶ refused (1), diagnostics
  ├─ pass 2: ranges written ─ error ─────────────────▶ refused (1), diagnostics
  ├─ pins planned (planPins) ─ views judged (Make, Judge) ─ check counted
  └─ --dry-run ? ──────────────────────────────────────▶ ok (0), nothing written
                 └─ writeFiles ─ cannot write ─────────▶ environment (3)
                               └───────────────────────▶ ok (0)
```

## `internal/repo`

```text
TargetBranch(root) (branch, from string)   origin/HEAD, else HEAD's branch; "" when neither (R3)
```

## `internal/config`

```text
Commands      []string                      the commands a fix may name; no Built (R6)
Vocabulary()  map[string][]string           keys per file and part, traits, selector keys,
                                            requirements per kind, placeholders; for TestFormatReference (R15)
```

## `internal/dist` (R7, R8, R10, R11)

```text
Build(root, commit string, engine, library string, out string) ([]string, error)
                                  writes the archives of the packages given ("" for none) and SHA256SUMS
EngineVersion(r *repo.Repo) (string, error)    the const Engine of internal/version/version.go at the commit
Platforms   linux-amd64, linux-arm64, darwin-amd64, darwin-arm64, windows-amd64, windows-arm64

Entry       Path string; Mode int64 (0644 | 0755); Body []byte     one file of an archive
            written sorted by Path, with the commit's time, uid/gid 0, no names

Tag(tag string, engine string) (Plan, error)
Plan        Package ("engine" | "library"); Version string; Prerelease bool

Formula(pkg, version string, sums map[string]string, urlBase string) string
```

The archives:

```text
bondstone-<v>-<os>-<arch>.tar.gz | .zip (windows)
  bin/bondstone[.exe]
  share/bondstone/skill/bondstone/SKILL.md
  share/doc/bondstone/LICENSE

bondstone-library-<v>.tar.gz and .zip
  share/bondstone/library/{packs,bridges,adapters,presets}/<name>/…   every file of library/
  share/bondstone/library/adapters/<adapter>/companion/{extension,preset}/…
                                       from companion/<tool.name of the adapter>/
  share/doc/bondstone-library/LICENSE

SHA256SUMS                             "<sha256>  <archive>\n", sorted by name
```
