---
id: CAP-setup
type: capability
title: Setup
status: active
owner: Adam Dworzyński
code: SET
depends-on: [CAP-configuration, CAP-components, CAP-views, CAP-adoption, CAP-output]
constrained-by: [ADR-029, ADR-033, ADR-034, ADR-061, ADR-074, ADR-075, ADR-076, ADR-077]
---
## Purpose

People install bondstone with one command for the engine and one for the library, from archives that are built from one commit, whatever the line endings of the machine that builds them, and published only when the user pushes a tag: through an install script for sh or PowerShell, or through Homebrew. The engine's package carries the general skill for agents, and the library's carries the Spec Kit companion beside its adapter, each as its tool installs it. `bondstone init` then sets a repository up in one run: it writes a whole starting profile from its options, pins what it takes from the installed library and writes the views, never writes over a profile, and counts what a check finds in documents that existed before, leaving the decision about them to the user. A README says how to install, how to set a repository up and adopt bondstone, how to install the skill and the companion, and shows git hooks, an agent stop hook and CI.

## Requirements

### REQ-SET-001: Build the engine's package

status: active

Building the engine's package for a version SHALL write, for each of `linux-amd64`, `linux-arm64`, `darwin-amd64`, `darwin-arm64`, `windows-amd64` and `windows-arm64`, one archive `bondstone-<version>-<os>-<arch>.tar.gz`, or `.zip` for Windows, that holds exactly `bin/bondstone` (`bin/bondstone.exe` on Windows), built for that platform without cgo, `share/bondstone/skill/bondstone/SKILL.md`, the general skill, and `share/doc/bondstone/LICENSE`; the engine in it SHALL have the version of the package as its own, which the `engine` range of a profile accepts or not, and building SHALL refuse, writing nothing, a version that is not the engine's own. The engine's own version MAY have a pre-release part, such as `1.1.0-rc.1`; the ranges of profiles and components accept it as they accept the version without that part.

#### Scenario: The archives

- GIVEN this repository at a commit whose engine's version is 1.0.0
- WHEN the engine's package is built for 1.0.0
- THEN it writes the six archives `bondstone-1.0.0-linux-amd64.tar.gz`, `bondstone-1.0.0-linux-arm64.tar.gz`, `bondstone-1.0.0-darwin-amd64.tar.gz`, `bondstone-1.0.0-darwin-arm64.tar.gz`, `bondstone-1.0.0-windows-amd64.zip` and `bondstone-1.0.0-windows-arm64.zip`, each holding the three files and nothing else, with `bin/bondstone` executable, and the skill in each is the text of `skill/bondstone/SKILL.md` at that commit; the engine of the archive for the platform of the test, in a repository whose profile has `engine: =1.0.0`, runs `bondstone profile check` with exit status 0, and with `engine: =1.0.1` stops with exit status 3

#### Scenario: Another version

- GIVEN the same commit
- WHEN the engine's package is built for 1.0.1
- THEN it says that 1.0.1 is not the engine's version 1.0.0, writes no archive, and fails

### REQ-SET-002: Build the library's package

status: active

Building the library's package for a version SHALL write `bondstone-library-<version>.tar.gz` and `bondstone-library-<version>.zip`, each holding `share/bondstone/library/` with the folder of every pack, bridge, adapter and preset of `library/`, its manifest, its templates and its fixtures, the Spec Kit companion of `companion/spec-kit/` as `share/bondstone/library/adapters/speckit/companion/extension/` and `share/bondstone/library/adapters/speckit/companion/preset/`, and `share/doc/bondstone-library/LICENSE`, and nothing else; every component SHALL have in the package the fingerprint that it has in `library/` at that commit.

#### Scenario: The archives

- GIVEN this repository at a commit
- WHEN the library's package is built for 1.0.0
- THEN it writes `bondstone-library-1.0.0.tar.gz` and `bondstone-library-1.0.0.zip` with the same files; every manifest, template and fixture of `library/` lies below `share/bondstone/library/` at the same path, every file of `companion/spec-kit/extension/` and `companion/spec-kit/preset/` below the companion's folders, and no other file but the license is there

#### Scenario: The pins of this repository hold

- GIVEN the library's package built from this repository's HEAD, unpacked into the prefix of the engine built from the same commit
- WHEN `bondstone update --restore` runs in this repository and in a copy of `example/`
- THEN each says that every pinned component is installed as pinned, and the exit status is 0

