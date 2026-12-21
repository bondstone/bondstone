---
id: CAP-exemptions
type: capability
title: Exemptions
status: active
owner: Adam Dworzyński
code: EXM
depends-on: [CAP-rules, CAP-history, CAP-configuration, CAP-output]
constrained-by: [ADR-017, ADR-049, ADR-050, ADR-051, ADR-052, ADR-053]
---

## Purpose

A diff rule that asks for a changed spec fires on every edit of tagged code, and many edits change no behaviour: a rename, a move, a reformat. A rule may opt in to a commit trailer, and a change whose commits carry it, with a reason, is exempted from that rule: for the nodes the trailer names, or for what only commits with the trailer changed. The exemption sits in history next to the change, where a reviewer sees it, and is read offline from git, so local and CI runs agree. An exempted violation stays visible, as info, with its commit, its trailer and its reason; a malformed trailer exempts nothing and is an error. A bug fix that leaves the spec as it was, because the spec was right, passes with one trailer.

## Requirements

### REQ-EXM-001: Read the trailers of a change

status: active

In a check against a base, bondstone SHALL take as the commits of the change every commit that HEAD reaches and the base commit does not, read each one's message from the git objects of the repository, with no git setting or replace ref changing which commits or messages it reads, and take as its trailers the lines of the message's last paragraph, when that paragraph is not its first, that start with a key followed by `:` and a space or the end of the line, where the key, compared without regard to case, is one that a diff rule in use at a severity other than `ignore` names under `exempt`, or `Known-Violations-Reset` while `known.added` is not at `ignore` (REQ-ADO-014); a line of that paragraph that starts with a space or a tab SHALL continue the value of the trailer above it, joined to it by one space. A message SHALL be read with every CRLF as LF and without a byte-order mark at its start.

Other lines of the last paragraph, such as `Signed-off-by: kim`, are no trailers of bondstone and change nothing; a key that only rules at `ignore` name is not read at all. What is not committed yet has no trailer, unless the run is given one (REQ-EXM-006).

The scenarios of this capability use the repository of *A spec forgotten* of REQ-RUL-024, with the preset `starter`, whose diff rule `living-specs-updated` names `exempt: Spec-Impact`, where `src/habits.py` also holds the untagged function `_normalise` after a blank line; the change is committed on the branch `work` unless a scenario says otherwise.

#### Scenario: A trailer in the last paragraph

- GIVEN a commit on `work` that renames a local variable of `create_habit`, with the message `Rename a variable`, a blank line, and `Spec-Impact: none (rename of a local variable)`
- WHEN `bondstone check --base=main` runs
- THEN it lists `starter/living-specs-updated` on `CAP-habits` as info, exempted by that trailer of that commit, reports no error and no warning, and the exit status is 0

#### Scenario: No trailer

- GIVEN three copies of that change whose messages are `Spec-Impact: none` alone; `Rename a variable`, a blank line, `Spec-Impact: none`, a blank line and `More text.`; and `Rename a variable`, a blank line and `Reviewed-By: kim`
- WHEN `bondstone check --base=main` runs on each
- THEN each reports `starter/living-specs-updated` on `CAP-habits` as an error, and the exit status is 1

#### Scenario: Any case, and a value on two lines

- GIVEN a copy of *A trailer in the last paragraph* whose last paragraph is `spec-impact: none, since only a local` followed by the line `  variable was renamed`
- WHEN `bondstone check --base=main --format json` runs
- THEN `starter/living-specs-updated` is exempted, with the reason `none, since only a local variable was renamed`

#### Scenario: Only the commits of the change

- GIVEN a repository whose base commit on `main` has the message `Start`, a blank line and `Spec-Impact: none`, a commit on `work` that edits `create_habit` with the message `Edit` and no trailer, and a later commit on `main`, after `work` left it, whose message holds `Spec-Impact: none` in its last paragraph
- WHEN `bondstone check --base=main` runs on `work`
- THEN it reports `starter/living-specs-updated` on `CAP-habits` as an error

#### Scenario: A key that only an ignored rule names

- GIVEN a profile with `severities: {starter/living-specs-updated: ignore}`, and a commit that edits `create_habit` with a message whose last paragraph is `Spec-Impact: [] rename`
- WHEN `bondstone check --base=main` runs
- THEN it reports nothing, and the exit status is 0

