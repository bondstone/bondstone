package diag

import (
	"fmt"
	"io"
	"slices"
	"sort"
	"strings"
)

// GraphPart is what bondstone graph exports. It is set on every report of graph, so that the
// machine output always has the key graph.
type GraphPart struct {
	Export  *GraphExport // nil when the configuration is wrong, the command refused or the environment is wrong
	Refused *EnvError    // why the command refused, or nil
}

// GraphExport is the graph as data: the nodes, the links and the code regions, each in its
// fixed order.
type GraphExport struct {
	Select  *GraphSelect // nil without ids
	Nodes   []GraphNode
	Links   []GraphLink
	Regions []GraphRegion
}

// GraphSelect is what the ids given select: each id once, in the natural order, and the depth.
type GraphSelect struct {
	IDs   []string
	Depth int
}

// GraphNode is one exported node.
type GraphNode struct {
	ID, Type, Title string
	Status          *string // nil for a type with neither a lifecycle nor a derived status
	File            string
	Document        *string // for an item: the id of its document, nil when that has none
	Line            *int    // for an item: the line of its heading
	Roles           []string
	Fields          Object // owner, then the declared fields in order; each a string or a []string
}

// GraphLink is one link that a node writes, once for each target.
type GraphLink struct {
	From, Link, Inverse, To string
	Short                   string // the link's name without its component, for text and Mermaid
	Broken                  bool
}

// GraphRegion is one code tag.
type GraphRegion struct {
	File       string
	Line       int
	Start, End *int // nil when the tag covers no code
	Nodes      []string
}

// graphTitle gives a title as one line: a line break is written as a space.
func graphTitle(s string) string { return lineBreaks.Replace(s) }

var lineBreaks = strings.NewReplacer("\r\n", " ", "\n", " ")

// writeGraph writes the graph for people: a line for each node, followed by its roles, its links
// and the regions that cover code and name it; then the problems of the configuration, with a
// summary line only when it is wrong; then the counts. A wrong configuration exports nothing, so
// its problems and its summary line stand alone.
// bondstone: REQ-GRA-005
func writeGraph(b *strings.Builder, r *Report) {
	x := r.Graph.Export
	if x == nil {
		for _, d := range r.Diagnostics {
			b.WriteString(Line(d))
		}
		if r.Summary.Errors > 0 {
			writeSummary(b, r.Summary)
		}
		return
	}
	byFrom := map[string][]GraphLink{}
	for _, l := range x.Links {
		byFrom[l.From] = append(byFrom[l.From], l)
	}
	for _, n := range x.Nodes {
		status := ""
		if n.Status != nil {
			status = ", " + *n.Status
		}
		place := n.File
		if n.Line != nil {
			place = fmt.Sprintf("%s:%d", n.File, *n.Line)
		}
		fmt.Fprintf(b, "%s %s (%s%s) in %s\n", n.ID, graphTitle(n.Title), n.Type, status, place)
		for _, role := range n.Roles {
			fmt.Fprintf(b, "  role %s\n", role)
		}
		for _, l := range byFrom[n.ID] {
			missing := ""
			if l.Broken {
				missing = " (no such node)"
			}
			fmt.Fprintf(b, "  %s %s%s\n", l.Short, l.To, missing)
		}
		delete(byFrom, n.ID)
		for _, region := range x.Regions {
			if region.Start == nil || !slices.Contains(region.Nodes, n.ID) {
				continue
			}
			if *region.Start == *region.End {
				fmt.Fprintf(b, "  tagged in %s:%d\n", region.File, *region.Start)
			} else {
				fmt.Fprintf(b, "  tagged in %s:%d-%d\n", region.File, *region.Start, *region.End)
			}
		}
	}
	for _, d := range r.Diagnostics {
		b.WriteString(Line(d))
	}
	fmt.Fprintf(b, "Nodes: %d, links: %d, code tags: %d.\n", len(x.Nodes), len(x.Links), len(x.Regions))
}

