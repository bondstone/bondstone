---
id: CAP-report
type: capability
title: Report
status: draft
owner: Adam Dworzyński
code: REP
depends-on: [CAP-configuration, CAP-documents, CAP-code, CAP-history, CAP-exemptions, CAP-adoption, CAP-output]
constrained-by: [ADR-025]
---
## Purpose

`bondstone report` shows how a repository stands rather than whether it passes: how many nodes each type has in each status, how much of the code that statuses ask for is tagged, which waivers hold, which expire soon and which have expired, how many known violations are left, and, against a base, which exemptions a change uses. Whoever owns the rules reads it to see what is put off, and when it comes due. It counts and never fails because of what it counts.

## Requirements

### REQ-REP-001: Count nodes by type and status

status: planned

`bondstone report` SHALL check the configuration as `bondstone profile check` does, and list nothing else while it has an error; otherwise it SHALL read the documents and code tags as `bondstone check` does, and count the nodes of each type in use that has nodes, by the type's full name, in the order of those names, and, for a type with a lifecycle, the nodes in each of its statuses, in the order of its lifecycle, a status without nodes included.

#### Scenario: Types and statuses

- GIVEN a repository with the pack `adr` and the decisions `ADR-001` superseded, `ADR-002` and `ADR-003` accepted and `ADR-004` proposed, and the pack `capability` with one active capability holding two active requirements and one planned
- WHEN `bondstone report` runs
- THEN it counts 4 nodes of `adr/adr`: 1 proposed, 2 accepted, 0 rejected, 0 deprecated and 1 superseded; 1 of `capability/capability`: 0 draft, 1 active and 0 deprecated; and 3 of `capability/requirement`: 1 planned, 2 active and 0 removed; and the exit status is 0

#### Scenario: CRLF and a byte-order mark

- GIVEN two copies of the repository of *Types and statuses*, one whose documents have LF line endings and no byte-order mark, the other whose documents have CRLF line endings and a byte-order mark
- WHEN `bondstone report --format json` runs in each
- THEN both write the same bytes

#### Scenario: A wrong configuration

- GIVEN a repository whose pack `adr` has an unknown key
- WHEN `bondstone report` runs
- THEN it reports the `config.invalid` error, counts nothing, and the exit status is 2

### REQ-REP-002: Count code coverage

status: planned

For each type in use with the trait `code-traceable`, `bondstone report` SHALL count the nodes whose status needs code, how many of them a tag that covers code names, as `code.uncovered` judges it, and that number in percent of the first, rounded down, or none when no node needs code.

#### Scenario: Coverage

- GIVEN the repository of *Types and statuses* of REQ-REP-001, with code tagged for one of the two active requirements
- WHEN `bondstone report` runs
- THEN it says that 1 of the 2 nodes of `capability/requirement` that need code is tagged, 50%

#### Scenario: Nothing needs code

- GIVEN the repository of *Types and statuses* of REQ-REP-001, with every requirement planned
- WHEN `bondstone report --format json` runs
- THEN the coverage of `capability/requirement` has `needs-code` 0, `tagged` 0 and `percent` `null`

### REQ-REP-003: Count waivers by state

status: planned

`bondstone report` SHALL count the profile's waivers that are invalid, those that expired before the date of the run, and those that hold on it, and among the latter those that drop nothing and those whose `until` is no more than 30 days after that date, or as many days as `--days` gives; and list each one that expires within those days, with its rule, its node, file or `all`, and its `until`, in the order of their `until`, then of their place in the profile.

So whoever owns the rules sees what comes due before a check fails on it.

#### Scenario: Waivers

- GIVEN a profile with waivers until 2027-01-10, 2027-03-01 and 2026-12-01, each valid, one of an unknown rule, and the first dropping nothing
- WHEN `bondstone report --date 2027-01-01` runs, and then with `--days 90`
- THEN the first counts 2 holding, of which 1 drops nothing and 1 expires within 30 days, listing the waiver until 2027-01-10, 1 expired and 1 invalid; the second lists the waivers until 2027-01-10 and 2027-03-01 as expiring within 90 days

#### Scenario: Days that are no number

- GIVEN any repository
- WHEN `bondstone report --days soon` runs
- THEN standard error says that `--days` takes a number of days, and the exit status is 3

### REQ-REP-004: Count known violations and used exemptions

status: planned

`bondstone report` SHALL count the entries of the list of known violations, those that a violation matches and those that match nothing, and the matched ones by rule, in the order of their names; with `--base[=<rev>]`, `--trailer` and `--no-exemptions`, as `bondstone check` takes them, it SHALL also count the violations that commit trailers exempt, by the key of the trailer and by commit, and without `--base` say that it counts no exemption.

#### Scenario: Known violations

- GIVEN the repository of *Fixed* of REQ-ADO-010, whose list holds three entries and one of them matches nothing
- WHEN `bondstone report` runs
- THEN it counts 3 entries, 2 matched, `adr/alternatives` 1 and `link.broken` 1, and 1 that matches nothing

#### Scenario: Exemptions of a change

- GIVEN the repository of *Every commit with a trailer* of REQ-EXM-004
- WHEN `bondstone report --base=main` runs, and then `bondstone report`
- THEN the first counts 1 exempted violation under `Spec-Impact`, by both commits; the second says that it counts no exemption without a base

### REQ-REP-005: Never fail because of what is counted

status: planned

`bondstone report` SHALL end with exit status 0 whatever it counts, violations, expired waivers and entries that match nothing included, 2 when the configuration is wrong and 3 when the environment is, as REQ-OUT-004 says; it SHALL write its counts in text, one section per kind of count, and with `--format json` as one object (REQ-OUT-002) whose `report` holds `nodes`, `coverage`, `waivers`, `known` and `exemptions`; and it SHALL change no file and use no network.

#### Scenario: Violations do not fail it

- GIVEN a repository with one `section.missing` error, an expired waiver and an entry of the list that matches nothing
- WHEN `bondstone report --date 2027-01-01` runs
- THEN it counts them, lists no diagnostic, and the exit status is 0

#### Scenario: As data

- GIVEN the repository of *Coverage* of REQ-REP-002
- WHEN `bondstone report --format json` runs
- THEN standard output parses as one object with `command` `"report"`, `outcome` `"ok"`, an empty `diagnostics`, and `report` with `nodes`, `coverage`, `waivers`, `known` and `exemptions`, `exemptions` being `null`; and the counts are those of the text output
