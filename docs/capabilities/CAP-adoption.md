---
id: CAP-adoption
type: capability
title: Adoption
status: active
owner: Adam Dworzyński
code: ADO
depends-on: [CAP-configuration, CAP-documents, CAP-history, CAP-exemptions, CAP-rules, CAP-output]
constrained-by: [ADR-064, ADR-041, ADR-049, ADR-017, ADR-028, ADR-044, ADR-066, ADR-067]
---
## Purpose

A repository that has lived without bondstone adopts it in one change, without fixing every old document first, and gates new work from there. The change that adopts bondstone, whose base has no profile, is not held to the steps and immutability of documents that only look new; once the target branch records the commit at which it adopted bondstone, older branches are compared with what that commit held. The problems that exist at adoption are recorded once as known violations, identified by rule, node or file, and detail rather than by line, and listed as info in every run, so that only new problems fail. The list may only shrink, except for what a change newly adopts, such as a rule it raises or a pack it adds, or in a commit that says why it resets the list.

## Requirements

### REQ-ADO-001: Record the adoption commit

status: active

`bondstone baseline --adopted=<rev>` SHALL write the full id of the commit that `<rev>` names as the value of the profile's `adopted`, in place of the value it has, or as a line `adopted: <id>` at the end of the profile when it has none, changing no other byte of the profile and ending the new line as the profile's first line ends, as the editing commands do (REQ-EDT-001); and it SHALL refuse, name what is wrong and change nothing when `<rev>` names no commit, when neither the local nor the remote copy of the profile's target branch, as REQ-HIS-002 names them, reaches that commit, or when that commit holds no `.bondstone/profile.yaml`.

The adoption commit is recorded after the change that adopts bondstone was merged, because a squash merge drops the commits of a branch: only a commit of the target branch stays. Recording it writes no known violation.

#### Scenario: Recorded after the merge

- GIVEN a repository whose branch `main` holds a commit without a profile, then a commit `A` that adds `.bondstone/profile.yaml` with `target: main`, and HEAD on `main` at `A`
- WHEN `bondstone baseline --adopted=HEAD` runs
- THEN the profile ends with the line `adopted: <full id of A>`, every byte before it is as it was, it writes `Recorded the adoption commit <full id of A> in .bondstone/profile.yaml.`, and the exit status is 0

#### Scenario: A value that exists

- GIVEN the repository of *Recorded after the merge*, whose profile has `adopted:` with the id of the first commit on its third line, followed by a comment line
- WHEN `bondstone baseline --adopted=HEAD` runs
- THEN only the value on the third line changes, to the full id of `A`, and the comment stays

#### Scenario: Refused

- GIVEN the repository of *Recorded after the merge*, and a branch `side` with a commit `B` that `main` does not reach
- WHEN `bondstone baseline` runs with `--adopted=nosuch`, with `--adopted=side`, and with `--adopted=HEAD~1`
- THEN each refuses with exit status 1 and the profile keeps its bytes: the first says that `nosuch` names no commit, the second that `B` is no commit of the target branch `main`, and the third that the commit holds no `.bondstone/profile.yaml`

#### Scenario: CRLF and a byte-order mark

- GIVEN the repository of *Recorded after the merge*, whose profile has CRLF line endings, a byte-order mark and no `adopted`
- WHEN `bondstone baseline --adopted=HEAD` runs
- THEN the profile keeps its byte-order mark and every other byte, and its last line is `adopted: <full id of A>` ending in CRLF

### REQ-ADO-002: Check the change that adopts bondstone

status: active

In a check against a base whose commit holds no `.bondstone/profile.yaml`, the change that adopts bondstone, bondstone SHALL report no `history.new-status`, `history.step`, `history.immutable`, `history.deleted` and `history.unreadable-base` and no `known.added`, and SHALL run every other check, those without a base and the diff rules included; unless the profile records an adoption commit that the base is older than, when REQ-ADO-003 holds instead.

Old documents look new or edited when they are compared with a base that had no profile, so a check of their statuses and immutability would misfire in the change that adopts bondstone. A base whose commit holds a profile, even one that cannot be read, is no such base.

#### Scenario: Old documents adopted

