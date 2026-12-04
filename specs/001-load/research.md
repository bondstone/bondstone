# Research: Load

Every choice below was proposed with its alternatives and settled with the user on 2026-12-04. The requirements that the feature delivers fix the behaviour. This file records only how the engine is built to meet them.

## R1. Language: Go

**Decision**: The engine is written in Go. The `go` line of `go.mod` names the stable Go release that is current when the module is created, and CI installs that release.

**Rationale**:
- **Platforms (Linux, macOS, Windows).** Go cross-compiles one static binary per OS and architecture from any machine. Users need no runtime.
- **Speed (1,000 documents and 10,000 code files: under 2 s without a base, under 5 s against a base with 100 changed files, on every platform).** The process starts in milliseconds. Files are read in parallel by a bounded pool of goroutines. git runs a fixed number of times per run, never once per file, because each process start costs 10–30 ms on Windows. The base is read through one `git cat-file --batch` process (build `history`). On Windows, opening 10,000 files is the main risk, because of antivirus scanning. Reading in parallel and reading only files that `code.include` selects keep it in bounds, and the timing test of build `history` measures it on all three CI platforms.
- **Patterns (ADR-023).** Go's `regexp/syntax` parses RE2 syntax, so the engine validates and matches patterns with the standard library (R5).
- **Simplicity.** A small language, quick builds, and a standard library with everything this build needs: `flag`, `encoding/json`, `os/exec`, `unicode/utf8`, `regexp/syntax`.

**Alternatives considered**:
- **Rust.** Equally fast, but the `regex` crate checks only Rust's syntax, so RE2 and Go acceptance would need emulating. The YAML parsers that give spans (saphyr, granit-parser) are still at 0.x. More code and slower builds for no gain at this size.
- **TypeScript on Node.** It has the best YAML editing library (eemeli/yaml), but needs Node or a 50–90 MB bundled binary. JS regular expressions are not RE2, so patterns would need re2js. Startup and file reads are slower on Windows.
- **Python.** Already installed and has ruamel.yaml, but its startup and pure-Python parsing of 1,000 frontmatters put the 2 s limit at risk on Windows, and users would need Python.

## R2. YAML reader: go.yaml.in/yaml/v3, behind `internal/yamlx`

**Decision**: Configuration is parsed with `go.yaml.in/yaml/v3`, the maintained successor of `gopkg.in/yaml.v3`, into its `yaml.Node` tree. No value is decoded through Go types. `internal/yamlx` wraps the tree and alone decides what is refused and how each value is read (REQ-CFG-005):

- **Before parsing.** Bytes that are not valid UTF-8 are refused, including UTF-16 with a byte-order mark. A leading byte-order mark is removed, and CRLF and lone CR become LF (REQ-CFG-002, see R4). The parser therefore never sees CR, and its columns count characters from the first character after the byte-order mark.
- **Second document.** The file is read with a `yaml.Decoder`; a second `Decode` that succeeds is "a file holds one document only".
- **Walking the tree.** `yamlx` reports:
  - an anchor: `Node.Anchor` is not empty;
  - an alias: `AliasNode`;
  - a merge key: a key whose value is `<<`;
  - a tag: `Node.Style & TaggedStyle`;
  - a duplicate key: a second key with the same text in one mapping, placed at the second one.
- **Scalars are read as written.** A plain scalar's `Value` is its text as written. A quoted scalar's `Value` is its unescaped content. The resolved `Tag` is ignored, so `1.0`, `on` and `2026-12-31` stay text where text is expected. Typed readers check each value against what its key expects:
  - **boolean:** plain `true` or `false` only;
  - **integer:** plain, matching `-?[0-9]+`; `min` and `max` also reject negatives;
  - **date:** `YYYY-MM-DD`, plain or quoted, and a valid calendar date;
  - **version:** see R6;
  - **text:** any scalar;
  - **list:** a sequence;
  - **map:** a mapping.
- **Places.** `Node.Line` and `Node.Column` count from 1, and the column counts characters. A syntax error reports a line but no column, so its place is that line and column 1.

**Rationale**: It is the most widely used Go YAML parser, maintained by the YAML organisation, with a stable v3 API. Its node tree exposes everything that REQ-CFG-005 must refuse. Because values are read as each key expects, YAML 1.1 versus 1.2 resolution never matters.

