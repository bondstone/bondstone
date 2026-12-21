package fixtures

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/bondstone/bondstone/internal/diag"
	"github.com/bondstone/bondstone/internal/text"
	"github.com/bondstone/bondstone/internal/yamlx"
)

var entryKeys = []string{"rule", "node", "file", "severity", "suppressed", "detail"}
var fixtureKeys = []string{"description", "expect", "date", "message", "gen"}

// read reads the fixtures of a component, each folder of its fixtures/ in the order of their
// names, and checks each as a fixture must be. It gives the problems of every one of them: when
// there is one, none of the component's fixtures is run.
// bondstone: REQ-FXT-002
func read(base string, c Component) ([]Fixture, []diag.Diagnostic) {
	entries, err := os.ReadDir(filepath.Join(c.Dir, "fixtures"))
	if err != nil {
		return nil, nil
	}
	var names []string
	for _, e := range entries {
		if e.IsDir() {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)
	var out []Fixture
	var sink diag.Sink
	for _, n := range names {
		dir := filepath.Join(c.Dir, "fixtures", n)
		fixture := Fixture{Name: n, Dir: dir, Rel: rel(base, dir), Gen: true}
		if readFixture(base, &fixture, &sink) {
			out = append(out, fixture)
		}
	}
	diags := sink.Diagnostics()
	for i := range diags {
		if diags[i].Hint != baseProfileHint {
			diags[i].Hint = "Correct the fixture as the message says; none of the component's fixtures runs until then."
		}
	}
	return out, diags
}

const baseProfileHint = "Add .bondstone/profile.yaml to base/, as the profile of the repository before the change."

func isDir(path string) bool {
	fi, err := os.Stat(path)
	return err == nil && fi.IsDir()
}

func isFile(path string) bool {
	fi, err := os.Stat(path)
	return err == nil && fi.Mode().IsRegular()
}

// readFixture reads fixture.yaml and checks what the fixture holds. It gives false when
// something is wrong, after reporting it.
func readFixture(base string, f *Fixture, sink *diag.Sink) bool {
	ok := true
	problem := func(place text.Place, format string, args ...any) {
		sink.Invalid(place, diag.ProblemFixture, format, args...)
		ok = false
	}
	at := text.FileOnly(f.Rel)
	f.HasBase = isDir(filepath.Join(f.Dir, "base"))
	hasYAML := isFile(filepath.Join(f.Dir, "fixture.yaml"))
	if !hasYAML {
		problem(at, "the fixture %s has no fixture.yaml", f.Name)
	}
	switch {
	case !isDir(filepath.Join(f.Dir, "head")):
		problem(at, "the fixture %s has no head/", f.Name)
	case !isFile(filepath.Join(f.Dir, "head", ".bondstone", "profile.yaml")):
		problem(at, "the fixture %s has no .bondstone/profile.yaml in head/", f.Name)
	}
	if f.HasBase && !isFile(filepath.Join(f.Dir, "base", ".bondstone", "profile.yaml")) {
		sink.Add(diag.Diagnostic{Rule: diag.ConfigInvalid, Severity: diag.Error, Place: text.FileOnly(f.Rel + "/base"),
			Message: fmt.Sprintf("the base of the fixture %s holds no .bondstone/profile.yaml", f.Name), Hint: baseProfileHint})
		ok = false
	}
	if !hasYAML {
		return false
	}
	waivers := headHasWaivers(filepath.Join(f.Dir, "head", ".bondstone", "profile.yaml"))
	path := f.Rel + "/fixture.yaml"
	b, err := os.ReadFile(filepath.Join(f.Dir, "fixture.yaml"))
	if err != nil {
		problem(text.FileOnly(path), "the file cannot be read: %v", err)
		return false
	}
	src, err := text.NewSource(path, b)
	if err != nil {
		problem(text.FileOnly(path), "the file is not UTF-8")
		return false
	}
	before := sink.Len()
	doc, parsed := yamlx.Parse(src, sink)
	if !parsed {
		return false
	}
	r := yamlx.Reader{Sink: sink}
	m, _ := r.Map(doc.Root, "the fixture "+f.Name, fixtureKeys, []string{"description", "expect"})
	if m == nil {
		return false
	}
	where := "the fixture " + f.Name
	if v := m.Get("description"); v != nil {
		f.Description, _ = r.NonEmptyText(v, yamlx.In("description", where))
	}
	if v := m.Get("date"); v != nil {
		f.Date, _ = r.Date(v, yamlx.In("date", where))
	}
	if v := m.Get("gen"); v != nil {
		f.Gen, _ = r.Bool(v, yamlx.In("gen", where))
	}
	if v := m.Get("message"); v != nil {
		f.Message, _ = r.Text(v, yamlx.In("message", where))
		if !f.HasBase {
			problem(m.Key("message").Place, "the fixture %s has message without base/", f.Name)
		}
	}
	if v := m.Get("expect"); v != nil {
		items, _ := r.List(v, yamlx.In("expect", where), "entries")
		for i, it := range items {
			if e, ok := readEntry(&r, sink, it, fmt.Sprintf("entry %d of %s", i+1, yamlx.In("expect", where))); ok {
				f.Expect = append(f.Expect, e)
			}
		}
	}
	if waivers && !m.Has("date") {
		problem(doc.Root.Place, "the fixture %s has waivers in its head profile and no date; expected date, the day of its check", f.Name)
	}
	return ok && sink.Len() == before
}

// readEntry reads one entry of expect: a rule and a severity, at most one of a node and a file,
// and a detail.
func readEntry(r *yamlx.Reader, sink *diag.Sink, n *yamlx.Node, where string) (Entry, bool) {
	m, _ := r.Map(n, where, entryKeys, []string{"rule", "severity"})
	if m == nil {
		return Entry{}, false
	}
	e := Entry{}
	good := true
	text := func(key string) (string, bool) {
		s, ok := r.NonEmptyText(m.Get(key), yamlx.In(key, where))
		good = good && ok
		return s, ok
	}
	for _, k := range m.Keys() {
		v := m.Get(k)
		e.Written = append(e.Written, Written{Key: k, Value: v.Text, Flow: yamlx.Flow(v)})
		switch k {
		case "rule":
			e.Rule, _ = text(k)
		case "node":
			if s, ok := text(k); ok {
				e.Node = &s
			}
		case "file":
			if s, ok := text(k); ok {
				e.File = &s
			}
		case "detail":
			if s, ok := r.Text(v, yamlx.In(k, where)); ok {
				e.Detail = &s
			} else {
				good = false
			}
		case "severity":
			if s, ok := oneOf(r, sink, v, yamlx.In(k, where), []string{"error", "warn", "info"}); ok {
				e.Severity = s
			} else {
				good = false
			}
		case "suppressed":
			if s, ok := oneOf(r, sink, v, yamlx.In(k, where), []string{"exempted", "known"}); ok {
				e.Suppressed = s
			} else {
				good = false
			}
		}
	}
	if m.Has("node") && m.Has("file") {
		sink.Invalid(m.Key("file").Place, diag.ProblemFixture, "%s has both node and file; expected at most one of them", where)
		good = false
	}
	return e, good
}

// oneOf reads text that is one of some values.
func oneOf(r *yamlx.Reader, sink *diag.Sink, n *yamlx.Node, subject string, values []string) (string, bool) {
	s, ok := r.Text(n, subject)
	if !ok {
		return "", false
	}
	for _, v := range values {
		if s == v {
			return s, true
		}
	}
	sink.Invalid(n.Place, diag.ProblemFixture, "%s is %q; expected one of %s", subject, s, strings.Join(values, ", "))
	return "", false
}

// headHasWaivers tells whether the profile of a fixture's head has waivers.
func headHasWaivers(path string) bool {
	b, err := os.ReadFile(path)
	if err != nil {
		return false
	}
	src, err := text.NewSource(path, b)
	if err != nil {
		return false
	}
	doc, ok := yamlx.Parse(src, &diag.Sink{})
	if !ok || doc.Root.Kind != yamlx.Mapping {
		return false
	}
	for _, p := range doc.Root.Pairs {
		if p.Key.Text == "waivers" {
			return p.Value.Kind == yamlx.Sequence && len(p.Value.Items) > 0
		}
	}
	return false
}