- GIVEN a base commit on `main` without a profile, holding the accepted decisions `ADR-001` and `ADR-002`, and a change that adds a profile with the pack `adr`, edits the section Decision of `ADR-001`, deletes `ADR-002` and adds the new decision `ADR-003` as superseded, a status that the pack allows for no new decision
- WHEN `bondstone check --base=main` runs
- THEN it reports no check of history, and the exit status is 0

#### Scenario: Diff rules still run

- GIVEN a base commit on `main` without a profile, holding `src/habits.py` tagged for `REQ-HAB-001` of `CAP-habits`, and a change that adds a profile with `extends: [starter@^1.0]` and `code: {include: ["src/**"]}` and edits a tagged line of `src/habits.py`
- WHEN `bondstone check --base=main` runs
- THEN it reports `starter/living-specs-updated` on `CAP-habits`

#### Scenario: A profile at the base

- GIVEN the repository of *Old documents adopted*, whose base commit also holds a `.bondstone/profile.yaml` with CRLF line endings, a byte-order mark and the unknown key `colour`
- WHEN `bondstone check --base=main` runs
- THEN it reports `history.immutable` on `ADR-001`, `history.deleted` on `ADR-002` and `history.new-status` on `ADR-003`

### REQ-ADO-003: Compare with the adoption commit what the base does not hold

status: active

When the profile's `adopted` names a commit that the base commit is older than, being one of its ancestors and not the commit itself, a check against a base SHALL compare each node of the working tree that the base does not have by its id, and that the adoption commit has, with its version at the adoption commit, read as REQ-HIS-005 reads the base, with the current configuration, and checked as REQ-HIS-006 to REQ-HIS-012 check a node against its base version; such a node is not new, and the change is not the one that adopts bondstone, even when its base has no profile. An entry of the list of known violations that the list at the adoption commit holds SHALL count as held at the base (REQ-ADO-012). Otherwise the adoption commit SHALL NOT be read.

A branch that left the target branch before it adopted bondstone compares its documents with what they were at adoption, so that their history is checked from there on.

#### Scenario: A branch older than adoption

- GIVEN a commit `O` on `main` without a profile, a later commit `A` on `main` that adds a profile with the pack `adr` and the accepted decision `ADR-001`, recorded as `adopted`, and a branch `work` from `O` that merges `main` and then edits the section Decision of `ADR-001`
- WHEN `bondstone check --base=<id of O>` runs on `work`
- THEN it reports `history.immutable` on `ADR-001`, and without `adopted` in the profile it reports no check of history

#### Scenario: New since adoption

- GIVEN the repository of *A branch older than adoption*, where `work` also adds the decision `ADR-002` as superseded, which neither `O` nor `A` holds
- WHEN `bondstone check --base=<id of O>` runs on `work`
- THEN it reports `history.new-status` on `ADR-002`

#### Scenario: A base that is not older

- GIVEN the repository of *A branch older than adoption*, with `adopted` naming `A`, and a branch from `A` that edits the section Decision of `ADR-001`
- WHEN `bondstone check --base=main` runs on it, where `main` is at `A`
- THEN it reports `history.immutable` on `ADR-001`, compared with the base alone

#### Scenario: CRLF and a byte-order mark at adoption

- GIVEN the repository of *A branch older than adoption*, where `ADR-001` at `A` has CRLF line endings and a byte-order mark, and `work` writes it with LF and without a byte-order mark, changing nothing else
- WHEN `bondstone check --base=<id of O>` runs on `work`
- THEN it reports nothing about `ADR-001`

### REQ-ADO-004: Report an adoption commit that is not available

status: active

In a check against a base, when the profile's `adopted` names a commit that the repository does not have, bondstone SHALL report `history.adoption-commit`, an error, at the value of `adopted` in the profile, on no node, with the id as its detail, saying that the commit is not available, and SHALL then check the change as if the profile recorded no adoption commit. A check without a base SHALL NOT report it.

The hint says to fetch the history of the target branch, as a shallow clone lacks it, or to record the adoption commit again with `bondstone baseline --adopted=<rev>`.

#### Scenario: Not in the repository

- GIVEN a base commit on `main` without a profile, holding the accepted decision `ADR-001`, and a change that adds a profile with the pack `adr` and `adopted: 0123456789abcdef0123456789abcdef01234567`, which names no commit of the repository, and edits the section Decision of `ADR-001`
- WHEN `bondstone check --base=main` runs, and then `bondstone check`
- THEN the first reports `history.adoption-commit` at the value of `adopted`, with the detail `0123456789abcdef0123456789abcdef01234567`, and no `history.immutable`, since the change then adopts bondstone, and the exit status is 1; the second reports nothing, and the exit status is 0

