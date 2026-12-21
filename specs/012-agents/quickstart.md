# Quickstart: validating Agents

Build and install as [AGENTS.md](../../AGENTS.md) says, with the library beside the engine:

```sh
p=$(mktemp -d)
go build -o "$p/bin/bondstone" ./cmd/bondstone
mkdir -p "$p/share/bondstone" && cp -R library "$p/share/bondstone/library"
```

## The scenarios

```sh
go test ./cmd/bondstone -run 'TestScripts/req-agt-'        # REQ-AGT-001 to 010
go test ./cmd/bondstone -run 'TestScripts/req-rul-035'     # explain <type>
go test ./cmd/bondstone -run 'TestScripts/acceptance-4'    # the agent adds "snooze a reminder" (REQ-AGT-014)
go test ./cmd/bondstone -run 'TestScripts/(req-rul-018|req-rul-020|req-cfg-022)'
go test ./cmd/bondstone -run 'TestSkill'                   # REQ-AGT-011 to 013
go test ./...
```

`TestScripts` also holds *Every diagnostic has a hint* for the scripts of CAP-agents.

## By hand, on a copy of the example

```sh
w=$(mktemp -d) && cp -R example/. "$w" && cd "$w"
git init -q && git symbolic-ref HEAD refs/heads/main && git add -A && git commit -qm base
"$p/bin/bondstone" context src/reminders.py --date 2027-01-01
```

Expected: the seven nodes and the rule of CMD-context's first example, ending in `7 nodes for 1 file; 1 diff rule asks about 1 node.`, exit status 0, and `git status --porcelain` empty afterwards.

```sh
"$p/bin/bondstone" context src/reminders.py --date 2027-01-01 --format json   # next: REQ-REM-003; ADR-002, ADR-003 immutable
"$p/bin/bondstone" context src/snooze.py --date 2027-01-01                    # src/snooze.py: added, code
git checkout -qb work && echo "# more" >> src/reminders.py
"$p/bin/bondstone" context --base=main --date 2027-01-01                      # Compared with main at …; specs-updated names CAP-reminders
"$p/bin/bondstone" context ../x.py; echo $?                                   # refused, 1
"$p/bin/bondstone" explain requirement                                       # Written: by hand, as a heading …
"$p/bin/bondstone" explain capability --format json                          # "written": {"by": "new", "set": ["code"], …}
```

## The whole build

```sh
scripts/verify.sh bondstone-v01
```

It must pass: the tests, `update --restore`, `check` and `gen` changing nothing here and in `example/`, and `pack test` on every folder of `library/`. No pin is expected to move.