### REQ-SET-003: Pack the bytes that the commit holds

status: active

The packages SHALL be built from the git objects of the commit they are built from, never from the files of a checkout, so that every file in an archive has the bytes that git stores for it, whatever line endings, byte-order marks or files that git does not track the working tree holds; and building twice from the same commit with the same Go toolchain SHALL write archives with the same bytes, their entries sorted by path, with the time of the commit as their time and no owner.

#### Scenario: CRLF and a byte-order mark in the checkout

- GIVEN two clones of this repository at the same commit, one checked out with LF line endings, the other with `core.autocrlf=true` and a byte-order mark added to `skill/bondstone/SKILL.md`, to `library/packs/adr/pack.yaml` and to `companion/spec-kit/extension/extension.yml` in its working tree, and an untracked file `library/packs/adr/notes.md`
- WHEN both packages are built for the same versions in each
- THEN the archives of both clones have the same bytes, every file in them has LF line endings and no byte-order mark, and neither holds `notes.md`

#### Scenario: Built twice

- GIVEN one clone of this repository
- WHEN the engine's and the library's packages are built twice from the same commit
- THEN both runs write the same bytes for every archive

### REQ-SET-004: List the checksums of the archives

status: active

Building the packages SHALL write, next to the archives, a file `SHA256SUMS` with one line per archive of the package, its SHA-256 in 64 lowercase hexadecimal digits, two spaces and its file name, sorted by file name and each ending in LF.

#### Scenario: The checksums

- GIVEN the archives of the engine's package for 1.0.0
- WHEN `sha256sum -c SHA256SUMS` runs next to them
- THEN every archive is listed in order of its name and is reported as OK, and the file has LF line endings

### REQ-SET-005: Install a package with one command

status: active

The scripts `install.sh`, for sh on Linux and macOS, and `install.ps1`, for PowerShell on Windows, SHALL each install one package, the engine by default or the library when given `library`, of the version that `--version` gives, else the highest version without a pre-release part among the tags `v<version>`, or `library-v<version>` for the library, that `git ls-remote --tags` lists for the repository, from that version's GitHub release, or from the folder that `--from` names; into the prefix that `--prefix` names, else, for the library, the prefix of the `bondstone` that `PATH` finds, the parent of its folder, else `$HOME/.local`, or `%LOCALAPPDATA%\Programs\bondstone` on Windows. Each SHALL verify the archive against `SHA256SUMS`, read as if every line ended in LF and without a byte-order mark, before it changes anything, replace the files of an earlier installation of the same package, the library's folder as a whole so that no component of an older version is left, say what it installed and where, and say how to add `<prefix>/bin` to `PATH` when it is not on it; when the archive does not match its checksum, or cannot be fetched, it SHALL say so, change nothing, and end with a status other than 0.

#### Scenario: Engine and library from a folder

- GIVEN a folder with the archives and `SHA256SUMS` of both packages for 1.0.0, built from this repository, and an empty folder `<tmp>/prefix`
- WHEN `install.sh --version 1.0.0 --from <folder> --prefix <tmp>/prefix` runs, then `install.sh library --version 1.0.0 --from <folder>` with `<tmp>/prefix/bin` first on `PATH`
- THEN `<tmp>/prefix/bin/bondstone` and `<tmp>/prefix/share/bondstone/skill/bondstone/SKILL.md` exist, the library lies in `<tmp>/prefix/share/bondstone/library/`, and `bondstone packs` lists the components of the library from there; both end with status 0

#### Scenario: A newer library replaces the older one

- GIVEN the prefix of *Engine and library from a folder*, and the library's package for 1.1.0, built from a copy of this repository whose library has no bridge `change-cli`
- WHEN `install.sh library --version 1.1.0 --from <folder>` runs
- THEN `<tmp>/prefix/share/bondstone/library/bridges/change-cli/` no longer exists, and `bondstone packs` lists no bridge `change-cli`

#### Scenario: A checksum that does not match

- GIVEN the folder of *Engine and library from a folder* with one byte of `bondstone-1.0.0-linux-amd64.tar.gz` changed, and the prefix after an installation of 1.0.0
- WHEN `install.sh --version 1.0.0 --from <folder>` runs on Linux on amd64
- THEN it says that the archive does not match its checksum, leaves every file of the prefix as it was, and ends with a status other than 0

#### Scenario: Checksums with CRLF and a byte-order mark