### REQ-ADO-005: Record known violations

status: active

`bondstone baseline` SHALL check the repository as `bondstone check` does without a base, and write to `.bondstone/known.yaml` one entry, as REQ-ADO-006 identifies it, for each error and warning that may be known (REQ-ADO-009) and that no waiver drops, and no other entry, so that the list holds exactly the violations of that run; it SHALL say how many entries it wrote, how many of them the list did not hold before, and how many errors and warnings could not be recorded, list those as `bondstone check` lists them, and end with exit status 1 when one of them is an error. The file SHALL start with the line `# Written by bondstone baseline. Do not edit: run bondstone baseline.`, hold only `known`, a block list of the entries, sorted by rule, then by node or file, then by detail, an entry without detail first, in the byte order of their text, each with `rule`, then `node` or `file`, then `detail` when it has one, each value written so that it reads back as given (REQ-EDT-002); over an existing file it SHALL end every line with CRLF when the first line of that file ends with CRLF, and with LF otherwise, and start with a byte-order mark when that file started with one; a new file has LF line endings and no byte-order mark. When no entry is left, it SHALL write no file and delete the one that exists. While the configuration has an error, it SHALL report it, as `bondstone check` does, and change nothing.

The list is a file of the configuration, reviewed like the rest of it; whether a change may let it grow is for a check against a base to judge (REQ-ADO-012).

#### Scenario: The first list

- GIVEN a repository with the pack `adr`, the decision `ADR-001` without its section Consequences, a capability `CAP-habits` whose `constrained-by` names `ADR-009`, which does not exist, the accepted decision `ADR-002` without its section Alternatives, which `adr/alternatives` warns about, a stale view, and no `.bondstone/known.yaml`
- WHEN `bondstone baseline` runs
- THEN `.bondstone/known.yaml` holds the first line, `known:`, and the entries `{rule: adr/alternatives, node: ADR-002, detail: Alternatives}`, `{rule: link.broken, node: CAP-habits, detail: ADR-009}` and `{rule: section.missing, node: ADR-001, detail: Consequences}`, in this order; it lists the `view.stale` error and says that it wrote 3 entries, 3 of them new, and that 1 error could not be recorded; and the exit status is 1

#### Scenario: Then the check passes

- GIVEN the repository of *The first list* after `bondstone gen` and `bondstone baseline`
- WHEN `bondstone check` runs
- THEN it lists the three violations as info, each marked as known, counts no error and no warning, and the exit status is 0

#### Scenario: Recorded again

- GIVEN the repository of *Then the check passes*, where `ADR-001` got its section Consequences and the decision `ADR-003` has none
- WHEN `bondstone baseline` runs
- THEN the list holds the entry for `ADR-003` and no longer the one for `ADR-001`, and it says that it wrote 3 entries, 1 of them new

#### Scenario: A waiver first

- GIVEN the repository of *Then the check passes*, with a waiver of `adr/alternatives` on `ADR-002` until 2027-06-30
- WHEN `bondstone baseline --date 2027-01-01` runs
- THEN the list holds no entry of `adr/alternatives`

#### Scenario: Nothing to record

- GIVEN a repository with a `.bondstone/known.yaml` whose entries match nothing, and no violation
- WHEN `bondstone baseline` runs
- THEN `.bondstone/known.yaml` no longer exists, it says that it wrote no entry, and the exit status is 0

#### Scenario: A wrong configuration

- GIVEN the repository of *Then the check passes*, whose pack `adr` has an unknown key
- WHEN `bondstone baseline` runs
- THEN it reports the `config.invalid` error, `.bondstone/known.yaml` keeps its bytes, and the exit status is 2

#### Scenario: CRLF and a byte-order mark stay

- GIVEN the repository of *Then the check passes*, with `.bondstone/known.yaml` converted to CRLF line endings and a byte-order mark, and the decision `ADR-003` without its section Consequences
- WHEN `bondstone baseline` runs
- THEN `.bondstone/known.yaml` starts with a byte-order mark, every line ends in CRLF, and without them it is the file that the same run writes in a copy with LF line endings

