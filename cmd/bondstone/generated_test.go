package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The generated repository of the speed test: 1,000 documents of the types of starter-cli and
// features of speckit, and 10,000 code files.
const (
	genCapabilities = 100 // each with 5 requirements, the last one planned
	genDecisions    = 300 // the last 10 proposed
	genCommands     = 150
	genBugs         = 150 // the last 10 open
	genReleases     = 20  // the last one planned
	genFeatures     = 280
	genCode         = 10000
)

// generated writes the documents and the code of the speed test's repository.
type generated struct {
	t   *testing.T
	dir string
}

func (g generated) write(path, content string) {
	g.t.Helper()
	full := filepath.Join(g.dir, filepath.FromSlash(path))
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		g.t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
		g.t.Fatal(err)
	}
}

func (g generated) profile() {
	g.write(".bondstone/profile.yaml", `engine: ^1.0
target: main
extends: [starter-cli@^1.0]
adapters: [speckit@^1.0]
managed: [docs]
code:
  include: ["src/**"]
severities:
  starter-cli/change-recorded: error
  starter-cli/references-updated: error
`)
}

func requirementID(capability, n int) string { return fmt.Sprintf("REQ-C%03d-%03d", capability, n) }

// activeRequirement gives the i-th of the requirements that are active at the base.
func activeRequirement(i int) string {
	i %= genCapabilities * 4
	return requirementID(i/4+1, i%4+1)
}

// capability writes a capability whose first active requirements are active, the rest planned.
func (g generated) capability(n, active int, words string) {
	var b strings.Builder
	fmt.Fprintf(&b, "---\nid: CAP-area-%d\ntype: capability\ntitle: Area %d\nstatus: active\nowner: sam\ncode: C%03d\nconstrained-by: [ADR-%03d, ADR-%03d, ADR-%03d]\n---\n\n## Purpose\n\n%s\n\n## Requirements\n",
		n, n, n, (n-1)*3+1, (n-1)*3+2, (n-1)*3+3, words)
	for k := 1; k <= 5; k++ {
		status := "active"
		if k > active {
			status = "planned"
		}
		fmt.Fprintf(&b, "\n### %s: Behaviour %d\n\nstatus: %s\n\nThe app SHALL do behaviour %d of area %d.\n\n#### Scenario: Behaviour %d\n\n- GIVEN a habit\n- WHEN the user does it\n- THEN behaviour %d happens\n",
			requirementID(n, k), k, status, k, n, k, k)
	}
	g.write(fmt.Sprintf("docs/capabilities/CAP-area-%d.md", n), b.String())
}

func (g generated) decision(n int, status string) {
	g.write(fmt.Sprintf("docs/adr/ADR-%03d-choice.md", n), fmt.Sprintf(`---
id: ADR-%03d
type: adr
title: Choice %d
status: %s
owner: sam
date: 2026-11-02
---

## Context

Users open the app offline, and nobody asked for sync.

## Decision

We take choice %d.

## Consequences

The app works offline and starts fast.

## Alternatives

Another choice: needs a network and an account.
`, n, n, status, n))
}

func (g generated) command(n int) {
	g.write(fmt.Sprintf("docs/cli/CMD-run-%d.md", n), fmt.Sprintf(`---
id: CMD-run-%d
type: command
title: run-%d
status: experimental
summary: Runs task %d
---

## Synopsis

`+"```text\nhabits run-%d\n```"+`

## Options

None.

## Exit codes

0: done.

## Examples

`+"```text\nhabits run-%d\n```"+`
`, n, n, n, n, n))
}

func (g generated) bug(n int, fixed bool) {
	status, rest := "open", ""
	if fixed {
		status, rest = "fixed", fmt.Sprintf("cause: right\ndelivers: %s\n", activeRequirement(n))
	}
	g.write(fmt.Sprintf("docs/bugs/BUG-%03d-fault.md", n), fmt.Sprintf(
		"---\nid: BUG-%03d\ntype: bug\ntitle: Fault %d\nstatus: %s\ndate: 2026-11-25\n%s---\n\n## Symptom\n\nThe app does the wrong thing.\n\n## Reproduction\n\nDo it twice.\n",
		n, n, status, rest))
}

// release writes a release that includes some changes.
func (g generated) release(n int, released bool, includes []string) {
	status, date := "planned", ""
	if released {
		status, date = "released", "date: 2026-11-30\n"
	}
	g.write(fmt.Sprintf("docs/releases/1.%d.0.md", n), fmt.Sprintf(
		"---\nid: 1.%d.0\ntype: release\ntitle: 1.%d.0\nstatus: %s\nversion: 1.%d.0\n%sincludes: [%s]\n---\n\n## Highlights\n\nBetter habits.\n",
		n, n, status, n, date, strings.Join(includes, ", ")))
}

