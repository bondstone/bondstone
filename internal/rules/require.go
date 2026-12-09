package rules

import (
	"fmt"
	"strings"

	"github.com/bondstone/bondstone/internal/config"
	"github.com/bondstone/bondstone/internal/documents"
	"github.com/bondstone/bondstone/internal/text"
)

// inverse gives, for each node and link, the nodes that name it under that link: the sources of
// an inverse. It is built once per check.
type inverse map[*documents.Node]map[*config.Link][]*documents.Node

// buildInverse indexes the sources of every link of the graph, each source once.
// bondstone: REQ-RUL-007, REQ-RUL-008
func buildInverse(g *documents.Graph) inverse {
	inv := inverse{}
	for _, src := range g.Nodes {
		for _, use := range src.Links {
			for _, t := range use.Targets {
				for _, target := range g.ByID[t.ID] {
					byLink := inv[target]
					if byLink == nil {
						byLink = map[*config.Link][]*documents.Node{}
						inv[target] = byLink
					}
					if l := byLink[use.Link]; len(l) == 0 || l[len(l)-1] != src {
						byLink[use.Link] = append(l, src)
					}
				}
			}
		}
	}
	return inv
}

// linked is a node on the other end of a link: a target of the node, or a source when the
// requirement names an inverse.
type linked struct {
	node    *documents.Node
	at      text.Place // where the target's id is written, for a target
	inverse bool
}

// linkedTo gives the distinct existing targets of a node under the links a name resolved to,
// and the distinct sources under the inverses it resolved to, each node once.
// bondstone: REQ-RUL-007, REQ-RUL-008
func (e *evaluator) linkedTo(n *documents.Node, ref *config.LinkRef) []linked {
	var out []linked
	seen := map[*documents.Node]bool{}
	for _, use := range n.Links {
		if !containsLink(ref.Links, use.Link) {
			continue
		}
		for _, t := range use.Targets {
			for _, target := range e.g.ByID[t.ID] {
				if !seen[target] {
					seen[target] = true
					out = append(out, linked{node: target, at: t.Place})
				}
			}
		}
	}
	for _, lk := range ref.Inverses {
		for _, src := range e.inv[n][lk] {
			if !seen[src] {
				seen[src] = true
				out = append(out, linked{node: src, inverse: true})
			}
		}
	}
	return out
}

func containsLink(list []*config.Link, l *config.Link) bool {
	for _, x := range list {
		if x == l {
			return true
		}
	}
	return false
}

// subject names a node as a message starts: with its status when it has one.
func subject(n *documents.Node) string {
	if n.Status != "" {
		return fmt.Sprintf("%s is %s and", n.ID, n.Status)
	}
	return n.ID
}

// nodeAt gives where a violation of a node lies: its document without a line, or its heading
// when it is an item.
func nodeAt(n *documents.Node) text.Place {
	if n.Item {
		return n.Heading
	}
	return text.FileOnly(n.Document.Path)
}

// ofNode starts a violation on a node: its place, its values and the id it lies on.
func ofNode(rule *config.Rule, n *documents.Node, message string, detail *string) violation {
	return violation{rule: rule, node: n, file: n.Document.Path, at: nodeAt(n), detail: detail,
		values: baseValues(n), message: message}
}

func detailOf(s string) *string { return &s }

// require checks one requirement of a node rule on a node, and gives each violation. The switch
// only sends a requirement to the function that does what it asks.
func (e *evaluator) require(rule *config.Rule, req *config.Requirement, n *documents.Node) []violation {
	switch req.Asks {
	case "link":
		return e.requireLink(rule, req, n)
	case "field":
		return requireField(rule, req, n)
	case "section":
		return requireSection(rule, req, n)
	case "text":
		return requireText(rule, req, n)
	case "items":
		return e.requireItems(rule, req, n)
	case "document":
		return e.requireDocument(rule, req, n)
	case "tagged":
		return e.requireTagged(rule, req, n)
	case "file":
		return e.requireFile(rule, req, n)
	case "any":
		return e.requireAny(rule, req, n)
	}
	return nil
}