### REQ-ADO-006: Identify a known violation without lines

status: active

An entry of the list of known violations SHALL name a violation by its rule, by its full name; by the id of the node it lies on, or, when it lies on no node, by its file, relative to the root of the repository with `/` between folders; and by its detail, the `detail` of its diagnostic (REQ-OUT-002), when it has one; it SHALL hold no line, column or count, so violations that these do not tell apart are one entry. A violation SHALL match an entry when its rule is the entry's, it lies on the entry's node or, lying on no node, in the entry's file, and its detail is the entry's or both have none.

So an edit elsewhere in a document leaves its known violations known, and a document keeps them when it moves, since its id does not change.

#### Scenario: Lines move

- GIVEN the repository of *Then the check passes* of REQ-ADO-005, where ten lines were added above the line of `CAP-habits` that names `ADR-009`
- WHEN `bondstone check` runs
- THEN `link.broken` on `CAP-habits` is listed as known, at its new line, and the exit status is 0

#### Scenario: A document moves

- GIVEN the repository of *Then the check passes* of REQ-ADO-005, where `docs/adr/ADR-001-x.md` was renamed to `docs/adr/ADR-001-y.md`
- WHEN `bondstone check` runs
- THEN `section.missing` on `ADR-001` is listed as known, and the exit status is 0

#### Scenario: One entry for violations alike

- GIVEN a decision `ADR-004` in its first status with two placeholders, a code file `src/a.go` with two tags that name `REQ-X-9`, which does not exist, and no list
- WHEN `bondstone baseline` runs, and then `bondstone check`
- THEN the list holds `{rule: document.placeholder, node: ADR-004}` and `{rule: code.unknown-node, file: src/a.go, detail: REQ-X-9}` once each, and the check lists all four violations as known

#### Scenario: A file moves

- GIVEN the repository of *One entry for violations alike* after `bondstone baseline`, where `src/a.go` was renamed to `src/b.go`
- WHEN `bondstone check` runs
- THEN it reports both `code.unknown-node` errors in `src/b.go`, and `known.unmatched` for the entry of `src/a.go`

#### Scenario: CRLF and a byte-order mark count for nothing

- GIVEN two copies of the repository of *The first list* of REQ-ADO-005, one whose documents have LF line endings and no byte-order mark, the other whose documents have CRLF line endings and a byte-order mark
- WHEN `bondstone baseline` runs in each
- THEN both write `.bondstone/known.yaml` with the same bytes

### REQ-ADO-007: Read the list of known violations

status: active

Bondstone SHALL read `.bondstone/known.yaml`, when it exists, as it reads the rest of the configuration (REQ-CFG-002, REQ-CFG-005): a file that holds only `known`, a list of entries with `rule`, text that is not empty, exactly one of `node` and `file`, text that is not empty, and optionally `detail`, text; and SHALL report any other key, a missing `rule`, both or neither of `node` and `file`, and a value that is not text, as a `config.invalid` error at its place, as `bondstone profile check` and every command that checks the configuration do. A missing file holds no entry. An entry whose rule names no rule in use and no built-in check, or that repeats an entry above it, is no error of the configuration but matches nothing (REQ-ADO-010).

The file is written by `bondstone baseline` alone, but read as a person or a merge may have left it.

#### Scenario: Keys and values

- GIVEN a `.bondstone/known.yaml` with an entry that has both `node: ADR-001` and `file: docs/a.md`, one without `rule`, one with the key `nodes`, and one with `detail: [a, b]`
- WHEN `bondstone profile check` runs, and then `bondstone check`
- THEN each reports four `config.invalid` errors at those entries, the second reads no document, and the exit status of each is 2

#### Scenario: CRLF and a byte-order mark read alike

- GIVEN two copies of the repository of *Then the check passes* of REQ-ADO-005, one with `.bondstone/known.yaml` as `bondstone baseline` wrote it, the other with the same file with CRLF line endings and a byte-order mark
- WHEN `bondstone check --format json` runs in each
- THEN both write the same bytes

#### Scenario: Not UTF-8

- GIVEN a `.bondstone/known.yaml` in UTF-16
- WHEN `bondstone check` runs
- THEN it reports `config.invalid` at `.bondstone/known.yaml`, saying that it is not UTF-8, and the exit status is 2

#### Scenario: An empty list

