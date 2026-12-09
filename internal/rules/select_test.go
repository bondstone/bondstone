package rules

import (
	"testing"

	"github.com/bondstone/bondstone/internal/config"
	"github.com/bondstone/bondstone/internal/documents"
	"github.com/bondstone/bondstone/internal/yamlx"
)

func scalar(s string) *yamlx.Node { return &yamlx.Node{Kind: yamlx.Scalar, Text: s} }

func list(items ...string) *yamlx.Node {
	n := &yamlx.Node{Kind: yamlx.Sequence}
	for _, it := range items {
		n.Items = append(n.Items, scalar(it))
	}
	return n
}

func sel(f func(*config.Selector)) *config.Selector {
	s := &config.Selector{}
	f(s)
	return s
}

func truth(b bool) *bool { return &b }

// Match: each key of a selector alone, and the keys together, all, any and not.
func TestMatch(t *testing.T) {
	adr := &config.Type{Name: "adr", Statuses: []string{"proposed", "accepted"},
		Fields: map[string]*config.Field{
			"due": {Name: "due", Type: "date"}, "urgent": {Name: "urgent", Type: "boolean"},
			"count": {Name: "count", Type: "integer"}, "tags": {Name: "tags", Type: "text", Many: true},
		},
		Traits: config.Traits{Owned: true, Finished: []string{"accepted"}}}
	note := &config.Type{Name: "note", Fields: map[string]*config.Field{}}
	m := &config.Model{RoleHolders: map[string][]*config.Type{"decision": {adr}}}
	n := &documents.Node{ID: "ADR-001", Title: "A title", Owner: "kim", Status: "accepted", Type: adr,
		Fields: map[string]*yamlx.Node{
			"due": scalar("2027-01-31"), "urgent": scalar("true"), "count": scalar("007"), "tags": list("ui", "billing"),
		}}
	bare := &documents.Node{ID: "NOTE-1", Type: note, Fields: map[string]*yamlx.Node{}}
	tagged := map[string]bool{"ADR-001": true}
	typeRef := func(ts ...*config.Type) []*config.NameRef {
		var out []*config.NameRef
		for _, t := range ts {
			out = append(out, &config.NameRef{Resolved: []*config.Type{t}})
		}
		return out
	}
	for _, c := range []struct {
		name string
		sel  *config.Selector
		node *documents.Node
		want bool
	}{
		{"an empty selector", &config.Selector{}, n, true},
		{"no selector", nil, bare, true},
		{"type", sel(func(s *config.Selector) { s.TypeRefs = typeRef(adr) }), n, true},
		{"another type", sel(func(s *config.Selector) { s.TypeRefs = typeRef(note) }), n, false},
		{"a list of types", sel(func(s *config.Selector) { s.TypeRefs = typeRef(note, adr) }), n, true},
		{"role", sel(func(s *config.Selector) { s.Role = []string{"decision"} }), n, true},
		{"a role that the type lacks", sel(func(s *config.Selector) { s.Role = []string{"decision"} }), bare, false},
		{"trait", sel(func(s *config.Selector) { s.Trait = []string{"owned"} }), n, true},
		{"a trait that the type lacks", sel(func(s *config.Selector) { s.Trait = []string{"indexed"} }), n, false},
		{"status", sel(func(s *config.Selector) { s.Status = []string{"accepted"} }), n, true},
		{"another status", sel(func(s *config.Selector) { s.Status = []string{"proposed"} }), n, false},
		{"a node without a status", sel(func(s *config.Selector) { s.Status = []string{"accepted"} }), bare, false},
		{"finished", sel(func(s *config.Selector) { s.Finished = truth(true) }), n, true},
		{"finished false of a finished node", sel(func(s *config.Selector) { s.Finished = truth(false) }), n, false},
		{"finished of a type without the trait", sel(func(s *config.Selector) { s.Finished = truth(true) }), bare, false},
		{"not finished of a type without the trait", sel(func(s *config.Selector) { s.Finished = truth(false) }), bare, true},
		{"tagged", sel(func(s *config.Selector) { s.Tagged = truth(true) }), n, true},
		{"not tagged", sel(func(s *config.Selector) { s.Tagged = truth(false) }), bare, true},
		{"a date as the field reads it", sel(func(s *config.Selector) { s.Fields = map[string][]string{"due": {"2027-01-31"}} }), n, true},
		{"a boolean by its truth", sel(func(s *config.Selector) { s.Fields = map[string][]string{"urgent": {"true"}} }), n, true},
		{"an integer by its value", sel(func(s *config.Selector) { s.Fields = map[string][]string{"count": {"7"}} }), n, true},
		{"a field that holds a list", sel(func(s *config.Selector) { s.Fields = map[string][]string{"tags": {"billing"}} }), n, true},
		{"a value of a list that the field lacks", sel(func(s *config.Selector) { s.Fields = map[string][]string{"tags": {"search"}} }), n, false},
		{"a field not set", sel(func(s *config.Selector) { s.Fields = map[string][]string{"due": {"2027-01-31"}} }), bare, false},
		{"id as text", sel(func(s *config.Selector) { s.Fields = map[string][]string{"id": {"ADR-001"}} }), n, true},
		{"title as text", sel(func(s *config.Selector) { s.Fields = map[string][]string{"title": {"A title"}} }), n, true},
		{"status as text", sel(func(s *config.Selector) { s.Fields = map[string][]string{"status": {"accepted", "proposed"}} }), n, true},
		{"owner as text", sel(func(s *config.Selector) { s.Fields = map[string][]string{"owner": {"sam"}} }), n, false},
		{"all of an empty list", sel(func(s *config.Selector) {}), n, true},
		{"all with one that fails", sel(func(s *config.Selector) {
			s.All = []*config.Selector{{Status: []string{"accepted"}}, {Status: []string{"proposed"}}}
		}), n, false},
		{"any of an empty list", sel(func(s *config.Selector) { s.AnyWritten = true }), n, false},
		{"any with one that holds", sel(func(s *config.Selector) {
			s.AnyWritten = true
			s.Any = []*config.Selector{{Status: []string{"proposed"}}, {Status: []string{"accepted"}}}
		}), n, true},
		{"not", sel(func(s *config.Selector) { s.Not = &config.Selector{Status: []string{"proposed"}} }), n, true},
		{"not of an empty selector", sel(func(s *config.Selector) { s.Not = &config.Selector{} }), n, false},
		{"not nested in any in all", sel(func(s *config.Selector) {
			s.All = []*config.Selector{{
				AnyWritten: true,
				Any:        []*config.Selector{{Not: &config.Selector{Status: []string{"proposed"}}}, {Tagged: truth(false)}},
			}}
		}), n, true},
		{"the keys of one map together", sel(func(s *config.Selector) {
			s.TypeRefs = typeRef(adr)
			s.Status = []string{"accepted"}
			s.Fields = map[string][]string{"owner": {"sam"}}
		}), n, false},
	} {
		if got := Match(m, tagged, c.sel, c.node); got != c.want {
			t.Errorf("%s: Match is %v, want %v", c.name, got, c.want)
		}
	}
}
