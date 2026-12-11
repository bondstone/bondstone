---
id: BUG-002
type: bug
title: A check against a base takes more than 5 seconds on Windows
status: fixed
date: 2026-12-11
cause: right
delivers: REQ-HIS-013
---
## Symptom

On the Windows runner of CI, `bondstone check --base=main` takes 5.1 seconds on the generated repository of 1,000 documents and 10,000 code files with 100 changed, where less than 5 seconds was expected. A check against a base stats and reads every file of the working tree once more for each commit of the change that it compares, such as one whose trailer exempts a rule, and opening a file is slow on Windows.

## Reproduction

`TestCheckWithinSeconds` in `cmd/bondstone/repository_test.go`, the scenario *Fast* of REQ-HIS-013, fails on `windows-latest` in CI since the merge of `build/exemptions` into `bondstone-v01`: `bondstone check --base=main took at least 5.113s in three runs, [5.113s 5.153s 5.182s], want less than 5s`. On Linux it passes, at 1.46 to 1.53 seconds on a machine with 16 cores, where a profile shows `history.changedFiles` stat and read the whole working tree twice: once against the base, and once more against the parent of the commit with the trailer `Spec-Impact`.
