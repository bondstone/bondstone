#!/usr/bin/env bash
# Build bondstone v1 from docs/design.md, from installing Spec Kit to the release.
#
#   scripts/build-v1.sh              do the next step, then ask about the one after it
#   scripts/build-v1.sh list         show all steps and which are done
#   scripts/build-v1.sh show STEP    show what a step does, without doing it
#   scripts/build-v1.sh run STEP     do one step (again)
#   scripts/build-v1.sh done STEP    mark a step as done without doing it
#   scripts/build-v1.sh reinstall    install the extension and the preset again, without a commit
#
# A step is either automatic or an agent session. A session opens with its prompt; answer its
# questions, review the result and leave with /exit. The script then asks whether the step is
# done, and a short session without tools writes the commit message from the diff; commit it,
# edit it or stop.
#
# Every build, and the release, goes through a pull request into the base branch, since only CI
# checks every platform of the design. Start pushes the branch and opens the pull request as a
# draft, every step after it pushes what it committed, and verify marks the pull request ready
# once scripts/verify.sh, which the first build writes, passes and no task is open. Merge waits
# for CI, asks, merges the pull request with gh and brings the base branch up to origin's. This
# needs gh, logged in, and the base branch on origin.
#
# A gap found late gets a build of its own: add a line to BUILDS above the release, and it comes
# next. Then run release/start again.
set -euo pipefail
cd "$(git rev-parse --show-toplevel)"

SPECKIT=${SPECKIT:-v1.4.5}          # Spec Kit version
AGENT=${AGENT:-claude}              # command that opens a session with a prompt
MODEL=${MODEL:-}                    # --model for every session, instead of the defaults of model()
EFFORT=${EFFORT:-}                  # --effort for every session (low to max), instead of model()'s
BASE=${BASE:-bondstone-v01}         # branch every build starts from and returns to
VERSION=${VERSION:-1.0.0}           # version to release at the end
DESIGN=docs/design.md
FORMAT=docs/format.md               # the format reference that the step format writes
COMPANION=companion/spec-kit        # the extension and the Spec Kit preset of section 16.2
DONE=$(git rev-parse --git-path build-v1.done)

specify() { uvx --from "git+https://github.com/github/spec-kit.git@$SPECKIT" specify "$@" </dev/null; }

