---
id: CAP-history
type: capability
title: Checks against a base
status: active
owner: Adam Dworzyński
code: HIS
depends-on: [CAP-configuration, CAP-documents, CAP-output]
constrained-by: [ADR-009, ADR-025, ADR-030, ADR-041, ADR-042, ADR-043, ADR-044, ADR-067]
---

## Purpose

A document is not only right or wrong as it stands: how it got there counts too. Given a base, the commit where the work left the target branch or a revision it names, `bondstone check` also compares the repository with it: a new node starts in a status its lifecycle allows for new ones, a status moves only along the steps of its lifecycle, a node is not deleted before its lifecycle ends, and a document that was immutable stays as it was, so that a decision once accepted is replaced rather than rewritten. The base is read with the configuration of the change, nodes are matched by their ids so that documents can move, and only git history is read, so local and CI runs agree. Line endings and byte-order marks never count as a change.

## Requirements

### REQ-HIS-001: Compare with a base

status: active

`bondstone check --base[=<rev>]` SHALL, besides everything that `bondstone check` reports without a base, compare the repository with its base commit, the commit where the work left the profile's target branch (REQ-HIS-002) or the revision given (REQ-HIS-003): the files of the working tree as `bondstone check` reads them, committed or not, with the files of that commit, so that every addition, modification and deletion since that commit counts and nothing that the base branch got after it does; it SHALL report what the checks of history find (REQ-HIS-007 to REQ-HIS-012), as the adoption of bondstone lets them (REQ-ADO-002 to REQ-ADO-004), and name the base: in text, the line `Compared with <ref> at <commit>.` before the `Checked` line, where `<ref>` is the branch it took, such as `main` or `origin/main`, or the revision as given, and `<commit>` the full id of the base commit; with `--format json`, `base`, an object with `ref` and `commit`, which is `null` in a run without a base.

`--base` takes a value only as `--base=<rev>`: `bondstone check --base main` is a command line that cannot be parsed, since `check` takes no argument, and the hint says to write `--base=main`. Without `--base`, `bondstone check` compares nothing with a base. Only git history is read, and no git setting or replace ref changes which commit is the base. Bondstone asks for no network; only in a partial clone does git fetch the files of the base that the clone lacks from the clone's remote, and keep them, as it does for any command that reads them.

#### Scenario: Nothing changed

- GIVEN a repository with the pack `adr` and the complete, accepted decision `ADR-001`, committed on `main`, and a branch `work` from that commit with no change
- WHEN `bondstone check --base=main` runs on `work`
- THEN it writes `Compared with main at <id of that commit>.`, `Checked 1 document and 0 items.` and `0 errors, 0 warnings`, and the exit status is 0

#### Scenario: Work that is not committed counts

- GIVEN the repository of *Nothing changed*, where the line of the section Decision of `ADR-001` is edited in the working tree of `work` and not committed
- WHEN `bondstone check --base=main` runs, and again after the edit is committed
- THEN each reports `history.immutable` on `ADR-001`, and the exit status is 1

#### Scenario: What the base branch got later does not count

- GIVEN the repository of *Nothing changed*, where `main` gets a commit that edits the section Decision of `ADR-001` after `work` left it, and `work` changes nothing
- WHEN `bondstone check --base=main` runs on `work`
- THEN it names the first commit as the base, reports nothing, and the exit status is 0

#### Scenario: The base as data

- GIVEN the repository of *Nothing changed*
- WHEN `bondstone check --base=main --format json` runs, and again `bondstone check --format json`
- THEN the first has `base` `{"ref": "main", "commit": "<id of the first commit>"}`, and the second has `base` `null`

#### Scenario: A value after a space

- GIVEN any repository
- WHEN `bondstone check --base main` runs
- THEN standard error says that `check` takes no argument `main` and to write `--base=main`, standard output is empty, and the exit status is 3

#### Scenario: Without a base

- GIVEN the repository of *Work that is not committed counts*
- WHEN `bondstone check` runs
- THEN it writes no `Compared with` line and reports nothing about the history of `ADR-001`, and the exit status is 0

#### Scenario: A partial clone

- GIVEN a repository whose `main` holds the accepted decision `ADR-001` and whose branch `work` edits its section Decision, and a clone of `work` made with `--filter=blob:none`, which lacks the file of `ADR-001` at `main`
- WHEN `bondstone check --base=origin/main` runs in the clone
- THEN it reports `history.immutable` on `ADR-001`, as in a full clone, and the clone holds that file afterwards