// requireLink checks that every target matches, or counts the targets that do.
func (e *evaluator) requireLink(rule *config.Rule, req *config.Requirement, n *documents.Node) []violation {
	if req.Link == nil {
		return nil
	}
	if req.All != nil {
		return e.requireLinkAll(rule, req, n)
	}
	return e.requireLinkCount(rule, req, n)
}

// requireLinkAll breaks once for each target, or each source of an inverse, that exists and
// does not match the selector, with its id as the detail.
// bondstone: REQ-RUL-007
func (e *evaluator) requireLinkAll(rule *config.Rule, req *config.Requirement, n *documents.Node) []violation {
	var out []violation
	for _, l := range e.linkedTo(n, req.Link) {
		if e.match(req.All, l.node) {
			continue
		}
		var v violation
		if l.inverse {
			v = ofNode(rule, n, fmt.Sprintf("%s of %s holds %s, which does not match %s", req.Link.Text, n.ID, l.node.ID, req.All.Written), detailOf(l.node.ID))
		} else {
			v = ofNode(rule, n, fmt.Sprintf("%s of %s names %s, which does not match %s", req.Link.Text, n.ID, l.node.ID, req.All.Written), detailOf(l.node.ID))
			v.at = l.at
		}
		v.values["link"], v.values["target"] = req.Link.Text, l.node.ID
		out = append(out, v)
	}
	return out
}

// requireLinkCount counts the distinct targets, or sources, that exist and match where, and
// breaks when there are too few or too many.
// bondstone: REQ-RUL-008
func (e *evaluator) requireLinkCount(rule *config.Rule, req *config.Requirement, n *documents.Node) []violation {
	count := 0
	for _, l := range e.linkedTo(n, req.Link) {
		if req.Where == nil || e.match(req.Where, l.node) {
			count++
		}
	}
	expected, broken := bounds(req, count)
	if !broken {
		return nil
	}
	of := ""
	if req.Where != nil {
		of = " that match " + req.Where.Written
	}
	v := ofNode(rule, n, fmt.Sprintf("%s has %d %s links%s; expected %s", subject(n), count, req.Link.Text, of, expected), detailOf(req.Link.Text))
	v.values["link"] = req.Link.Text
	return []violation{v}
}

// bounds says whether a count breaks the min and max of a requirement, and what it expected.
func bounds(req *config.Requirement, count int) (string, bool) {
	below, above := count < req.Min, req.Max >= 0 && count > req.Max
	switch {
	case !below && !above:
		return "", false
	case req.Min > 0 && req.Max >= 0:
		return fmt.Sprintf("from %d to %d", req.Min, req.Max), true
	case below:
		return fmt.Sprintf("at least %d", req.Min), true
	}
	return fmt.Sprintf("at most %d", req.Max), true
}

// requireField breaks, with the field as the detail, unless the node sets the field.
// bondstone: REQ-RUL-009
func requireField(rule *config.Rule, req *config.Requirement, n *documents.Node) []violation {
	if sets(n, req.Field) {
		return nil
	}
	v := ofNode(rule, n, fmt.Sprintf("%s does not set the field %q", subject(n), req.Field), detailOf(req.Field))
	v.values["field"] = req.Field
	return []violation{v}
}

// sets tells whether a node sets a field: it writes it with a value, whether its type allows
// that value or not.
func sets(n *documents.Node, field string) bool {
	switch field {
	case "id":
		return n.ID != ""
	case "type":
		return true
	case "status":
		return n.Status != "" || n.Set["status"]
	case "title":
		return n.Title != "" || n.Set["title"]
	case "owner":
		return n.Owner != "" || n.Set["owner"]
	}
	return n.Set[field]
}

// requireSection breaks, with the section as the detail, unless the node has the section and
// it holds more than blank lines.
// bondstone: REQ-RUL-010
func requireSection(rule *config.Rule, req *config.Requirement, n *documents.Node) []violation {
	body, found := n.Section(req.Section)
	var message string
	switch {
	case !found:
		message = fmt.Sprintf("%s has no section %q", subject(n), req.Section)
	case strings.TrimSpace(body) == "":
		message = fmt.Sprintf("%s has a section %q that holds only blank lines", subject(n), req.Section)
	default:
		return nil
	}
	v := ofNode(rule, n, message, detailOf(req.Section))
	v.values["section"] = req.Section
	return []violation{v}
}

