package config

import (
	"fmt"

	"github.com/bondstone/bondstone/internal/diag"
	"github.com/bondstone/bondstone/internal/yamlx"
)

// Lifecycle is the statuses of a type and the steps between them.
type Lifecycle struct {
	Statuses []string
	New      []string
	Steps    map[string][]string
	Default  string // item types only
}

// Derived is one entry of a derived status: the status a node has when the condition holds.
type Derived struct {
	Status    string
	Exists    *PathGlob
	TasksDone *PathGlob
}

// FirstStatus gives the first status of the type's lifecycle, or "" without one.
func (t *Type) FirstStatus() string {
	if lc := t.Traits.Lifecycle; lc != nil && len(lc.Statuses) > 0 {
		return lc.Statuses[0]
	}
	return ""
}

// IsFinal tells whether a status is final: no step of the lifecycle leaves it. A lifecycle
// without steps has no final status.
// bondstone: REQ-DOC-012
func (t *Type) IsFinal(status string) bool {
	lc := t.Traits.Lifecycle
	return lc != nil && len(lc.Steps) > 0 && len(lc.Steps[status]) == 0
}

// Allows tells whether the lifecycle allows the step from one status to another: every step
// when it has no steps.
func (lc *Lifecycle) Allows(from, to string) bool {
	return len(lc.Steps) == 0 || contains(lc.Steps[from], to)
}

// lifecycle reads a lifecycle: statuses, a list of distinct names that is not empty, and new,
// steps and, in an item type only, default, which name statuses of that list.
// bondstone: REQ-CFG-017
func (l *loader) lifecycle(t *Type, n *yamlx.Node) {
	where := "the lifecycle of " + t.describe()
	m, _ := l.r.Map(n, where, []string{"statuses", "new", "steps", "default"}, []string{"statuses"})
	if m == nil {
		t.statusesKnown = false
		t.hasStatuses = true
		return
	}
	lc := &Lifecycle{Steps: map[string][]string{}}
	t.Traits.Lifecycle = lc
	t.hasStatuses = true
	statuses, ok := l.statusList(m.Get("statuses"), yamlx.In("statuses", where))
	lc.Statuses = statuses
	t.Statuses = statuses
	t.statusesKnown = ok
	if v := m.Get("new"); v != nil {
		lc.New = l.statusesOf(t, v, yamlx.In("new", where))
	}
	if v := m.Get("steps"); v != nil {
		sm, _ := l.r.Map(v, yamlx.In("steps", where), nil, nil)
		for _, k := range sm.Keys() {
			from, ok := l.statusOf(t, sm.Key(k), "a status under steps in "+where)
			targets := l.statusesOf(t, sm.Get(k), yamlx.In(k, "steps in "+where))
			if ok {
				lc.Steps[from] = targets
			}
		}
	}
	if v := m.Get("default"); v != nil {
		if t.Kind == DocumentType {
			l.sink.Invalid(m.Key("default").Place, diag.ProblemDefaultStatus,
				"%s is a default status, which only an item type has; the type %s is a document type", yamlx.In("default", where), t.Name)
		} else {
			lc.Default, _ = l.statusOf(t, v, yamlx.In("default", where))
		}
	}
}

// statusList reads the statuses of a lifecycle: names, distinct, at least one.
// bondstone: REQ-CFG-017
func (l *loader) statusList(n *yamlx.Node, subject string) ([]string, bool) {
	items, ok := l.r.List(n, subject, "statuses")
	if !ok {
		return nil, false
	}
	if len(items) == 0 {
		l.sink.Invalid(n.Place, diag.ProblemWrongValue, "%s is an empty list; expected at least one status", subject)
		return nil, false
	}
	var out []string
	seen := map[string]bool{}
	for _, it := range items {
		s, _ := l.name(it, "status")
		if s == "" {
			continue
		}
		if seen[s] {
			l.sink.Invalid(it.Place, diag.ProblemDuplicate, "the status %q is listed twice in %s; expected each status once", s, subject)
			continue
		}
		seen[s] = true
		out = append(out, s)
	}
	return out, true
}