### REQ-HIS-002: Take the target branch as the base

status: active

With `--base` and no value, bondstone SHALL take the profile's `target` branch, of which the local copy `refs/heads/<target>` and the remote copy count: the branch that the local copy tracks, as `branch.<target>.remote` and `branch.<target>.merge` set it, or else `refs/remotes/origin/<target>`. Where both exist, the copy that the work left later SHALL count, the one whose commit where HEAD left it descends from that of the other, and the remote one when neither was left later; where only one exists, that one; and when HEAD is the branch `<target>` itself, the remote copy. The base commit is the commit where HEAD left the copy that counts. When HEAD is the target branch and it has no remote copy, or when the target branch has no copy at all, the run SHALL stop with an environment error that says so, and exit status 3.

A detached HEAD is on no branch, so the rule for other branches applies. The text output names a remote copy as `<remote>/<branch>`, such as `origin/main`.

#### Scenario: Only a local copy

- GIVEN a profile with `target: main`, a repository without a remote whose `main` has two commits, and a branch `work` that left `main` at the first and has one commit of its own
- WHEN `bondstone check --base` runs on `work`
- THEN it writes `Compared with main at <id of the first commit>.`

#### Scenario: The remote copy was left later

- GIVEN a clone whose `origin/main` is one commit ahead of its local `main`, and a branch `work` that left `origin/main` at its last commit
- WHEN `bondstone check --base` runs on `work`
- THEN it names `origin/main` and its last commit as the base

#### Scenario: The local copy was left later

- GIVEN a clone whose local `main` has one commit that is not pushed, and a branch `work` that left `main` at that commit
- WHEN `bondstone check --base` runs on `work`
- THEN it names `main` and that commit as the base

#### Scenario: Neither was left later

- GIVEN a clone whose `main` and `origin/main` each have a commit that the other lacks, and a branch `work` that left both at the commit they share
- WHEN `bondstone check --base` runs on `work`
- THEN it names `origin/main` and the shared commit as the base

#### Scenario: The branch that the target tracks

- GIVEN a clone with the remotes `origin` and `upstream`, whose `main` tracks `upstream/main`, which is one commit ahead of the local `main` and of `origin/main`, and a branch `work` that left `upstream/main` at its last commit
- WHEN `bondstone check --base` runs on `work`
- THEN it names `upstream/main` and its last commit as the base, and never `origin/main`

#### Scenario: On the target branch

- GIVEN a clone on `main`, which has one commit that is not pushed and which edits the section Decision of the accepted `ADR-001`
- WHEN `bondstone check --base` runs
- THEN it names `origin/main` as the base, reports `history.immutable` on `ADR-001`, and the exit status is 1

#### Scenario: On the target branch without a remote copy

- GIVEN a repository without a remote, on its target branch `main`
- WHEN `bondstone check --base` runs, and again with `--format json`
- THEN it says that the target branch `main` has no remote copy to compare with, the hint says to name a base with `--base=<rev>` or to run without `--base`; the JSON has `outcome` `"environment"`; and the exit status is 3

#### Scenario: No copy of the target branch

- GIVEN a profile with `target: trunk`, in a repository that has no branch `trunk` and no remote copy of it
- WHEN `bondstone check --base` runs
- THEN it says that the target branch `trunk` has neither a local nor a remote copy, and the exit status is 3

#### Scenario: A detached HEAD

- GIVEN the repository of *Only a local copy*, with HEAD detached at the last commit of `work`
- WHEN `bondstone check --base` runs
- THEN it writes `Compared with main at <id of the first commit>.`

### REQ-HIS-003: Name a base

status: active

With `--base=<rev>`, bondstone SHALL take as the base commit the commit where HEAD left the commit that `<rev>` names, for any revision that git 2.25 reads, such as a branch, a tag, a remote branch, a commit id or `HEAD~1`; it SHALL stop with an environment error and exit status 3 when `<rev>` names no commit, when HEAD has no commit, and when HEAD and `<rev>` have no commit in common, as for unrelated histories or a shallow clone that lacks it, each saying what is missing and what helps.

`--base=HEAD` compares the working tree with the last commit, so that only what is not committed counts, as a commit hook needs.

