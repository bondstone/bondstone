# Data model: Load

These are the in-memory structures of the engine for this build, by package. Their validation rules are the requirements named next to them, which are not repeated here. Every value read from a file keeps its `Place`, so that every diagnostic about it can name where it is.

## internal/text

| Entity | Fields | Notes |
| --- | --- | --- |
| `Source` | `Path` (repository-relative, `/`), `Text` (normalised: no BOM, LF only), `HadBOM`, `LineStarts []int`, `origOffsets` | Built from bytes. Fails when the bytes are not UTF-8 (REQ-CFG-002). `Pos(offset)` gives line and column in characters. `OrigOffset(offset)` maps back to the original bytes, for editing (research R3). |
| `Place` | `File`, `Line`, `Column` (0 = no line) | Lines and columns count from 1. |

## internal/repo

| Entity | Fields | Notes |
| --- | --- | --- |
| `Repo` | `Root` (absolute), `Files map[string]Entry` | Built by `Open(dir)` from the two `git ls-files` calls (research R7). |
| `Entry` | `Path`, `Symlink bool`, `Tracked bool` | Mode `120000` when tracked, `os.Lstat` when untracked. |

`Repo.Read(path)` returns the bytes of a path in `Files` that is not a symbolic link. `Repo.HasDir(prefix)` tells whether any path lies under a folder; a folder that is itself a symbolic link shows up as one path, so `Lookup(path)` reports that.

## internal/yamlx

| Entity | Fields | Notes |
| --- | --- | --- |
| `Doc` | `Source`, `Root *Node` | One document only. Anchors, aliases, merge keys, tags and duplicate keys are reported while it is built (REQ-CFG-005). |
| `Node` | `Kind` (scalar, sequence, mapping, null), `Text` (as written for a plain scalar, content for a quoted one), `Style`, `Place`, `Items []*Node`, `Pairs []Pair` | `Pair` = `Key *Node`, `Value *Node`. |
| `Reader` | | Typed access that reports and carries on: `Map(node, allowed keys, required keys)`, `Text`, `NonEmptyText`, `Bool`, `Int`, `Date`, `Version`, `Range`, `Name`, `List`, `NameList`. Each returns its value and whether it could be read. Problems go to a `diag.Sink`. |

## internal/semver

| Entity | Fields | Notes |
| --- | --- | --- |
| `Version` | `Major`, `Minor`, `Patch` | Written exactly `X.Y.Z` (research R6). |
| `Range` | `Text`, `Comparators []Comparator` | `Accepts(Version)`. The syntax is REQ-CFG-008's. |
| `Ref` | `Name`, `Range`, `Place` | One entry `name@range` in a list (REQ-CFG-008). |

## internal/pattern

| Entity | Notes |
| --- | --- |
| `Check(p string) error` | The error names lookaround, a backreference, Go's syntax error, or a construct that RE2, Go and Rust do not share (research R5, REQ-CFG-024). |

## internal/config: the model

