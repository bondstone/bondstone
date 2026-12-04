---
id: ADR-029
type: adr
title: Install the engine and the library into one prefix
status: proposed
owner: Adam Dworzyński
date: 2026-12-04
---

## Context

The engine and the library of components are separate packages with versions of their own, and each installs with one command, on Linux, macOS and Windows. The engine must find an installed library without being told, the same way wherever it was installed. The engine verifies the library against pins but never installs it. Tests must install the library the way users do, and an input that differs between machines, such as an environment variable, makes results harder to reproduce.

## Decision

We ship each release as archives that install into one prefix. The engine archive holds `bin/bondstone`, and the library archive holds `share/bondstone/library/` with its `packs`, `bridges`, `adapters` and `presets`. Homebrew formulae and install scripts for sh and PowerShell put both into the same prefix. The engine looks for the library only at `<prefix>/share/bondstone/library/`, where `<prefix>` is the parent of the folder that holds its executable. It tries the path as it was started and the path with symbolic links resolved.

## Consequences

No language runtime is needed. One lookup rule covers Homebrew, `~/.local` and a per-user folder on Windows, and no environment variable or search path is read. Tests install exactly as users do: the binary into `<tmp>/bin`, the library into `<tmp>/share/bondstone/library`. A package manager that keeps each package in a folder of its own, such as Scoop, would put the two apart, so it is not offered. A library must be installed into the prefix of the engine that uses it.

## Alternatives

- **Python wheels installed with uv or pipx:** one command everywhere and familiar to Spec Kit users, but on Windows the executable may be copied out of its environment, which breaks the lookup.
- **A per-user data folder for the library:** independent of where the engine lives, but it ties the library to one user and needs a list of folders per OS.
- **An environment variable naming the library:** one more input that makes machines differ.
- **`go install`:** needs a Go toolchain.