# ── The scope of the design, as builds ───────────────────────────────────────────────────────
# name | what it covers in docs/design.md | commands | decisions to record | acceptance scenarios
#      | decisions recorded by the step decisions that this build links and accepts
BUILDS='
load|Read the profile and the local packs and bridges into one model, and report everything wrong with it: sections 4.1, 4.2, 4.5 and 4.7, and the row Configuration of section 8; Output and Outcome of section 11. Read every pack and bridge in the full format of the format reference, rules, views and templates included, and report what does not fit it; what rules, views, code tags and history do comes in later builds. Not yet: documents, presets, adapters, severities of the profile, and the output for code hosts (SARIF).|profile check|D15||D1
check|Read the documents into a graph and check it against that model: section 5, with how principle 5 of section 2 reads text, what the traits of section 4.1 ask of a document, derived status included, though only the adapter of the library uses it, and the rows Documents, Ids, Fields and sections, Links and Supersession of section 8. Not yet: what traits do with code or a base.|check|||D7, D12
configuration|Presets, severities, locks, waivers, and where components come from, with pins of installed libraries and the update that writes them and restores what is pinned: sections 4.4, 4.6, 4.7 and 4.8 without git sources; the row Waivers of section 8; the date a run can be given, which decides whether a waiver has expired (principle 5 of section 2). Tests install the library from its sources in this repository, as the plan of load settled, so that the example and the test repositories of later builds take its components as an installed library, pinned as section 4.8 says, and pin them again when one changes.|packs, update|D10, D11||D2, D3
code|Code tags, regions and coverage: section 6; the row Code of section 8.||||D8
rules|Selectors, node rules and existence rules, their explanation, and fixtures without a base: section 7 without diff rules, and the configuration errors of section 4.7 for such rules; Explain (for rules and built-in checks) and Fixtures of section 11. A fix may name any command of section 11, built or not; output offers it once that command exists.|rules, explain, pack test||18 without diff rules|
adapter|Adapters and the Spec Kit adapter: section 4.3 and the Spec Kit part of section 14. Also what earlier builds left out for adapters: a profile or a preset that names one (sections 4.4 and 4.5); adapters from an installed library, pinned and listed by packs (section 4.8); the place of the type of an adapter (section 5); and pack test for adapters.||D19||D14
history|Checks against a base commit: the base and the configuration it is read with, lifecycles, immutability and renames of section 9; the row History of section 8 without the adoption commit; Companions of section 5 and Fixtures of section 11 with a base.||D20|15, 20|D17
diff-rules|Diff rules and tracing: the diff rules of section 7, and the configuration errors of section 4.7 and the waivers of section 4.6 for them; Tracing of section 9.||D6|5, 7, 12, 18|
exemptions|Exemptions: Exemptions of section 9, the configuration errors of section 4.7 for rules that opt in to a trailer, the row Exemptions of section 8; exempted violations in every output of section 11.||D4, D18|14|
views|Tables, trees and matrices: section 10, and the configuration errors of section 4.7 for views; the row Views of section 8; the offered fix for a stale view; views written with LF line endings on every platform (principle 5 of section 2).|gen||1, 2, 3, 16|D9
editing|Editing commands: section 11, and that a file they edit keeps its line endings and its byte-order mark (principle 5 of section 2); the fixes in the output that these commands make possible; their machine output, such as the id and the path of the document that new wrote, which the agent of scenario 4 reads.|new, status, supersede, waive||6, 10, 13, 17|
agents|Context, Explain for types, and the general skill: sections 11 and 12; the machine output of context and explain, such as the id of the next item, which the agent of scenario 4 reads.|context|D16|4|
adoption|The adoption commit, known violations and the report: section 13, and how known violations read the configuration of the base in section 9; the row Known violations and the adoption commit of section 8; the configuration error of section 4.7 for a rule that opts in to the trailer kept for known violations; report of section 11; the output for code hosts (SARIF) of section 11, with known and exempted violations shown as suppressed; known violations in every other output of section 11.|baseline, report|D5|8|
sources|Git sources, which update now fetches and pins too: section 4.8.|||9|
graph|The export of the graph: section 11.|graph|D13||
library|The engine and the library as two packages, and how they are published, which I start; the setup of a new repository, README and integration: section 15, init of section 11, section 14, and the part of the general skill of section 12 that helps to set up a repository, now that init and baseline exist. Fixtures of all components pass, and the format reference docs/format.md matches what the engine reads and writes.|init||11, 19|
'
PHASES='start design specify plan tasks implement audit verify merge'
FORMAT_DECISIONS='D1, D2, D3, D7, D8, D9, D12, D14, D17'   # those the format of packs rests on

steps() {
  echo speckit constitution format packs companion install decisions | tr ' ' '\n'
  local name
  while IFS='|' read -r name _; do
    [ -n "$name" ] && printf "$name/%s\n" $PHASES
  done <<<"$BUILDS"
  printf 'release/%s\n' start session verify merge
}

# The model and the effort of a step's session: implementing follows tasks that are already
# planned, so it runs on sonnet; designing, planning and auditing run on opus. Audit is the net
# for what implementing missed, so it thinks hardest.
model() {
  case $1 in
  */implement) echo "${MODEL:-sonnet} ${EFFORT:-high}" ;;
  */audit) echo "${MODEL:-opus} ${EFFORT:-xhigh}" ;;
  commit) echo "${MODEL:-sonnet} ${EFFORT:-low}" ;; # the commit message: reads a diff, no tools
  *) echo "${MODEL:-opus} ${EFFORT:-high}" ;;
  esac
}

field() { awk -F'|' -v n="$1" -v f="$2" '$1 == n { gsub(/^ +| +$/, "", $f); print $f }' <<<"$BUILDS"; }

