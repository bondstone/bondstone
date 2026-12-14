# Research: Sources

The requirements under `delivers` and the references CMD-update, CMD-packs, CMD-profile-check, CMD-check and CMD-pack-test fix the behaviour. This file records only how it is built, choosing the simplest way the requirements allow. Nothing was left to clarify; one point needs the user's choice (R12).

## R1. One package, `sources`, holds everything about a git source

**Decision**: A new package `internal/sources` holds what a source is and everything that runs git for one. `Source` has `Git` (as written, user info included), `URL` (without user info), `Ref` and `Path`. `ID()` is URL, NUL, ref, NUL, path, which tells two entries apart (REQ-CMP-014); `Name()` is `<URL>@<ref>` followed by `:<path>` when there is a path (REQ-CMP-008); `Prefix()` is `<`, URL, `@`, ref, `>/`, then the path and `/` when there is one (REQ-CMP-016). `CheckURL`, `CheckRef` and `CheckPath` say what is wrong with a value, without running git, for the readers of the profile, the presets and the pins to report at its place. `Store` is the folder of fetched sources; `Fetch`, `FetchPinned` and `Has` run git (R4, R5); `Open` gives a source at a commit as a library (R2). The package reports nothing itself; the loader and `update` do.

**Rationale**: Validation, naming, fetching and reading share one identity and one place where user info is removed; one package keeps them from drifting, and the rest of the engine sees a source only as one more library.

**Alternatives considered**: Putting fetching into `repo` (it sees the repository being checked, not other repositories); validation inside `config` (pins and the profile both need it, and `update` needs the same names).

## R2. A git source is read as a library

**Decision**: `library.Library` gains a reader of its own: a function that gives the bytes of a listed file, used instead of the disk when set. `sources.Open(store, src, commit)` lists the files of the commit below the source's `path` with `ls-tree -r -z --full-tree <commit> -- <path>` and reads them through one `cat-file --batch`, as `repo.AtCommit` reads a base commit (a twin of it for a bare repository, R4). Only the manifests and the files below `templates/` of the folders `packs/`, `bridges/`, `adapters/` and `presets/` are listed, keyed by `Prefix()` and their path below `path`, so that `<file://…/team.git@main>/bondstone/packs/adr/pack.yaml` is both the key and the name in output. A symbolic link is listed as one, as in an installed library; a submodule as an entry that cannot be read, reported as a submodule that bondstone does not follow. A listing with no entry at all, when the source has a path, is a folder the commit lacks. `Library.Fingerprint` then fingerprints a component of a source exactly as one of the installed library (REQ-CMP-004).

The loader already reads a second library with a prefix of its own, the source of a component under test; it now holds a list of libraries, the git sources in their order, and `libraryOf` takes the one whose prefix is the longest that the path starts with, since one source may lie in a folder of another at the same URL and ref.

**Rationale**: Every rule about reading a component, its symbolic links, case and line endings, and its fingerprint, holds for a source with no code of its own (REQ-CMP-016). Blobs are the stored bytes, so no git setting and no `.gitattributes` changes them.