// statusOf reads a status that the type must have.
// bondstone: REQ-CFG-017
func (l *loader) statusOf(t *Type, n *yamlx.Node, subject string) (string, bool) {
	s, ok := l.r.NonEmptyText(n, subject)
	if !ok {
		return "", false
	}
	if !t.statusesKnown || contains(t.Statuses, s) {
		return s, true
	}
	if !t.hasStatuses {
		l.sink.Invalid(n.Place, diag.ProblemUnknownName,
			"%s names %q, but %s has no statuses; expected a lifecycle or a derived status that has it", subject, s, t.describe())
		return "", false
	}
	l.sink.Invalid(n.Place, diag.ProblemUnknownName, "%s names %q, which is not a status of %s; expected one of %s",
		subject, s, t.describe(), listOr(t.Statuses))
	return "", false
}

// statusesOf reads a list of statuses that the type must have.
func (l *loader) statusesOf(t *Type, n *yamlx.Node, subject string) []string {
	items, ok := l.r.List(n, subject, "statuses")
	if !ok {
		return nil
	}
	var out []string
	for _, it := range items {
		if s, ok := l.statusOf(t, it, "a status of "+subject); ok {
			out = append(out, s)
		}
	}
	return out
}

// derivedStatus reads a derived status: a list of entries, each with status and when, where
// when is exists: <file> or tasks-done: <file>. It is never used together with lifecycle.
// bondstone: REQ-CFG-017
func (l *loader) derivedStatus(t *Type, key, n *yamlx.Node) {
	where := "derived-status of " + t.describe()
	if t.Traits.Lifecycle != nil || (t.hasStatuses && !t.statusesKnown) {
		l.sink.Invalid(key.Place, diag.ProblemOneOfTwo,
			"the type %s has both lifecycle and derived-status; expected one of them only", t.Name)
	}
	items, ok := l.r.List(n, where, "entries with status and when")
	own := t.Traits.Lifecycle == nil && !t.hasStatuses
	t.hasStatuses = true
	if !ok {
		if own {
			t.statusesKnown = false
		}
		return
	}
	for i, it := range items {
		ew := fmt.Sprintf("entry %d of %s", i+1, where)
		m, _ := l.r.Map(it, ew, []string{"status", "when"}, []string{"status", "when"})
		if m == nil {
			if own {
				t.statusesKnown = false
			}
			continue
		}
		d := Derived{}
		if v := m.Get("status"); v != nil {
			d.Status, _ = l.name(v, "status")
		}
		if v := m.Get("when"); v != nil {
			wm, _ := l.r.Map(v, yamlx.In("when", ew), []string{"exists", "tasks-done"}, nil)
			switch {
			case wm == nil:
			case wm.Has("exists") && wm.Has("tasks-done"):
				l.sink.Invalid(wm.Key("tasks-done").Place, diag.ProblemOneOfTwo,
					"%s has both exists and tasks-done; expected one of them only", yamlx.In("when", ew))
			case wm.Has("exists"):
				if p, ok := l.path(wm.Get("exists"), yamlx.In("exists", "when of "+ew)); ok {
					d.Exists = &p
				}
			case wm.Has("tasks-done"):
				if p, ok := l.path(wm.Get("tasks-done"), yamlx.In("tasks-done", "when of "+ew)); ok {
					d.TasksDone = &p
				}
			case len(wm.Node.Pairs) == 0:
				l.sink.Invalid(v.Place, diag.ProblemMissingKey, "%s is empty; expected exists or tasks-done", yamlx.In("when", ew))
			}
		}
		t.Traits.DerivedStatus = append(t.Traits.DerivedStatus, d)
		if own && d.Status != "" && !contains(t.Statuses, d.Status) {
			t.Statuses = append(t.Statuses, d.Status)
		}
	}
}