#### Scenario: A commit id

- GIVEN a repository whose branch `main` has three commits
- WHEN `bondstone check --base=<id of the first commit>` runs on `main`
- THEN it writes `Compared with <id of the first commit> at <id of the first commit>.`

#### Scenario: Only what is not committed

- GIVEN a repository on `main` whose last commit edits the section Decision of the accepted `ADR-001`, and whose working tree changes nothing
- WHEN `bondstone check --base=HEAD` runs, and again with `--base=HEAD~1`
- THEN the first reports nothing, and the second reports `history.immutable` on `ADR-001`

#### Scenario: A revision that names no commit

- GIVEN any repository with a commit
- WHEN `bondstone check --base=nosuch --format json` runs
- THEN standard output has `outcome` `"environment"` and an `error.message` that names `nosuch` as no commit, and the exit status is 3

#### Scenario: No commit yet

- GIVEN a repository that has no commit
- WHEN `bondstone check --base=main` runs
- THEN it says that the repository has no commit to compare with, and the exit status is 3

#### Scenario: No commit in common

- GIVEN a repository with a branch `main` and an orphan branch `other` that shares no commit with it
- WHEN `bondstone check --base=other` runs on `main`
- THEN it says that `main` and `other` have no commit in common, and the exit status is 3

#### Scenario: A shallow clone

- GIVEN a clone with `--depth 1` of a branch `work`, whose commit where it left `main` is not in the clone, and `origin/main` fetched with `--depth 1`
- WHEN `bondstone check --base=origin/main` runs
- THEN it says that `work`, the branch of HEAD, and `origin/main` have no commit in common in this clone, the hint says to fetch the full history, such as with `git fetch --unshallow`, and the exit status is 3

### REQ-HIS-004: Read the base with the current configuration

status: active

Bondstone SHALL read the base, which of its files are documents, their types, places, statuses and the traits of those types, with the configuration of the working tree: the profile, the presets, packs, bridges and adapters it names and the pins it holds; it SHALL NOT read the configuration that the base commit holds, so that a change to the configuration applies to the change that makes it.

A node whose base version this configuration cannot read is listed as REQ-HIS-012 says.

#### Scenario: A trait added in the change

- GIVEN a pack `notes` in `.bondstone/packs/notes/` whose type `note` has a lifecycle and no `immutable` at the base, and a note in the status `filed`; and a change that adds `immutable: {statuses: [filed]}` to the type and edits the body of that note
- WHEN `bondstone check --base=main` runs
- THEN it reports `history.immutable` on the note

#### Scenario: A trait removed in the change

- GIVEN the same pack with `immutable: {statuses: [filed]}` at the base, and a change that removes the trait and edits the body of the filed note
- WHEN `bondstone check --base=main` runs
- THEN it reports nothing

#### Scenario: The configuration of the base is not read

- GIVEN a base commit whose profile names a pack `old@^1.0` that does not exist and holds a pin of a component that is not installed, and a change that corrects the profile and changes no document
- WHEN `bondstone check --base=main` runs
- THEN it reports nothing, and the exit status is 0

#### Scenario: A pack adopted in the change

- GIVEN a base commit whose profile names no pack and which holds the accepted decision `docs/adr/ADR-001-x.md`, and a change that adds the pack `adr` to the profile and edits the section Decision of `ADR-001`
- WHEN `bondstone check --base=main` runs
- THEN it reports `history.immutable` on `ADR-001`, and no `history.new-status`, since the base held `ADR-001` already

### REQ-HIS-005: Read the base as git stores it, with any line ending

status: active

Bondstone SHALL take the files of the base from the base commit as git stores them, every file of that commit, and never through the working tree, the line-ending conversion of git's settings or a replace ref of the clone; it SHALL find the documents among them as REQ-DOC-002 finds those of the working tree, by managed folders, places and `not-documents`, without generated files and the files of another repository, a folder that holds a profile of its own at the base or a submodule, and without following a symbolic link; and it SHALL read them, and the files that a derived status names, as REQ-DOC-003 reads documents: as UTF-8, without a byte-order mark, with every line ending read as LF and a last line without LF read as if it had one. A base and a working tree that differ only in line endings, a byte-order mark or the LF at the end hold the same documents, statuses and text.

#### Scenario: CRLF and a byte-order mark at the base

