package documents

import (
	"fmt"
	"slices"
	"strings"

	"github.com/bondstone/bondstone/internal/config"
	"github.com/bondstone/bondstone/internal/diag"
)

// supersession checks the replacements of each supersedable type: single chains, with the
// right statuses.
// bondstone: REQ-DOC-012
func (c *checker) supersession() {
	for _, t := range c.documentTypes() {
		s := t.Traits.Supersedable
		if s == nil || s.Link == nil {
			continue
		}
		link := t.Pack.Links[strings.TrimPrefix(s.Link.Text, t.Pack.Name+"/")]
		var nodes []*Node
		for _, n := range c.graph.Nodes {
			if n.Type == t {
				nodes = append(nodes, n)
			}
		}
		// replaces holds what each node replaces, with the places that name it, and
		// successors the reverse. A target that is broken, ambiguous, itself or of another
		// type is reported elsewhere.
		replaces := map[*Node][]replacement{}
		successors := map[*Node][]*Node{}
		for _, n := range nodes {
			for _, use := range n.Links {
				if use.Link != link {
					continue
				}
				for _, target := range use.Targets {
					old := c.graph.ByID[target.ID]
					if len(old) != 1 || old[0] == n || old[0].Type != t {
						continue
					}
					replaces[n] = append(replaces[n], replacement{old[0], target})
					successors[old[0]] = append(successors[old[0]], n)
				}
			}
		}
		for _, n := range nodes {
			c.replaced(n, s, link.Name, successors[n])
			if len(replaces[n]) > 0 && n.StatusKnown && n.Status != s.Status && t.IsFinal(n.Status) {
				c.report(finding{rule: diag.SupersessionFinal, at: n.StatusPlace, node: n,
					hint: fmt.Sprintf("Remove %s from %s; a document in the status %s replaces nothing.", link.Name, n.name(), n.Status)},
					"%s replaces %s, but its status %s is final", n.name(), and(targetsOf(replaces[n])), n.Status)
			}
		}
		c.cycles(nodes, replaces, link.Name)
	}
}

// replaced checks a document against those that replace it.
// bondstone: REQ-DOC-012
func (c *checker) replaced(n *Node, s *config.Supersedable, link string, successors []*Node) {
	var names []string
	for _, successor := range successors {
		names = append(names, successor.name())
	}
	slices.Sort(names)
	if len(names) > 1 {
		c.report(finding{rule: diag.SupersessionMultiple, at: n.IDPlace, node: n,
			hint: fmt.Sprintf("Keep %s: %s in one successor only; a later one replaces that successor.", link, n.name())},
			"%s is replaced by %s", n.name(), and(names))
	}
	if !n.StatusKnown {
		return
	}
	switch {
	case len(names) > 0 && n.Status != s.Status:
		has := "its status is " + n.Status
		if n.Status == "" {
			has = "it has no status"
		}
		c.report(finding{rule: diag.SupersessionStatus, at: n.StatusPlace, node: n, fix: statusFix(n, s.Status),
			hint: fmt.Sprintf("Give %s the status %s, or remove %s from %s.", n.name(), s.Status, n.name(), link)},
			"%s is replaced by %s, but %s, not %s", n.name(), and(names), has, s.Status)
	case len(names) == 0 && n.Status == s.Status:
		c.report(finding{rule: diag.SupersessionDangling, at: n.StatusPlace, node: n,
			hint: fmt.Sprintf("Name %s under %s in the document that replaces it.", n.name(), link)},
			"%s is %s, but no document names it under %s", n.name(), s.Status, link)
	}
}

// statusFix gives the command that gives a replaced document the status of a replaced one,
// where its lifecycle allows the step and its status may still change; else nil.
// bondstone: REQ-DOC-012
func statusFix(n *Node, to string) []string {
	const command = "bondstone status"
	lc, im := n.Type.Traits.Lifecycle, n.Type.Traits.Immutable
	switch {
	case !config.HasCommand(command), lc == nil, !lc.Allows(n.Status, to):
		return nil
	case im != nil && slices.Contains(im.Statuses, n.Status) && !slices.Contains(im.Fields, "status"):
		return nil
	}
	return append(strings.Fields(command), n.ID, to)
}

// replacement is one document that a node replaces, with where the node says so.
type replacement struct {
	old *Node
	by  Target
}

func targetsOf(r []replacement) []string {
	var out []string
	for _, one := range r {
		out = append(out, one.by.ID)
	}
	return out
}

// cycles reports every document of a cycle of replacements: the strongly connected
// components of more than one node, found with Tarjan's algorithm.
// bondstone: REQ-DOC-012
func (c *checker) cycles(nodes []*Node, replaces map[*Node][]replacement, link string) {
	index, low := map[*Node]int{}, map[*Node]int{}
	var stack []*Node
	onStack := map[*Node]bool{}
	var visit func(n *Node)
	visit = func(n *Node) {
		index[n] = len(index) + 1
		low[n] = index[n]
		stack = append(stack, n)
		onStack[n] = true
		for _, r := range replaces[n] {
			switch {
			case index[r.old] == 0:
				visit(r.old)
				low[n] = min(low[n], low[r.old])
			case onStack[r.old]:
				low[n] = min(low[n], index[r.old])
			}
		}
		if low[n] != index[n] {
			return
		}
		i := slices.Index(stack, n)
		component := stack[i:]
		stack = stack[:i]
		in := map[*Node]bool{}
		var names []string
		for _, m := range component {
			onStack[m] = false
			in[m] = true
			names = append(names, m.name())
		}
		if len(component) < 2 {
			return
		}
		slices.Sort(names)
		for _, m := range component {
			next := replaces[m][slices.IndexFunc(replaces[m], func(r replacement) bool { return in[r.old] })]
			c.report(finding{rule: diag.SupersessionCycle, at: next.by.Place, node: m,
				hint: fmt.Sprintf("Remove one of the links under %s, so that the replacements form a chain.", link)},
				"%s is in a cycle of replacements: %s", m.name(), strings.Join(names, ", "))
		}
	}
	for _, n := range nodes {
		if index[n] == 0 {
			visit(n)
		}
	}
}
