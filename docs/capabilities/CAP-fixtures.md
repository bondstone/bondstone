---
id: CAP-fixtures
type: capability
title: Fixtures
status: active
owner: Adam Dworzyński
code: FXT
depends-on: [CAP-rules, CAP-components, CAP-history, CAP-exemptions, CAP-views, CAP-adoption, CAP-output]
constrained-by: [ADR-018, ADR-030, ADR-033]
---

## Purpose

Whoever writes a pack, a bridge, an adapter or a preset shows what it does with fixtures: small repositories, each with the violations a check of it must produce, and, where a fixture has a base, the state before a change, so that what a component asks of a change can be shown too. `bondstone pack test` runs a component's fixtures and says which pass, so that a component can be changed without breaking what it promised, in its own repository or in the library. A fixture gives the same result on every machine, whatever its line endings and whatever the user's git settings.

## Requirements

### REQ-FXT-001: Test components by their fixtures

status: active

`bondstone pack test [<folder>...]` SHALL run the fixtures of each component folder given, a folder that holds `pack.yaml`, `bridge.yaml`, `adapter.yaml` or `preset.yaml` and lies in a folder named `packs`, `bridges`, `adapters` or `presets` to match, or, without a folder, of every component in the repository's own `.bondstone/packs/`, `.bondstone/bridges/`, `.bondstone/adapters/` and `.bondstone/presets/`; each fixture is a folder in the component's `fixtures/`. It SHALL write one line per fixture, sorted by component and fixture, that says whether it passed, failed or was skipped, under a failed one what differed, and a summary that counts the fixtures that passed, failed and were skipped, and SHALL end with exit status 1 when a fixture failed.

A folder that holds none of those manifests, or lies in no such folder, is refused: the command cannot run. A component without fixtures is listed as having none, which fails nothing. The command reads no profile of the repository around the folder.

#### Scenario: A pack whose fixtures pass

- GIVEN `library/packs/adr` of this repository, copied into a folder `src/packs/adr` of a new repository, with all its fixtures, with and without a base
- WHEN `bondstone pack test src/packs/adr` runs
- THEN it writes one line `pass` per fixture and a summary that counts them all as passed and none as failed or skipped, and the exit status is 0

#### Scenario: An adapter whose fixtures pass

- GIVEN `library/adapters/speckit` of this repository, copied into a folder `src/adapters/speckit` of a new repository
- WHEN `bondstone pack test src/adapters/speckit` runs
- THEN it writes `pass  adapter speckit  passes` and the summary `1 fixture: 1 passed, 0 failed, 0 skipped`, and the exit status is 0

#### Scenario: A fixture that fails

- GIVEN a pack `notes` in `.bondstone/packs/notes/` with a rule `signed` and a fixture `unsigned` that expects `notes/signed` on `NOTE-001`, whose head has `NOTE-001` with the field the rule asks for
- WHEN `bondstone pack test` runs
- THEN it writes `fail` for `unsigned`, below it the expected violation that was not reported, a summary with one failed fixture, and the exit status is 1

#### Scenario: Not a component

- GIVEN a folder `docs/` without a manifest, and a folder `tools/adr/` with a `pack.yaml`
- WHEN `bondstone pack test docs` runs, and then `bondstone pack test tools/adr`
- THEN each says why the folder is no component folder, standard output is empty, and the exit status is 3

#### Scenario: No fixtures

- GIVEN a pack in `.bondstone/packs/notes/` without `fixtures/`
- WHEN `bondstone pack test` runs
- THEN it says that `notes` has no fixtures, and the exit status is 0

### REQ-FXT-002: Read a fixture

status: active

A fixture SHALL be a folder with `fixture.yaml` and `head/`, and MAY have `base/`, the repository before the change; `fixture.yaml` SHALL have `description`, text that is not empty, and `expect`, a list of entries with `rule`, the full name of a rule or a built-in check, at most one of `node`, an id, and `file`, a path, `severity`, one of `error`, `warn` and `info`, and MAY have `suppressed`, `exempted` or `known`, and `detail`, text; it MAY have `date`, a date, which it SHALL have when the profile in `head/` has waivers, `message`, text, only with `base/`, and `gen`, a boolean. `head/`, and `base/` when there is one, SHALL hold `.bondstone/profile.yaml`, so that the repository around a fixture never reads it; the check of a fixture reads only the profile of `head/`. `bondstone pack test` SHALL report what is wrong in a fixture as a `config.invalid` error at its place, run none of the component's fixtures then, and end with exit status 2. `fixture.yaml` is read as configuration is: as UTF-8, without a byte-order mark and with every line ending read as LF. A fixture whose check cannot run, such as a head profile whose `engine` range does not accept this engine, a pin of a component that the installed library does not hold, or a git source, which the new repository of a fixture has never fetched and a fixture may not fetch, is reported as a `config.invalid` error at its `head/.bondstone/profile.yaml`, is listed neither as passed nor as failed, and the command ends with exit status 2.