**Alternatives considered**:
- **goccy/go-yaml.** Its tokens carry byte offsets and its syntax errors have columns, but it is less widely used. If the editing build finds yaml.v3's start-only places too weak, `yamlx` can switch to it without touching any other package.
- **Decoding into structs with `KnownFields(true)`.** This stops at the first error, loses places, and lets YAML typing change values silently, contrary to ADR-010.

## R3. Editing keeps the text: splice by place

**Decision**: Parsers only read. An editing command (build `editing`) finds the exact place of the value it changes and replaces only those bytes in the original file. Comments, key order, quoting, untouched text, line endings and the byte-order mark therefore stay as they are by construction.

- **YAML (profile and frontmatter).** The start comes from the node. The end follows from the scalar's style: a plain or quoted scalar on one line, a flow sequence up to its `]`, or the last line of a block sequence. `yamlx` gives that end, so editing code never scans YAML itself.
- **Markdown body.** `github.com/yuin/goldmark` (build `check` onwards) gives byte segments for headings, code blocks and inline code, so placeholders and headings in code are skipped and items are found by offset.
- **Item field blocks** (`key: value` lines below a heading). A line-based reader in `internal/markdown` gives each value's span.
- **Line endings and byte-order mark.** The text that parsers see is normalised (R4), and a map turns positions in it back into offsets in the original bytes. An inserted line takes the file's own line ending.

**Rationale**: "Keep comments, order and text" then holds byte for byte. No parser needs to round-trip, and one mechanism serves YAML, Markdown and field blocks.

**Alternatives considered**: Round-trip through a tree that holds comments (`yaml.Node` re-encoded, goccy with comments). It needs less code per edit, but re-encoding changes indentation, quoting and folded text.

## R4. Text: UTF-8, byte-order mark, LF, characters

**Decision**: `internal/text` turns a file's bytes into a `Source`:
- **Encoding.** A file that is not valid UTF-8 is refused.
- **Byte-order mark.** A leading U+FEFF is dropped and remembered.
- **Line endings.** CRLF and a lone CR become LF.
- **Places.** It keeps the start offset of each line, so a column is the count of runes from the line start, plus 1. It keeps the normalised-to-original offset map that R3 needs.

Every reader uses it: the profile, manifests and templates now, and documents and code later.

**Rationale**: One place for principle 5 of the constitution. Diagnostics then have the same places for LF and CRLF copies (REQ-CFG-002).

## R5. Patterns: RE2, Go and Rust's shared syntax

**Decision**: `internal/pattern.Check(p)` reports the first problem it finds, in this order:
1. **Lookaround**: `(?=`, `(?!`, `(?<=` or `(?<!`, named as lookaround.
2. **Backreference**: `\1`–`\9` or `\k<`, named as a backreference.
3. **Not accepted by Go.** `regexp/syntax.Parse(p, syntax.Perl)` fails, and its message names the syntax error. This also covers what RE2 refuses: `\C`, repetitions above 1000.
4. **Accepted by Go but refused by Rust, or read differently there**:
   - `\Q…\E`;
   - the `x` and `R` flags;
   - `\<`, `\>` and `\b{…}`, which are word boundaries in Rust but literals in Go;
   - inside a character class, `&&`, `--` and `~~`, and a nested `[` other than `[:name:]`, which are set operations in Rust but literals in Go.

The scan in steps 1, 2 and 4 skips escaped characters, so `\(?=` is no lookaround. Matching (later builds) uses `regexp.Compile` with `(?m)` prepended, which gives the per-line `^` and `$` of ADR-023.

**Rationale**: The parser of one of the three plus a short list of the differences. The list is tested by a table of patterns, one or more per item.

**Open point, outside this build**: `\d`, `\w`, `\s` and `\b` are ASCII in RE2 and Go but Unicode in Rust. The syntax is shared, but the result differs on non-ASCII text. ADR-023 says every implementation gives the same result, which does not hold for these. The engine matches as Go does. A later decision either refuses these classes or states that they are ASCII.

**Alternatives considered**: Running Rust's parser as well, through a sidecar or WASM: a second toolchain for a handful of known differences.

## R6. Versions and ranges

