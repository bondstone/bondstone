package views

import (
	"strings"
	"testing"

	"github.com/bondstone/bondstone/internal/config"
	"github.com/bondstone/bondstone/internal/documents"
	"github.com/bondstone/bondstone/internal/yamlx"
)

func TestWritten(t *testing.T) {
	for in, want := range map[string]string{
		"one\ntwo":    "one two",
		"one\r\ntwo":  "one two",
		"one\rtwo":    "one two",
		"a | b":       `a \| b`,
		"as it reads": "as it reads",
	} {
		if got := written(in); got != want {
			t.Errorf("written(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestFieldValue(t *testing.T) {
	scalar := func(s string) *yamlx.Node { return &yamlx.Node{Kind: yamlx.Scalar, Text: s} }
	for _, c := range []struct {
		node *yamlx.Node
		want string
	}{
		{nil, ""},
		{scalar("2026-01-01"), "2026-01-01"},
		{&yamlx.Node{Kind: yamlx.Sequence, Items: []*yamlx.Node{scalar("b"), scalar("a|c")}}, `b, a\|c`},
		{&yamlx.Node{Kind: yamlx.Null}, ""},
		{&yamlx.Node{Kind: yamlx.Mapping}, ""},
	} {
		if got := fieldValue(c.node); got != c.want {
			t.Errorf("fieldValue(%+v) = %q, want %q", c.node, got, c.want)
		}
	}
}

func TestColumnHeader(t *testing.T) {
	for in, want := range map[string]string{"id": "Id", "superseded-by": "Superseded by", "adr/supersedes": "Supersedes", "title": "Title"} {
		if got := columnHeader(in); got != want {
			t.Errorf("columnHeader(%q) = %q, want %q", in, got, want)
		}
	}
}

// small is a graph of nodes in files of their own, each of one type, with one link.
type small struct {
	m    *config.Model
	g    *documents.Graph
	typ  *config.Type
	next *config.Link
}

func newSmall() *small {
	pack := &config.Component{Name: "notes"}
	return &small{
		m:    &config.Model{Index: map[string]map[string][]string{"type": {"note": {"notes"}}}},
		g:    &documents.Graph{ByID: map[string][]*documents.Node{}},
		typ:  &config.Type{Name: "note", Pack: pack},
		next: &config.Link{Name: "next", Owner: pack, Inverse: "previous"},
	}
}

// add adds a node that names others under the link next.
func (s *small) add(id, status string, next ...string) {
	n := &documents.Node{ID: id, Type: s.typ, Title: "T", Status: status, Document: &documents.Document{Path: id + ".md"}}
	if len(next) > 0 {
		use := &documents.LinkUse{Link: s.next}
		for _, t := range next {
			use.Targets = append(use.Targets, documents.Target{ID: t})
		}
		n.Links = []*documents.LinkUse{use}
	}
	s.g.Nodes = append(s.g.Nodes, n)
	s.g.ByID[id] = append(s.g.ByID[id], n)
}

func (s *small) forward() *config.LinkRef { return &config.LinkRef{Links: []*config.Link{s.next}} }

// text makes one view and gives the lines of its layout.
func (s *small) text(v *config.View) string {
	v.Owner, v.Name, v.File.Text = "profile", "v", "v.md"
	s.m.Profile = &config.Profile{Views: map[string]*config.View{"v": v}}
	made := Make(s.m, s.g, nil)
	_, layout, _ := strings.Cut(made[0].Text, "-->\n\n")
	return layout
}

func selects(status string) *config.Selector { return &config.Selector{Status: []string{status}} }

func TestTreeLeavesOutTheWayBack(t *testing.T) {
	s := newSmall()
	s.add("N-1", "root", "N-10", "N-2")
	s.add("N-2", "x", "N-3")
	s.add("N-3", "x", "N-1", "N-2", "N-4")
	s.add("N-10", "x")
	s.add("N-4", "x")
	s.add("N-5", "root")
	f := s.forward()
	got := s.text(&config.View{Layout: "tree", Select: selects("root"), Reverse: true, Follow: []string{"next", "next", "next"},
		FollowLinks: []*config.LinkRef{f, f, f}})
	want := "- [N-5](N-5.md): T (root)\n" +
		"- [N-1](N-1.md): T (root)\n" +
		"  - [N-2](N-2.md): T (x)\n" +
		"    - [N-3](N-3.md): T (x)\n" +
		"      - [N-4](N-4.md): T (x)\n" +
		"  - [N-10](N-10.md): T (x)\n"
	if got != want {
		t.Errorf("tree =\n%s\nwant\n%s", got, want)
	}
}

func TestTreeThatSelectsNothing(t *testing.T) {
	s := newSmall()
	f := s.forward()
	if got := s.text(&config.View{Layout: "tree", Select: selects("none"), Follow: []string{"next"}, FollowLinks: []*config.LinkRef{f}}); got != "" {
		t.Errorf("tree = %q, want no line", got)
	}
}

func TestMatrix(t *testing.T) {
	s := newSmall()
	s.add("N-1", "row", "N-3", "N-9")
	s.add("N-2", "row", "N-9")
	s.add("N-3", "mid", "N-10", "N-4")
	s.add("N-10", "col")
	s.add("N-4", "col", "N-4")
	f := s.forward()
	got := s.text(&config.View{Layout: "matrix", Rows: selects("row"), MatrixColumns: selects("col"), Reverse: true,
		Path: []string{"next", "next"}, PathLinks: []*config.LinkRef{f, f}})
	want := "|  | [N-4](N-4.md) | [N-10](N-10.md) |\n" +
		"| --- | --- | --- |\n" +
		"| [N-2](N-2.md) |  |  |\n" +
		"| [N-1](N-1.md) | x | x |\n"
	if got != want {
		t.Errorf("matrix =\n%s\nwant\n%s", got, want)
	}
}