#### Scenario: What a fixture lacks

- GIVEN fixtures of one pack: one without `fixture.yaml`, one without `head/`, one whose `head/` holds no profile, one whose `base/` holds no profile, one whose `fixture.yaml` has no `description`, one with `message` and no `base/`, and one whose `fixture.yaml` is in UTF-16
- WHEN `bondstone pack test` runs
- THEN it reports seven `config.invalid` errors, one for each, the last saying that the file is not UTF-8, runs no fixture of the pack, and the exit status is 2

#### Scenario: Entries of expect

- GIVEN a fixture whose `expect` holds an entry with both `node` and `file`, one with `severity: fatal`, one with `suppressed: waived`, and one with the key `nodes`
- WHEN `bondstone pack test` runs
- THEN it reports four `config.invalid` errors at those entries, and the exit status is 2

#### Scenario: Waivers need a date

- GIVEN a fixture whose head profile has a waiver, and whose `fixture.yaml` has no `date`
- WHEN `bondstone pack test` runs
- THEN it reports that the fixture needs a `date`, and the exit status is 2

#### Scenario: A check that cannot run

- GIVEN a fixture whose head profile has `engine: ^2.0`, which this engine does not accept
- WHEN `bondstone pack test` runs
- THEN it reports a `config.invalid` error at the head profile of the fixture, saying that the check of the fixture cannot run, lists the fixture as neither passed nor failed, and the exit status is 2

#### Scenario: A git source in a fixture

- GIVEN a fixture whose head profile has `sources: [{git: "file://<tmp>/team.git", ref: v1}]`, with a `.bondstone/pins.yaml` that pins that source, and a git repository `<tmp>/team.git` whose tag `v1` holds what the profile names
- WHEN `bondstone pack test` runs
- THEN it reports a `config.invalid` error at the head profile of the fixture, saying that the check of the fixture cannot run because the source is not fetched, runs no git command that reaches `team.git`, lists the fixture as neither passed nor failed, and the exit status is 2

#### Scenario: CRLF and a byte-order mark

- GIVEN a pack whose fixture passes, and a copy in which `fixture.yaml` and every file of `head/` have CRLF line endings and a byte-order mark
- WHEN `bondstone pack test --format json` runs on each
- THEN both outputs are identical, apart from the folder of the component, and both fixtures pass

### REQ-FXT-003: Run a fixture as a repository of its own

status: active

`bondstone pack test` SHALL copy the fixture's `head/` byte for byte into a new git repository outside the repository it runs in, commit it, and check it as `bondstone check` does without a base; for a fixture with `base/`, it SHALL first copy `base/` byte for byte and commit it, then replace every file with those of `head/` and commit them with the fixture's `message`, or the message `Change` when it has none, and check as `bondstone check --base=<the first commit>` does; in both, with the fixture's `date` as the date of the run, taking components from that repository's own `.bondstone/` first, then from the source of the component under test, the folder that holds its `packs/`, `bridges/`, `adapters/` and `presets/`, and then from the installed library; components of the source under test need no pin, every other one from outside the fixture does. Unless the fixture has `gen: false`, it SHALL write the views of each state before it commits that state, as `bondstone gen` does in it with that state's own configuration, writing none while that configuration is wrong, so that a fixture holds no views and no view is reported as missing or stale; with `gen: false` it writes none, so that a fixture can show the checks of views. A fixture whose views cannot be written is not checked, and is reported as wrong, as one whose check cannot run is.

#### Scenario: A bridge and the packs beside it

- GIVEN a source `src/` with the packs `adr` and `capability` and the bridge `adr-capability` of this repository's library, no library installed, and a fixture of the bridge whose head profile names all three and has no pins
- WHEN `bondstone pack test src/bridges/adr-capability` runs
- THEN the fixture is checked with the three components of `src/`, and nothing is reported about pins

#### Scenario: An adapter beside the bridge under test

- GIVEN a source `src/` with the pack `capability`, the bridge `change-capability` and the adapter `speckit` of this repository's library, no library installed, and a fixture of the bridge whose head profile names all three, has no pins, and holds a finished feature that delivers a planned requirement
- WHEN `bondstone pack test src/bridges/change-capability` runs
- THEN the fixture is checked with the three components of `src/`, and passes when its `expect` holds `change-capability/delivered-built` on the feature and nothing about pins

