// Package fixtures runs the fixtures of packs, bridges, adapters and presets: each as a
// repository of its own, compared with what it expects.
package fixtures

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/bondstone/bondstone/internal/diag"
	"github.com/bondstone/bondstone/internal/library"
	"github.com/bondstone/bondstone/internal/repo"
)

// Component is a pack, a bridge, an adapter or a preset whose fixtures are run.
type Component struct {
	Kind   string // pack, bridge, adapter or preset
	Name   string
	Folder string // relative to the current folder, with /
	Source string // the folder above <kind>s/, absolute
	Dir    string // the folder of the component, absolute
}

// Fixture is one fixture of a component.
type Fixture struct {
	Name        string
	Dir         string // absolute
	Rel         string // relative to the current folder, with /
	Description string
	Expect      []Entry
	Date        string
	HasBase     bool
	Message     string // of the commit of the head, for a fixture with a base
	Gen         bool   // its views are written before each state is committed
}

// Entry is one thing that a fixture expects the check to report.
type Entry struct {
	Rule       string
	Node       *string
	File       *string
	Severity   string
	Suppressed string // exempted, known, or "" for a diagnostic that nothing suppresses
	Detail     *string
	Written    []Written // the keys as written, in order
}

// Written is one key of an entry as written in fixture.yaml: its value, and as flow YAML.
type Written struct{ Key, Value, Flow string }

// Outcome of a fixture.
const (
	Pass = "pass"
	Fail = "fail"
	None = "none" // a component without fixtures
)

// Result is what became of one fixture.
type Result struct {
	Component  Component
	Fixture    string
	Outcome    string
	Reason     *string
	Missing    []Entry
	Unexpected []diag.Diagnostic
}

// CheckFunc checks a repository as bondstone check does, with the installed library and the
// source of the component under test, on a date, and against the commit base unless that is
// empty.
type CheckFunc func(r *repo.Repo, lib, source *library.Library, date, base string) (diags []diag.Diagnostic, env *diag.EnvError)

// GenFunc writes the views of the repository in a folder as bondstone gen does, with the
// installed library and the source of the component under test, on a date; it writes nothing
// while the configuration is wrong. It gives an environment error when a view cannot be
// written.
type GenFunc func(dir string, lib, source *library.Library, date string) *diag.EnvError

// Find gives the components to test: each folder given, relative to base, which holds
// <kind>.yaml and lies in a folder <kind>s, where a kind is pack, bridge, adapter or preset; or,
// with none, those of .bondstone/packs, bridges, adapters and presets at the root of the git
// working tree, sorted by kind and name. A folder that is no component folder cannot be run.
// bondstone: REQ-FXT-001
func Find(base string, folders []string, root string) ([]Component, *diag.EnvError) {
	if len(folders) == 0 {
		return findOwn(base, root), nil
	}
	var out []Component
	for _, f := range folders {
		abs := f
		if !filepath.IsAbs(abs) {
			abs = filepath.Join(base, f)
		}
		abs = filepath.Clean(abs)
		c, env := componentAt(base, f, abs)
		if env != nil {
			return nil, env
		}
		out = append(out, c)
	}
	return out, nil
}

const componentFolderHint = "Name a folder that holds pack.yaml, bridge.yaml, adapter.yaml or preset.yaml and lies in a folder packs, bridges, adapters or presets to match."