# ── Prompts of the sessions ──────────────────────────────────────────────────────────────────
prompt() {
  local name=${1%/*} covers commands decisions scenarios accept all
  covers=$(field "$name" 2) commands=$(field "$name" 3)
  decisions=$(field "$name" 4) scenarios=$(field "$name" 5) accept=$(field "$name" 6)
  all=$decisions
  if [ -n "$accept" ]; then all=${all:+$all, }$accept; fi
  case $1 in
  format) cat <<P
Read all of $DESIGN. Do the first half of step 2 of section 16.3: decide the format of packs, bridges, adapters, presets, the profile and fixtures, and where they are stored, and how documents write fields, links, items, statuses and placeholders, how code tags name nodes, and how a commit trailer gives its reason and names nodes.
Show me the format on the adr pack, the adr-capability bridge and the starter preset of section 15. Give the alternatives where there is a real choice, and ask me before you settle it. It must be able to express everything sections 4 to 7, 9 (exemptions), 10, 11 (fixtures), 13 and 15 ask for; list anything it cannot.
When I agree, write the format down as a short reference in $FORMAT, for those who write their own packs (section 14), with the alternatives and why they were not taken, and write these three components with their templates and fixtures. Write no engine code and no other component.
P
    ;;
  packs) cat <<P
Read all of $DESIGN and $FORMAT with the components that are already there. Do the rest of step 2 of section 16.3: write every other pack, bridge, adapter and preset of section 15, with templates and fixtures, and this repository's own profile in two files. The full one has starter-cli, the Spec Kit adapter, the two rules of starter-cli raised to errors, and the target branch $BASE; it stands where bondstone does not read it. The active one has only what the first build can read: local packs and bridges. Each build moves over what the engine can do. In both, the code and the managed folders leave out fixtures, the example, test data, $DESIGN and $FORMAT: their tags and documents name ids that this repository does not have.
Then write the example of section 17 as a small repository of its own, in a place this repository's profile does not read: its discovery pack and bridge, its profile with the waiver and the traced diff rule, its documents, and its code with tags. Its profile takes adr, capability and adr-capability from the installed library, as section 17 says; their pins come once update exists. Builds turn scenarios 1 to 6 of section 17 into tests against it; the other scenarios use small repositories of their own.
Descriptions, placeholders and hints are what an agent reads, so write them as section 12 asks. Write no engine code and no view: gen writes views once it exists. At the end compare the result with section 15, row by row, and list every difference.
P
    ;;
  companion) cat <<P
Read sections 12, 14 and 16 of $DESIGN, and the packs. Do step 3 of section 16.3: write the Spec Kit extension (id bondstone; commands speckit.bondstone.design, decide, cli, bug, release and finish) in $COMPANION/extension and the Spec Kit preset (id bondstone) in $COMPANION/preset, for Spec Kit $SPECKIT. Look at how Spec Kit's own commands, extensions and presets are built before you write.
Hooks: decide after Spec Kit's plan, finish after its implement. finish lists a change in a release only when the active profile reads changes, so not before the adapter build; until then a feature is no node, and listing it would be a broken link. There is no bondstone to call yet, so the commands read the packs' files and follow them by hand; where a bondstone command exists later, they use it. Keep them short. Do not install them; the next step does.
P
    ;;
  decisions) cat <<P
/speckit-bondstone-decide Record $FORMAT_DECISIONS of section 18 of $DESIGN as proposed, one document each, with the reason and the rejected alternatives from there. The format of packs rests on them. Then record the choices that $FORMAT explains. Leave the other decisions of section 18 for the design that first rests on them.
P
    ;;
  */design) cat <<P
/speckit-bondstone-design Build "$name". From $DESIGN: $covers
Read sections 2 and 3 of it too, and the format reference $FORMAT. Each requirement needs scenarios that can become tests. Put requirements into the capability they belong to, or a new draft. Do not design what other builds cover.
Where this build adds to what exists, such as a command's output or the explanation of a new check, update that capability and command reference too. Link the proposed decisions this design rests on; the build accepts them.
Principle 5 of section 2 holds for whatever this build reads, compares, fingerprints or writes: design that too, with scenarios on files that have CRLF line endings or a byte-order mark.
P
    [ -z "$commands" ] || echo "Commands to write references for, as planned: $commands."
    [ -z "$decisions" ] || echo "Decisions of section 18 to record as proposed and to link: $decisions."
    [ -z "$accept" ] || echo "Decisions already recorded as proposed that this design rests on, to link: $accept."
    [ "$name" != load ] || echo "Also link the decisions on the format that the step decisions recorded besides those of section 18; this build accepts them."
    [ -z "$scenarios" ] || echo "Scenarios of section 17 that must hold when this is built: $scenarios."
    ;;
  */specify) cat <<P