#### Scenario: A component of the library that is not pinned

- GIVEN the library of this repository installed, a pack `notes` in `.bondstone/packs/notes/`, and a fixture of it whose head profile also names `adr@^1.0` and has no `.bondstone/pins.yaml`
- WHEN `bondstone pack test` runs
- THEN the fixture's check reports `config.invalid` because `adr` is not pinned, and the fixture fails unless it expects that error

#### Scenario: A fixture with a base

- GIVEN the pack `adr` of the library in a source `src/`, and a fixture whose base holds the accepted decision `ADR-001`, whose head edits its section Decision, and which expects `history.immutable` on `ADR-001`
- WHEN `bondstone pack test src/packs/adr` runs
- THEN the fixture passes, and with `expect: []` it fails, listing `history.immutable` as reported and not expected

#### Scenario: A base with CRLF and a byte-order mark

- GIVEN a fixture of the pack `adr` whose `base/` holds the accepted decision `ADR-001` and the proposed `ADR-002` with LF line endings, whose `head/` holds the same text with CRLF line endings and a byte-order mark and `ADR-002` accepted, and which expects nothing; and a copy of it whose `base/` has CRLF line endings and a byte-order mark and whose `head/` has LF
- WHEN `bondstone pack test` runs on each
- THEN both fixtures pass

#### Scenario: Views generated first

- GIVEN the pack `adr` of the library in a source `src/`, whose view `decision-log` writes `docs/adr/README.md`, and a fixture without `gen` whose head holds two complete decisions and no `docs/adr/README.md`, and which expects nothing
- WHEN `bondstone pack test src/packs/adr` runs
- THEN the fixture passes

#### Scenario: Views of a base

- GIVEN a fixture of that pack with a base, whose `base/` holds the accepted decision `ADR-001` and whose `head/` adds the proposed `ADR-002`, neither with a view, and a profile in each with the diff rule `log-unchanged`, `kind: diff`, `on: {paths: [docs/adr/README.md], changes: [modified]}` and `require: {changed: {type: adr}, min: 0, max: 0}`, and which expects that rule on the change once
- WHEN `bondstone pack test src/packs/adr` runs
- THEN the fixture passes, since the view was written in the base before it was committed, so that the head modified it rather than adding it

#### Scenario: Views not generated

- GIVEN a fixture of that pack with `gen: false`, whose head holds two complete decisions and no view, and which expects `{rule: view.missing, file: docs/adr/README.md, severity: error, detail: adr/decision-log}`
- WHEN `bondstone pack test src/packs/adr` runs
- THEN the fixture passes; without `gen: false` it fails, listing that entry as expected and not reported

#### Scenario: The fixture's date

- GIVEN a fixture with `date: 2027-01-01`, whose head has a decision without the section Consequences and a waiver of `section.missing` on it until 2026-12-31, and which expects `section.missing` and `waiver.expired`
- WHEN `bondstone pack test` runs on any day
- THEN the fixture passes

### REQ-FXT-004: Compare what a fixture expects with what is reported

status: active

A fixture SHALL pass when the diagnostics of its check, with or without a base, every one that is listed whatever its severity, and the entries of its `expect` can be paired one to one, in any order: a diagnostic pairs with an entry when its rule, node or file, severity and suppression are those of the entry, and its detail is the entry's `detail` when the entry gives one; an entry without `node` and `file` pairs with a diagnostic on neither. Under a failed fixture, `bondstone pack test` SHALL list every entry that no diagnostic paired with, and every diagnostic that no entry paired with, as `bondstone check` writes it.

#### Scenario: Any order, as many as listed

- GIVEN a fixture that expects `adr/alternatives` on `ADR-003` and on `ADR-001`, in that order, and whose head reports it on `ADR-001` and `ADR-003`
- WHEN `bondstone pack test` runs
- THEN the fixture passes; with a third entry for `ADR-001` it fails, listing that entry as expected and not reported

#### Scenario: Detail only when given

- GIVEN a fixture whose head reports `field.missing` on `ADR-001` with the detail `owner`, and whose `expect` holds `{rule: field.missing, node: ADR-001, severity: error}`; and a copy that expects the detail `date`
- WHEN `bondstone pack test` runs on each
- THEN the first passes, and the second fails, listing the entry and the diagnostic

#### Scenario: Severity counts

- GIVEN a fixture that expects `adr/alternatives` as an `error`, whose head reports it as a warning
- WHEN `bondstone pack test` runs
- THEN the fixture fails

#### Scenario: Something not expected