func (g generated) feature(n int) {
	folder := fmt.Sprintf("specs/%03d-feature", n)
	g.write(folder+"/spec.md", fmt.Sprintf(
		"---\nmodifies: [CAP-area-%d]\ndelivers: [%s]\ndecided-by: [ADR-%03d]\n---\n\n# Feature Specification: Feature %d\n\nUsers get more.\n",
		(n%genCapabilities)+1, activeRequirement(n), n%(genDecisions-10)+1, n))
	g.write(folder+"/plan.md", "# Plan\n\nBuild it.\n")
	g.write(folder+"/tasks.md", "# Tasks\n\n- [x] T001 Build it\n- [x] T002 Test it\n")
}

// code writes a code file; the first ones are tagged for the active requirements and the
// commands.
func (g generated) code(n int, body string, ids ...string) {
	var b strings.Builder
	for k, id := range ids {
		// The tag is put together here, so that no line of this file reads as one.
		fmt.Fprintf(&b, "// %s: %s\nfunc tagged%d_%d() {}\n\n", "bondstone", id, n, k)
	}
	fmt.Fprintf(&b, "package p%d\n\nfunc f%d() string {\n\treturn %q\n}\n", n/100, n, body)
	g.write(fmt.Sprintf("src/p%d/f%d.go", n/100, n), b.String())
}

func tagsOf(n int) []string {
	switch {
	case n < genCapabilities*4:
		return []string{activeRequirement(n)}
	case n < genCapabilities*4+genCommands:
		return []string{fmt.Sprintf("CMD-run-%d", n-genCapabilities*4+1)}
	case n < 2000:
		return []string{activeRequirement(n)}
	}
	return nil
}

// base writes the repository as it is on main.
func (g generated) base() {
	g.profile()
	for n := 1; n <= genCapabilities; n++ {
		g.capability(n, 4, "Users keep track of their habits.")
	}
	for n := 1; n <= genDecisions; n++ {
		status := "accepted"
		if n > genDecisions-10 {
			status = "proposed"
		}
		g.decision(n, status)
	}
	for n := 1; n <= genCommands; n++ {
		g.command(n)
	}
	var finished []string
	for n := 1; n <= genBugs; n++ {
		g.bug(n, n <= genBugs-10)
		if n <= genBugs-10 {
			finished = append(finished, fmt.Sprintf("BUG-%03d", n))
		}
	}
	for n := 1; n <= genFeatures; n++ {
		g.feature(n)
		finished = append(finished, fmt.Sprintf("%03d-feature", n))
	}
	per := len(finished)/(genReleases-1) + 1
	for n := range genReleases - 1 {
		g.release(n, true, finished[min(n*per, len(finished)):min((n+1)*per, len(finished))])
	}
	g.release(genReleases-1, false, nil)
	for n := range genCode {
		g.code(n, "base", tagsOf(n)...)
	}
}

// change makes the branch: 100 files, documents and code, each status moved along its steps,
// with a new change record among them.
func (g generated) change() {
	var included []string
	for n := genDecisions - 9; n <= genDecisions; n++ { // 10 decisions accepted
		g.decision(n, "accepted")
	}
	for n := genBugs - 9; n <= genBugs; n++ { // 10 bugs fixed
		g.bug(n, true)
		included = append(included, fmt.Sprintf("BUG-%03d", n))
	}
	g.bug(genBugs+1, true) // a new change record
	included = append(included, fmt.Sprintf("BUG-%03d", genBugs+1))
	g.release(genReleases-1, false, included) // the planned release
	for n := 1; n <= 10; n++ {                // 10 capabilities, each with a requirement activated
		g.capability(n, 5, "Users keep track of their habits, and see them.")
	}
	// The capabilities of the requirements that the 11 fixed bugs deliver, which a rule of
	// starter-cli asks to change with them.
	for n := 36; n <= 38; n++ {
		g.capability(n, 4, "Users keep track of their habits without faults.")
	}
	// 65 code files, 10 of them with the tags of the activated requirements, and one tagged for
	// a requirement of a capability that the change leaves alone, which a trailer of the commit
	// has to exempt.
	for k := range 65 {
		n := 2000 + k
		var ids []string
		switch {
		case k < 10:
			ids = []string{requirementID(k+1, 5)}
		case k == 10:
			ids = []string{requirementID(genCapabilities/2, 1)}
		}
		g.code(n, "changed", ids...)
	}
}
