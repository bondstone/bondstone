# Quickstart: validate Graph

## Prerequisites

Go as pinned by `go.mod`, git 2.25 or later, and an installed library beside a built engine, as AGENTS.md *Build and run* says:

```sh
p=$(mktemp -d)
go build -o "$p/bin/bondstone" ./cmd/bondstone
mkdir -p "$p/share/bondstone" && cp -R library "$p/share/bondstone/library"
"$p/bin/bondstone" update --restore
```

## The scenarios

```sh
go test ./cmd/bondstone -run 'TestScripts/req-gra-'     # every scenario of CAP-graph, hints included
go test ./cmd/bondstone -run 'TestScripts/req-(cfg-022|rul-018|rul-020)'   # fixes for commands that come later, now init
go test ./cmd/bondstone -run 'TestSkill'                 # only init comes later
go test ./internal/export ./internal/diag ./internal/cli
go test ./...
scripts/verify.sh bondstone-v01
```

Each passes. CI runs the same on Linux, macOS and Windows, and on Linux with git 2.25; *Every platform* of REQ-GRA-009 compares the JSON of each.

## By hand, on this repository

```sh
"$p/bin/bondstone" graph | tail -1                              # Nodes: <n>, links: <m>, code tags: <k>.
"$p/bin/bondstone" graph CAP-graph                              # the capability, its requirements, decisions and command
"$p/bin/bondstone" graph CAP-graph --depth 0 --format mermaid  # paste into a ```mermaid block of a pull request
"$p/bin/bondstone" graph --format json | head -20               # version 1, command "graph", graph.select null
"$p/bin/bondstone" graph CAP-nothing; echo $?                   # names no node, with a hint; 1
"$p/bin/bondstone" graph --depth 2; echo $?                     # --depth is given only with ids; 3
git status --porcelain                                          # unchanged: graph writes nothing
```

Expected: every node of `docs/` in the natural order of ids (`ADR-009` before `ADR-010`, `REQ-GRA-009` before `REQ-GRA-010` if it existed), each requirement with `tagged in internal/…` lines once this build tags it, and `CMD-graph` with `implements CAP-graph`. The Mermaid output renders in a GitHub Markdown preview.