- GIVEN a base commit that holds, with CRLF line endings and a byte-order mark, the accepted decision `ADR-001` and the proposed decision `ADR-002`; and a working tree where both have LF line endings and no byte-order mark, and `ADR-002` is accepted
- WHEN `bondstone check --base=main --format json` runs
- THEN it reports nothing, and the exit status is 0

#### Scenario: CRLF and a byte-order mark in the working tree

- GIVEN a base commit with `ADR-001` accepted and `ADR-002` proposed, with LF line endings; and a working tree where both have CRLF line endings and a byte-order mark, and `ADR-002` is rejected
- WHEN `bondstone check --base=main --format json` runs
- THEN it reports nothing, and the output is the same as for a working tree with the same text and LF line endings

#### Scenario: Git converts the line endings

- GIVEN a repository whose documents are committed with LF line endings, among them the accepted `ADR-001`, with `core.autocrlf=true` set and the working tree checked out again, so that every document there has CRLF line endings
- WHEN `bondstone check --base=HEAD` runs
- THEN it reports nothing

#### Scenario: Mixed line endings and no LF at the end

- GIVEN a base commit with the accepted `ADR-001` in LF line endings, and a working tree where its lines end alternately in LF and CRLF and its last line has no LF
- WHEN `bondstone check --base=main` runs
- THEN it reports nothing

#### Scenario: Another repository at the base

- GIVEN a base commit that holds `docs/example/.bondstone/profile.yaml` and the accepted decision `docs/example/docs/adr/ADR-001-x.md`, and a change that deletes `docs/example/`
- WHEN `bondstone check --base=main` runs in the repository around it, whose profile has `managed: [docs]` and the pack `adr`
- THEN it reports nothing about `docs/example/`

#### Scenario: Ignored at the base, tracked all the same

- GIVEN a base commit that holds the accepted decision `docs/adr/ADR-001-x.md`, tracked although `.gitignore` lists it, and a change that deletes it
- WHEN `bondstone check --base=main` runs
- THEN it reports `history.immutable` on `ADR-001`, since a file of the base commit is tracked

#### Scenario: A replace ref at the base

- GIVEN a base commit with the accepted decision `ADR-001`, a working tree that changes nothing, and a replace ref, made with `git replace`, that makes git show the file of `ADR-001` at the base with its section Decision edited
- WHEN `bondstone check --base=main` runs
- THEN it reports nothing, since the base commit stores `ADR-001` as the working tree holds it

### REQ-HIS-006: Match each node with its base version

status: active

Bondstone SHALL take a node of the working tree and a node of the base as the same node when they have the same id, wherever their files lie; of the documents that this leaves without a match on both sides, because an id cannot be read or names no node on the other side, it SHALL take those at the same path as the same document; an item SHALL be matched by its id alone, in whichever document it is. A node of the working tree without a match is new, and a node of the base without a match is deleted. Git's rename detection SHALL NOT be used.

So a document can be moved and rewritten in one change and stay the same node, and a document that keeps its path and gets another id is the same document with another id.

#### Scenario: Moved and rewritten

- GIVEN a base commit with the proposed decision `docs/adr/ADR-001-use-sqlite.md`, and a change that moves it to `docs/adr/ADR-001-store-habits-locally.md`, rewrites its title and every section, and accepts it, so that git sees no rename
- WHEN `bondstone check --base=main` runs
- THEN it reports nothing

#### Scenario: Moved, with a step that is not allowed

- GIVEN a base commit with the rejected decision `docs/adr/ADR-002-sync.md`, and a change that moves it to `docs/adr/ADR-002-sync-habits.md` and accepts it
- WHEN `bondstone check --base=main` runs
- THEN it reports `history.step` on `ADR-002` at the line of its `status` in `docs/adr/ADR-002-sync-habits.md`, and no `history.new-status` or `history.deleted`

#### Scenario: Another id at the same path

- GIVEN a base commit with the accepted decision `ADR-001` in `docs/adr/ADR-001-x.md`, and a change that writes `id: ADR-007` in that file, which no node of the base has
- WHEN `bondstone check --base=main` runs
- THEN it reports `history.immutable` on `ADR-007`, saying that it had the id `ADR-001` at the base, besides `id.place`, and no `history.deleted`

#### Scenario: Items by their ids

