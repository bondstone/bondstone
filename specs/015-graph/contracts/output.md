# Contract: what `bondstone graph` writes

CMD-graph fixes the synopsis, the text lines, the JSON shape, the flowchart and the messages of `--depth`. This file fixes only what it leaves open.

## Messages

| Case | Stream | Text |
| --- | --- | --- |
| An id names no node | stderr (text, mermaid); `refused` (json) | `bondstone graph: CAP-nothing names no node` / `Hint: Give the ids of nodes that exist; bondstone graph without ids lists every node.` |
| Several ids name no node | as above | `bondstone graph: ADR-9 and CAP-nothing name no node`, the ids in the natural order, joined as a sentence; the same hint |
| `--depth` is no whole number | stderr | `bondstone: --depth takes a number of steps, and was given "far"` / `Hint: graph takes ids, --depth <n> with ids, --format text\|json\|mermaid, --date YYYY-MM-DD and -C <dir>.` |
| `--depth` without ids | stderr | `bondstone: --depth is given only with ids` / the same hint |
| `--format` names no format of graph | stderr | `bondstone: unknown format "xml" for --format` / the same hint; for `sarif`, which another command writes, the command is named as every command but `check` does, `bondstone graph: unknown format "sarif" for --format` |

In JSON, `refused` is `{"message": "CAP-nothing names no node", "hint": "Give the ids …"}`, without the prefix `bondstone graph: `.

## Keys of the JSON

`version`, `command`, `outcome`, `diagnostics`, `summary`, `graph`, then `refused` only when it refused and `error` only on an environment error. `graph` is present in every JSON report of `graph`, `null` unless the graph was written ([research.md](../research.md) R6). Empty lists are `[]`.

## Streams by format

As the table of [research.md](../research.md) R5: with `--format mermaid`, standard output holds the flowchart and nothing else, or nothing; each problem of the configuration goes to standard error as its text line, followed by the summary line only when the configuration is wrong.

## Edge cases the reference does not name

- A node with an empty title is written with its title empty: `ADR-001  (adr/adr, accepted) in …` in text, `n1["ADR-001: <br/>adr/adr, accepted"]` in Mermaid.
- Two exported nodes with one id: both are exported, in the order of their files; in Mermaid a link to that id is drawn to the first.
- An item whose document has no id: `document` is `null`; in Mermaid it hangs from no node.