#### Scenario: CRLF and a byte-order mark in the message

- GIVEN a copy of *A trailer in the last paragraph* whose commit is made with `git commit --cleanup=verbatim -F <file>`, where the file holds the same message with CRLF line endings and a byte-order mark at its start
- WHEN `bondstone check --base=main --format json` runs
- THEN the output is that of *A trailer in the last paragraph*, but for the id of the commit

#### Scenario: A replace ref

- GIVEN the copy of *No trailer* whose message is `Rename a variable`, a blank line and `Reviewed-By: kim`, and a replace ref, made with `git replace`, that makes git show that commit with the message of *A trailer in the last paragraph*
- WHEN `bondstone check --base=main` runs
- THEN it reports `starter/living-specs-updated` on `CAP-habits` as an error, since the commit itself has no trailer

### REQ-EXM-002: Report malformed trailers

status: active

For each trailer of the change (REQ-EXM-001) and each one given with `--trailer` (REQ-EXM-006) whose value is neither `<reason>` nor `[<ids>] <reason>`, bondstone SHALL report `exemption.malformed`, an error, on the change as a whole, with the trailer as written as its detail, each byte of it that is not UTF-8 written as U+FFFD, whether or not a rule needs it, and the trailer SHALL exempt nothing: a value that starts with `[` and has no `]`, brackets that hold no id or an empty id between commas, an id that names no node of the working tree, no reason after the brackets or none at all, and a value that is not UTF-8. Its message SHALL name the commit by the first 12 digits of its id, or say that the trailer was given with `--trailer`, and what is wrong; its hint SHALL say how the trailer is written and that the message of a commit is corrected by rewording it, such as with `git commit --amend` for the last one.

A typo must neither exempt a change silently nor fail to exempt it silently. No waiver covers `exemption.malformed` (REQ-CFG-035), and a run with `--no-exemptions` reads no trailer, so it reports none.

#### Scenario: Malformed trailers

- GIVEN a commit that edits `create_habit` and whose message's last paragraph holds the six lines `Spec-Impact: [REQ-HAB-001 rename`, `Spec-Impact: [] rename`, `Spec-Impact: [REQ-HAB-001, ] rename`, `Spec-Impact: [REQ-HAB-009] rename`, `Spec-Impact: [REQ-HAB-001]` and `Spec-Impact:`
- WHEN `bondstone check --base=main` runs
- THEN it reports six `exemption.malformed` errors on the change, each naming the commit and saying what is wrong with its trailer: no `]`, no id, an empty id, `REQ-HAB-009` names no node, and no reason twice; and `starter/living-specs-updated` on `CAP-habits` as an error; and the exit status is 1

#### Scenario: As data

- GIVEN a commit that edits `create_habit` and whose message's last paragraph is `Spec-Impact: [] rename`
- WHEN `bondstone check --base=main --format json` runs
- THEN the diagnostic of `exemption.malformed` has `file`, `line`, `column`, `node` and `files` `null`, `detail` `"Spec-Impact: [] rename"`, `suppressed` and `exemptions` `null`, a `message` that holds the first 12 digits of the commit's id, and a `hint` that says how the trailer is written

#### Scenario: Whether or not a rule needs it

- GIVEN a commit that edits only `_normalise`, which no tag covers, with a message whose last paragraph is `Spec-Impact: [] tidy`
- WHEN `bondstone check --base=main` runs
- THEN it reports `exemption.malformed` only, and the exit status is 1

#### Scenario: Not UTF-8

- GIVEN a commit that edits `create_habit` and whose message's last paragraph is `Spec-Impact: none (caf` followed by the byte 0xE9 and `)`, made with `git -c i18n.commitEncoding=ISO-8859-1 commit`, since git otherwise stores the byte as UTF-8
- WHEN `bondstone check --base=main` runs
- THEN it reports `exemption.malformed`, saying that the trailer is not UTF-8, and `starter/living-specs-updated` on `CAP-habits` as an error

#### Scenario: Corrected

- GIVEN the repository of *As data*, after `git commit --amend` gives the commit the message `Rename a variable`, a blank line and `Spec-Impact: none (rename of a local variable)`
- WHEN `bondstone check --base=main` runs
- THEN it reports no error and no warning, and the exit status is 0

### REQ-EXM-003: Exempt the nodes that a trailer names