- GIVEN a `.bondstone/known.yaml` that holds `known: []`
- WHEN `bondstone check` runs on a repository without violations
- THEN it reports nothing, and the exit status is 0

### REQ-ADO-008: List a known violation as info

status: active

Bondstone SHALL apply a violation's effective severity first, then waivers, then the list of known violations: a violation that an entry matches SHALL be listed with the severity `info`, whatever its effective severity, marked as known with the place of its entry, as REQ-OUT-001 and REQ-OUT-002 write it, and SHALL fail nothing, also with `--strict`; every other violation keeps its severity, also on a node that has known ones.

So a known violation is never hidden: every run lists it, and says where it is recorded.

#### Scenario: Info, also when strict

- GIVEN the repository of *Then the check passes* of REQ-ADO-005
- WHEN `bondstone check --strict --format json` runs
- THEN `diagnostics` holds the three violations with `severity` `"info"` and `suppressed` `"known"`, `summary` is `{"errors": 0, "warnings": 0, "infos": 3}`, `outcome` is `"ok"`, and the exit status is 0

#### Scenario: Another violation on the same node

- GIVEN the repository of *Then the check passes* of REQ-ADO-005, where `ADR-001` also lost its section Context, and `CAP-habits` also names `ADR-010`, which does not exist
- WHEN `bondstone check` runs
- THEN it reports `section.missing` on `ADR-001` with the detail `Context` and `link.broken` on `CAP-habits` with the detail `ADR-010` as errors, lists the known ones as info, and the exit status is 1

### REQ-ADO-009: Never know what must always be seen

status: active

A violation SHALL be one that may be known unless it is a violation of a diff rule; of a built-in check of the areas `config`, `history`, `exemption`, `view`, `waiver` and `known`; or of a rule declared with `known: false`, or that a preset in use locks with `{known: false}`. `bondstone baseline` SHALL record no such violation, and an entry that names its rule SHALL match nothing. A rule that a preset locks with `{}` accepts known violations.

What concerns a change, the configuration, views, waivers, exemptions and the list itself must be fixed, not recorded, and a standard may refuse to be recorded where it is declared or locked.

#### Scenario: Not recorded

- GIVEN a repository with a stale view, an expired waiver, the decision `ADR-001` without its section Consequences, and a profile rule `signed` with `known: false` that `ADR-001` breaks
- WHEN `bondstone baseline --date 2027-01-01` runs
- THEN the list holds only `{rule: section.missing, node: ADR-001, detail: Consequences}`, and it says that 3 errors could not be recorded, listing `view.stale`, `waiver.expired` and `profile/signed`

#### Scenario: Entries that may not be known

- GIVEN the repository of *Not recorded* after `bondstone baseline`, whose list also holds entries for `view.stale` on the view's file and for `profile/signed` on `ADR-001`, as a person may write them
- WHEN `bondstone check --date 2027-01-01` runs
- THEN it reports `known.unmatched` for both entries, each saying that its rule may never be known, and `view.stale` and `profile/signed` as errors

#### Scenario: Locks

- GIVEN a preset `team` with `locks: {adr/alternatives: {known: false}, section.missing: {}}` that the profile extends, accepted decisions without the sections Alternatives and Consequences, and no list
- WHEN `bondstone baseline` runs
- THEN the list holds the entries of `section.missing`, and none of `adr/alternatives`, which it lists as not recorded

### REQ-ADO-010: Report an entry that matches nothing

status: active

`bondstone check` SHALL report `known.unmatched`, a warning, for each entry of the list that matches no violation of the run, at the place where the entry starts in `.bondstone/known.yaml`, on no node, with the entry as its detail, written `<rule> on <node>` or `<rule> in <file>`, followed by `: <detail>` when it has one, saying why it matches nothing: no such violation is reported any more, a waiver drops it, its rule is no rule in use and no built-in check, its rule may never be known, or it repeats the entry on an earlier line; and SHALL offer the fix `bondstone baseline --prune`.

So the list shrinks as problems are fixed: a fixed problem is reported until its entry goes.

#### Scenario: Fixed

- GIVEN the repository of *Then the check passes* of REQ-ADO-005, where `ADR-001` got its section Consequences
- WHEN `bondstone check` runs
- THEN it reports `.bondstone/known.yaml:<line of the entry>:3: warn known.unmatched: ` with the detail `section.missing on ADR-001: Consequences`, saying that no such violation is reported any more, followed by ` Fix: bondstone baseline --prune`, and the exit status is 0; with `--strict` it is 1