// jsonGraphReport is the machine output of graph: the keys of every report, then graph, null
// unless the graph was written, then refused and error when they apply.
type jsonGraphReport struct {
	Version     int              `json:"version"`
	Command     string           `json:"command"`
	Outcome     string           `json:"outcome"`
	Diagnostics []jsonDiagnostic `json:"diagnostics"`
	Summary     Summary          `json:"summary"`
	Graph       *jsonGraph       `json:"graph"`
	Refused     *jsonError       `json:"refused,omitempty"`
	Error       *jsonError       `json:"error,omitempty"`
}

type jsonGraph struct {
	Select  *jsonGraphSelect  `json:"select"`
	Nodes   []jsonGraphNode   `json:"nodes"`
	Links   []jsonGraphLink   `json:"links"`
	Regions []jsonGraphRegion `json:"regions"`
}

type jsonGraphSelect struct {
	IDs   []string `json:"ids"`
	Depth int      `json:"depth"`
}

type jsonGraphNode struct {
	ID       string   `json:"id"`
	Type     string   `json:"type"`
	Title    string   `json:"title"`
	Status   *string  `json:"status"`
	File     string   `json:"file"`
	Document *string  `json:"document"`
	Line     *int     `json:"line"`
	Roles    []string `json:"roles"`
	Fields   Object   `json:"fields"`
}

type jsonGraphLink struct {
	From    string `json:"from"`
	Link    string `json:"link"`
	Inverse string `json:"inverse"`
	To      string `json:"to"`
	Broken  bool   `json:"broken"`
}

type jsonGraphRegion struct {
	File  string   `json:"file"`
	Line  int      `json:"line"`
	Start *int     `json:"start"`
	End   *int     `json:"end"`
	Nodes []string `json:"nodes"`
}

// writeGraphJSON writes the report of graph for programs, as REQ-OUT-002 says, with the graph as
// data: the nodes, links and regions in the orders of the export, and null for what a node or a
// region does not have. A list is never null.
// bondstone: REQ-GRA-006
func writeGraphJSON(w io.Writer, r *Report) error {
	out := jsonGraphReport{Version: JSONVersion, Command: r.Command, Outcome: r.Outcome.String(),
		Diagnostics: []jsonDiagnostic{}, Summary: r.Summary}
	for _, d := range r.Diagnostics {
		out.Diagnostics = append(out.Diagnostics, toJSON(d))
	}
	if x := r.Graph.Export; x != nil {
		g := &jsonGraph{Nodes: []jsonGraphNode{}, Links: []jsonGraphLink{}, Regions: []jsonGraphRegion{}}
		if x.Select != nil {
			g.Select = &jsonGraphSelect{IDs: orEmpty(x.Select.IDs), Depth: x.Select.Depth}
		}
		for _, n := range x.Nodes {
			fields := n.Fields
			if fields == nil {
				fields = Object{}
			}
			g.Nodes = append(g.Nodes, jsonGraphNode{ID: n.ID, Type: n.Type, Title: n.Title, Status: n.Status, File: n.File,
				Document: n.Document, Line: n.Line, Roles: orEmpty(n.Roles), Fields: fields})
		}
		for _, l := range x.Links {
			g.Links = append(g.Links, jsonGraphLink{From: l.From, Link: l.Link, Inverse: l.Inverse, To: l.To, Broken: l.Broken})
		}
		for _, region := range x.Regions {
			g.Regions = append(g.Regions, jsonGraphRegion{File: region.File, Line: region.Line, Start: region.Start,
				End: region.End, Nodes: orEmpty(region.Nodes)})
		}
		out.Graph = g
	}
	if e := r.Graph.Refused; e != nil {
		out.Refused = &jsonError{Message: e.Message, Hint: e.Hint}
	}
	if e := r.Error; e != nil {
		out.Error = &jsonError{Message: e.Message, Hint: e.Hint}
	}
	return encode(w, out)
}

