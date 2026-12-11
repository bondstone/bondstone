package cli

import (
	"slices"
	"sort"

	"github.com/bondstone/bondstone/internal/config"
	"github.com/bondstone/bondstone/internal/diag"
	"github.com/bondstone/bondstone/internal/documents"
	"github.com/bondstone/bondstone/internal/editing"
)

const waiveName = "waive"

// runWaive runs bondstone waive <rule>: it adds a waiver to the profile. It changes no view.
// bondstone: CMD-waive
func runWaive(e *env) *diag.Report {
	return edit(e, waiveName, func(m *config.Model, g *documents.Graph) (*editing.Plan, *editing.Refusal) {
		rule, no := ruleToWaive(m, e.opts.names[0])
		if no != nil {
			return nil, no
		}
		return editing.Waive(e.repo, m, g, editing.WaiveArgs{Rule: rule, Node: e.opts.node, File: e.opts.file,
			All: e.opts.all, Until: e.opts.until, Reason: e.opts.reason, Date: e.opts.date})
	}, false)
}

// ruleToWaive gives the full name of the rule or built-in check that a name names, as explain
// finds it, or refuses a name that names none, naming the closest ones, or more than one.
func ruleToWaive(m *config.Model, name string) (string, *editing.Refusal) {
	var found []string
	for _, t := range lookUp(m, name) {
		if t.what != "type" {
			found = append(found, t.name)
		}
	}
	switch len(found) {
	case 1:
		return found[0], nil
	case 0:
		types := map[string]bool{}
		for _, t := range m.Types() {
			types[typeName(m, t)] = true
		}
		close := slices.DeleteFunc(refuseUnknown(m, name).Names, func(n string) bool { return types[n] })
		what := "nothing is close"
		switch len(close) {
		case 0:
		case 1:
			what = "the closest is " + close[0]
		default:
			what = "the closest are " + andWords(close)
		}
		return "", &editing.Refusal{Message: "no rule or built-in check is named " + name + "; " + what,
			Hint: "Give a rule by its full name; bondstone rules lists them."}
	}
	sort.Strings(found)
	return "", &editing.Refusal{Message: name + " names the rules " + andWords(found), Hint: "Give it by its full name."}
}
