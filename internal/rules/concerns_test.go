package rules

import (
	"testing"

	"github.com/bondstone/bondstone/internal/config"
)

// Concerns: the keys that a type settles are judged, every other key is possible, and all, any
// and not combine them in three values.
func TestConcerns(t *testing.T) {
	adr := &config.Type{Name: "adr", Statuses: []string{"proposed", "accepted"}, Traits: config.Traits{Owned: true}}
	note := &config.Type{Name: "note"}
	m := &config.Model{RoleHolders: map[string][]*config.Type{"decision": {adr}}}
	ref := func(ts ...*config.Type) []*config.NameRef {
		var out []*config.NameRef
		for _, t := range ts {
			out = append(out, &config.NameRef{Resolved: []*config.Type{t}})
		}
		return out
	}
	node := func(s *config.Selector) *config.Rule { return &config.Rule{Kind: "node", Select: s} }
	for _, c := range []struct {
		name string
		rule *config.Rule
		want bool
	}{
		{"type, true", node(&config.Selector{TypeRefs: ref(adr)}), true},
		{"type, false", node(&config.Selector{TypeRefs: ref(note)}), false},
		{"role, true", node(&config.Selector{Role: []string{"decision"}}), true},
		{"role, false", node(&config.Selector{Role: []string{"change"}}), false},
		{"trait, true", node(&config.Selector{Trait: []string{"owned"}}), true},
		{"trait, false", node(&config.Selector{Trait: []string{"indexed"}}), false},
		{"status, possible", node(&config.Selector{Status: []string{"accepted"}}), true},
		{"status, false", node(&config.Selector{Status: []string{"done"}}), false},
		{"another key is possible", node(&config.Selector{Fields: map[string][]string{"owner": {"kim"}}}), true},
		{"finished is possible", node(&config.Selector{Finished: new(bool)}), true},
		{"a selector without keys", node(&config.Selector{}), true},
		{"no selector", node(nil), true},
		{"not of a possible one stays possible", node(&config.Selector{Not: &config.Selector{Tagged: new(bool)}}), true},
		{"not of a true one", node(&config.Selector{Not: &config.Selector{TypeRefs: ref(adr)}}), false},
		{"not of a false one", node(&config.Selector{Not: &config.Selector{TypeRefs: ref(note)}}), true},
		{"all with a false one", node(&config.Selector{All: []*config.Selector{{TypeRefs: ref(adr)}, {TypeRefs: ref(note)}}}), false},
		{"all with a true and a possible one", node(&config.Selector{All: []*config.Selector{{TypeRefs: ref(adr)}, {Status: []string{"done"}, AnyWritten: false}}}), false},
		{"any with a false and a possible one", node(&config.Selector{AnyWritten: true, Any: []*config.Selector{{TypeRefs: ref(note)}, {Tagged: new(bool)}}}), true},
		{"any of an empty list", node(&config.Selector{AnyWritten: true}), false},
		{"any, all and not mixed", node(&config.Selector{AnyWritten: true, Any: []*config.Selector{
			{Not: &config.Selector{AnyWritten: true, Any: []*config.Selector{{TypeRefs: ref(adr)}}}},
			{All: []*config.Selector{{TypeRefs: ref(note)}}},
		}}), false},
		{"a diff rule by its nodes trigger", &config.Rule{Kind: "diff", On: []config.Trigger{{Nodes: &config.Selector{TypeRefs: ref(adr)}}}}, true},
		{"a diff rule whose trigger names another type", &config.Rule{Kind: "diff", On: []config.Trigger{{Nodes: &config.Selector{TypeRefs: ref(note)}}}}, false},
		{"a diff rule with no nodes trigger", &config.Rule{Kind: "diff", On: []config.Trigger{{Code: true}}}, false},
		{"an existence rule by its type", &config.Rule{Kind: "exists", Require: []config.Requirement{{Asks: "document", Type: &config.NameRef{Resolved: []*config.Type{adr}}}}}, true},
		{"an existence rule of another type", &config.Rule{Kind: "exists", Require: []config.Requirement{{Asks: "document", Type: &config.NameRef{Resolved: []*config.Type{note}}}}}, false},
		{"an existence rule without a type", &config.Rule{Kind: "exists", Require: []config.Requirement{{Asks: "document"}}}, false},
	} {
		if got := Concerns(m, c.rule, adr); got != c.want {
			t.Errorf("%s: Concerns is %v, want %v", c.name, got, c.want)
		}
	}
}