- GIVEN the folder of *Engine and library from a folder* whose `SHA256SUMS` has CRLF line endings, a byte-order mark, and the line of the engine's archive for the platform first, and an empty folder `<tmp>/prefix`
- WHEN `install.sh --version 1.0.0 --from <folder> --prefix <tmp>/prefix` runs on Linux or macOS
- THEN `<tmp>/prefix/bin/bondstone` exists, and the exit status is 0

#### Scenario: PowerShell on Windows

- GIVEN the folder of *Engine and library from a folder*, on Windows
- WHEN `install.ps1 -Version 1.0.0 -From <folder> -Prefix <tmp>\prefix` runs, then `install.ps1 library -Version 1.0.0 -From <folder>` with `<tmp>\prefix\bin` first on `PATH`
- THEN `<tmp>\prefix\bin\bondstone.exe` runs and `bondstone packs` lists the components of the library from `<tmp>\prefix\share\bondstone\library`

### REQ-SET-006: Install with Homebrew

status: active

Publishing a package SHALL write its Homebrew formula into the tap repository `bondstone/homebrew-tap`: `bondstone`, which installs the engine's archive for the platform, macOS or Linux on amd64 or arm64, by its URL in the release and its SHA-256; or `bondstone-library`, which depends on `bondstone` and installs the library's archive; so that Homebrew links the library to `<HOMEBREW_PREFIX>/share/bondstone/library`, where the engine, started as `<HOMEBREW_PREFIX>/bin/bondstone`, finds it.

#### Scenario: Both formulae

- GIVEN the formulae written for both packages for 1.0.0, with the URLs of a local folder that holds their archives, in a local tap, on macOS with Homebrew
- WHEN `brew install` installs `bondstone` and `bondstone-library` from that tap
- THEN `bondstone packs --format json` gives `<HOMEBREW_PREFIX>/share/bondstone/library` as the library and lists its components

### REQ-SET-007: Publish a package when the user pushes its tag

status: active

A package SHALL be published only by a workflow of this repository that runs on a tag that the user pushes, `v<version>` for the engine and `library-v<version>` for the library, with a semantic version: it SHALL build the package from the tagged commit, install it as REQ-SET-016 does on Linux, macOS and Windows, and only when that passes, create the GitHub release of the tag, with the archives, `SHA256SUMS`, `install.sh` and `install.ps1`, marked as a pre-release when the version has a pre-release part, and then, for a version without one, write the formula into the tap. A tag of the engine whose version is not the engine's own, a tag whose release exists already, and a failed installation SHALL publish nothing; nothing else, no branch, pull request or other tag, SHALL publish anything.

#### Scenario: The engine

- GIVEN the tag `v1.0.0` pushed on a commit whose engine's version is 1.0.0
- WHEN the workflow runs
- THEN the release `v1.0.0` holds the six archives of the engine, `SHA256SUMS`, `install.sh` and `install.ps1`, and the tap's formula `bondstone` names version 1.0.0 and the SHA-256 of the archives of macOS and Linux

#### Scenario: A tag of another version

- GIVEN the tag `v1.0.1` pushed on a commit whose engine's version is 1.0.0
- WHEN the workflow runs
- THEN it fails before it builds, naming both versions, and no release and no formula is written

#### Scenario: The library

- GIVEN the tag `library-v1.0.0` pushed on a commit of this repository
- WHEN the workflow runs
- THEN the release `library-v1.0.0` holds both archives of the library, `SHA256SUMS`, `install.sh` and `install.ps1`, and the tap's formula `bondstone-library` names version 1.0.0

#### Scenario: A pre-release

- GIVEN the tag `v1.1.0-rc.1` pushed on a commit whose engine's version is 1.1.0-rc.1
- WHEN the workflow runs
- THEN the release `v1.1.0-rc.1` is marked as a pre-release, and the tap's formula is not written

### REQ-SET-008: Set up a repository with init

status: active