**Alternatives considered**: A reader interface for every place a component lies (a larger change of `config` for the same result); checking a source out into a temporary folder (git's conversions, and a write on every command).

## R3. The loader collects sources and asks a policy for their commits

**Decision**: The profile reads `sources` (REQ-CFG-006), a preset reads it in its manifest (REQ-CFG-031), and `peek` reads it quietly, as it reads what a preset names. In `settle`, each round lists the profile's valid sources, then those of each preset in the order in which the presets are applied; a source already listed keeps its place, so the list only grows (ADR-070), and a new source empties the cache of copies, since it may hold copies of any component. The rounds end when neither the picks nor the list change. `copiesOf` looks in the repository, the source of a component under test, each readable git source in order, then the installed library (REQ-CMP-002).

For each source, the loader asks a policy for the commit to read: `Load` uses the offline policy, which takes the commit of the source's pin, the state *not pinned* without one, and *not fetched* when the store lacks that commit; `LoadWith` takes another policy, which `update` gives (R9) and `pack test` gives (R11). `Model.Sources` keeps, for each source in order, the entries that name it with their places, its pin, its state and its library. A source that cannot be read, not pinned or not fetched, holds nothing, and while one is listed the loader reports no component for which no copy was found, since that source might hold it (REQ-CMP-006). A `path` that the commit lacks is reported at the `path` of each entry that names the source (REQ-CMP-016).

**Rationale**: Sources are found as presets are found, so only the loader knows them all; the policy is the one thing that differs between `check`, `update`, `update --restore` and a fixture. The base of a check, loaded with `Load` on a commit, reads its sources offline at the commits its own pins name, with no code of its own.

**Alternatives considered**: Resolving every source before loading (impossible: presets in sources list more sources); fetching inside the loader (the network would then be one argument away from every command).

## R4. The folder of fetched sources

**Decision**: The store is `bondstone/sources/` in the folder that `git rev-parse --git-common-dir` names, made absolute against the root of the working tree, and asked for only when a source is listed. Each URL without user info has one bare repository there, named by the first 24 hexadecimal digits of the SHA-256 of that URL, made with `git init --bare -q` by `update` alone. Every git command on it runs with `--git-dir=<bare>`, `--no-replace-objects` and git's local environment variables removed (`GIT_DIR`, `GIT_WORK_TREE`, `GIT_INDEX_FILE`, `GIT_OBJECT_DIRECTORY`, `GIT_ALTERNATE_OBJECT_DIRECTORIES`, `GIT_COMMON_DIR` and the rest of `git rev-parse --local-env-vars`), so that a hook that sets them cannot turn a read of a source into a read of the repository. Each fetched commit is kept by a ref `refs/bondstone/<commit>`, written with `update-ref`, so that no `gc` ever prunes a commit that a branch or worktree pins; nothing is removed. `Has(url, commit)` is `rev-parse --verify --quiet <commit>^{commit}` on the bare repository, false when it does not exist.

**Rationale**: ADR-068 fixes the place and the reading from objects; a hash keeps names short on Windows and free of characters a folder cannot hold. Removing git's local variables is the only way a git command started inside a hook reads the repository it is told to.

## R5. Fetching

**Decision** (ADR-071): `Fetch(src)` resolves the ref as `git fetch` does, without parsing git's messages: for a name, `git ls-remote <git>` lists the source's refs, and the first of `<ref>`, `refs/<ref>`, `refs/tags/<ref>`, `refs/heads/<ref>`, `refs/remotes/<ref>` and `refs/remotes/<ref>/HEAD` that the list holds is fetched with `git -c gc.auto=0 fetch --no-tags -q <git> <full ref>`, and its commit is `rev-parse --verify FETCH_HEAD^{commit}`, so a tag beats a branch of the same name and an annotated tag gives its commit. A name that the list does not hold is a ref that names nothing (REQ-CMP-015). For a commit id, and for `FetchPinned(src, commit)` of `--restore`, it fetches every branch and tag, `+refs/heads/*:refs/bondstone/heads/*` and `+refs/tags/*:refs/bondstone/tags/*`, and then looks for the commit; one it still lacks names nothing, or, for a pin, cannot be fetched (REQ-CMP-010). A source is fetched once per run. A failed `ls-remote` or `fetch` is an environment error that names the source and gives what git reported, without user info (R6).

**Rationale**: Resolving from the list of refs is exactly the rule that `git fetch` applies to the refs of the server, works with git 2.25 against any server, and tells a ref that names nothing from a server that cannot be reached without reading localized text. Fetching all branches and tags is the only way git 2.25 can fetch a commit by its id from any server (ADR-068).

**Alternatives considered**: Parsing `couldn't find remote ref` from `git fetch` (depends on git's wording and language); fetching every ref on every update (more data for nothing).

## R6. No prompt, no user info

**Decision**: Every git command of `sources` that may reach a URL runs with standard input empty, `GIT_TERMINAL_PROMPT=0`, `GIT_ASKPASS` set and empty (which makes git skip `core.askPass` and `SSH_ASKPASS`), `SSH_ASKPASS` removed, `SSH_ASKPASS_REQUIRE=never`, `GIT_ALLOW_PROTOCOL=https:http:ssh:git:file` (so that no `url.insteadOf` reaches another transport), `LC_ALL=C`, and, on Unix, in a session of its own, so that neither git nor ssh has a terminal to open (REQ-CMP-017). Credential helpers and an ssh agent work as configured. The URL with its user info goes only to `ls-remote` and `fetch` as an argument; git writes FETCH_HEAD with the URL anonymized, and no remote is configured, so no file of the store holds it. Every text of git that bondstone shows passes through `sources.Redact`, which replaces the URL as written with the URL without user info and then removes each remaining occurrence of the user info, the user name and the password.

**Rationale**: The settings are the ones git and OpenSSH read; a session of its own is the only way to keep ssh from `/dev/tty`. Redacting at the one place git's text enters the output covers every message and hint.

## R7. The file of pins holds two lists

**Decision**: `pins.Pin` gains `Git`, `Ref` and `Path`, set when `Source` is `git`, and `pins.Source` is gone: `library` and `git` are its two values. A new `pins.SourcePin` holds `Git`, `Ref`, `Path`, `Commit` and `Place`. `readPins` reads `pins` and `sources` with the keys that REQ-CMP-005 allows (a pin's `git`, `ref` and `path` only with `source: git`, `path` only when the source has one), each URL through `CheckURL` with user info refused without repeating it, each commit by the pattern of 40 or 64 lowercase hexadecimal digits, a second entry of one source, and a component pinned from a source that `sources` does not pin. `Encode(pins, sources, old)` writes the header, `pins:` when there is one, then `sources:` when there is one, in the orders and with the keys of REQ-CMP-008, and keeps the line endings and byte-order mark of `old` (REQ-CMP-012). `Plan` compares a pin's place too, and records the place it moved from; `PlanSources(current, wanted, moving)` gives the lines and counts of sources.

**Rationale**: The file stays one reviewed file (ADR-069), read by the reader of the configuration, so CRLF and a byte-order mark count for nothing.

## R8. Verifying the pins

**Decision**: `VerifyPins` checks the sources first, then the components, and still lets an environment error win over every diagnostic (REQ-CMP-007):

- A listed source without a pin of the same URL, ref and path: `config.invalid` at each entry that names it, saying it is not pinned and naming `bondstone update` (REQ-CMP-006). A ref changed in the profile is a source without a pin.
- A pinned source whose commit the store lacks: an environment error, `the source <name> is pinned at <12 digits> but not fetched`, with the hint of `update --restore` (REQ-CMP-007).
- A component taken from a git source or the library whose pin names another place: `config.invalid` at each entry that names it, `the <kind> <name> is pinned from <place> and taken from <place>`, naming `bondstone update`.
- A component of a git source at another version or with another fingerprint than its pin: an environment error, `the <kind> <name> <version> of <source> differs from its pin`, or `is pinned at … and found at …`, with the hint of `update --restore`, or `bondstone update` if the user agrees to move the pins.

The components are taken from `Model.FromOutside()`, which lists those of the library and of git sources; `FromLibrary` stays for no other caller and goes.

## R9. `bondstone update`

**Decision**: `runUpdate` loads with a policy that depends on the mode, then plans and writes as now:

- **Without names**: each source is fetched at its ref (`Fetch`) and read at the commit fetched. Every source pin that differs moves; every listed source without one is pinned; a pin of a source that nothing lists is removed.
- **With names**: a first load reads each pinned source at its pin (fetching the pinned commit when missing) and each source without a pin at its ref. The sources that a name concerns are those from which a named component is taken in that load, or from which a pin of a named component was taken. When one of them has a pinned commit other than its ref's commit, a second load reads those at their ref's commit, the others as before. Only the concerned sources' pins change, and the pins of the named components and of every component taken from a concerned source (REQ-CMP-009).
- **`--restore`**: each pinned source whose commit is missing is fetched with `FetchPinned`, one `fetched` line each; then `VerifyPins` runs as for every command; nothing is planned or written (REQ-CMP-010).

The configuration's problems, apart from those that the update resolves itself, stop it with exit status 2 (REQ-CMP-011); a fetch that fails, or a ref that names nothing, stops it with exit status 3 during the load, before any pin is planned (REQ-CMP-015). A name that is neither a component from outside the repository nor a pin is refused with `no component from outside the repository and no pin is named …`. `diag.UpdatePart` gains `SourceChanges`, `Sources` (counts), `Fetched`, and `ShowSources`, which is true when the configuration lists a source or the file pinned one, so that the `Sources:` line and the JSON keys follow REQ-CMP-008 and CMD-update.

**Rationale**: Two loads at most, and only with names, is the simplest way to know which sources a name concerns at the commits that are pinned, and what those sources hold at their new commits; without names one load does.

**Alternatives considered**: Moving every source on a named update (breaks REQ-CMP-009); planning sources before loading (sources come from presets in sources).

## R10. `bondstone packs`

**Decision**: `runPacks` loads with the offline policy. `diag.PacksPart` gains `Sources`, one line each: the sources of `Model.Sources` in their order, then each source that only the pins name, each with its pin's commit and whether the store has it. `Catalogue` adds the components of each readable source to the names it lists, keeps the order of `copiesOf`, so that a source's copies stand after the repository's and before the library's, and gives each line from a source `Source` `git` with its `Git`, `Ref` and `Path`; the pin state of a copy in use from a source is that of `VerifyPins` in words (REQ-CMP-013). A source that is not pinned or not fetched lists no components. `packs` still runs no network command and writes nothing.

## R11. Fixtures never fetch

**Decision**: `pack test` loads each fixture with the fixture policy, under which every listed source is *not fetched*, whether or not it is pinned, so that `VerifyPins` gives an environment error that names the source, and `runFixture` reports it as the check of a fixture that cannot run, at its `head/.bondstone/profile.yaml` (REQ-FXT-002). No git command reaches the source.

**Rationale**: The path for a check that cannot run exists; the policy is the only addition, and a fixture with a source but no pin is caught the same way.

## R12. The configuration of the base, for known violations

**Decision**: `known.baseModel` loads the base's configuration with `Load`, so its sources are read offline at the commits that the base's own pins name, and a source the store lacks holds nothing there. REQ-ADO-013 counts a component from outside the repository as in use at the base only when its pin at the base is its pin now. Today `known.inUse` compares pins only for the library; for a component of a git source it would compare versions only. The simplest code that holds REQ-ADO-013 changes two lines of `known/adopts.go`: `inUse` compares pins for every component not of the repository, and `pinnedAlike` compares the pin's source, URL, ref and path too.

**Decided by the user on 2026-12-14**: the first of the three choices below, a scenario designed first and CAP-adoption in `modifies` (plan.md, *Decided by the user*).

**The choice it needed**: that code is tagged for REQ-ADO-013, of CAP-adoption, which the feature does not list under `modifies`, so `living-specs-updated` asks for CAP-adoption to change in this change. Either (recommended) a scenario of REQ-ADO-013 with a component of a git source pinned at another commit at the base is designed first, and CAP-adoption joins `modifies`; or the user agrees to a `Spec-Impact` trailer, since the requirement already says *outside the repository*; or the two lines are left out, and a component of a git source with the same version and another pin at the base counts as in use there, against REQ-ADO-013.

## R13. Tests

**Decision**: One testscript per scenario that this build adds: 46 across REQ-CMP-002, 005 to 010, 012 to 017 and REQ-FXT-002. Each writes its git sources as repositories in `$WORK`, with `git init`, commits and `git tag`, and names them as `file://$WORK/team.git`; none reaches the network. `acceptance-9-offline.txtar` holds scenario 9 of section 17 in parts: with a source and the installed library pinned, every command but `update` writes what it wrote before the source was moved away, `update` stops, and content that differs from its pin is detected in the source and in the library, comparing `check --format json` with `want.json`. The harness gains `gitserve NAME DIR USER:PASSWORD`, which serves the repositories of `DIR` over HTTP on `127.0.0.1` with `git http-backend` behind `net/http/cgi`, answers 401 to a request without those credentials, sets `$NAME` to its port, and stops with the script; both servers of REQ-CMP-017 are this one, one with no credential helper and one with the credentials in the URL. An askpass program that records that it ran is written by the script. Line endings and byte-order marks with `crlf` and `bom`; `core.autocrlf` and `.gitattributes` in a source; `\` in paths, and `file:///C:/…` URLs, under `[windows]`; a tag and a branch of one name, a commit as the ref, a source in a preset, two worktrees that pin different commits, and a clone. Unit tests where a script cannot see the detail: `CheckURL`, `CheckRef`, `CheckPath`, `Redact` and the order of ref rules in `sources`; `Encode`, `Plan` and `PlanSources` in `pins`; the longest prefix in `config`. `TestScripts` already holds *Every diagnostic has a hint* for every `req-cmp-` and `req-fxt-` script.

## R14. Tags

**Decision**: REQ-CMP-014 on `CheckURL`, `CheckRef`, `CheckPath` and the readers of `sources` in the profile and presets; REQ-CMP-015 on `Fetch`, `FetchPinned` and the store; REQ-CMP-016 on `sources.Open` and the reader of a library from a commit; REQ-CMP-017 on the environment of git and `Redact`; REQ-CMP-002 on the search order in `copiesOf` and the collection of sources in `settle`; REQ-CMP-005 on `readPins`; REQ-CMP-006 and REQ-CMP-007 on `VerifyPins`; REQ-CMP-008, 009, 010 and 012 on `pins` and `runUpdate`; REQ-CMP-011 on the stop in `runUpdate`; REQ-CMP-013 on `Catalogue` and `runPacks`; REQ-CFG-006 on reading `sources` in the profile; REQ-CFG-009 on `loadComponent` from a source; REQ-CFG-031 on `presetManifest`; REQ-FXT-002 on the fixture policy. No requirement of this build lacks code of its own.
