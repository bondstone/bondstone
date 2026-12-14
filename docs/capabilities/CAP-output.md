---
id: CAP-output
type: capability
title: Output
status: active
owner: Adam Dworzyński
code: OUT
constrained-by: [ADR-024, ADR-025, ADR-036, ADR-037, ADR-046, ADR-049]
---

## Purpose

What every command reports, and how it ends. People read one line per problem, with where it is, how severe it is, which rule it breaks and how to fix it; programs and agents read the same as versioned structured data, and act on an exit status that tells "the work is wrong" from "the configuration is wrong" and "the checker could not run". The same repository gives the same output on every machine.

## Requirements

### REQ-OUT-001: Report each problem on one line

status: active

A command SHALL write each diagnostic on one line of the form `<place>: <severity> <rule>: <message> Hint: <hint>`, followed by ` Fix: <command>` when it offers a fix, its arguments separated by spaces and each one that is empty or holds a space, a tab or a `"` written in double quotes, with `"` and `\` escaped by `\`, where the place is `<file>:<line>:<column>` when a line is known, `<file>` when only the file is, and the word `change` for a violation of a diff rule that lies on the change as a whole, whose message names the first three of the files that set the rule off, in the order of their paths, and how many others did, and for a malformed commit trailer (REQ-EXM-002), whose message names its commit; a violation that a commit trailer exempts (REQ-EXM-005) SHALL have the severity `info` and, between its message and ` Hint: `, ` Exempted: ` and each trailer that exempts it, as written, followed by ` (commit <the first 12 digits of its id>)`, or ` (next commit)` for one given with `--trailer`, separated by `; `, in the order of REQ-OUT-002; and end its output with one summary line that counts errors and warnings; files are relative to the root of the repository with `/` between folders, lines and columns count from 1, a column counts characters, and every line of output ends in LF.

The same repository gives the same output, byte for byte, on every platform and in every run: diagnostics are sorted by file, line, column, rule and message, whatever order they were found in, those on the change as a whole before every one that has a file.

#### Scenario: One line per problem, then a summary

- GIVEN a repository whose pack `adr` has the unknown key `descripton` on line 14, column 5 of `.bondstone/packs/adr/pack.yaml`, and whose bridge `adr-capability` has no `description`
- WHEN `bondstone profile check` runs
- THEN the output has exactly three lines: one starting `.bondstone/bridges/adr-capability/bridge.yaml:`, then one starting `.bondstone/packs/adr/pack.yaml:14:5: error config.invalid: `, each with a `Hint: ` that is not empty, then `2 errors, 0 warnings`

#### Scenario: The same bytes on every run and platform

- GIVEN a repository with three configuration problems in three files
- WHEN `bondstone profile check` runs twice, on Linux, macOS and Windows
- THEN all outputs are identical byte for byte, use `/` in every path and end every line in LF, never CRLF

#### Scenario: Columns count characters

- GIVEN a pack manifest whose line 3 is `description: Zählt Gewohnheiten` followed on line 4 by `  véry: 1`, an unknown key
- WHEN `bondstone profile check` runs
- THEN the place of the problem is `.bondstone/packs/<name>/pack.yaml:4:3`, the same as for an ASCII key at that place

#### Scenario: A fix after the hint

- GIVEN the pack `cli`, a profile rule with `select: {type: command}`, `require: {section: Machine output}`, a hint and `fix: bondstone explain {section}`, and a command `CMD-add` without that section
- WHEN `bondstone check` runs
- THEN the line of the violation ends with `Hint: ` and the rule's hint, then ` Fix: bondstone explain "Machine output"`

#### Scenario: A violation on the change as a whole

- GIVEN a profile with `extends: [starter-cli@^1.0]` and `code: {include: ["src/**"]}`, the library of this repository installed, pins that `bondstone update` wrote, a base commit on `main`, and a change that edits the five untagged files `src/a.py` to `src/e.py`, adds the proposed decision `ADR-001` in `docs/adr/ADR-001-x.md` without its section Consequences, and creates no change record
- WHEN `bondstone check --base=main` runs
- THEN its first line starts `change: warn starter-cli/change-recorded: `, names `src/a.py`, `src/b.py` and `src/c.py` and says that 2 more files set the rule off, and ends with the rule's hint; the line of `section.missing` follows it

#### Scenario: An exempted violation

- GIVEN the repository of *Every commit with a trailer* of REQ-EXM-004, whose two commits carry `Spec-Impact: none (rename)` and `Spec-Impact: none (reformat)`
- WHEN `bondstone check --base=main` runs
- THEN it writes the line `docs/capabilities/CAP-habits.md: info starter/living-specs-updated: CAP-habits is traced from code that changed in src/habits.py, and did not change Exempted: Spec-Impact: none (rename) (commit <first 12 digits of the first commit>); Spec-Impact: none (reformat) (commit <first 12 digits of the second commit>) Hint: ` followed by the rule's hint, and the summary `0 errors, 0 warnings`

### REQ-OUT-002: Give programs structured output

status: active

With `--format json`, a command SHALL write one JSON object to standard output, in UTF-8 and ending in LF, with `version` (the integer 1 for this shape), `command`, `outcome` (`ok`, `violations`, `configuration` or `environment`), `diagnostics`, a list in the order of the text output, each with `rule`, `severity`, `file`, `line`, `column`, `message`, `hint`, `fix` (the bondstone command that resolves it, as a list of its arguments whose first is `"bondstone"`, or `null` when no single command of the running engine resolves it), `node` (the id of the node the problem lies on, or `null` when it lies on no node), `detail` (what tells the problem apart from others of its rule on the same node, or `null`), `files` (for a violation of a diff rule, the files that caused it, every one, in the order of their paths; `null` for every other diagnostic), `suppressed` (`"exempted"` for a violation that a commit trailer exempts, else `null`) and `exemptions` (for an exempted violation, every trailer that exempts it, a commit before those that descend from it and otherwise in the order of their ids, the next commit last, each with `commit`, the full id of its commit or `null` for a trailer given with `--trailer`, `trailer`, as written, `nodes`, the ids in its brackets, a list that is empty without them, and `reason`; `null` for every other diagnostic), and `summary` with the counts `errors`, `warnings` and `infos`; `line` and `column` are `null` when the place has no line; `file`, `line`, `column`, `node` and `detail` are all `null` for a violation of a diff rule on the change as a whole, and `file`, `line`, `column` and `node` for a malformed trailer, whose `detail` is the trailer as written.

A field is only ever added to this shape while its `version` stays the same; a change that removes or changes a field raises `version`.

#### Scenario: A wrong configuration as data

- GIVEN a repository whose pack `adr` has the unknown key `descripton` on line 14, column 5
- WHEN `bondstone profile check --format json` runs
- THEN standard output parses as one JSON object with `version` 1, `command` `"profile check"`, `outcome` `"configuration"`, and one diagnostic with `rule` `"config.invalid"`, `severity` `"error"`, `file` `".bondstone/packs/adr/pack.yaml"`, `line` 14, `column` 5, a `message` that names `descripton`, a `hint` that is not empty, and `fix`, `node` and `detail` `null`; `summary` is `{"errors": 1, "warnings": 0, "infos": 0}`; the exit status is 2

#### Scenario: A problem of a document as data

- GIVEN a repository whose decision `ADR-001` in `docs/adr/ADR-001-x.md` has no section Consequences
- WHEN `bondstone check --format json` runs
- THEN standard output has `command` `"check"`, `outcome` `"violations"`, and one diagnostic with `rule` `"section.missing"`, `file` `"docs/adr/ADR-001-x.md"`, `line` and `column` `null`, `node` `"ADR-001"` and `detail` `"Consequences"`; the exit status is 1

#### Scenario: Nothing wrong as data

- GIVEN a repository whose configuration is valid
- WHEN `bondstone profile check --format json` runs
- THEN `outcome` is `"ok"`, `diagnostics` is an empty list, and the exit status is 0

#### Scenario: A fix as data

- GIVEN the repository of *A fix after the hint* of REQ-OUT-001
- WHEN `bondstone check --format json` runs
- THEN the violation's `fix` is `["bondstone", "explain", "Machine output"]`

#### Scenario: The files of a violation as data

- GIVEN the repository of *A violation on the change as a whole* of REQ-OUT-001
- WHEN `bondstone check --base=main --format json` runs
- THEN the first diagnostic has `rule` `"starter-cli/change-recorded"`, `file`, `line`, `column`, `node` and `detail` `null`, and `files` `["src/a.py", "src/b.py", "src/c.py", "src/d.py", "src/e.py"]`; the diagnostic of `section.missing` has `files` `null`

#### Scenario: An exempted violation as data

- GIVEN the repository of *An exempted violation* of REQ-OUT-001
- WHEN `bondstone check --base=main --format json` runs
- THEN the diagnostic of `starter/living-specs-updated` has `severity` `"info"`, `suppressed` `"exempted"` and `exemptions` with two entries, `{"commit": "<id of the first commit>", "trailer": "Spec-Impact: none (rename)", "nodes": [], "reason": "none (rename)"}` and then that of the second commit with the reason `none (reformat)`; `summary` is `{"errors": 0, "warnings": 0, "infos": 1}`; and every diagnostic that no trailer exempts has `suppressed` and `exemptions` `null`

#### Scenario: Text and data agree

- GIVEN a repository with configuration problems in several files
- WHEN `bondstone profile check` runs with and without `--format json`
- THEN the data has one diagnostic per line of the text output, in the same order, with the same place, severity, rule, message and hint

### REQ-OUT-003: Say why a command cannot run

status: active

A command that cannot run SHALL say what is wrong and what helps: in text on standard error, and with `--format json` as one JSON object on standard output with `version`, `command`, `outcome` `"environment"` and `error`, which holds `message` and `hint`.

#### Scenario: No profile

- GIVEN a git repository without `.bondstone/profile.yaml`
- WHEN `bondstone profile check --format json` runs
- THEN standard output is one JSON object with `outcome` `"environment"`, an `error.message` that names `.bondstone/profile.yaml` and an `error.hint` that says to create it, and the exit status is 3

#### Scenario: A command line that cannot be parsed

- GIVEN any repository
- WHEN `bondstone profile check --frmat json` runs
- THEN standard error names the unknown option `--frmat` and the options that `profile check` takes, standard output is empty, and the exit status is 3

### REQ-OUT-004: Tell four outcomes apart by exit status

status: active

Every command SHALL end with exit status 0 when nothing fails, warnings included; 1 when violations fail the run or the command refuses what it was asked; 2 when the configuration is wrong; and 3 when the environment is, which includes a command line that cannot be parsed, a folder outside a git working tree, a missing profile, an engine version that the profile does not accept, a pinned component that is not installed as it is pinned, and, for a run against a base, a repository without a commit, a revision that names no commit, a target branch without a copy to compare with, and no commit in common with the base. When several hold, the highest number wins.

#### Scenario: Warnings do not fail

- GIVEN a valid configuration whose only diagnostic is a `config.unconnected` warning
- WHEN `bondstone profile check` runs
- THEN the warning is listed and the exit status is 0

#### Scenario: Violations fail

- GIVEN a valid configuration and a document with one `section.missing` error and one `document.placeholder` warning
- WHEN `bondstone check` runs
- THEN both are listed and the exit status is 1; with the section added, the warning alone is listed and the exit status is 0

#### Scenario: A wrong configuration

- GIVEN a configuration with one `config.invalid` error and one `config.unconnected` warning
- WHEN `bondstone profile check` runs
- THEN both are listed and the exit status is 2

#### Scenario: The environment wins

- GIVEN a profile whose `engine` is `">=99.0"`, and a pack it names that has an unknown key
- WHEN `bondstone profile check` runs
- THEN it says that the engine version is not accepted, reports nothing about the pack, and the exit status is 3

#### Scenario: No base and a wrong configuration

- GIVEN a profile that names a pack that does not exist, in a repository without a remote, on its target branch `main`
- WHEN `bondstone check --base` runs, and again with `--base=nosuch`
- THEN each says why there is no base, reports nothing about the pack, and the exit status is 3

### REQ-OUT-005: Explain every built-in check from the tool

status: active

Every built-in check SHALL have, in the engine itself, an id of the form `area.check`, a default severity and an explanation of when it fires, why it exists and how to fix it, and every diagnostic of a built-in check SHALL carry a hint that says how to fix that diagnostic.

The built-in checks are not documents: a repository reads their explanations through the tool, for the engine version that runs.

#### Scenario: Every built-in check is explained

- GIVEN the engine's list of built-in checks, which holds at least `config.invalid` (error), `config.unconnected` (warn), `document.unreadable`, `document.no-frontmatter`, `document.no-type`, `document.unknown-type`, `document.misplaced`, `document.ambiguous-type`, `document.untyped`, `document.item-heading`, `document.placeholder`, `id.missing`, `id.format`, `id.place`, `id.duplicate`, `field.missing`, `field.unknown`, `field.invalid`, `section.missing`, `link.broken`, `link.target-type`, `link.self`, `link.count`, `link.ambiguous`, `supersession.status`, `supersession.multiple`, `supersession.final`, `supersession.cycle`, `waiver.invalid`, `waiver.expired`, `code.unknown-node`, `code.not-traceable`, `history.new-status`, `history.step`, `history.immutable`, `exemption.malformed`, `view.missing`, `view.stale`, `view.orphan`, `view.blocked` (all error), `supersession.dangling`, `waiver.unused`, `code.retired`, `code.empty-region`, `code.uncovered` and `history.deleted` (warn), and `history.unreadable-base` (info)
- WHEN a test reads each check's id, default severity and explanation
- THEN every id matches `^[a-z]+\.[a-z]+(-[a-z]+)*$`, every severity is `error`, `warn`, `info` or `ignore`, and when it fires, why it exists and how to fix it are each not empty; the explanation of `document.placeholder` says that it is a warning while the document is in the first status of its lifecycle, that of `waiver.unused` says that a waiver of a diff rule or of a check of history is not reported for dropping nothing, that of `code.uncovered` says that its default severity is the one that the node's type gives under `code-traceable`, those of the checks `history.*` and of `exemption.malformed` say that they run only in a check against a base, and those of `view.missing`, `view.stale` and `view.orphan` say that `bondstone gen` resolves them, that of `supersession.status` that `bondstone status` resolves it where the lifecycle allows the step, that of `history.immutable` that `bondstone supersede` replaces a document whose type allows it, and that of `view.stale` that line endings, a byte-order mark and the LF at the end of a view do not count; the default of `document.placeholder` and `code.uncovered`, which depends on the node, is marked as varying, so that `bondstone rules` shows `varies` for them while no layer sets them, and no other check is marked

#### Scenario: Every diagnostic has a hint

- GIVEN the test repositories of every scenario of CAP-configuration, CAP-components, CAP-documents, CAP-code, CAP-rules, CAP-fixtures, CAP-history, CAP-exemptions, CAP-views, CAP-editing and CAP-agents that reports a problem
- WHEN the command of the scenario runs in each, with `--format json`, or, where that command edits, the check that the scenario runs after it
- THEN every diagnostic has a `hint` that is not empty

### REQ-OUT-006: Fail on warnings when asked

status: active

With the option `--strict`, `bondstone check` and `bondstone profile check` SHALL let a warning fail the run as an error does, so that the exit status is at least 1 and `outcome` at least `"violations"` when a warning is listed; an `info` never fails the run.

Without the option, a warning is listed and fails nothing, so a team can tighten a gate, such as CI, without raising each rule to an error.

#### Scenario: A warning fails when asked

- GIVEN a valid configuration and a proposed decision with a placeholder left in it, its only problem
- WHEN `bondstone check --strict` runs, and again without `--strict`
- THEN both report one `document.placeholder` warning; the first ends with exit status 1 and, with `--format json`, `outcome` `"violations"`; the second with exit status 0

#### Scenario: Info never fails

- GIVEN a profile with `severities: {link.broken: info}`, and a decision with a broken link
- WHEN `bondstone check --strict` runs
- THEN it lists `link.broken` as info, and the exit status is 0

#### Scenario: A warning about the configuration

- GIVEN a valid configuration whose only diagnostic is a `config.unconnected` warning
- WHEN `bondstone profile check --strict` runs
- THEN the warning is listed, and the exit status is 1