/speckit-specify Build "$name": the requirements designed for it that are still planned, and the active ones this build changes. Scope in $DESIGN: $covers
P
    ;;
  */plan)
    echo "/speckit-plan Keep it as simple as the requirements allow. The requirements that the feature delivers fix the behaviour, so read them in their capabilities; $DESIGN is background and leaves the implementation open."
    [ "$name" != load ] || echo "Nothing is chosen yet: propose the language, libraries, architecture and folder layout with alternatives, and ask me before you settle them. Settle with them how the engine and the library are packaged and installed, and how the engine finds an installed library, which the build configuration needs. Choose for the platforms of section 1 and the speed of scenario 20 of section 17 on each of them. Choose parsers that can write as well: the editing commands of section 11 change frontmatter, the profile, and the statuses and links that items write in the Markdown body, and keep comments, order and text. Use git as git 2.25 allows, which has no git log --diff-merges, for example; and count as ignored only what the repository's own .gitignore files ignore (section 5), since git's standard exclusion, as in ls-files --exclude-standard and check-ignore, also reads the user's global excludes and .git/info/exclude."
    [ "$name" != library ] || echo "Keep the sources of the companion in $COMPANION, and let the package of the library take them from there, so that scripts/build-v1.sh reinstall keeps working."
    ;;
  */tasks)
    echo "/speckit-tasks A test for each scenario of the requirements the feature delivers, including the active ones it changes."
    [ -z "$scenarios" ] || echo "Tests for these scenarios of section 17 of $DESIGN, each on the repository that section 17 gives it: $scenarios."
    case ", $scenarios," in *", "[1-6]","*) echo "Scenarios 1 to 6 run on the example: complete it where a scenario needs more, and give every test on it the date, as scenario 1 does, so that none fails once its waiver expires." ;; esac
    [ "$name" != load ] || echo "A task for an AGENTS.md that says how to run bondstone and the tests here, that tests keep tag text in fixture files, never in strings in code that the profile reads, and that bondstone uses git as git 2.25 allows and counts as ignored only what the repository's own .gitignore files ignore, with a line @AGENTS.md in CLAUDE.md, the file Claude Code reads; one for scripts/verify.sh, which takes the base branch, runs the tests and bondstone's own check of this repository (profile check until check exists), and fails when either does; and one for CI that has the full git history and runs it on Linux, macOS and Windows, and on Linux with git 2.25, the oldest that section 1 allows, for example in an ubuntu:20.04 container."
    [ "$name" != check ] || echo "A task that makes scripts/verify.sh run bondstone check instead of profile check."
    [ "$name" != history ] || echo "A task that makes scripts/verify.sh check against the base it is given, and CI against the branch a pull request goes to. A pull request from the target branch into another one is checked without a base. Scenario 20's generated repository uses the full starter-cli profile, so that it also times what later builds add."
    [ "$name" != diff-rules ] || echo "Scenario 7 checks a copy of this repository at HEAD, such as a git worktree, and makes its change without a change record there, so that work in progress cannot fail it."
    [ "$name" != views ] || echo "A task that generates the views of the test repositories that earlier builds made, such as the generated repository of scenario 20, wherever their packs declare views, since a check now reports the missing ones."
    [ "$name" != agents ] || echo "A task that installs the general skill in this repository, so that the sessions of the next builds use it."
    echo "Tasks that tag code tag what does what a requirement says, not code that only wires parts together, so that a later build that wires in more does not touch earlier requirements."
    echo "Before the last tasks: move what the engine can do from now on from the full profile to the active one and correct this repository's documents; once pack test exists, make scripts/verify.sh run every fixture it can run, fix those that this build's checks change, and list the others; and let the commands in $COMPANION use the bondstone commands that exist now, then run scripts/build-v1.sh reinstall, so that finish uses them when this build ends."
    ;;
  */implement) echo "/speckit-implement The base of this change is the branch $BASE." ;;
  */audit) cat <<P