| Entity | Fields | Rules |
| --- | --- | --- |
| `Profile` | `Engine Range`, `Target`, `Packs []Ref`, `Bridges []Ref`, `Managed []PathGlob`, `NotDocuments []PathGlob`, `Code{Include, Exclude []PathGlob; Comments []CommentEntry}`, `Roles map[role][]NameRef`, `Rules map[name]*Rule`, `Views map[name]*View` | REQ-CFG-006, REQ-CFG-007, REQ-CFG-025. Its rules and views are named `profile/<name>`. |
| `CommentEntry` | `Files PathGlob`, `Marks []string` | Marks are not empty. |
| `Component` | `Kind` (pack or bridge), `Name`, `Dir`, `Manifest` path, `Ref` (the entry that named it), `Version`, `Engine Range`, `Description`, `Unreadable bool` | REQ-CFG-009, REQ-CFG-010, REQ-CFG-011. An unreadable component takes part in resolution only to stop follow-on reports (research R12). |
| `Pack` | `Component`, `Types map[name]*Type`, `Links map[name]*Link`, `Rules`, `Views`, `Templates []string` | REQ-CFG-012, REQ-CFG-026. |
| `Bridge` | `Component`, `Requires{Packs, Bridges []Ref; Roles []RoleRef}`, `Roles map[role][]NameRef`, `Links`, `Rules`, `Views` | REQ-CFG-020. Defines no types. |
| `Type` | `Pack`, `Name`, `Description`, `ID IDPattern`, `Path *PathPattern` (document type) or `ItemOf NameRef`, `Section`, `Heading HeadingPattern` (item type), `Fields map[name]*Field`, `Sections []string`, `Traits Traits`, `Place` | REQ-CFG-012 to REQ-CFG-018. Item types: REQ-CFG-016. |
| `IDPattern` | `Text`, `Parts []Part` (literal, `{n}`/`{n:K}`, `{slug}`, `{field}`, `{document.field}`) | REQ-CFG-013. |
| `PathPattern` | `Text`, `Parts` (literal, `{id}`, `{slug}`) | REQ-CFG-014, REQ-CFG-025. |
| `HeadingPattern` | `Level` (2–6), `Parts` (`{id}`, `{title}` once each) | REQ-CFG-016. |
| `Field` | `Name`, `Type` (text, date, integer, boolean, version), `Required`, `Many`, `Values []Value`, `Pattern`, `Default`, `Description` | REQ-CFG-015, REQ-CFG-024. Reserved names: `id`, `type`, `title`, `status`, `owner`. |
| `Traits` | `Lifecycle *Lifecycle`, `DerivedStatus []Derived`, `Finished []string`, `Owned`, `Immutable *{Statuses, Fields}`, `Supersedable *{Link NameRef; Status}`, `CodeTraceable *{NeedsCode, Retired []string; Severity}`, `Indexed` | REQ-CFG-017, REQ-CFG-018. |
| `Lifecycle` | `Statuses []string`, `New []string`, `Steps map[status][]status`, `Default` (item types only) | REQ-CFG-017. |
| `Derived` | `Status`, `When{Exists or TasksDone PathGlob}` | REQ-CFG-017, REQ-CFG-025. |
| `Link` | `Owner` (component), `Name`, `Description`, `From`, `To []Endpoint`, `Inverse`, `Min`, `Max *int` | REQ-CFG-019. |
| `Endpoint` | `Type NameRef` or `Role` | Resolved against what the owner may name (REQ-CFG-019). |
| `NameRef` | `Text` (`name` or `component/name`), `Place`, resolved target | REQ-CFG-021. |
| `Rule` | `Owner`, `Name`, `Kind` (node, exists, diff), `Severity`, `Lock`, `Known`, `Description`, `Select *Selector`, `Files []PathGlob`, `On []Trigger`, `Require []Requirement`, `Exempt`, `Hint`, `Fix`, `Place` | REQ-CFG-022. Keys and shapes are checked, and the names inside selectors and requirements are resolved once every component is loaded (REQ-CFG-029). |
| `Selector` | `Type`, `Role`, `Trait`, `Status []string`, `TypeRefs []NameRef` (the types it names, for its statuses and fields), `Finished`, `Tagged *bool`, `Fields map[field][]Value`, `All`, `Any []Selector`, `Not *Selector`, `Base *Selector` (diff rules only) | REQ-CFG-022. |
| `Requirement` | `Asks` (one key), `Settings` (that key's own), `Any []Requirement` | REQ-CFG-022. The allowed keys and settings come from a table per rule kind. |
| `Trigger` | `Code` or `Paths []PathGlob` or `Nodes *Selector`, `Changes []string` | REQ-CFG-022. |
| `View` | `Owner`, `Name`, `File PathGlob`, `Layout` (table, tree, matrix), `Title`, `Reverse`, `Select`, `Columns []string`, `Follow []string`, `Rows`, `MatrixColumns *Selector`, `Path []string` | REQ-CFG-023. Names in columns, follow and path are resolved (REQ-CFG-029), and no two views write the same file, case ignored (REQ-CFG-030). |
| `PathGlob` | `Text`, `Place` | Relative, `/`, no `..`, backslash or drive letter (REQ-CFG-025). |
| `Model` | `Profile`, `Packs`, `Bridges map[name]*Component`, `Index` (short name to declarations, by kind: type, link, rule, view), `RoleHolders map[role][]*Type`, `Counts` | Built by `Load` (research R12). `Counts` feeds REQ-CFG-028. |

### Name index and qualification (REQ-CFG-021)

For each of type, link, rule and view, `Index[kind][short]` lists the components in use that declare `short`. A reference resolves like this:

- **`short`:** resolves when exactly one component declares it. With several it is ambiguous, and with none it is unknown.
- **`c/short`:** resolves when `c` is in use and declares `short`.
- **Roles:** never qualified.
- **Unreadable components:** a reference that could land in one resolves silently.

### Groups (REQ-CFG-027)

A union-find over the packs in use. Each bridge joins:

- the packs it requires;
- the packs of the types its `roles` name;
- the packs of the types that hold a role it requires or names in a link endpoint.

Role holders come from every bridge and the profile. Groups are sorted by their smallest pack name, and the packs inside a group by name.

## internal/diag

| Entity | Fields | Notes |
| --- | --- | --- |
| `Check` | `ID` (`area.check`), `Default` severity, `Fires`, `Why`, `Fix` | The registry holds `config.invalid` (error) and `config.unconnected` (warn) (REQ-OUT-005). |
| `Diagnostic` | `Rule`, `Severity`, `Place`, `Message`, `Hint`, `Fix *string` | `Hint` is never empty. `Fix` is always nil in this build. |
| `Sink` | | Collects diagnostics. Readers report into it and carry on. |
| `EnvError` | `Message`, `Hint` | Stops the run with outcome `environment` (REQ-OUT-003). |
| `Outcome` | `ok` 0, `violations` 1, `configuration` 2, `environment` 3 | The highest one wins (REQ-OUT-004). |
| `Report` | `Command`, `Outcome`, `Diagnostics` (sorted), `Summary{Errors, Warnings, Infos}`, `Loaded *Counts`, `Error *EnvError` | Rendered as text or JSON (contracts/cli-profile-check.md). |

## States

There is no persistent state. One run goes: open the repository, then read the profile, then check the engine, then load the components, then resolve, then report. An environment error ends the run at any step before resolving.