// quoted writes a pattern in single quotes, a quote in it doubled.
func quoted(p string) string { return "'" + strings.ReplaceAll(p, "'", "''") + "'" }

// requireText breaks unless the pattern matches somewhere in the node's text, or in its
// section, which breaks when the node has none.
// bondstone: REQ-RUL-011
func requireText(rule *config.Rule, req *config.Requirement, n *documents.Node) []violation {
	if req.Text == nil {
		return nil
	}
	if req.Section == "" {
		if req.Text.MatchString(n.Text()) {
			return nil
		}
		return []violation{ofNode(rule, n, fmt.Sprintf("%s has no text that matches %s", subject(n), quoted(req.TextSrc)), nil)}
	}
	body, found := n.Section(req.Section)
	var message string
	switch {
	case !found:
		message = fmt.Sprintf("%s has no section %q", subject(n), req.Section)
	case !req.Text.MatchString(body):
		message = fmt.Sprintf("%s has no text in its section %q that matches %s", subject(n), req.Section, quoted(req.TextSrc))
	default:
		return nil
	}
	v := ofNode(rule, n, message, detailOf(req.Section))
	v.values["section"] = req.Section
	return []violation{v}
}

// requireItems counts the items of the item type in the node that match where, and breaks when
// there are too few or too many.
// bondstone: REQ-RUL-012
func (e *evaluator) requireItems(rule *config.Rule, req *config.Requirement, n *documents.Node) []violation {
	if req.Items == nil || len(req.Items.Resolved) != 1 {
		return nil
	}
	count := 0
	for _, it := range n.Document.Items {
		if n.Item || it.Type != req.Items.Resolved[0] {
			continue
		}
		if req.Where == nil || e.match(req.Where, it) {
			count++
		}
	}
	expected, broken := bounds(req, count)
	if !broken {
		return nil
	}
	of := ""
	if req.Where != nil {
		of = " that match " + req.Where.Written
	}
	return []violation{ofNode(rule, n, fmt.Sprintf("%s has %d %s items%s; expected %s", subject(n), count, req.Items.Text, of, expected), detailOf(req.Items.Text))}
}

// requireDocument breaks, with no detail, on an item whose document does not match.
// bondstone: REQ-RUL-013
func (e *evaluator) requireDocument(rule *config.Rule, req *config.Requirement, n *documents.Node) []violation {
	if !n.Item || req.Document == nil || e.match(req.Document, n.Document.Node) {
		return nil
	}
	return []violation{ofNode(rule, n, fmt.Sprintf("%s lies in %s, which does not match %s", subject(n), n.Document.Node.ID, req.Document.Written), nil)}
}

// requireTagged breaks, with no detail, when the node is tagged and must not be, or is not and
// must be.
// bondstone: REQ-RUL-014
func (e *evaluator) requireTagged(rule *config.Rule, req *config.Requirement, n *documents.Node) []violation {
	tagged := n.ID != "" && e.tagged[n.ID]
	switch {
	case tagged == req.Tagged:
		return nil
	case req.Tagged:
		return []violation{ofNode(rule, n, subject(n)+" is not tagged in code", nil)}
	}
	return []violation{ofNode(rule, n, subject(n)+" is tagged in code", nil)}
}

// requireAny holds when one of its requirements gives no violation, and otherwise breaks once
// on the node, with no detail.
// bondstone: REQ-RUL-016
func (e *evaluator) requireAny(rule *config.Rule, req *config.Requirement, n *documents.Node) []violation {
	var written []string
	for i := range req.Any {
		if len(e.require(rule, &req.Any[i], n)) == 0 {
			return nil
		}
		written = append(written, req.Any[i].Written)
	}
	return []violation{ofNode(rule, n, fmt.Sprintf("%s satisfies none of [%s]", subject(n), strings.Join(written, ", ")), nil)}
}