Audit build "$name" before it is verified. The base of this change is the branch $BASE. From $DESIGN it was to cover: $covers
Compare that with the repository, part by part: requirements in capabilities, active and tagged where they are built, with scenarios; a test for each scenario, and the tests pass; the references of the commands it adds or changes; the decisions it rests on, accepted and linked; principle 5 of section 2 for what it reads, compares, fingerprints or writes. Run scripts/verify.sh $BASE, which runs the tests and bondstone's own check.
List every gap. Close those that belong to this build and ask me about the rest. Do not start the work of another build.
P
    [ -z "$commands" ] || echo "Command references that must exist now, as experimental: $commands."
    [ -z "$all" ] || echo "Decisions of section 18 that must be accepted now: $all."
    [ "$name" != load ] || echo "The decisions on the format that the step decisions recorded besides those of section 18 must be accepted now too."
    [ -z "$scenarios" ] || echo "Scenarios of section 17 that must have passing tests now: $scenarios."
    ;;
  release/session) cat <<P
/speckit-bondstone-release $VERSION. Before anything else, compare the repository with $DESIGN: goals G1 to G6 and the constraints of section 1, the commands of section 11, the library of section 15, every scenario of section 17 and the decisions of section 18, all accepted, and see that the active profile is the full one and that $FORMAT matches what the engine reads and writes. Run the tests and the check. The base of this change is the branch $BASE. List what is missing and stop if anything is. If the release changes a file that the profile calls code, such as the version, its commit needs the exemption trailer: give the check that trailer, as section 9 allows for changes not committed yet, and tell me the trailer at the end; I add it when the script commits. Do not tag, push or publish.
P
    ;;
  esac
}

# ── Automatic steps ──────────────────────────────────────────────────────────────────────────
do_speckit() {
  [ -f "$DESIGN" ] || die "$DESIGN is missing"
  clean || die "commit or stash your changes first"
  [ ! -e .specify ] || die "Spec Kit is already set up; use: $0 done speckit"
  specify init --here --force --non-interactive --integration claude --script sh
}

do_constitution() {
  local file=.specify/memory/constitution.md principles
  principles=$(awk '/^## 3\. /{exit} p; /^## 2\. /{p=1}' "$DESIGN")
  [ -n "$principles" ] || die "section 2 not found in $DESIGN"
  [ -f "$file" ] || die "$file is missing; use: $0 run speckit"
  if ! grep -q 'PROJECT_NAME' "$file"; then
    confirm "$file is already filled in. Replace it?" || return 1
  fi
  cat >"$file" <<C
# Bondstone Constitution

## Core Principles
$principles

## Governance

- Accepted decisions bind every plan. A plan that needs another choice proposes a decision that supersedes the old one.
- Behaviour is written in capabilities only. Features name requirements and never repeat them.
- Where a capability or a decision disagrees with $DESIGN, the capability or the decision wins.

**Version**: 1.0.0 | **Ratified**: $(date +%F) | **Last Amended**: $(date +%F)
C
  cat "$file"
}

# Whether the companion differs from commit $1, whether the session committed the change or not.
companion_changed() {
  ! git diff --quiet "$1" -- "$COMPANION" || [ -n "$(git ls-files --others --exclude-standard -- "$COMPANION")" ]
}

do_install() {
  [ -f "$COMPANION/extension/extension.yml" ] && [ -f "$COMPANION/preset/preset.yml" ] ||
    { echo "error: the extension or the preset is missing in $COMPANION" >&2; return 1; }
  specify extension add --dev "$COMPANION/extension" --force || return 1
  [ ! -d .specify/presets/bondstone ] || specify preset remove bondstone || return 1
  specify preset add --dev "$COMPANION/preset"
}