status: active

A trailer of the change, or one given with `--trailer`, that is not malformed and names nodes SHALL exempt every violation of a diff rule that names its key under `exempt` that lies on one of those nodes, or on an item of a document it names, whichever commit changed what caused the violation; it SHALL exempt no violation on the change as a whole, none on a node it does not name, such as the document of an item it names, and none of a rule that names another key or none.

The scenarios use the preset `starter-cli` as in *A fix without its scenario* of REQ-RUL-032, where the open bug `BUG-001` delivers `REQ-HAB-002`, and the change makes it fixed, with `cause: right`, and leaves `CAP-habits` as it was.

#### Scenario: A named requirement

- GIVEN that change, committed with a message whose last paragraph is `Spec-Impact: [REQ-HAB-002] the scenario Done today covers it`
- WHEN `bondstone check --base=main` runs
- THEN it lists `bug-capability/scenario-added` on `REQ-HAB-002` as info, exempted by that trailer, reports no error and no warning, and the exit status is 0

#### Scenario: A document covers its items, an item not its document

- GIVEN that change, which also edits `log_completion`, committed once with the trailer `Spec-Impact: [CAP-habits] the scenario Done today covers it`, and once with `Spec-Impact: [REQ-HAB-002] the scenario Done today covers it` instead
- WHEN `bondstone check --base=main` runs on each
- THEN the first lists `bug-capability/scenario-added` on `REQ-HAB-002` and `starter/living-specs-updated` on `CAP-habits` as info and the exit status is 0; the second lists the first as info and reports the second as an error, and the exit status is 1

#### Scenario: For the whole change

- GIVEN the repository of REQ-EXM-001, and two commits on `work`: the first edits `create_habit` with the trailer `Spec-Impact: [CAP-habits] renames only`, the second edits `log_completion` and has no trailer
- WHEN `bondstone check --base=main` runs
- THEN it lists `starter/living-specs-updated` on `CAP-habits` as info, exempted by the trailer of the first commit, and the exit status is 0

#### Scenario: Not on the change as a whole

- GIVEN the repository of *A waiver on the change as a whole* of REQ-RUL-024 without the waiver, whose change edits `create_habit` and `CAP-habits` and creates no change record, committed with the trailer `Spec-Impact: [CAP-habits] rename`
- WHEN `bondstone check --base=main` runs
- THEN it reports `starter-cli/change-recorded` as a warning on the change as a whole, not as info

#### Scenario: Only a rule that opts in

- GIVEN the repository of REQ-EXM-001 with a profile rule `specs-touched` with `kind: diff`, `on: {code: true}` and `require: {traced: {type: capability}}`, which names no `exempt`, and a commit that edits `create_habit` with the trailer `Spec-Impact: [CAP-habits] rename`
- WHEN `bondstone check --base=main` runs
- THEN it lists `starter/living-specs-updated` on `CAP-habits` as info, and reports `profile/specs-touched` on `CAP-habits` as an error

### REQ-EXM-004: Exempt what only commits with a trailer changed

status: active

A violation of a diff rule that names a key under `exempt` SHALL be exempted when every commit of the change that changed what caused it, and at least one, carries a trailer of that key that names no node and is not malformed: for a violation on a traced document, the commits whose own changes trace to that document; for one on a node named under a link, the commits that added, modified or deleted a node that the rule's `linked` requirement takes and that names it; and for one on the change as a whole, the commits that added, modified or deleted a file that set the rule off. Each commit SHALL be compared with its parent as REQ-RUL-025 compares the change, and traced as REQ-RUL-029 traces it, with the current configuration and the nodes of the working tree; a merge commit SHALL count only for what differs from each of its parents: a file whose content differs from that in every parent, a node whose text differs from that in every parent, and a line that it adds or removes compared with every parent, so that a clean merge changes nothing. What is not committed SHALL count as one more commit, the next one, compared with HEAD, which carries only the trailers given with `--trailer`.

So a trailer on one commit never exempts what another commit changed, and a commit that only changes line endings or a byte-order mark changes nothing.

#### Scenario: Every commit with a trailer

- GIVEN two commits on `work`: the first edits `create_habit` with the trailer `Spec-Impact: none (rename)`, the second edits `log_completion` with the trailer `Spec-Impact: none (reformat)`
- WHEN `bondstone check --base=main --format json` runs
- THEN `starter/living-specs-updated` on `CAP-habits` is info, exempted by both trailers, the first commit's first, and the exit status is 0