- GIVEN a base commit with a capability whose requirements are `REQ-HAB-001` active, `REQ-HAB-002` removed and `REQ-HAB-003` planned, and a change that puts them in the order 3, 2, 1, makes `REQ-HAB-003` active and tags code for it, and makes `REQ-HAB-002` active
- WHEN `bondstone check --base=main` runs
- THEN, of the checks of history, it reports only `history.step` on `REQ-HAB-002`

### REQ-HIS-007: Start a new node in a status allowed for new ones

status: active

For a new node of a pack's type with a lifecycle, bondstone SHALL report `history.new-status`, an error, when its status is not one of those that the lifecycle names under `new`, or, when the lifecycle names none, not its first status, at the value of the node's `status`, at the value in an item's status line, or at an item's heading when the item has its type's default status. It SHALL NOT check the status of a new file of another tool, since its adapter cannot say which statuses a new one may have. A node whose type at the base is not its type now counts as new for this check.

A new node may so take several steps in the change that creates it, as a decision that is proposed and accepted at once, but cannot appear in a status that only steps reach.

#### Scenario: Start statuses

- GIVEN the packs `adr` and `cli` of the library, a base commit with the experimental command `CMD-add` and its tagged code, and a change that adds the stable command `CMD-export` with its tagged code and its section Machine output, the planned command `CMD-log` without code, the complete superseded decision `ADR-001` and the complete accepted decision `ADR-002`
- WHEN `bondstone check --base=main --format json` runs
- THEN, of the checks of history, it reports only `history.new-status` on `CMD-export` and on `ADR-001`, each at the line of its `status`, and the exit status is 1

#### Scenario: Without new

- GIVEN a pack `notes` whose type `note` has `lifecycle: {statuses: [draft, filed]}` and no `new`, and a change that adds the note `NOTE-1` as filed and `NOTE-2` as draft
- WHEN `bondstone check --base=main` runs
- THEN it reports `history.new-status` on `NOTE-1` only

#### Scenario: An item with its default status

- GIVEN a pack `tasks` with a document type `list` and an item type `task` whose lifecycle has `statuses: [open, done]`, `new: [open]` and `default: done`, and a change that adds a list with the task `T-1`, whose heading has no status below it, and the task `T-2` with `status: open`
- WHEN `bondstone check --base=main` runs
- THEN it reports `history.new-status` on `T-1` at its heading, and nothing about `T-2`

#### Scenario: A requirement with its default status

- GIVEN the pack `capability`, and a change that adds to a capability a requirement with no status below its heading, which is active by default, with its tagged code
- WHEN `bondstone check --base=main` runs
- THEN it reports nothing about the requirement

#### Scenario: A file of another tool

- GIVEN an adapter `tracker` whose type `story` has the place `stories/{id}.md`, its status under the key `state` and `lifecycle: {statuses: [open, closed]}`, and a change that adds a story with `state: closed`
- WHEN `bondstone check --base=main` runs
- THEN it reports nothing about the story

#### Scenario: Another type

- GIVEN the packs `a`, with the type `memo`, and `b`, with the type `record`, both with the place `docs/records/{id}.md` and the id `R-{n}`, `memo` with the statuses `open` and `closed` and `record` with the statuses `received` and `filed` and `new: [received]`; a base commit with `R-1` as a closed memo; and a change that makes `R-1` a filed record
- WHEN `bondstone check --base=main` runs
- THEN it reports `history.new-status` on `R-1`

#### Scenario: CRLF and a byte-order mark

- GIVEN the repository of *Start statuses*, where every document of the change has CRLF line endings and a byte-order mark
- WHEN `bondstone check --base=main --format json` runs
- THEN the output is the same as in *Start statuses*

### REQ-HIS-008: Move a status only along the steps of its lifecycle

status: active

For a node of a pack's type whose lifecycle has `steps`, which is matched with its base version, has the same type there and has another status now, bondstone SHALL report `history.step`, an error, at its status, unless a chain of one or more steps that the lifecycle allows leads from its status at the base to its status now; an item without a status line has its type's default status, at the base as now. A lifecycle without `steps` lets every status follow every other.

One change may so take several steps in a row, as running `status` twice does.

#### Scenario: Steps that are not allowed