**Decision**: `internal/semver` reads a version as exactly `MAJOR.MINOR.PATCH`: digits without leading zeros, no pre-release and no build metadata, as REQ-CFG-010 asks. A range is read as REQ-CFG-008 defines it: comma-separated comparators, missing parts read as 0, `^` below 1.0 bounded by the next minor version, and `*`. The engine's own version is the constant `version.Engine` in `internal/version`. It holds the version the next release will have, `1.0.0` for v1, and is set where the code holds it when releasing. Tests compare against that constant, never a literal.

**Alternatives considered**:
- **A library such as Masterminds/semver.** Its range syntax is wider than the one specified (`1.x`, hyphen ranges, `||`), so every extension would have to be refused again.
- **The version injected with `-ldflags` at release.** Unreleased builds would then carry a version that `engine: ^1.0` rejects.

## R7. git: what the engine asks of it

**Decision**: The engine runs the `git` on `PATH`, and uses only commands and options that git 2.25 has. CI runs everything with git 2.25.1, in an `ubuntu:20.04` container. This build uses:

| Need | Command | Notes |
| --- | --- | --- |
| Root of the working tree | `git -C <dir> rev-parse --show-toplevel` | A failure (status 128, "not a git repository", or inside `.git`) is the environment error "runs outside a git working tree". On Windows the path uses `/`. `--path-format` (2.31) is not used. |
| Tracked files, with symbolic links | `git ls-files -z -s -- .bondstone/` | Mode `120000` is a symbolic link. Conflict stages are deduplicated by path in code (`--deduplicate` is 2.31). `--format` (2.38) is not used. |
| Untracked files that only the repository ignores | `git ls-files -z -o --exclude-per-directory=.gitignore -- .bondstone/` | Without `--exclude-standard`, git reads neither `.git/info/exclude` nor `core.excludesFile`. Parent `.gitignore` files still count with a pathspec (tested with this git on 2026-12-04). An untracked symbolic link is listed as one path and identified by `os.Lstat`. |

The file set is the union of the two lists. A configuration file or folder exists only when its exact path is in that set, so case and Unicode form are compared as git records them (REQ-CFG-003). Content is read from the working tree, and only for paths in the set. A path that is a symbolic link is never opened. Later builds widen the pathspec and add `git cat-file --batch`, `git diff -z --name-status` and `git log` without `--diff-merges` (2.31).

**Rationale**: git already knows exactly what is tracked and what the repository's own `.gitignore` files ignore. Two calls give both, in about 30 ms even for large repositories, and no gitignore matcher has to be written.

**Alternatives considered**:
- **`--exclude-standard` or `check-ignore`.** They also read the user's global excludes and `.git/info/exclude`.
- **Reading the index and matching `.gitignore` in Go (go-git).** It duplicates git and drifts from it on edge cases.

## R8. Command line

**Decision**: The standard library's `flag` package, with one `FlagSet` per command in `ContinueOnError` mode and output discarded. `-C` is resolved against the current folder. On a parse error, standard error names the unknown option as typed (`--frmat`) and the options of the command, standard output stays empty, and the exit status is 3 (REQ-OUT-003). The only command is `profile check`. `bondstone` alone or an unknown command is a usage error.

**Alternatives considered**: cobra or kong. They bring help generation and completions that no requirement asks for, and their error texts would need overriding.

## R9. Output

**Decision**: `internal/diag` holds:
- **The built-in checks.** A registry of `config.invalid` (error) and `config.unconnected` (warn), each with when it fires, why it exists and how to fix it (REQ-OUT-005).
- **Diagnostics.** Each is created with a hint chosen for its kind of problem.
- **Sorting.** By file, then line, then column, with a place that has no line first, then rule, then message. Strings are compared as bytes.
- **Text and JSON renderers.** JSON uses `encoding/json` with HTML escaping off, two-space indentation and a final LF.

Every line of output ends in LF on every platform.

## R10. Tests

**Decision**:
- **Scenario tests.** Each scenario of a delivered requirement is one `.txtar` script under `testdata/scripts/`, run by `github.com/rogpeppe/go-internal/testscript` against the real binary. A script writes the repository's files, runs `git init`, `git add` and so on, then `bondstone profile check`, and compares standard output, standard error and the exit status. The name of each script starts with its requirement's id, such as `req-cfg-003-case-counts.txtar`. Each script tags its requirement in a comment, so tag text stays in fixture files and never in Go strings that the profile reads as code (`**/testdata/**` is excluded from code already).
- **Unit tests.** Table tests for `text`, `yamlx`, `semver` and `pattern`.
- **Identical output on every platform.** Scripts that need it compare against the same golden file on all three CI platforms. Scripts that need LF and CRLF copies write them byte for byte.
- **Repository fixtures.** "This repository" scenarios run the binary on the repository itself, through `scripts/verify.sh`.
- **An installed library.** Tests build the binary into `<tmp>/bin` and copy `library/` to `<tmp>/share/bondstone/library` (R11). This build loads no installed library yet; build `configuration` is the first to need it.

