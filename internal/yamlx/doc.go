// Package yamlx reads configuration files as strict YAML: one document, no anchors, aliases,
// merge keys or tags, no duplicate keys, and every value taken as its key expects.
package yamlx

import (
	"errors"
	"io"
	"regexp"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/bondstone/bondstone/internal/diag"
	"github.com/bondstone/bondstone/internal/text"
)

// Kind is the kind of a node.
type Kind int

const (
	Null     Kind = iota // nothing was written
	Scalar               // text, as written
	Sequence             // a list
	Mapping              // a map
	Bad                  // something already reported, such as an alias; readers skip it silently
)

// Style is how a scalar or a collection was written.
type Style int

const (
	Plain Style = iota
	SingleQuoted
	DoubleQuoted
	Literal
	Folded
	FlowStyle
)

// Node is one value of a document, with its place.
type Node struct {
	Kind  Kind
	Text  string // a scalar as written when plain, its content when quoted
	Style Style
	Place text.Place
	Items []*Node // of a sequence
	Pairs []Pair  // of a mapping, without duplicate keys and merge keys
}

// Pair is a key of a mapping with its value.
type Pair struct {
	Key, Value *Node
}

// Doc is one configuration file, read.
type Doc struct {
	Source *text.Source
	Root   *Node
}

var lineRe = regexp.MustCompile(`^yaml: line (\d+): (.*)$`)
var anchorRe = regexp.MustCompile(`^yaml: unknown anchor '(.*)' referenced$`)

// parserErrors are the messages of errors that go.yaml.in/yaml/v3 places one line early.
var parserErrors = []string{
	"did not find expected <document start>",
	"did not find expected node content",
	"did not find expected key",
	"did not find expected '-' indicator",
	"did not find expected ',' or ']'",
	"did not find expected ',' or '}'",
}

// Parse reads a source as one YAML document. It reports into the sink what it refuses, and
// gives false when the file cannot be parsed at all.
func Parse(src *text.Source, sink *diag.Sink) (*Doc, bool) {
	dec := yaml.NewDecoder(strings.NewReader(src.Text))
	var root yaml.Node
	if err := dec.Decode(&root); err != nil {
		if errors.Is(err, io.EOF) {
			return &Doc{Source: src, Root: &Node{Kind: Null, Place: place(src, 1, 1)}}, true
		}
		reportParseError(src, sink, err)
		return nil, false
	}
	w := walker{src: src, sink: sink}
	doc := &Doc{Source: src, Root: &Node{Kind: Null, Place: place(src, 1, 1)}}
	if len(root.Content) > 0 {
		doc.Root = w.node(root.Content[0])
	}
	w.secondDocument(dec)
	return doc, true
}

// reportParseError reports a syntax error at its line, column 1, or an alias whose anchor
// is not in the file at that alias.
func reportParseError(src *text.Source, sink *diag.Sink, err error) {
	msg := err.Error()
	if m := anchorRe.FindStringSubmatch(msg); m != nil {
		sink.Invalid(aliasPlace(src, m[1]), diag.ProblemYAMLFeature,
			"an alias %q; bondstone reads no aliases", "*"+m[1])
		return
	}
	line := 1
	if m := lineRe.FindStringSubmatch(msg); m != nil {
		line, _ = strconv.Atoi(m[1])
		msg = m[2]
		// The parser, unlike the scanner, counts the line of its errors from 0.
		for _, p := range parserErrors {
			if msg == p {
				line++
			}
		}
	} else {
		msg = strings.TrimPrefix(msg, "yaml: ")
	}
	if line > len(src.LineStarts) {
		line = len(src.LineStarts)
	}
	sink.Invalid(place(src, line, 1), diag.ProblemSyntax, "the file is not valid YAML: %s", msg)
}

// aliasPlace finds where an alias is written, for an alias that YAML could not resolve.
func aliasPlace(src *text.Source, name string) text.Place {
	re := regexp.MustCompile(`(^|[\s\[{,:])\*` + regexp.QuoteMeta(name) + `($|[\s\]},])`)
	if loc := re.FindStringSubmatchIndex(src.Text); loc != nil {
		return src.Place(loc[3])
	}
	return place(src, 1, 1)
}

func place(src *text.Source, line, column int) text.Place {
	return text.Place{File: src.Path, Line: line, Column: column}
}

type walker struct {
	src  *text.Source
	sink *diag.Sink
}

// secondDocument reports a second document in the file.
func (w walker) secondDocument(dec *yaml.Decoder) {
	var next yaml.Node
	err := dec.Decode(&next)
	switch {
	case err == nil:
		w.sink.Invalid(place(w.src, next.Line, next.Column), diag.ProblemSecondDocument,
			"a second YAML document; a file holds one document only")
	case !errors.Is(err, io.EOF):
		reportParseError(w.src, w.sink, err)
	}
}

// node turns a yaml.Node into a Node, reporting anchors, aliases, merge keys, tags and
// duplicate keys.
// bondstone: REQ-CFG-005
func (w walker) node(y *yaml.Node) *Node {
	n := &Node{Place: place(w.src, y.Line, y.Column)}
	if y.Anchor != "" {
		w.sink.Invalid(n.Place, diag.ProblemYAMLFeature, "an anchor %q; bondstone reads no anchors", "&"+y.Anchor)
	}
	if y.Style&yaml.TaggedStyle != 0 {
		w.sink.Invalid(n.Place, diag.ProblemYAMLFeature, "a tag %q; bondstone reads no tags", y.Tag)
	}
	switch y.Kind {
	case yaml.AliasNode:
		w.sink.Invalid(n.Place, diag.ProblemYAMLFeature, "an alias %q; bondstone reads no aliases", "*"+y.Value)
		n.Kind = Bad
	case yaml.ScalarNode:
		n.Text = y.Value
		n.Style = scalarStyle(y.Style)
		n.Kind = Scalar
		if n.Style == Plain && y.Value == "" {
			n.Kind = Null
		}
	case yaml.SequenceNode:
		n.Kind = Sequence
		if y.Style&yaml.FlowStyle != 0 {
			n.Style = FlowStyle
		}
		for _, c := range y.Content {
			n.Items = append(n.Items, w.node(c))
		}
	case yaml.MappingNode:
		n.Kind = Mapping
		if y.Style&yaml.FlowStyle != 0 {
			n.Style = FlowStyle
		}
		first := map[string]*Node{}
		for i := 0; i+1 < len(y.Content); i += 2 {
			k, v := w.node(y.Content[i]), w.node(y.Content[i+1])
			if y.Content[i].Kind == yaml.ScalarNode && k.Style == Plain && k.Text == "<<" {
				w.sink.Invalid(k.Place, diag.ProblemYAMLFeature, "a merge key \"<<\"; bondstone reads no merge keys")
				continue
			}
			if k.Kind == Scalar || k.Kind == Null {
				if f, ok := first[k.Text]; ok {
					w.sink.Invalid(k.Place, diag.ProblemDuplicateKey,
						"duplicate key %q, first at line %d; expected each key once", k.Text, f.Place.Line)
					continue
				}
				first[k.Text] = k
			}
			n.Pairs = append(n.Pairs, Pair{Key: k, Value: v})
		}
	default:
		n.Kind = Null
	}
	return n
}

func scalarStyle(s yaml.Style) Style {
	switch {
	case s&yaml.SingleQuotedStyle != 0:
		return SingleQuoted
	case s&yaml.DoubleQuotedStyle != 0:
		return DoubleQuoted
	case s&yaml.LiteralStyle != 0:
		return Literal
	case s&yaml.FoldedStyle != 0:
		return Folded
	}
	return Plain
}