- GIVEN the pack `adr`, a base commit with `ADR-001` rejected, `ADR-002` proposed and `ADR-003` accepted, and a change that makes `ADR-001` accepted, `ADR-002` deprecated and `ADR-003` proposed
- WHEN `bondstone check --base=main` runs
- THEN it reports `history.step` on `ADR-001` and `ADR-003`, each at the line of its `status`, naming the statuses that the lifecycle allows next, and nothing about `ADR-002`, which went through accepted

#### Scenario: Several steps in one change

- GIVEN the pack `cli`, a base commit with the planned command `CMD-log`, and a change that makes it stable, with its tagged code and its section Machine output
- WHEN `bondstone check --base=main` runs
- THEN it reports nothing about the step of `CMD-log`

#### Scenario: The status of an item

- GIVEN the pack `capability`, a base commit with a capability whose requirement `REQ-HAB-002` is removed and `REQ-HAB-003` planned, and a change that makes `REQ-HAB-002` active and `REQ-HAB-003` removed
- WHEN `bondstone check --base=main` runs
- THEN it reports `history.step` on `REQ-HAB-002` at its line `status: active`, and nothing about `REQ-HAB-003`

#### Scenario: A default status at the base

- GIVEN the pack `capability`, a base commit with a requirement that has no status line, which is active by default, and a change that adds `status: planned` below its heading
- WHEN `bondstone check --base=main` runs
- THEN it reports `history.step` on the requirement at that line

#### Scenario: A lifecycle without steps

- GIVEN a pack `notes` whose type `note` has `lifecycle: {statuses: [draft, filed]}` without `steps`, a base commit with a filed note, and a change that makes it a draft
- WHEN `bondstone check --base=main` runs
- THEN it reports nothing

#### Scenario: CRLF and a byte-order mark

- GIVEN the repository of *Steps that are not allowed*, where the base commit holds every decision with CRLF line endings and a byte-order mark, and the working tree holds them with LF
- WHEN `bondstone check --base=main --format json` runs
- THEN the output is the same as in *Steps that are not allowed*

### REQ-HIS-009: Warn when a node is deleted before its lifecycle ends

status: active

For a node of the base that is deleted, whose type has a lifecycle with `steps` and whose status at the base has a next step, bondstone SHALL report the warning `history.deleted` on that node, at the file it had at the base, without a line, saying that deleting it skips the step that would retire it.

A node whose status at the base is final, without a next step, may be deleted without a word, unless its document is immutable (REQ-HIS-010). So may a node whose lifecycle has no `steps`: such a lifecycle lets every status follow every other and names no step that would retire the node, so there is nothing to move it to instead. Deleting a document deletes its items too.

#### Scenario: Decisions deleted

- GIVEN the pack `adr`, a base commit with `ADR-001` accepted, `ADR-002` proposed, `ADR-003` rejected and `ADR-004` accepted, and a change that deletes the first three
- WHEN `bondstone check --base=main` runs
- THEN it reports `history.deleted` on `ADR-001` and `ADR-002`, each at its file at the base, and `history.immutable` on `ADR-001` and `ADR-003`, and the exit status is 1

#### Scenario: A requirement deleted

- GIVEN the pack `capability`, a base commit with a capability whose requirement `REQ-HAB-002` is active and `REQ-HAB-003` removed, and a change that deletes both headings and what is below them, and the code tagged for `REQ-HAB-002`
- WHEN `bondstone check --base=main` runs
- THEN it reports one `history.deleted` warning on `REQ-HAB-002`, at the capability's file, and the exit status is 0

#### Scenario: A lifecycle without steps

- GIVEN a pack `notes` whose type `note` has a lifecycle without `steps`, a base commit with a draft note, and a change that deletes it
- WHEN `bondstone check --base=main` runs
- THEN it reports nothing

### REQ-HIS-010: Keep a document unchanged once it is immutable

status: active

For a document whose type, read with the current configuration, is immutable in the document's status at the base, bondstone SHALL report `history.immutable`, an error, once per document, when the document in the working tree differs from its base version in anything but the fields that the trait allows, by default `status`: each frontmatter key compared by its value as its field reads it, and the body by its text as REQ-HIS-005 reads it; when the document is deleted; and when it has another id. The diagnostic SHALL lie at the first frontmatter key whose value differs or that was added, else at the first line of the body that differs, else at the file, for a deletion at the file it had at the base, and its message SHALL name what differs and say to supersede the document instead.

The place of a document is no field, so an immutable document can be moved. A link is a frontmatter key, so adding one to an immutable document changes it.