`bondstone init` SHALL write `.bondstone/profile.yaml` at the root of the git working tree, with LF line endings and no byte-order mark, as exactly these lines, the optional ones only when their option is given: `# The profile of this repository, written by bondstone init. bondstone check reads it.`; `engine: ^<major>.<minor>` of the running engine; `target: <branch>`, the branch that `--target` gives, else the branch that `refs/remotes/origin/HEAD` names, else the current branch; `extends: [<name>@<range>, …]` for each `--preset`, in the order given; `adapters: [<name>@<range>, …]` for each `--adapter`, in the order given; `managed: ["<folder>", …]` for each `--managed`; and `code:` and `  include: ["<glob>", …]` for each `--code`; a component given as `<name>` SHALL be written with the caret range of the major and minor version of the copy it takes, `^<major>.<minor>`, and one given as `<name>@<range>` as given, in double quotes when it holds a space, a comma or a character that YAML reads otherwise at the start of a value; each copy taken from the repository's own `.bondstone/` first, then from the installed library, the highest version that fits.

#### Scenario: A new repository on a preset

- GIVEN a new git repository whose current branch is `main`, with no remote and no file, and the library of this repository installed
- WHEN `bondstone init --preset starter-cli` runs
- THEN `.bondstone/profile.yaml` is exactly the lines `# The profile of this repository, written by bondstone init. bondstone check reads it.`, `engine: ^1.0`, `target: main` and `extends: [starter-cli@^1.0]`, each ending in LF, and the exit status is 0

#### Scenario: Every option

- GIVEN a git repository whose `refs/remotes/origin/HEAD` names `refs/remotes/origin/trunk`, on a branch `adopt`, with a folder `docs/` and the library of this repository installed
- WHEN `bondstone init --preset starter --adapter speckit --managed docs --code "src/**" --code "**/*.go"` runs
- THEN the profile holds `target: trunk`, `extends: [starter@^1.0]`, `adapters: [speckit@^1.0]`, `managed: ["docs"]`, `code:` and `  include: ["src/**", "**/*.go"]`, in this order after `engine`

#### Scenario: The target given

- GIVEN the repository of *Every option*
- WHEN `bondstone init --target main` runs
- THEN the profile holds `target: main` and no `extends`, `adapters`, `managed` or `code`

#### Scenario: A preset of the repository and a range

- GIVEN a new git repository with a preset `team` at version 1.2.0 in `.bondstone/presets/team/` whose manifest has CRLF line endings and a byte-order mark, with `packs: [note@^1.0]` and the pack `note` beside it, and once more with LF and no byte-order mark
- WHEN `bondstone init --preset team` runs in each, and in a third copy `bondstone init --preset "team@>=1.0, <2"`
- THEN the first two profiles both hold `extends: [team@^1.2]` and are the same bytes, the third holds `extends: ["team@>=1.0, <2"]`, and no `.bondstone/pins.yaml` is written

#### Scenario: From a subfolder

- GIVEN a new git repository on `main` with a folder `src/`
- WHEN `bondstone init` runs in `src/`
- THEN it writes `.bondstone/profile.yaml` at the root of the repository, not in `src/`

### REQ-SET-009: Never write over a profile

status: active

`bondstone init` SHALL refuse when `.bondstone/profile.yaml` exists at the root of the git working tree, whatever it holds, say so, change no file, and end with exit status 1.

#### Scenario: A profile exists

- GIVEN a repository whose `.bondstone/profile.yaml` holds a profile, once with LF line endings and once with CRLF line endings and a byte-order mark, and once an empty file
- WHEN `bondstone init --preset starter` runs in each
- THEN each says that `.bondstone/profile.yaml` exists already and that init never writes over a profile, leaves every file with the bytes and the time of modification it had, and the exit status is 1

### REQ-SET-010: Pin and write the views at setup

status: active

Once it wrote the profile, `bondstone init` SHALL pin what the configuration takes from the installed library exactly as `bondstone update` would, writing the same lines and the same `.bondstone/pins.yaml`, then write the views exactly as `bondstone gen` would, writing its lines; it SHALL fetch nothing, install no hook, write no file but the profile, the pins and the files of views, and delete none but a generated file that no view makes, as `bondstone gen` does.

#### Scenario: A new repository is set up

- GIVEN the repository of *A new repository on a preset* of REQ-SET-008
- WHEN `bondstone init --preset starter-cli` runs, then `git add -A` and `git commit`, then `bondstone check`
- THEN init writes `created .bondstone/profile.yaml`, a line `pinned <kind> <name> <version>` for each of the 14 components that `starter-cli` takes, `Pins: 14 pinned, 0 moved, 0 unpinned, 0 unchanged.`, a line `wrote <file> (view <view>)` for each view, and `Views: 11 written, 0 deleted, 0 unchanged, 0 not written.`; `.bondstone/pins.yaml` is the file that `bondstone update` writes for this profile; no file lies in `.git/hooks/` but the samples of git; and the check reports nothing, with exit status 0