#### Scenario: One commit without

- GIVEN the same two commits, where the second has no trailer
- WHEN `bondstone check --base=main` runs
- THEN it reports `starter/living-specs-updated` on `CAP-habits` as an error, and the exit status is 1

#### Scenario: A commit that traces to nothing

- GIVEN two commits on `work`: the first edits only `_normalise`, which no tag covers, and has no trailer; the second edits `create_habit` with the trailer `Spec-Impact: none (rename)`
- WHEN `bondstone check --base=main` runs
- THEN it lists `starter/living-specs-updated` on `CAP-habits` as info, exempted by the trailer of the second commit only, and the exit status is 0

#### Scenario: Only what sets the rule off

- GIVEN the repository of REQ-EXM-001, where `src/views.py` also holds `show_habit`, tagged for `REQ-HAB-002`, and the profile has a rule `habits-updated` with `kind: diff`, `on: {paths: [src/habits.py]}`, `require: {traced: {type: capability}}` and `exempt: Spec-Impact`; and two commits on `work`: the first edits `create_habit` with the trailer `Spec-Impact: none (rename)`, the second edits `show_habit` and has no trailer
- WHEN `bondstone check --base=main` runs
- THEN it lists `profile/habits-updated` on `CAP-habits` as info, exempted by the trailer of the first commit, since the second changed no file that sets that rule off; and reports `starter/living-specs-updated` on `CAP-habits` as an error, since any code sets it off; and the exit status is 1

#### Scenario: Line endings only

- GIVEN two commits on `work`: the first writes `src/habits.py` with CRLF line endings and a byte-order mark and changes nothing else, and has no trailer; the second edits `create_habit` with the trailer `Spec-Impact: none (rename)`
- WHEN `bondstone check --base=main` runs
- THEN it lists `starter/living-specs-updated` on `CAP-habits` as info, and the exit status is 0

#### Scenario: The change as a whole

- GIVEN the repository of *A waiver on the change as a whole* of REQ-RUL-024 without the waiver, and a commit that edits `create_habit` and `CAP-habits`, creates no change record, and has the trailer `Spec-Impact: none (rename)`; and a copy with a second commit that adds `src/streaks.py` without a trailer
- WHEN `bondstone check --base=main --format json` runs on each
- THEN the first lists `starter-cli/change-recorded` as info on the change as a whole; the second reports it as a warning, with `files` `["src/habits.py", "src/streaks.py"]`

#### Scenario: A changed node that names another

- GIVEN the repository of REQ-EXM-003, and a commit that makes `BUG-001` fixed with the trailer `Spec-Impact: none (the scenario Done today covers it)`; and a copy with a second commit that corrects a word in the body of `BUG-001` without a trailer
- WHEN `bondstone check --base=main` runs on each
- THEN the first lists `bug-capability/scenario-added` on `REQ-HAB-002` as info; the second reports it as an error

#### Scenario: Work not committed

- GIVEN a commit on `work` that edits `create_habit` with the trailer `Spec-Impact: none (rename)`, and an edit of `log_completion` in the working tree that is not committed
- WHEN `bondstone check --base=main` runs, and again with `--trailer "Spec-Impact: none (reformat)"`
- THEN the first reports `starter/living-specs-updated` on `CAP-habits` as an error; the second lists it as info, exempted by the trailer of the commit and by the one given for the next commit

#### Scenario: A clean merge

- GIVEN a branch `side` from `main` with a commit that edits `log_completion` with the trailer `Spec-Impact: none (reformat)`, and on `work` a commit that edits `create_habit` with the trailer `Spec-Impact: none (rename)`, followed by `git merge --no-ff side`, which merges without a conflict and whose message has no trailer
- WHEN `bondstone check --base=main` runs on `work`
- THEN it lists `starter/living-specs-updated` on `CAP-habits` as info, exempted by the trailers of the two commits, and the exit status is 0

#### Scenario: A resolved conflict

- GIVEN a branch `side` from `main` and the branch `work`, each with a commit that changes the same line of `create_habit` in its own way, each with the trailer `Spec-Impact: none (rename)`, and a merge of `side` into `work` that resolves the conflict with a line that neither had, with a message without a trailer; and a copy whose merge message has the trailer `Spec-Impact: none (rename)`
- WHEN `bondstone check --base=main` runs on each
- THEN the first reports `starter/living-specs-updated` on `CAP-habits` as an error; the second lists it as info