**Rationale**: A scenario reads like the requirement it tests. txtar keeps whole repositories reviewable in one file. testscript runs on all three platforms and handles `exec git`, exit statuses and golden comparisons.

## R11. Packaging, installation and how the engine finds the library

**Decision**:
- **Engine.** Each release has an archive per OS and architecture (linux, darwin and windows; amd64 and arm64), laid out as `bin/bondstone[.exe]`. Install with one command per platform:
  - Homebrew (macOS and Linux): `brew install <tap>/bondstone`;
  - `install.sh` on Linux and macOS, into `~/.local` by default;
  - `install.ps1` on Windows, into `%LOCALAPPDATA%\bondstone`, adding `bin` to the user's `PATH`.
- **Library.** A separate archive with its own version, laid out as `share/bondstone/library/{packs,bridges,adapters,presets}/`, carrying the companion next to its adapter. It installs into the same prefix as the engine: `brew install <tap>/bondstone-library`, or the same scripts with `--library`.
- **How the engine finds the library.** It looks in exactly one place: `<prefix>/share/bondstone/library/`, where `<prefix>` is the parent of the folder that holds the engine's executable, after resolving symbolic links with `os.Executable` and `filepath.EvalSymlinks`. It also tries the path as invoked, which covers Homebrew's `bin/` links into the Cellar. No environment variable and no per-user folder are read. Pins (build `configuration`) verify whatever is found.
- **Build configuration.** `go build ./cmd/bondstone` needs no flags. The archives are made by a release script that cross-compiles with `CGO_ENABLED=0` and lays out `bin/` and `share/`. Tests install the same way: binary to `<tmp>/bin`, `library/` copied to `<tmp>/share/bondstone/library`.

**Rationale**: No language runtime is needed. The `bin/` + `share/` layout under one prefix is how Homebrew, `~/.local` and Windows per-user installs already work, so one lookup rule covers every channel, and tests install exactly as users do.

**Alternatives considered**:
- **Python wheels via uv or pipx, ruff-style, with the library as a data wheel.** On Windows, uv may copy the executable out of its environment, which breaks the prefix lookup.
- **A per-user data folder for the library.** It ties the library to one user and needs a lookup list per OS.
- **`go install` only.** It needs a Go toolchain.
- **An environment variable for the library path.** One more input that makes machines differ.

## R12. Architecture of loading

**Decision**: `profile check` runs these steps in order:

1. **Find the repository.** `repo.Open(dir)` gives the root and the file set (R7). A failure is an environment error.
2. **Read the profile.** `config.Load` reads `.bondstone/profile.yaml`. A missing profile is an environment error. The profile's `engine` is checked first: a range that cannot be read is `config.invalid`, and a range that rejects the running engine is an environment error that stops the run, reporting nothing else (REQ-CFG-007, REQ-OUT-004).
3. **Load each component.** Each reference `name@range` that the profile names (REQ-CFG-008) is loaded on its own: path exists in the file set, not a symbolic link, UTF-8, YAML, keys and shapes, names, declarations. The result is a `Component`, or a component marked **unreadable** when its manifest cannot be parsed.
4. **Resolve.** Run only once every component is loaded, so the result does not depend on the order of the profile's lists:
   - qualified and short names (REQ-CFG-021);
   - `requires`, roles and link endpoints;
   - field, link and inverse clashes;
   - templates;
   - groups for `config.unconnected`.
5. **Report.** `diag` sorts and renders, and the exit status is the highest outcome.

**No problem that follows from another (REQ-CFG-004).** A lookup that would land in an unreadable component, or in a declaration that could not be read, counts as found and is not reported. `config.unconnected` is not reported while any component in use is unreadable. Everything that can be read is kept, so one file's problems never hide another's.

**Rationale**: Two passes, load then resolve, make the result independent of order and let every file be read even after another fails.