- GIVEN a fixture with `expect: []` whose head has a broken link
- WHEN `bondstone pack test --format json` runs
- THEN the fixture fails, its `unexpected` holds the `link.broken` diagnostic, and the exit status is 1

#### Scenario: A wrong configuration in a fixture

- GIVEN a fixture of a bridge whose head profile does not name a pack that the bridge requires, and which expects that `config.invalid` error at the manifest of the bridge, which the check of a fixture names `<source>/bridges/<name>/bridge.yaml`
- WHEN `bondstone pack test` runs
- THEN the fixture passes

### REQ-FXT-005: Exempt the change of a fixture by its message

status: active

`bondstone pack test` SHALL check a fixture that has `base/` with its `message` as the message of the one commit of its change, so that the trailers in the message's last paragraph exempt the violations of its diff rules, and are reported when malformed, as the trailers of a commit are (REQ-EXM-001 to REQ-EXM-004); an exempted violation pairs only with an entry of `expect` with `severity: info` and `suppressed: exempted`, and such an entry only with an exempted violation. It SHALL skip no fixture because of its trailers.

A fixture holds one commit and no work that is not committed, so several commits, merges and the trailer given for the next commit are left to the engine's own tests.

#### Scenario: A pack with both

- GIVEN `library/packs/adr` of this repository, which has fixtures with and without `base/` and no diff rule
- WHEN `bondstone pack test library/packs/adr` runs
- THEN it runs all ten fixtures, `accepted-edited`, `decided-deleted`, `start-status`, `status-step` and `supersede-passes` against their bases, lists each as passed, and the exit status is 0

#### Scenario: A preset with an exempted fixture

- GIVEN `library/presets/starter` of this repository, whose fixtures with a base extend `starter`, which has the diff rule `living-specs-updated` with `exempt: Spec-Impact`, and whose fixture `exempted` has a message with a trailer `Spec-Impact` and expects the rule on `CAP-habits` as info, exempted
- WHEN `bondstone pack test library/presets/starter` runs
- THEN it lists `exempted`, `passes` and `spec-forgotten` as passed, writes the summary `3 fixtures: 3 passed, 0 failed, 0 skipped`, and the exit status is 0

#### Scenario: Expected without its exemption

- GIVEN a copy of the fixture `exempted` of `library/presets/starter` whose `expect` holds `{rule: starter/living-specs-updated, node: CAP-habits, severity: error}` instead
- WHEN `bondstone pack test` runs
- THEN the fixture fails, listing that entry as expected and not reported, and the info of the exempted violation as reported and not expected

#### Scenario: A trailer that no rule opts in to

- GIVEN a pack `notes` with two fixtures with a base whose head profile has a diff rule `specs-updated` with `exempt: Spec-Impact`, whose change breaks it: one whose message holds the trailer `Reviewed-By: kim`, and one whose message holds `spec-impact: none` and whose head profile has `severities: {profile/specs-updated: ignore}`
- WHEN `bondstone pack test` runs
- THEN both fixtures run against their bases, the first with `profile/specs-updated` as an error, and the second without it

#### Scenario: A malformed trailer

- GIVEN a fixture of that pack whose message's last paragraph is `Spec-Impact: [] rename`, and which expects `{rule: exemption.malformed, severity: error, detail: "Spec-Impact: [] rename"}` and `profile/specs-updated` as an error
- WHEN `bondstone pack test` runs
- THEN the fixture passes

#### Scenario: CRLF and a byte-order mark

- GIVEN the fixture `exempted` of `library/presets/starter`, and a copy in which `fixture.yaml` and every file of `base/` and `head/` have CRLF line endings and a byte-order mark
- WHEN `bondstone pack test --format json` runs on each
- THEN both fixtures pass, and the outputs are identical, apart from the folder of the component

### REQ-FXT-006: Run fixtures apart from the repository and the user's git settings

status: active

`bondstone pack test` SHALL write nothing in the repository it runs in and leave no folder behind, and SHALL create and commit each fixture's repository with an author, a committer and settings of its own, so that the user's or the system's git configuration, such as a missing identity, commit signing, hooks, a template folder or line-ending conversion, changes neither whether it runs nor what it reports.

#### Scenario: The user's git settings

- GIVEN a home folder whose `.gitconfig` has no `user.name` and no `user.email`, and has `commit.gpgsign=true`, `core.autocrlf=true`, `core.hooksPath` set to a folder with a `pre-commit` hook that fails, and `init.templateDir` set to a folder with such a hook, and a pack whose fixture passes
- WHEN `bondstone pack test` runs with that home folder
- THEN the fixture passes, and the exit status is 0

#### Scenario: Nothing left behind