#### Scenario: Documents with CRLF and a byte-order mark

- GIVEN two copies of a repository with the decisions `ADR-001` and `ADR-002` in `docs/adr/`, the library of this repository installed, one copy with LF line endings and no byte-order mark, the other with CRLF line endings and a byte-order mark in both decisions
- WHEN `bondstone init --preset starter` runs in each
- THEN the decision log `docs/adr/README.md` is written with the same bytes in both, with LF line endings and no byte-order mark, and both decisions keep their bytes

#### Scenario: A file where a view belongs

- GIVEN a new repository on `main` whose `docs/adr/README.md` was written by hand, and the library of this repository installed
- WHEN `bondstone init --preset starter` runs
- THEN it leaves `docs/adr/README.md` as it was, counts it as not written, writes the other views, and the exit status is 0

#### Scenario: A generated file that no view makes

- GIVEN a new repository on `main` whose `docs/old/list.md` starts with the line that marks a file generated for a view `gone/list`, and the library of this repository installed
- WHEN `bondstone init --preset starter` runs
- THEN it writes `deleted docs/old/list.md (view gone/list)` and `Views: 4 written, 1 deleted, 0 unchanged, 0 not written.`, `docs/old/list.md` no longer exists, and the exit status is 0

### REQ-SET-011: Refuse a configuration that would be wrong

status: active

Before it writes anything, `bondstone init` SHALL check the configuration that it would write as `bondstone profile check` does, and SHALL refuse, writing no file, when that reports an error, when a component that it would take from outside the repository is not installed, or when it cannot tell the target branch; it SHALL list the errors, each with its place in the profile it would write, say why it refused, and end with exit status 1.

#### Scenario: A preset that is not installed

- GIVEN a new git repository on `main`, and an installed library without a preset `team`
- WHEN `bondstone init --preset team` runs
- THEN it reports `config.invalid` at the entry `team@` of `extends` in `.bondstone/profile.yaml`, naming `.bondstone/presets/team/preset.yaml`, says that it refused because the profile it would write is wrong, writes no file, and the exit status is 1

#### Scenario: A glob that cannot be read

- GIVEN a new git repository on `main`
- WHEN `bondstone init --code "../src/**"` runs
- THEN it reports the glob as `config.invalid`, as a path that leaves the repository, writes no file, and the exit status is 1

#### Scenario: No branch

- GIVEN a git repository with no remote whose HEAD is detached
- WHEN `bondstone init` runs
- THEN it says that it cannot tell the target branch and to give it with `--target`, writes no file, and the exit status is 1

### REQ-SET-012: Count what a check finds after setup

status: active

Once it wrote its files, `bondstone init` SHALL check the repository as `bondstone check` does without a base and SHALL say the target branch, the presets and adapters with the versions it took, and how many errors and warnings the check reports, without listing them; when it reports any, it SHALL say that `bondstone check` lists them and that `bondstone baseline` records them as known violations when the user decides to; it SHALL record no known violation, and end with exit status 0 whatever the check reports.

#### Scenario: An old repository

- GIVEN a repository on `main` whose `docs/adr/` holds a decision without its section `Consequences`, and the library of this repository installed
- WHEN `bondstone init --preset starter` runs
- THEN it says that the target is `main`, that it took the preset `starter` 1.0.0, and that `bondstone check` reports 1 error and 0 warnings, names `bondstone check` and `bondstone baseline`, writes no `.bondstone/known.yaml`, and the exit status is 0

### REQ-SET-013: Show what init would write

status: active

`bondstone init --dry-run` SHALL say everything that `bondstone init` would say and refuse, with the text of the profile it would write and the lines of what it would pin and write, and SHALL write no file.

#### Scenario: Tried first

- GIVEN the repository of *A new repository on a preset* of REQ-SET-008
- WHEN `bondstone init --preset starter-cli --dry-run` runs
- THEN it writes the text of the profile, the lines of the 14 pins and of the views, and the counts, the folder `.bondstone/` does not exist afterwards, and the exit status is 0

### REQ-SET-014: Give programs what init did

status: active

`bondstone init --format json` SHALL write one JSON object with the fields that the reference of `init` gives under *Machine output*, among them every file that it wrote or would write, the profile's text, the pins, the target and the counts of the check.