#### Scenario: Why each matches nothing

- GIVEN a list with an entry for `section.missing` on `ADR-001`, which a waiver drops, one for the rule `adr/colour`, which no component has, and the entry for `link.broken` on `CAP-habits` with the detail `ADR-009` twice
- WHEN `bondstone check --date 2027-01-01 --format json` runs
- THEN it reports three `known.unmatched` warnings, saying in turn that a waiver drops the violation, that `adr/colour` is no rule in use, and that the entry repeats the one on its earlier line; each with `node` `null`, the entry as `detail` and `fix` `["bondstone", "baseline", "--prune"]`

### REQ-ADO-011: Prune the entries that match nothing

status: active

`bondstone baseline --prune` SHALL remove from `.bondstone/known.yaml` every entry that `known.unmatched` reports, with its lines, add none, and change no other byte of the file; it SHALL delete the file when no entry is left, say how many entries it removed and how many are left, and change nothing while the configuration has an error.

Pruning only shrinks the list, so it is the fix of `known.unmatched` that an agent may run.

#### Scenario: One fixed

- GIVEN the repository of *Fixed* of REQ-ADO-010, where the decision `ADR-003` also lacks its section Consequences
- WHEN `bondstone baseline --prune` runs
- THEN the list no longer holds the entry of `ADR-001`, every other byte is as it was, it holds no entry for `ADR-003`, it says that it removed 1 entry and 2 are left, and the exit status is 0

#### Scenario: Nothing left

- GIVEN a list whose only entry matches nothing
- WHEN `bondstone baseline --prune` runs
- THEN `.bondstone/known.yaml` no longer exists

#### Scenario: Nothing to prune

- GIVEN the repository of *Then the check passes* of REQ-ADO-005
- WHEN `bondstone baseline --prune` runs
- THEN `.bondstone/known.yaml` is not written, and it says that it removed no entry

#### Scenario: CRLF and a byte-order mark stay

- GIVEN the repository of *One fixed*, with `.bondstone/known.yaml` converted to CRLF line endings and a byte-order mark
- WHEN `bondstone baseline --prune` runs
- THEN the file keeps its byte-order mark and the bytes of every entry that stays, CRLF included

### REQ-ADO-012: Let the list not grow since the base

status: active

In a check against a base, bondstone SHALL report `known.added`, an error, for each entry of the list of the working tree that the list at the base commit does not hold, compared by what identifies an entry (REQ-ADO-006), at the place where the entry starts, on the entry's node, or on no node for an entry of a file, with the entry as its detail written as for `known.unmatched` (REQ-ADO-010); unless the change adopts bondstone (REQ-ADO-002), the list at the adoption commit holds the entry (REQ-ADO-003), or the entry's node, or else its file, is at the base and the change newly adopts its rule there (REQ-ADO-013). A list at the base that cannot be read counts as holding no entry. A reset may exempt `known.added` (REQ-ADO-014).

The violation that an added entry records is still listed as known; what fails is that the list grew.

#### Scenario: An entry added

- GIVEN the repository of *Then the check passes* of REQ-ADO-005 committed on `main`, and a branch that adds the decision `ADR-005` without its section Consequences and runs `bondstone baseline`
- WHEN `bondstone check --base=main` runs
- THEN it reports `known.added` on `ADR-005` with the detail `section.missing on ADR-005: Consequences`, lists `section.missing` on `ADR-005` as known, and the exit status is 1

#### Scenario: Entries removed and reordered

- GIVEN the repository of *Then the check passes* of REQ-ADO-005 committed on `main`, and a branch that fixes `ADR-001`, runs `bondstone baseline --prune`, and writes the list again with its entries in another order, with CRLF line endings and a byte-order mark
- WHEN `bondstone check --base=main` runs
- THEN it reports nothing, and the exit status is 0

#### Scenario: Without a base

- GIVEN the branch of *An entry added*
- WHEN `bondstone check` runs
- THEN it reports no `known.added`, and the exit status is 0

### REQ-ADO-013: Tell what a change newly adopts by the configuration of the base

status: active