do_start() {
  clean || die "commit or stash your changes first"
  gh_ready
  sync_base || return 1
  if git show-ref -q --verify "refs/heads/build/$1"; then
    # The branch may predate what was merged into $BASE since, such as a build added late.
    git switch "build/$1" && git merge --no-edit "$BASE" || return 1
  else
    git switch -c "build/$1" "$BASE" || return 1
  fi
  # GitHub opens no pull request for a branch without commits of its own.
  [ -n "$(git rev-list -1 "$BASE..HEAD")" ] ||
    git commit -q --allow-empty -m "chore: start $(pr_title "$1" | tr '[:upper:]' '[:lower:]')" -m "$(pr_body "$1")"
  push "$1" || return 1
  [ -n "$(pr "$1")" ] ||
    gh pr create --draft --base "$BASE" --head "build/$1" --title "$(pr_title "$1")" --body "$(pr_body "$1")"
}

# The tests and bondstone's own check pass, and the build left no task open.
do_verify() {
  local file files=() n
  clean || die "commit or stash your changes first"
  if [ "$1" != release ]; then
    mapfile -t files < <(git diff --name-only --diff-filter=d "$BASE...HEAD" -- 'specs/*/tasks.md')
    [ ${#files[@]} -gt 0 ] || { echo "No task list changed since $BASE."; return 1; }
    for file in "${files[@]}"; do
      grep -qE '^[[:space:]]*[-*] \[[xX]\]' "$file" || { echo "No task is done in $file."; return 1; }
      if grep -HnE '^[[:space:]]*[-*] \[ \]' "$file"; then echo "These tasks are open."; return 1; fi
    done
  fi
  [ -f scripts/verify.sh ] || { echo "scripts/verify.sh is missing; the build load writes it."; return 1; }
  bash scripts/verify.sh "$BASE" </dev/null || { echo "scripts/verify.sh failed."; return 1; }
  clean || { echo "scripts/verify.sh changed files:"; git status --short; return 1; }
  push "$1" || return 1
  n=$(pr "$1")
  [ -n "$n" ] || { echo "build/$1 has no open pull request into $BASE; open one with: $0 run $1/start"; return 1; }
  [ "$(gh pr view "$n" --json isDraft --jq .isDraft)" != true ] || gh pr ready "$n"
}

do_merge() {
  local n s i
  clean || die "commit or stash your changes first"
  for s in $(steps); do
    case $s in
    "$1/merge") break ;;
    "$1"/*) is_done "$s" || die "step $s is not done yet" ;;
    esac
  done
  gh_ready
  push "$1" || return 1
  n=$(pr "$1")
  if [ -n "$n" ]; then
    git log --oneline "$BASE..build/$1"
    gh pr view "$n" --json number,title,url --jq '"#\(.number) \(.title): \(.url)"'
    echo "Waiting for CI, which runs on every platform of section 1 of $DESIGN."
    # Checks of a commit just pushed take a moment to appear.
    for i in $(seq 30); do
      [ "$(gh pr view "$n" --json statusCheckRollup --jq '.statusCheckRollup | length')" = 0 ] || break
      sleep 10
    done
    gh pr checks "$n" --watch --interval 30 ||
      { echo "CI did not pass. Fix it on build/$1 and commit, then: $0 run $1/merge"; return 1; }
    confirm "CI passed. Merge pull request #$n into $BASE?" || return 1
    gh pr merge "$n" --merge --subject "Merge build/$1" --match-head-commit "$(git rev-parse "build/$1")" ||
      { echo "Merging #$n failed; merge it on GitHub, then: $0 run $1/merge"; return 1; }
  elif [ -z "$(gh pr list --head "build/$1" --base "$BASE" --state merged --json number --jq '.[0].number // empty')" ]; then
    echo "build/$1 has no pull request into $BASE; open one with: $0 run $1/start"
    return 1
  fi
  git switch "$BASE" && sync_base || return 1
  git merge-base --is-ancestor "build/$1" "$BASE" ||
    { echo "$BASE on origin does not hold build/$1: commits came after the merge. Push them, then: $0 run $1/merge"; return 1; }
}

# ── GitHub ───────────────────────────────────────────────────────────────────────────────────
gh_ready() {
  command -v gh >/dev/null || die "gh is missing; every build goes through a pull request"
  gh auth status >/dev/null 2>&1 || die "gh is not logged in; run: gh auth login"
}

pr_title() { if [ "$1" = release ]; then echo "Release $VERSION"; else echo "Build $1"; fi; }

pr_body() {
  if [ "$1" = release ]; then
    echo "Release $VERSION: everything of $DESIGN, compared with the repository before the release."
  else
    echo "From $DESIGN: $(field "$1" 2)"
  fi
  echo
  echo "scripts/build-v1.sh pushes this branch after every step, marks this pull request ready when verify passes, and merges it when CI passes."
}

# The number of the open pull request of build $1 into $BASE, if there is one.
pr() { gh pr list --head "build/$1" --base "$BASE" --state open --json number --jq '.[0].number // empty'; }

# A failed push keeps the work: the next step pushes again. git takes gh's login, which origin
# over https needs, without a change to the git configuration.
push() {
  git -c credential.helper= -c 'credential.helper=!gh auth git-credential' push -q -u origin "build/$1" || { echo "Pushing build/$1 failed. Push it yourself: git push -u origin build/$1"; return 1; }
}

# Bring $BASE up to origin's, which must hold every commit of it.
sync_base() {
  git fetch -q origin "$BASE" ||
    { echo "Fetching $BASE from origin failed. If origin has no $BASE yet, push it once: git push -u origin $BASE"; return 1; }
  git merge-base --is-ancestor "$BASE" FETCH_HEAD ||
    { echo "Your $BASE has commits that origin does not have. Push them or move them first."; return 1; }
  if [ "$(git branch --show-current)" = "$BASE" ]; then
    git merge -q --ff-only FETCH_HEAD
  else
    git update-ref "refs/heads/$BASE" FETCH_HEAD "$(git rev-parse "$BASE")"
  fi
}

# ── Running ──────────────────────────────────────────────────────────────────────────────────
die() { echo "error: $*" >&2; exit 1; }
ask() { read -rp "$1 " "$2" || exit 1; }
confirm() { local a; ask "$1 [y/N]" a; [[ $a == [yY]* ]]; }
clean() { [ -z "$(git status --porcelain)" ]; }
is_done() { grep -qxF "$1" "$DONE" 2>/dev/null; }
mark() { is_done "$1" || echo "$1" >>"$DONE"; }
next() { local s; for s in $(steps); do is_done "$s" || { echo "$s"; return; }; done; }
known() { grep -qxF -- "$1" < <(steps) || die "no step '$1'; see: $0 list"; }

show() {
  case $1 in
  speckit) echo "automatic: install Spec Kit $SPECKIT in this repository, for Claude" ;;
  constitution) echo "automatic: section 2 of $DESIGN becomes Spec Kit's constitution" ;;
  install) echo "automatic: install the extension and the preset from $COMPANION" ;;
  */start) echo "automatic: branch build/${1%/*} from $BASE, or bring $BASE into it when it exists; push it and open a draft pull request into $BASE" ;;
  */verify) echo "automatic: no open task, and scripts/verify.sh $BASE passes; mark the pull request ready" ;;
  */merge) echo "automatic: wait for CI, merge the pull request of build/${1%/*} into $BASE, and bring $BASE up to origin's" ;;
  *) prompt "$1" ;;
  esac
}