#### Scenario: Set up as data

- GIVEN the repository of *A new repository on a preset* of REQ-SET-008
- WHEN `bondstone init --preset starter-cli --format json` runs
- THEN the output has `outcome` `"ok"`, `target` with the branch `main` from the current branch, `components` with the preset `starter-cli` at version 1.0.0, a `changes` entry `created` for `.bondstone/profile.yaml` and for `.bondstone/pins.yaml` and one `written` for each of the 11 views, `pins` with 14 pinned, and `check` with 0 errors and 0 warnings

### REQ-SET-015: Say in the README how to install, set up and integrate

status: active

This repository SHALL hold a `README.md` that says how to install the engine and the library with the install scripts and with Homebrew; how to set a repository up with `bondstone init` and adopt bondstone in one that has documents, with `bondstone baseline` and `bondstone baseline --adopted`; how to install the skill from `<prefix>/share/bondstone/skill/bondstone/` and the Spec Kit companion with `specify extension add --dev` and `specify preset add --dev` from `<prefix>/share/bondstone/library/adapters/speckit/companion/`; that bondstone installs no hook; and shows, each in a code block, a git hook that runs `bondstone check` before a commit, one that runs `bondstone check --base` before a push, an agent stop hook that runs `bondstone check --base`, and a CI workflow that fetches the whole history, runs `bondstone update --restore` and then `bondstone check --base` against the branch that a pull request goes to, and without a base on a pull request from the target branch into another one; and that points to `docs/format.md` for those who write their own packs, bridges, adapters and presets. Every `bondstone` command line in its code blocks SHALL be one that the engine accepts.

#### Scenario: The commands of the README

- GIVEN the `README.md` of this repository
- WHEN a test reads every line of its code blocks that starts with `bondstone `, after a `$ ` or a shell's control word
- THEN each names a command of the engine and is parsed by it without a command-line error

#### Scenario: The git hooks of the README

- GIVEN a repository set up with `bondstone init --preset starter` and committed, with the pre-commit and the pre-push hook of the README's code blocks installed in `.git/hooks/`, and a bare repository as its `origin` that holds `main`
- WHEN a decision without its section `Consequences` is committed, and then, with the section written, committed and pushed to `origin`
- THEN the first commit fails and is not made, the second is made, the push succeeds, and each hook's output names what the check reported

#### Scenario: The stop hook of the README

- GIVEN the repository of *The git hooks of the README* on a branch `work` with a decision without its section `Consequences`, uncommitted
- WHEN the command of the README's agent stop hook runs, then again once the section is written
- THEN the first ends with the status that tells the agent to go on, with the diagnostic on standard error, and the second ends with status 0

#### Scenario: The CI of the README

- GIVEN the README's CI workflow
- WHEN a test reads it as YAML
- THEN it checks out with `fetch-depth: 0`, runs `bondstone update --restore` before `bondstone check`, passes the branch that a pull request goes to as the base, and passes none when the pull request comes from the target branch

### REQ-SET-016: Install from the built packages

status: active

In a clean environment, with git and without Go or bondstone, the engine and the library SHALL install from the packages built from one commit of this repository, the skill and the companion SHALL install from those packages, `bondstone init --preset starter-cli` SHALL succeed in a new repository, and `bondstone check` SHALL pass there.

#### Scenario: Installation

- GIVEN the packages built from this repository's HEAD in a folder, on Linux, macOS and Windows each, in an environment with git, Spec Kit and no Go and no bondstone
- WHEN the engine and then the library are installed from that folder with `install.sh`, or `install.ps1` on Windows, into a new prefix; the skill is copied from `<prefix>/share/bondstone/skill/bondstone/` into `.claude/skills/bondstone/` of a new git repository on `main`; `specify init` sets up Spec Kit there, and `specify extension add --dev` and `specify preset add --dev` install the companion from `<prefix>/share/bondstone/library/adapters/speckit/companion/`; `bondstone init --preset starter-cli --adapter speckit` runs, everything is committed, and `bondstone check` runs
- THEN every step ends with status 0, the skill and the companion's commands are where their tools read them, and the check reports nothing

#### Scenario: The fixtures of the installed library

- GIVEN the prefix of *Installation*
- WHEN `bondstone pack test` runs on every folder of `<prefix>/share/bondstone/library/packs/`, `bridges/`, `adapters/` and `presets/`
- THEN every fixture passes, and the exit status is 0