// orEmpty gives a list that is never nil, so that it is written [] and not null.
func orEmpty(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

// mermaidLabel escapes the characters of a label that Mermaid reads as its own, in one pass, so
// that what one replacement writes is never replaced again, and writes a line break as a space.
var mermaidLabel = strings.NewReplacer("#", "#35;", `"`, "#quot;", "<", "#lt;", ">", "#gt;", "\r\n", " ", "\n", " ")

// WriteMermaid writes the graph as a Mermaid flowchart: each node, each target that no node has,
// and each file of code that a region of an exported node lies in, as a shape with a key that
// follows the order of the ids and paths; then the links, the items under their documents and
// the tags. The targets that no node has come in the order that less gives, the natural order of
// ids, which lies in a package that this one cannot import.
// bondstone: REQ-GRA-007
func WriteMermaid(w io.Writer, x *GraphExport, less func(a, b string) bool) error {
	var b strings.Builder
	b.WriteString("flowchart LR\n")
	keys := map[string]string{} // the key of the first node of an id
	for i, n := range x.Nodes {
		key := fmt.Sprintf("n%d", i+1)
		if _, seen := keys[n.ID]; !seen {
			keys[n.ID] = key
		}
		label := mermaidLabel.Replace(n.ID+": "+n.Title) + "<br/>" + mermaidLabel.Replace(n.Type)
		if n.Status != nil {
			label += mermaidLabel.Replace(", " + *n.Status)
		}
		fmt.Fprintf(&b, "    %s[\"%s\"]\n", key, label)
	}
	var missing []string
	for _, l := range x.Links {
		if l.Broken && !slices.Contains(missing, l.To) {
			missing = append(missing, l.To)
		}
	}
	sort.SliceStable(missing, func(i, j int) bool { return less(missing[i], missing[j]) })
	broken := map[string]string{}
	for i, id := range missing {
		broken[id] = fmt.Sprintf("m%d", i+1)
		fmt.Fprintf(&b, "    %s[\"%s\"]:::missing\n", broken[id], mermaidLabel.Replace(id))
	}
	var files []string
	for _, region := range x.Regions {
		if region.Start == nil || slices.Contains(files, region.File) {
			continue
		}
		if slices.ContainsFunc(region.Nodes, func(id string) bool { _, ok := keys[id]; return ok }) {
			files = append(files, region.File)
		}
	}
	slices.Sort(files)
	fileKeys := map[string]string{}
	for i, f := range files {
		fileKeys[f] = fmt.Sprintf("f%d", i+1)
		fmt.Fprintf(&b, "    %s[[\"%s\"]]\n", fileKeys[f], mermaidLabel.Replace(f))
	}
	for _, l := range x.Links {
		from, ok := keys[l.From]
		to := keys[l.To]
		if l.Broken {
			to = broken[l.To]
		}
		if ok && to != "" {
			fmt.Fprintf(&b, "    %s -->|%s| %s\n", from, l.Short, to)
		}
	}
	for i, n := range x.Nodes {
		if n.Document == nil {
			continue
		}
		if document, ok := keys[*n.Document]; ok {
			fmt.Fprintf(&b, "    %s -.- n%d\n", document, i+1)
		}
	}
	for _, f := range files {
		for i, n := range x.Nodes {
			named := slices.ContainsFunc(x.Regions, func(region GraphRegion) bool {
				return region.File == f && region.Start != nil && slices.Contains(region.Nodes, n.ID)
			})
			if named {
				fmt.Fprintf(&b, "    %s -.-> n%d\n", fileKeys[f], i+1)
			}
		}
	}
	if len(missing) > 0 {
		b.WriteString("    classDef missing stroke-dasharray: 4 4\n")
	}
	_, err := io.WriteString(w, b.String())
	return err
}

// WriteGraphProblems writes the problems of the configuration that graph found as lines of text,
// with the summary line only when the configuration is wrong, as graph writes them to standard
// error beside a flowchart.
// bondstone: REQ-GRA-007
func WriteGraphProblems(w io.Writer, r *Report) error {
	var b strings.Builder
	for _, d := range r.Diagnostics {
		b.WriteString(Line(d))
	}
	if r.Summary.Errors > 0 {
		writeSummary(&b, r.Summary)
	}
	_, err := io.WriteString(w, b.String())
	return err
}
