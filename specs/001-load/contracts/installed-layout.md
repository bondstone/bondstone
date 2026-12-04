# Contract: packages and the installed library

The engine and the library are two packages with versions of their own. Both install into one prefix. The engine finds the library from its own place. This build ships neither package and loads no installed library: build `configuration` first reads it, and build `library` publishes both. This build fixes the layout, because the build configuration and the tests depend on it.

## Engine archive

`bondstone-<version>-<os>-<arch>.tar.gz` (`.zip` for windows):

```text
bin/bondstone        (bin/bondstone.exe on windows)
```

- `<os>`: `linux`, `darwin` or `windows`.
- `<arch>`: `amd64` or `arm64`.
- The binary is built with `CGO_ENABLED=0 go build -trimpath ./cmd/bondstone` and no other flags. Its version is the constant `version.Engine`.

## Library archive

`bondstone-library-<version>.tar.gz`, the same for every platform:

```text
share/bondstone/library/
  packs/<name>/pack.yaml, templates/…, fixtures/…
  bridges/<name>/bridge.yaml, fixtures/…
  adapters/<name>/adapter.yaml, fixtures/…, plus the companion of its tool
  presets/<name>/preset.yaml, fixtures/…
```

It is taken from `library/` in this repository, unchanged.

## Installation, one command each

| Platform | Engine | Library |
| --- | --- | --- |
| macOS, Linux (Homebrew) | `brew install <tap>/bondstone` | `brew install <tap>/bondstone-library` |
| Linux, macOS (script) | `curl -fsSL <url>/install.sh \| sh` (prefix `~/.local`) | `… \| sh -s -- --library` |
| Windows (PowerShell) | `irm <url>/install.ps1 \| iex` (prefix `%LOCALAPPDATA%\bondstone`, adds `bin` to the user's `PATH`) | `& ([scriptblock]::Create((irm <url>/install.ps1))) -Library` |

The tap and the URLs are chosen in build `library`.

## How the engine finds the library

1. `exe := os.Executable()`. Candidates are `filepath.Dir(filepath.Dir(exe))` and the same for `filepath.EvalSymlinks(exe)`, in that order, without duplicates.
2. The library is `<candidate>/share/bondstone/library/` at the first candidate where that folder exists.
3. No environment variable, no per-user folder and no search path is read. A component found there is used only when the profile or a preset names it, and only as pinned (build `configuration`).

## Tests

A test that needs an installed library:

1. builds the binary into `<tmp>/bin/`;
2. copies `library/` to `<tmp>/share/bondstone/library/`;
3. runs `<tmp>/bin/bondstone`.

This is exactly the layout of an installation.