# A step after the branch was made must not run on another branch. A merge switches by itself.
on_branch() {
  local want=$BASE now
  case $1 in */start | */merge | install) return ;; */*) want=build/${1%/*} ;; esac
  now=$(git branch --show-current)
  [ "$now" != "$want" ] || return 0
  if [ "$want" != "$BASE" ] && git show-ref -q --verify "refs/heads/$want"; then
    die "step $1 belongs on branch $want, this is $now. To go there and bring in $BASE: $0 run ${1%/*}/start"
  fi
  die "step $1 belongs on branch $want, this is $now"
}

# A commit message for what is staged, from the diff and what step $1 was to do. Prints nothing
# when the session fails.
message() {
  local model effort
  read -r model effort < <(model commit)
  echo "Writing the commit message: model $model, effort $effort." >&2
  { git diff --cached --stat; echo; git diff --cached | head -c 400000; } |
    "$AGENT" -p "$(cat <<P
Write the git commit message for the change on stdin: a diff stat, then the diff, cut off when long. It is the work of step $1 of the build of bondstone by scripts/build-v1.sh; the step was to do this:

$(show "$1")

Recent subjects, for the style:
$(git log -8 --no-merges --format='%s')

The subject is a conventional commit (feat, fix, docs, test, refactor, chore, ci, build) in the imperative, at most 72 characters, and says what changed, not the step's name. Then a blank line and a body of a few short lines or bullets on what a reviewer needs: requirements and decisions added or changed, behaviour, tests. Mention the step once in the body, as "Step $1.". No trailers, no Co-Authored-By, no code fences, no preamble: print only the message.
P
)" --model "$model" --effort "$effort" --tools "" 2>/dev/null |
    grep -vi '^co-authored-by:'
}

# core.fileMode may be off here; a clone still needs the executable bits.
commit() {
  local a msg file
  if clean; then return; fi
  git -c core.fileMode=true add -A
  git status --short
  msg=$(message "$2") || true
  [ -n "${msg//[[:space:]]/}" ] || { echo "No message was written; using the default."; msg=$1; }
  file=$(git rev-parse --git-path BUILD_V1_MSG)
  printf '%s\n' "$msg" >"$file"
  printf '\n%s\n\n' "$msg"
  ask "Commit with this message? [y/N, e = edit it, for example to add a trailer]" a
  case $a in
  [yY]*) git commit -q -F "$file" ;;
  [eE]*) git commit -q -e -F "$file" ;;
  *) false ;;
  esac || { git reset -q; echo "Not committed and not marked as done. Commit it yourself, then: $0 done $2"; return 1; }
}

run() {
  local failed= head= model effort
  on_branch "$1"
  echo; echo "── $1"; show "$1"; echo
  case $1 in
  speckit | constitution | install) "do_$1" ;;
  */start) do_start "${1%/*}" ;;
  */verify) do_verify "${1%/*}" ;;
  */merge) do_merge "${1%/*}" ;;
  *)
    confirm "Open the session?" || return 1
    head=$(git rev-parse HEAD)
    read -r model effort < <(model "$1")
    echo "Model $model, effort $effort."
    "$AGENT" --model "$model" --effort "$effort" "$(prompt "$1")" ||
      echo "The session ended with an error."
    confirm "Is step $1 done?" || { echo "Not marked as done; the same step comes next."; return 1; }
    ;;
  esac || return 1
  case $1 in
  */start | */verify | */merge) ;;
  *)
    on_branch "$1" # a session may have switched
    # The build may have changed the commands. Reinstalling writes new dates into .specify, so
    # it runs only then. A failed install keeps the session's work.
    case $1 in */implement | */audit)
      if companion_changed "$head"; then
        do_install || failed="Installing the companion failed. Fix it, then: $0 run install"
      fi ;;
    esac
    [ -z "$failed" ] || echo "$failed"
    [ "$1" != release/session ] || echo "If the session named a trailer for this commit, answer e and add it to the message."
    commit "${1/\//: }" "$1" || return 1
    case $1 in */*) push "${1%/*}" || failed="The step is committed but not pushed." ;; esac
    ;;
  esac
  mark "$1"
  [ -z "$failed" ]
}

# bash reads a script while it runs it, and a session may edit this one: main is called on one
# line that ends in exit, so nothing more is read from the file.
main() {
  case ${1:-} in
  list) for s in $(steps); do is_done "$s" && echo "x $s" || echo "  $s"; done ;;
  show) known "${2:-}"; show "$2" ;;
  run) known "${2:-}"; run "$2" ;;
  done) known "${2:-}"; mark "$2" ;;
  reinstall) do_install ;;
  '')
    while s=$(next); [ -n "$s" ]; do
      run "$s" || exit 1
      n=$(next)
      [ -n "$n" ] || break
      confirm "Next is $n. Continue?" || exit 0
    done
    echo "All steps are done. $BASE holds the release. Merge it where it belongs, then set the target branch in the profile to that branch; tag, push and publish it yourself, as the README says."
    ;;
  *) sed -n '2,/^set /s/^# \{0,1\}//p' "$0"; exit 2 ;;
  esac
}

main "$@"; exit