### REQ-EXM-005: List an exempted violation as info

status: active

Bondstone SHALL apply a violation's effective severity first, then waivers, then exemptions: a violation that a waiver drops is not listed, whatever trailer there is, and one that a trailer exempts SHALL be listed with the severity `info`, whatever its effective severity, with every trailer that exempts it, its commit, its key, the nodes it names and its reason, as REQ-OUT-001 and REQ-OUT-002 write them; an info fails nothing, also with `--strict`.

So an exemption hides nothing: whoever reads the output sees what was exempted, by which commit and why.

#### Scenario: Info, also when strict

- GIVEN the repository of *A trailer in the last paragraph* of REQ-EXM-001
- WHEN `bondstone check --base=main --strict --format json` runs
- THEN `diagnostics` holds `starter/living-specs-updated` with `severity` `"info"`, `summary` is `{"errors": 0, "warnings": 0, "infos": 1}`, `outcome` is `"ok"`, and the exit status is 0

#### Scenario: A warning exempted

- GIVEN the first repository of *The change as a whole* of REQ-EXM-004, where `starter-cli/change-recorded` is a warning
- WHEN `bondstone check --base=main` runs
- THEN it lists `starter-cli/change-recorded` as info, and the summary counts no warning

#### Scenario: A waiver first

- GIVEN the repository of *A trailer in the last paragraph* of REQ-EXM-001 with a waiver of `starter/living-specs-updated` on `CAP-habits` until 2027-06-30
- WHEN `bondstone check --base=main --date 2027-01-01` runs
- THEN it reports nothing, neither the rule nor the waiver, and the exit status is 0

### REQ-EXM-006: Give the trailer of the next commit, or ignore exemptions

status: active

`bondstone check --base` SHALL take the option `--trailer <trailer>`, which may be given more than once, each a trailer `<key>: <value>` that the next commit will carry, and that the work not committed yet carries (REQ-EXM-004) and that exempts, and is reported when malformed, as a trailer of a commit does; and the option `--no-exemptions`, with which it SHALL read no trailer, exempt nothing and report no `exemption.malformed`. Each of the two without `--base`, the two together, and a `--trailer` that does not start with a key of letters, digits and `-` that starts with a letter, followed by `:` and a space or nothing, SHALL be a command line that cannot be parsed, with exit status 3.

A commit hook runs before the commit exists, so it gives the trailer of the message being written, and an audit can see what fails without any exemption. As in a message (REQ-EXM-001), a trailer whose key no diff rule in use names is not read.

#### Scenario: The trailer of the next commit

- GIVEN the repository of REQ-EXM-001 on `main`, with `create_habit` edited in the working tree and not committed
- WHEN `bondstone check --base=HEAD --format json` runs, and again with `--trailer "Spec-Impact: none (rename)"`
- THEN the first reports `starter/living-specs-updated` on `CAP-habits` as an error; the second lists it as info, with one exemption whose `commit` is `null` and whose `trailer` is `"Spec-Impact: none (rename)"`, and the exit status is 0

#### Scenario: A malformed trailer given

- GIVEN the same repository
- WHEN `bondstone check --base=HEAD --trailer "Spec-Impact: []"` runs
- THEN it reports `exemption.malformed` on the change, saying that the trailer given with `--trailer` has no id and no reason, and `starter/living-specs-updated` on `CAP-habits` as an error

#### Scenario: Ignore exemptions

- GIVEN the repository of *A trailer in the last paragraph* of REQ-EXM-001, whose message also holds the line `Spec-Impact: [] rename` in its last paragraph
- WHEN `bondstone check --base=main --no-exemptions` runs
- THEN it reports `starter/living-specs-updated` on `CAP-habits` as an error and no `exemption.malformed`, and the exit status is 1

#### Scenario: Command lines that cannot be parsed

- GIVEN any repository
- WHEN `bondstone check --trailer "Spec-Impact: none"`, `bondstone check --no-exemptions`, `bondstone check --base --no-exemptions --trailer "Spec-Impact: none"` and `bondstone check --base --trailer none` run
- THEN each writes to standard error why the command line cannot be parsed, the first two that the option needs `--base`, the third that the two options exclude each other, the last that a trailer is written `<key>: <value>`; standard output is empty, and each exit status is 3