#### Scenario: The text edited

- GIVEN the pack `adr`, a base commit with the accepted decision `ADR-001` whose line 16 is in the section Decision, and a change that edits that line
- WHEN `bondstone check --base=main` runs
- THEN it reports `history.immutable` on `ADR-001` at line 16, with a hint that says to restore the text and to replace the decision with a new one that supersedes it, and the exit status is 1

#### Scenario: The fields that may change

- GIVEN the pack `adr`, whose type allows `status` and `owner` to change, a base commit with the accepted decisions `ADR-001` and `ADR-002`, and a change that gives `ADR-002` another owner, and makes `ADR-001` superseded by a new accepted decision `ADR-003`
- WHEN `bondstone check --base=main` runs
- THEN it reports nothing

#### Scenario: Frontmatter written differently

- GIVEN a base commit with the accepted decision `ADR-001` with `date: 2026-11-02`, and a change that writes its keys in another order, writes `date: "2026-11-02"`, and adds a comment line to its frontmatter
- WHEN `bondstone check --base=main` runs
- THEN it reports nothing

#### Scenario: A field or a link added

- GIVEN the pack `release`, whose type is immutable in the status `released` with only `status` allowed to change, a base commit with the released `1.0.0` with `date: 2026-11-02`, and a change that writes `date: 2026-11-03`; and the pack `adr`, with the accepted `ADR-001` and `ADR-002`, to which the change adds `supersedes: ADR-001`
- WHEN `bondstone check --base=main` runs
- THEN it reports `history.immutable` on `1.0.0` at `date` and on `ADR-002` at `supersedes`, besides what the other checks say about `ADR-001`, which is not superseded

#### Scenario: Not immutable yet

- GIVEN a base commit with the proposed decision `ADR-001`, and a change that rewrites its section Decision and accepts it
- WHEN `bondstone check --base=main` runs
- THEN it reports nothing

#### Scenario: Moved

- GIVEN a base commit with the accepted decision `docs/adr/ADR-001-use-sqlite.md`, and a change that renames the file to `docs/adr/ADR-001-store-habits-locally-with-sqlite.md` and changes nothing else
- WHEN `bondstone check --base=main` runs
- THEN it reports nothing

#### Scenario: Deleted

- GIVEN a base commit with the rejected decision `docs/adr/ADR-003-sync.md`, and a change that deletes it
- WHEN `bondstone check --base=main --format json` runs
- THEN it reports `history.immutable` with `node` `"ADR-003"`, `file` `"docs/adr/ADR-003-sync.md"` and `line` `null`, and no `history.deleted`, since rejected is final

#### Scenario: Line endings, a byte-order mark and the LF at the end

- GIVEN a base commit with the accepted decision `ADR-001` in LF line endings, and a change that writes it with CRLF line endings, a byte-order mark and no LF after its last line, and changes nothing else
- WHEN `bondstone check --base=main` runs
- THEN it reports nothing; with one word of its section Decision changed as well, it reports `history.immutable` at that line, the same line as without CRLF and the byte-order mark

### REQ-HIS-011: Count the files of a derived status as part of their document

status: active

For a document whose type has a `derived-status`, bondstone SHALL derive its status at the base from the files that its entries name as they were in the base commit, and SHALL count those files, its companions, as part of the document: a companion that was added, deleted, or whose text changed as REQ-HIS-005 reads it, changes the document; when the document is immutable at the base, that is `history.immutable` on the document, at the first line of the companion that differs, or at the companion's file when it was added or deleted.

The scenarios use a type `memo` with the place `docs/memos/{id}/memo.md`, `derived-status: [{status: closed, when: {tasks-done: tasks.md}}, {status: open, when: {exists: memo.md}}]` and `immutable: {statuses: [closed]}`.

#### Scenario: A task added to a closed memo

- GIVEN a base commit with the memo `M-1` whose `tasks.md` has only ticked tasks, and a change that adds the line `- [x] e` to that `tasks.md`
- WHEN `bondstone check --base=main` runs
- THEN it reports `history.immutable` on `M-1` at the line `- [x] e` of `docs/memos/M-1/tasks.md`

#### Scenario: Closing a memo

- GIVEN a base commit with the memo `M-2` whose `tasks.md` has one task that is not ticked, and a change that ticks it and edits the body of `memo.md`
- WHEN `bondstone check --base=main` runs
- THEN it reports nothing, since `M-2` was open at the base