To judge an added entry, and for nothing else, bondstone SHALL read the configuration of the base commit as git stores it: its profile and the presets, packs, bridges and adapters of the repository's own that it names, and its pins, taking a component from outside the repository as the one in use now when its pin at the base is the pin now, and as not in use at the base, without reading it, otherwise; a profile or a component at the base that cannot be read SHALL count as not in use there. A change SHALL newly adopt an entry's rule when that rule is no built-in check and the base does not use it, because the component that declares it now is not in use at the base in the version in use now, or does not declare it there; when the rule's effective severity at the base is `info` or `ignore` and is `warn` or `error` now, for a check whose default depends on the node the severity it has on the entry's node, such as the one that the node's type gives `code.uncovered`; or when the entry lies on a node whose type a component declares that is not in use at the base in the version in use now.

So a change that raises a rule, adopts a pack or a newer version of a component may record what it finds on old documents, and nothing else; a version is that of the component's manifest, and, from outside the repository, its pin.

#### Scenario: A rule raised

- GIVEN a base commit on `main` with the pack `adr`, `severities: {adr/alternatives: info}` and accepted decisions without the section Alternatives, and a change that removes that severity and runs `bondstone baseline`
- WHEN `bondstone check --base=main` runs
- THEN it reports no `known.added`, and the exit status is 0

#### Scenario: A check raised on a node

- GIVEN a base commit on `main` with the pack `capability`, whose type `requirement` gives `code.uncovered` the severity `warn`, `code: {include: ["src/**"]}`, `severities: {code.uncovered: info}` and an active requirement that no code is tagged for, and a change that removes that severity and runs `bondstone baseline`
- WHEN `bondstone check --base=main` runs
- THEN it reports no `known.added`, and the exit status is 0

#### Scenario: A pack adopted

- GIVEN a base commit on `main` whose profile names no pack and which holds `docs/adr/ADR-001-x.md`, an accepted decision without the section Consequences, and a change that adds the pack `adr` in `.bondstone/packs/adr/` to the profile and runs `bondstone baseline`
- WHEN `bondstone check --base=main` runs
- THEN it reports no `known.added` for `section.missing` on `ADR-001`, and the exit status is 0

#### Scenario: A newer version

- GIVEN a base commit on `main` whose profile extends `starter@^1.0` from the library of this repository, with the pins that `bondstone update` wrote, and a change after which the library is installed again with a rule added to the pack `capability` and its version raised, `bondstone update` and `bondstone baseline` run, and the new rule's violations on capabilities of the base recorded
- WHEN `bondstone check --base=main` runs
- THEN it reports no `known.added`

#### Scenario: Nothing newly adopted

- GIVEN a base commit on `main` with the pack `adr` at version 1.0.0 and its rule `alternatives` at `warn`, and a change that runs `bondstone baseline` after removing the section Alternatives from an accepted decision of the base
- WHEN `bondstone check --base=main` runs
- THEN it reports `known.added` for `adr/alternatives` on that decision, besides `history.immutable`

#### Scenario: A node that the base does not have

- GIVEN the repository of *A pack adopted*, where the change also adds the decision `ADR-002` without the section Consequences before `bondstone baseline` runs
- WHEN `bondstone check --base=main` runs
- THEN it reports `known.added` on `ADR-002` and none on `ADR-001`

#### Scenario: A configuration at the base that cannot be read

- GIVEN the repository of *Nothing newly adopted*, whose profile at the base is not valid YAML
- WHEN `bondstone check --base=main` runs
- THEN it reports no `known.added`

#### Scenario: CRLF and a byte-order mark at the base

- GIVEN the repository of *A rule raised*, whose profile and pack manifest at the base have CRLF line endings and a byte-order mark
- WHEN `bondstone check --base=main` runs
- THEN it reports no `known.added`, as in *A rule raised*

#### Scenario: A component of a git source pinned at another commit

- GIVEN a git repository `<tmp>/team.git` whose branch `main` holds the pack `adr` at version 1.0.0, and a base commit on `main` of a repository that takes that pack from it as a source at `main`, with the pins that `bondstone update` wrote and accepted decisions without the section Alternatives; then a commit on the branch `main` of `team.git` that adds to the pack, at the same version, a rule that asks a decision for that section, and a change that runs `bondstone update` and `bondstone baseline`
- WHEN `bondstone check --base=main` runs
- THEN it reports no `known.added`, and the exit status is 0