- GIVEN a repository whose pack has fixtures, and whose working tree is clean
- WHEN `bondstone pack test` runs
- THEN `git status --porcelain --ignored` shows nothing afterwards, and no folder that it created is left in the temporary folder

### REQ-FXT-007: Give programs the result of the fixtures

status: active

With `--format json`, `bondstone pack test` SHALL write the shape of REQ-OUT-002, with `command` `"pack test"`, the problems of fixtures in `diagnostics`, and `fixtures`, a list in the order of the text output, each with `component` (`kind`, `name` and `folder`), `fixture`, `result` (`"pass"` or `"fail"`), `reason` (always `null`, since no fixture is skipped), `missing` (the entries of `expect` that no diagnostic paired with, as written) and `unexpected` (the diagnostics that no entry paired with, in the shape of `diagnostics`), and `tested`, the counts `passed`, `failed` and `skipped`, the last of them 0.

#### Scenario: Pass and fail as data

- GIVEN a pack with a fixture that passes, one that fails, and one with a base whose message holds a trailer that exempts a violation, which it expects as exempted
- WHEN `bondstone pack test --format json` runs
- THEN `fixtures` holds three entries with the results `"pass"`, `"fail"` and `"pass"`, each with `reason` `null`, `tested` is `{"passed": 2, "failed": 1, "skipped": 0}`, `outcome` is `"violations"`, and the exit status is 1

### REQ-FXT-008: Pass the fixtures of the library

status: active

Every fixture of each pack, bridge, adapter and preset in this repository's `library/` SHALL pass `bondstone pack test`, and none SHALL be skipped.

#### Scenario: The library

- GIVEN this repository's `library/`
- WHEN `bondstone pack test` runs on every folder of `library/packs/`, `library/bridges/`, `library/adapters/` and `library/presets/`
- THEN every fixture passes, among them the fixtures `exempted` of the bridge `bug-capability` and of the presets `starter` and `starter-cli`, whose messages hold the trailer `Spec-Impact`, none is skipped, and the exit status is 0

### REQ-FXT-009: Test known violations in a fixture

status: active

`bondstone pack test` SHALL check a fixture whose `head/` holds `.bondstone/known.yaml` with that list of known violations, and one whose `base/` holds one with that list at the base, as a check of a repository reads them (REQ-ADO-007 to REQ-ADO-012); a known violation SHALL pair only with an entry of `expect` with `severity: info` and `suppressed: known`, and such an entry only with a known violation. Since `base/` holds a profile, the change of a fixture never adopts bondstone.

So a component can show that a rule accepts known violations, or that it refuses them with `known: false`.

#### Scenario: A known violation

- GIVEN a fixture of the pack `adr` whose `head/` holds the decision `ADR-001` without its section Consequences and a list with the entry `{rule: section.missing, node: ADR-001, detail: Consequences}`, and which expects `{rule: section.missing, node: ADR-001, severity: info, suppressed: known, detail: Consequences}`
- WHEN `bondstone pack test` runs
- THEN the fixture passes; with `severity: error` and no `suppressed` in its entry it fails, listing the entry and the diagnostic

#### Scenario: An entry added since the base

- GIVEN a fixture with `base/`, whose `head/` adds the decision `ADR-002` without its section Consequences and its entry to the list, and which expects `known.added` on `ADR-002` as an error and `section.missing` on `ADR-002` as a known info
- WHEN `bondstone pack test` runs
- THEN the fixture passes

#### Scenario: A rule that refuses known violations

- GIVEN a fixture of a pack whose rule `signed` has `known: false`, whose `head/` breaks it on `NOTE-1` and lists the entry `{rule: notes/signed, node: NOTE-1}`, and which expects `notes/signed` on `NOTE-1` as an error and `known.unmatched` at `.bondstone/known.yaml` as a warning
- WHEN `bondstone pack test` runs
- THEN the fixture passes

### REQ-FXT-010: Cover every rule of the library by a fixture

status: planned

Every pack and bridge of this repository's `library/` SHALL have a fixture that expects no violation and, for each of its rules, a fixture that expects a violation of that rule, with a base where the rule is a diff rule or needs one; every preset SHALL have a fixture that expects no violation and, for each of its own rules, one that expects a violation of it; and every adapter SHALL have a fixture that expects no violation.

#### Scenario: The library

- GIVEN this repository's `library/`
- WHEN a test reads the manifest and the `fixture.yaml` of every fixture of each component
- THEN each pack, bridge, preset and adapter has a fixture whose `expect` holds no error or warning, and each rule of a pack, a bridge or a preset is named, by its full name, in the `expect` of a fixture of its own component, a diff rule only in one that has a `base/`