#### Scenario: A companion deleted

- GIVEN a base commit with the closed memo `M-3`, and a change that deletes its `tasks.md`
- WHEN `bondstone check --base=main` runs
- THEN it reports `history.immutable` on `M-3` at `docs/memos/M-3/tasks.md`

#### Scenario: CRLF and a byte-order mark in a companion

- GIVEN a base commit with the closed memo `M-4`, and a change that writes its `tasks.md` with CRLF line endings and a byte-order mark and changes nothing else
- WHEN `bondstone check --base=main` runs
- THEN it reports nothing

### REQ-HIS-012: List the nodes whose base version cannot be read

status: active

For a node of the working tree whose base version the current configuration cannot read, because its file at the base cannot be loaded as a document, as when it is not UTF-8, is a symbolic link, has no frontmatter or frontmatter that cannot be read, or states a type that is no document type in use, or because its status at the base is missing or none of the statuses of its type, bondstone SHALL report `history.unreadable-base`, an info, on the node at its file in the working tree, saying why, when its type's lifecycle has `steps` or its type is immutable, and SHALL then check neither its status step nor its immutability, nor those of the items of its document; such a node is neither new nor deleted.

An info fails nothing, also with `--strict`, so a change that renames a status in a pack and in its documents passes.

#### Scenario: A status renamed in the change

- GIVEN a pack `notes` in `.bondstone/packs/notes/` whose type `note` has the statuses `open` and `done` with the step from `open` to `done` at the base, the notes `NOTE-1` and `NOTE-2` done, and a change that renames `done` to `closed` in the pack and in both notes
- WHEN `bondstone check --base=main --strict` runs
- THEN it reports `history.unreadable-base` as info on `NOTE-1` and `NOTE-2`, each saying that the status `done` at the base is no status of `note`, no `history.step`, and the exit status is 0

#### Scenario: Not UTF-8 at the base

- GIVEN a base commit with the accepted decision `ADR-001` whose title holds the byte 0xE9, and a change that writes the title in UTF-8 and edits its section Decision
- WHEN `bondstone check --base=main` runs
- THEN it reports `history.unreadable-base` on `ADR-001`, saying that its file at the base is not UTF-8, and no `history.immutable`

#### Scenario: A type renamed in the change

- GIVEN a base commit with the accepted decision `ADR-001` that states `type: decision`, and a change that writes `type: adr` and edits its section Decision, with the pack `adr` in use
- WHEN `bondstone check --base=main` runs
- THEN it reports `history.unreadable-base` on `ADR-001`, saying that `decision` is no document type in use, and no `history.immutable`

#### Scenario: A symbolic link at the base

- GIVEN a base commit in which `docs/adr/ADR-002-y.md` is a symbolic link to an accepted decision, and a change that makes it a regular file with the accepted decision `ADR-002`
- WHEN `bondstone check --base=main` runs
- THEN it reports `history.unreadable-base` on `ADR-002`, saying that its file at the base is a symbolic link

#### Scenario: Nothing to check

- GIVEN a pack `notes` whose type `note` has a lifecycle without `steps` and no `immutable`, and a base commit whose note `NOTE-1` is not UTF-8
- WHEN `bondstone check --base=main` runs after a change that writes `NOTE-1` in UTF-8
- THEN it reports nothing about `NOTE-1`

### REQ-HIS-013: Check within seconds

status: active

On a generated repository of 1,000 documents and 10,000 code files with the profile of the library's preset `starter-cli`, `bondstone check` SHALL take less than 2 seconds without a base, and `bondstone check --base=<rev>` less than 5 seconds when 100 files changed since the base, on the machine that runs the tests.

A check is fast enough for a commit hook and an agent's stop hook, so that it runs on every change.

#### Scenario: Fast

- GIVEN a generated repository whose profile extends `starter-cli`, with 1,000 documents of its types, among them capabilities with requirements, and 10,000 code files, many of them tagged, committed on `main`; and a branch that changes 100 of those files, documents and code, with valid status steps
- WHEN `bondstone check` runs on the branch three times, and then `bondstone check --base=main` three times
- THEN the fastest run of the first ends in less than 2 seconds and the fastest run of the second in less than 5 seconds, each measured over the whole run of the command