### REQ-ADO-014: Reset the list with a trailer

status: active

In a check against a base, bondstone SHALL read trailers whose key is `Known-Violations-Reset`, in any case, from the commits of the change and from `--trailer`, as REQ-EXM-001 and REQ-EXM-006 read the keys of diff rules, while `known.added` is not at `ignore`, and report a malformed one as REQ-EXM-002 does; such a trailer SHALL exempt `known.added` as a trailer exempts a diff rule (REQ-EXM-003 to REQ-EXM-005): one that names nodes, the entries on those nodes for the whole change; one that names none, an entry when every commit of the change that changed `.bondstone/known.yaml`, each compared with its parent, carries one, work that is not committed counting as the next commit. No other key exempts `known.added`, and `--no-exemptions` reads none.

A deliberate reset records the list again in a commit whose trailer says why, where a reviewer sees it; an override of `known.added` would stay in the profile and keep it off for later changes too.

#### Scenario: A reset

- GIVEN the branch of *An entry added* of REQ-ADO-012, committed with a message whose last paragraph is `Known-Violations-Reset: ADR-005 is rewritten next quarter`
- WHEN `bondstone check --base=main` runs
- THEN it lists `known.added` on `ADR-005` as info, exempted by that trailer of that commit, and the exit status is 0

#### Scenario: A trailer for a refactoring resets nothing

- GIVEN the branch of *An entry added* of REQ-ADO-012, committed with the trailer `Spec-Impact: none (rename)`, in a profile whose rules name `Spec-Impact`
- WHEN `bondstone check --base=main` runs
- THEN it reports `known.added` on `ADR-005` as an error

#### Scenario: Another commit changed the list

- GIVEN the branch of *A reset*, with one more commit without a trailer that adds an entry of `section.missing` on `ADR-001` with the detail `Context` by hand
- WHEN `bondstone check --base=main` runs
- THEN it reports `known.added` for both added entries as errors, since a commit without the trailer changed the list

#### Scenario: Named nodes, and the next commit

- GIVEN the branch of *An entry added* of REQ-ADO-012 with the list not committed yet
- WHEN `bondstone check --base=main --trailer "Known-Violations-Reset: [ADR-005] rewritten next quarter"` runs, and then with `--trailer "Known-Violations-Reset: []"`
- THEN the first lists `known.added` on `ADR-005` as info, exempted by the next commit; the second reports `exemption.malformed` and `known.added` as errors

#### Scenario: CRLF and a byte-order mark in the message

- GIVEN a copy of *A reset* whose commit is made with `git commit --cleanup=verbatim -F <file>`, where the file holds the same message with CRLF line endings and a byte-order mark at its start
- WHEN `bondstone check --base=main --format json` runs
- THEN the output is that of *A reset*, but for the id of the commit

### REQ-ADO-015: Adopt a rule with known violations, without editing a document

status: active

A repository whose documents break a rule that a change adopts SHALL pass `bondstone check`, with and without a base, after `bondstone baseline` ran once in that change, without an edit of a document; a new violation SHALL then fail, and so SHALL adding its entry to the list.

#### Scenario: Recorded once

- GIVEN a repository whose base commit on `main` has a profile with the pack `adr` and `severities: {adr/alternatives: ignore}`, and the accepted decisions `ADR-001` to `ADR-003` without the section Alternatives, and a change that sets that severity to `error` and runs `bondstone baseline`
- WHEN `bondstone check` runs, and then `bondstone check --base=main`
- THEN each lists the three violations as known, reports no error, and the exit status is 0

#### Scenario: A new violation fails

- GIVEN the repository of *Recorded once* with the change committed on `main`, and a branch that adds the accepted decision `ADR-004` without the section Alternatives
- WHEN `bondstone check --base=main` runs
- THEN it reports `adr/alternatives` on `ADR-004` as an error, and the exit status is 1

#### Scenario: Adding it to the list fails

- GIVEN the branch of *A new violation fails*, after `bondstone baseline`
- WHEN `bondstone check --base=main` runs
- THEN it reports `known.added` on `ADR-004`, and the exit status is 1

#### Scenario: CRLF and a byte-order mark

- GIVEN the repository of *Recorded once*, whose decisions have CRLF line endings and a byte-order mark
- WHEN `bondstone check --base=main --format json` runs
- THEN the output is that of *Recorded once*
