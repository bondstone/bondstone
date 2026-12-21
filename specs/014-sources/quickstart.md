# Quickstart: validate Sources

## Prerequisites

Go as pinned by `go.mod`, git 2.25 or later, and an installed library beside a built engine, as AGENTS.md *Build and run* says:

```sh
p=$(mktemp -d)
go build -o "$p/bin/bondstone" ./cmd/bondstone
mkdir -p "$p/share/bondstone" && cp -R library "$p/share/bondstone/library"
"$p/bin/bondstone" update --restore
```

No test reaches the network: every source is a repository that the test writes, named by `file://`, or served on `127.0.0.1` by the harness's `gitserve`.

## The scenarios

```sh
go test ./cmd/bondstone -run 'TestScripts/req-cmp-'          # CAP-components, old and new scenarios
go test ./cmd/bondstone -run 'TestScripts/req-cfg-0(06|09|31)' # the profile, loading, presets
go test ./cmd/bondstone -run 'TestScripts/req-fxt-002'       # a fixture with a git source
go test ./cmd/bondstone -run 'TestScripts/acceptance-9'      # scenario 9 of section 17
go test ./internal/sources ./internal/pins ./internal/library ./internal/config ./internal/repo
go test ./...
```

Each passes; `TestScripts` also holds *Every diagnostic has a hint* for every `req-cmp-` and `req-fxt-` script. On CI the same runs on Linux, macOS and Windows, and on Linux with git 2.25.

## By hand, on scratch repositories

1. Make a source: `git init team && cd team`, copy `library/packs/adr` to `packs/adr`, change its `version` to `1.1.0`, commit, `git tag v1`, and back.
2. Make a repository with a profile with `engine: ^1.0`, `target: main`, `sources: [{git: "file://<abs>/team", ref: v1}]` and `packs: [adr@^1.0]`; `git init`, commit.
3. `bondstone profile check`: `config.invalid` at the entry of `sources`, `not pinned`, naming `bondstone update`, and, since the installed library holds `adr` too, at `adr@^1.0`, `not pinned`; exit status 2. Without the library there is only the first.
4. `bondstone update`: `pinned source file://<abs>/team@v1 at <12>`, `pinned pack adr 1.1.0`, then `Pins:` and `Sources:` lines; `git status --porcelain` lists only `.bondstone/pins.yaml`; `ls "$(git rev-parse --git-common-dir)/bondstone/sources"` lists one folder. Run `bondstone gen`, which writes the views of the pack `adr`; `check` reports them missing without it.
5. `bondstone packs`: `Source: file://<abs>/team@v1, pinned at <12>`, `pack adr 1.1.0 file://<abs>/team@v1 in use, pinned` before `pack adr 1.0.0 library available`.
6. Move `team` away. `bondstone check`, `profile check`, `packs`, `rules` and `update --restore` behave as before; `bondstone update` stops with exit status 3, naming the source, and `pins.yaml` is unchanged. Move it back.
7. Commit, `git clone` the repository elsewhere, and in the clone run `bondstone check`: environment error `source … is pinned at <12> but not fetched`, hint `bondstone update --restore`, exit status 3. `bondstone update --restore`: `fetched … <12>`, `Every pinned component is installed as pinned: 1 component.`, exit status 0; then `bondstone check` passes, when the views were committed.
8. In `team`, change a word of `packs/adr/templates/adr.md`, commit, move the tag (`git tag -f v1`). In the first repository, `bondstone check` still passes (pinned commit); `bondstone update` writes `moved source … <old> -> <new>` and `moved pack adr 1.1.0, content changed`.
9. Edit a fingerprint in `pins.yaml` by hand: `bondstone check` says the pack `adr` 1.1.0 of the source differs from its pin, exit status 3.
10. List a source as `https://sam:s3cret@127.0.0.1:1/team.git`: `bondstone update` and `bondstone update --format json` stop with exit status 3, and neither output holds `sam` or `s3cret`; `grep -r s3cret "$(git rev-parse --git-common-dir)"` finds nothing.

## The repository

```sh
scripts/verify.sh bondstone-v01
```

It passes: the tests, `update --restore`, `check` and `gen` changing nothing here and in `example/`, and `pack test` on every folder of `library/`. `bondstone check --base=bondstone-v01` reports no error and no warning, and the planned requirements under `delivers` are active and tagged.
