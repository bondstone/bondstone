package documents

import (
	"fmt"
	"slices"
	"strings"

	"github.com/bondstone/bondstone/internal/config"
	"github.com/bondstone/bondstone/internal/diag"
	"github.com/bondstone/bondstone/internal/yamlx"
)

// linksNamed gives the links from a type that a key names, by short or qualified name.
func (c *checker) linksNamed(t *config.Type, key string) []*config.Link {
	var out []*config.Link
	for _, lk := range c.model.LinksFrom(t) {
		if lk.Name == key || lk.QualifiedName() == key {
			out = append(out, lk)
		}
	}
	return out
}

func (c *checker) isLink(t *config.Type, key string) bool { return len(c.linksNamed(t, key)) > 0 }

// linkName names a link as a node of a type may write it: short, unless that is ambiguous.
func (c *checker) linkName(t *config.Type, lk *config.Link) string {
	if len(c.linksNamed(t, lk.Name)) > 1 {
		return lk.QualifiedName()
	}
	return lk.Name
}

// links reads the links of every node and checks their targets and how many there are.
// bondstone: REQ-DOC-011
func (c *checker) links() {
	for _, n := range c.graph.Nodes {
		// unread holds the links whose targets are not known, so that nothing follows from
		// that in how many there are.
		unread := map[*config.Link]bool{}
		named := map[*config.Link]map[string]bool{}
		for _, p := range n.written {
			key := p.Key.Text
			links := c.linksNamed(n.Type, key)
			if len(links) > 1 {
				var names []string
				for _, lk := range links {
					unread[lk] = true
					names = append(names, lk.QualifiedName())
				}
				c.report(finding{rule: diag.LinkAmbiguous, at: p.Key.Place, node: n, detail: key,
					hint: fmt.Sprintf("Write the link with its component, as %s.", strings.Join(names, " or "))},
					"%s of %s is ambiguous between %s", key, n.name(), and(names))
				continue
			}
			lk := links[0]
			if named[lk] == nil {
				named[lk] = map[string]bool{}
			}
			use := &LinkUse{Link: lk, Name: key, Key: p.Key.Place}
			if !c.targets(n, key, p.Value, use, named[lk]) {
				unread[lk] = true
			}
			n.Links = append(n.Links, use)
			for _, target := range use.Targets {
				c.target(n, key, lk, target)
			}
		}
		for _, lk := range c.model.LinksFrom(n.Type) {
			if !unread[lk] {
				c.count(n, lk, len(named[lk]))
			}
		}
	}
}

// targets reads the ids under a link: one id or a list of ids, none of them twice. It gives
// false when the value is none of these.
// bondstone: REQ-DOC-011
func (c *checker) targets(n *Node, key string, v *yamlx.Node, use *LinkUse, named map[string]bool) bool {
	values := []*yamlx.Node{v}
	switch v.Kind {
	case yamlx.Null:
		return true
	case yamlx.Sequence:
		values = v.Items
	}
	ok := true
	for _, one := range values {
		f := finding{rule: diag.FieldInvalid, at: one.Place, node: n, detail: key,
			hint: fmt.Sprintf("Write under %s one id, or a list of ids such as [A, B].", key)}
		switch {
		case one.Kind != yamlx.Scalar || strings.TrimSpace(one.Text) == "":
			c.report(f, "the link %q of %s holds %s; expected an id or a list of ids", key, n.name(), found(one))
			ok = false
		case named[one.Text]:
			f.hint = fmt.Sprintf("Remove the second %s.", one.Text)
			c.report(f, "%s of %s names %s twice", key, n.name(), one.Text)
		default:
			named[one.Text] = true
			use.Targets = append(use.Targets, Target{ID: one.Text, Place: one.Place})
		}
	}
	return ok
}

// target checks one target: that it is a node, not the node itself, and of a type that the
// link goes to.
// bondstone: REQ-DOC-011
func (c *checker) target(n *Node, key string, lk *config.Link, t Target) {
	f := finding{at: t.Place, node: n, detail: t.ID}
	nodes := c.graph.ByID[t.ID]
	switch {
	case len(nodes) == 0:
		// An id of a document that is not loaded is not missing.
		// bondstone: REQ-DOC-014
		if c.graph.Known[t.ID] {
			return
		}
		f.rule = diag.LinkBroken
		f.hint = fmt.Sprintf("Write the id of an existing %s under %s, or remove %s.", c.ends(lk.To), key, t.ID)
		if strings.Contains(t.ID, "/") || strings.HasSuffix(t.ID, ".md") {
			f.hint = fmt.Sprintf("Write the id of the document under %s instead of a path.", key)
			if id := c.idAt(t.ID); id != "" {
				f.hint = fmt.Sprintf("Write the id %s under %s instead of a path.", id, key)
			}
		}
		c.report(f, "%s of %s names %s, which is no node", key, n.name(), t.ID)
	case len(nodes) > 1:
		// id.duplicate says what is wrong with such a target.
	case nodes[0] == n:
		f.rule = diag.LinkSelf
		f.hint = fmt.Sprintf("Remove %s from %s.", t.ID, key)
		c.report(f, "%s of %s names %s itself", key, n.name(), t.ID)
	case !c.model.Allows(lk.To, nodes[0].Type):
		f.rule = diag.LinkTargetType
		f.hint = fmt.Sprintf("Name under %s a node of %s, or remove %s.", key, c.ends(lk.To), t.ID)
		c.report(f, "%s of %s names %s, of the type %s; %s goes to %s",
			key, n.name(), t.ID, c.typeName(nodes[0].Type), key, c.ends(lk.To))
	}
}

// idAt gives the id of the document at a path, or "".
func (c *checker) idAt(path string) string {
	for _, d := range c.graph.Documents {
		if d.Path == strings.TrimPrefix(path, "./") {
			return d.Node.ID
		}
	}
	return ""
}

// ends names the ends of a link for messages.
func (c *checker) ends(ends []*config.Endpoint) string {
	var out []string
	for _, e := range ends {
		if e.Type == nil {
			out = append(out, "a type with the role "+e.Role)
			continue
		}
		out = append(out, c.typeNames(e.Type.Resolved)...)
	}
	return strings.Join(out, " or ")
}

// count checks how many distinct targets a node names under a link from its type.
// bondstone: REQ-DOC-011
func (c *checker) count(n *Node, lk *config.Link, targets int) {
	var allows string
	switch {
	case lk.Min != nil && targets < *lk.Min:
		allows = fmt.Sprintf("at least %d", *lk.Min)
	case lk.Max != nil && targets > *lk.Max:
		allows = fmt.Sprintf("at most %d", *lk.Max)
	default:
		return
	}
	name, at := c.linkName(n.Type, lk), n.place()
	if i := slices.IndexFunc(n.Links, func(u *LinkUse) bool { return u.Link == lk }); i >= 0 {
		at = n.Links[i].Key
	}
	c.report(finding{rule: diag.LinkCount, at: at, node: n, detail: name,
		hint: fmt.Sprintf("Name %s under %s of %s.", plural(allows, "node"), name, n.name())},
		"%s of %s names %s; %s allows %s", name, n.name(), plural(fmt.Sprint(targets), "target"), name, allows)
}

// plural writes a count, such as "at most 1", with its noun.
func plural(count, noun string) string {
	if count == "1" || strings.HasSuffix(count, " 1") {
		return count + " " + noun
	}
	return count + " " + noun + "s"
}