### REQ-EXM-007: Pass a bug fix with the rules of starter-cli

status: active

With the library's preset `starter-cli`, its rules `change-recorded` and `references-updated` raised to errors, `bondstone check --base` SHALL report an error for a change that fixes code tagged for a requirement, unless the change records a fixed bug that states its cause and delivers that requirement, and changes the requirement's capability or carries a trailer `Spec-Impact` that exempts that; and SHALL report no error and no warning for a change that does all of this.

So a fix leaves the spec sharper, and when the spec was right, one trailer, with the user's agreement, exempts every rule that asks for a changed spec.

The scenarios use a profile with `extends: [starter-cli@^1.0]`, `severities: {starter-cli/change-recorded: error, starter-cli/references-updated: error}` and `code: {include: ["src/**"]}`, the library of this repository installed, pins that `bondstone update` wrote, and a base commit on `main` with the active capability `CAP-habits`, whose active requirement `REQ-HAB-002` has the scenario `Done today` and is tagged above `log_completion` in `src/habits.py`, and the planned release `1.1.0`. The fix corrects a line of `log_completion`, on the branch `fix`, and a fixed bug that it adds is listed under `includes` of `1.1.0` in the same commit.

#### Scenario: No record

- GIVEN a commit that fixes `log_completion` and adds a scenario to `REQ-HAB-002`
- WHEN `bondstone check --base=main` runs
- THEN it reports only `starter-cli/change-recorded` on the change as a whole, as an error, and the exit status is 1

#### Scenario: No cause

- GIVEN a commit that fixes `log_completion`, adds a scenario to `REQ-HAB-002`, and adds the fixed bug `BUG-001`, which delivers `REQ-HAB-002` and has no `cause`
- WHEN `bondstone check --base=main` runs
- THEN it reports only `bug/cause-stated` on `BUG-001`, and the exit status is 1

#### Scenario: No changed spec

- GIVEN a commit that fixes `log_completion` and adds the fixed bug `BUG-001` with `cause: silent`, which delivers `REQ-HAB-002`, and leaves `CAP-habits` as it was
- WHEN `bondstone check --base=main` runs
- THEN it reports only `starter/living-specs-updated` on `CAP-habits` and `bug-capability/scenario-added` on `REQ-HAB-002`, both as errors, and the exit status is 1

#### Scenario: All three

- GIVEN the commit of *No changed spec*, which also adds to `REQ-HAB-002` the scenario that would have caught the bug
- WHEN `bondstone check --base=main` runs
- THEN it reports no error and no warning, and the exit status is 0

#### Scenario: The spec was right

- GIVEN a commit that fixes `log_completion`, adds the fixed bug `BUG-001` with `cause: right`, which delivers `REQ-HAB-002`, leaves `CAP-habits` as it was, and has the message `Fix the day of a completion`, a blank line and `Spec-Impact: none (the scenario Done today already covers it)`
- WHEN `bondstone check --base=main` runs
- THEN it lists `starter/living-specs-updated` on `CAP-habits` and `bug-capability/scenario-added` on `REQ-HAB-002` as info, both exempted by that one trailer, reports no error and no warning, and the exit status is 0

#### Scenario: The trailer on another commit

- GIVEN two commits on `fix`: the first fixes `log_completion` and has no trailer; the second adds the fixed bug `BUG-001` with `cause: right`, which delivers `REQ-HAB-002`, and has the trailer `Spec-Impact: none (the scenario Done today already covers it)`
- WHEN `bondstone check --base=main` runs
- THEN it lists `bug-capability/scenario-added` on `REQ-HAB-002` as info, and reports `starter/living-specs-updated` on `CAP-habits` as an error, since the first commit changed the code traced to it; and the exit status is 1

#### Scenario: CRLF and a byte-order mark

- GIVEN the repository of *The spec was right*, where the documents and the code of the fix have CRLF line endings and a byte-order mark, and the commit is made with `git commit --cleanup=verbatim -F <file>`, the file holding the message with CRLF line endings
- WHEN `bondstone check --base=main --format json` runs
- THEN the output is that of *The spec was right* with `--format json`, but for the id of the commit