// componentAt checks that a folder is a component folder, and describes it.
func componentAt(base, given, abs string) (Component, *diag.EnvError) {
	shown := rel(base, abs)
	if fi, err := os.Stat(abs); err != nil || !fi.IsDir() {
		return Component{}, &diag.EnvError{
			Message: fmt.Sprintf("%s is no component folder: it is not a folder", shown),
			Hint:    componentFolderHint,
		}
	}
	parent := filepath.Base(filepath.Dir(abs))
	var kinds []string
	for _, k := range library.Kinds {
		if _, err := os.Stat(filepath.Join(abs, k+".yaml")); err == nil {
			kinds = append(kinds, k)
		}
	}
	hint := componentFolderHint
	switch {
	case len(kinds) == 0:
		return Component{}, &diag.EnvError{Message: fmt.Sprintf("%s is no component folder: it holds none of pack.yaml, bridge.yaml, adapter.yaml and preset.yaml", shown), Hint: hint}
	case len(kinds) > 1 || parent != kinds[0]+"s":
		return Component{}, &diag.EnvError{
			Message: fmt.Sprintf("%s is no component folder: it holds %s.yaml and lies in a folder named %s, not %ss", shown, kinds[0], parent, kinds[0]),
			Hint:    hint,
		}
	}
	return Component{Kind: kinds[0], Name: filepath.Base(abs), Folder: shown, Source: filepath.Dir(filepath.Dir(abs)), Dir: abs}, nil
}

// findOwn lists the components of .bondstone/ at the root of the working tree.
func findOwn(base, root string) []Component {
	var out []Component
	for _, k := range library.Kinds {
		dir := filepath.Join(root, repo.ConfigDir, k+"s")
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		var names []string
		for _, e := range entries {
			if e.IsDir() {
				names = append(names, e.Name())
			}
		}
		sort.Strings(names)
		for _, n := range names {
			abs := filepath.Join(dir, n)
			if _, err := os.Stat(filepath.Join(abs, k+".yaml")); err != nil {
				continue
			}
			out = append(out, Component{Kind: k, Name: n, Folder: rel(base, abs), Source: filepath.Dir(dir), Dir: abs})
		}
	}
	return out
}

// rel gives a path relative to a folder, with /.
func rel(base, abs string) string {
	r, err := filepath.Rel(base, abs)
	if err != nil {
		return filepath.ToSlash(abs)
	}
	return strings.TrimPrefix(filepath.ToSlash(r), "./")
}

// Run runs the fixtures of each component: it reads them, and when none of the component's is
// wrong runs each in a repository of its own and compares what it expects with what is
// reported. It gives the results, the problems of fixtures as config.invalid errors, and an
// environment error when a fixture cannot be run at all.
func Run(base string, components []Component, lib *library.Library, check CheckFunc, gen GenFunc, today string) ([]Result, []diag.Diagnostic, *diag.EnvError) {
	var results []Result
	var problems []diag.Diagnostic
	for _, c := range components {
		fixtures, bad := read(base, c)
		if len(bad) > 0 {
			problems = append(problems, bad...)
			continue
		}
		if len(fixtures) == 0 {
			results = append(results, Result{Component: c, Outcome: None})
			continue
		}
		source := library.OpenAs(c.Source, nil, library.SourcePrefix)
		for _, f := range fixtures {
			res, bad, env := runOne(base, c, f, lib, source, check, gen, today)
			if env != nil {
				return nil, nil, env
			}
			problems = append(problems, bad...)
			if res != nil {
				results = append(results, *res)
			}
		}
	}
	return results, problems, nil
}

// runOne runs a fixture and compares what it reports with what it expects.
func runOne(base string, c Component, f Fixture, lib, source *library.Library, check CheckFunc, gen GenFunc, today string) (*Result, []diag.Diagnostic, *diag.EnvError) {
	date := f.Date
	if date == "" {
		date = today
	}
	// A fixture with a base is checked against it, with its message as that of the one commit of
	// its change, so that the trailers there exempt as those of any commit do. None is skipped.
	// bondstone: REQ-FXT-005
	diags, bad, env := runFixture(base, c, f, lib, source, check, gen, date)
	if env != nil || bad != nil {
		return nil, bad, env
	}
	missing, unexpected := Compare(f.Expect, diags)
	res := &Result{Component: c, Fixture: f.Name, Outcome: Pass, Missing: missing, Unexpected: unexpected}
	if len(missing) > 0 || len(unexpected) > 0 {
		res.Outcome = Fail
	}
	return res, nil, nil
}
