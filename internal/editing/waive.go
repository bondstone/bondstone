package editing

import (
	"slices"
	"strconv"
	"strings"

	"github.com/bondstone/bondstone/internal/config"
	"github.com/bondstone/bondstone/internal/diag"
	"github.com/bondstone/bondstone/internal/documents"
	"github.com/bondstone/bondstone/internal/repo"
	"github.com/bondstone/bondstone/internal/text"
	"github.com/bondstone/bondstone/internal/yamlx"
)

// WaiveArgs is what waive is given.
type WaiveArgs struct {
	Rule   string  // the full name of a rule or a built-in check
	Node   *string // --node, or nil
	File   *string // --file, or nil
	All    bool    // --all
	Until  string  // --until, a date YYYY-MM-DD
	Reason *string // --reason, or nil
	Date   string  // the date of the run
}

// Waive adds a waiver to the profile.
// bondstone: REQ-EDT-017
func Waive(r *repo.Repo, m *config.Model, g *documents.Graph, a WaiveArgs) (*Plan, *Refusal) {
	if no := waivable(m, a.Rule); no != nil {
		return nil, no
	}
	w, no := waiverOf(r, g, a)
	if no != nil {
		return nil, no
	}
	if no := waivedAlready(m, w); no != nil {
		return nil, no
	}
	eds := newEditors(r)
	ed, no := eds.of(config.ProfilePath)
	if no != nil {
		return nil, no
	}
	addWaiver(ed, m.Profile.Doc, w)
	return &Plan{Edited: eds.files(), Part: diag.EditPart{Waiver: w}}, nil
}

// waivable refuses a rule or a check that no waiver covers: a locked one, config.invalid, the
// checks on waivers and that on malformed trailers.
// bondstone: REQ-EDT-017
func waivable(m *config.Model, rule string) *Refusal {
	if rule == diag.ConfigInvalid || strings.HasPrefix(rule, "waiver.") || rule == diag.ExemptionMalformed {
		return refuse("Fix what it reports.", "no waiver covers %s", rule)
	}
	if no := knownCheck(rule); no != nil {
		return no
	}
	by, _, locked := m.LockedBy(rule)
	if !locked {
		return nil
	}
	who, owner := "the preset "+by, "the preset "+by
	if by == "declaration" {
		owner, _, _ = strings.Cut(rule, "/")
		who = "the declaration of " + owner
	}
	return refuse("Fix what it reports, or ask whoever owns "+owner+".", "%s is locked by %s, so no waiver covers it", rule, who)
}

// knownCheck refuses a waiver of a check on known violations.
// bondstone: REQ-EDT-017
func knownCheck(rule string) *Refusal {
	if rule != diag.KnownUnmatched && rule != diag.KnownAdded {
		return nil
	}
	return refuse("Fix what it reports.",
		"%s is a check on known violations, which no waiver covers, since a waiver would let the list grow or keep entries that match nothing", rule)
}

// waiverOf reads the waiver that the command line gives, and refuses one that would be invalid:
// not exactly one target, a node or a file that does not exist, no reason, or a last day before
// the date of the run.
// bondstone: REQ-EDT-017
func waiverOf(r *repo.Repo, g *documents.Graph, a WaiveArgs) (*diag.WaiverPart, *Refusal) {
	targets := 0
	for _, given := range []bool{a.Node != nil, a.File != nil, a.All} {
		if given {
			targets++
		}
	}
	if targets != 1 {
		return nil, refuse("Give --node <id>, --file <path> or --all.", "give exactly one of --node, --file and --all")
	}
	w := &diag.WaiverPart{Rule: a.Rule, All: a.All, Until: a.Until}
	if a.Node != nil {
		if w.Node = *a.Node; len(g.ByID[w.Node]) == 0 {
			return nil, refuse("Give the id of a node; bondstone check lists what is there.", "%s names no node", w.Node)
		}
	}
	if a.File != nil {
		if w.File = *a.File; !r.Present(w.File) {
			return nil, refuse("Give a path relative to the root of the repository, with /.", "%s is no file of the repository", w.File)
		}
	}
	const why = "Give --reason <why the exception is right>."
	if a.Reason == nil {
		return nil, refuse(why, "the reason is missing")
	}
	if no := checkText("--reason", *a.Reason); no != nil {
		return nil, no
	}
	if w.Reason = *a.Reason; strings.TrimSpace(w.Reason) == "" {
		return nil, refuse(why, "the reason is empty")
	}
	if a.Until < a.Date {
		return nil, refuse("Give the last day the waiver holds, from "+a.Date+" on.", "--until %s is before the date of the run, %s", a.Until, a.Date)
	}
	return w, nil
}

// waivedAlready refuses a waiver of a rule on a target that the profile has a waiver of, expired
// or not, naming its entry.
// bondstone: REQ-EDT-017
func waivedAlready(m *config.Model, w *diag.WaiverPart) *Refusal {
	target := "everything"
	switch {
	case w.Node != "":
		target = "node " + w.Node
	case w.File != "":
		target = "file " + w.File
	}
	for _, old := range m.Profile.Waivers {
		if old.Rule == w.Rule && old.Node == w.Node && old.File == w.File && (old.All != nil && *old.All) == w.All {
			return refuse("Change that waiver in "+config.ProfilePath+" instead.",
				"the profile has a waiver of %s on %s already, until %s, at line %s", w.Rule, target, old.Until, strconv.Itoa(old.Place.Line))
		}
	}
	return nil
}

// addWaiver writes a waiver into the profile: after the last entry of a block list, indented as
// it is; before the ] of a flow list; below the key waivers when it has no value; and as the key
// waivers with a block list at the end of a profile without it.
// bondstone: REQ-EDT-017
func addWaiver(ed *text.Editor, doc *yamlx.Doc, w *diag.WaiverPart) {
	pairs := func(inList bool) []string {
		out := []string{"rule: " + yamlx.Write(w.Rule, inList)}
		switch {
		case w.Node != "":
			out = append(out, "node: "+yamlx.Write(w.Node, inList))
		case w.File != "":
			out = append(out, "file: "+yamlx.Write(w.File, inList))
		default:
			out = append(out, "all: true")
		}
		return append(out, "until: "+yamlx.Write(w.Until, inList), "reason: "+yamlx.Write(w.Reason, inList))
	}
	// block gives the entry as the lines of a block list, with spaces before its - and before
	// its keys.
	block := func(dash, key int) []string {
		lines := pairs(false)
		for i := range lines {
			if i == 0 {
				lines[i] = strings.Repeat(" ", dash) + "-" + strings.Repeat(" ", max(key-dash-1, 1)) + lines[i]
			} else {
				lines[i] = strings.Repeat(" ", max(key, dash+2)) + lines[i]
			}
		}
		return lines
	}
	root := doc.Root
	i := slices.IndexFunc(root.Pairs, func(p yamlx.Pair) bool { return p.Key.Text == "waivers" })
	if i < 0 {
		end := len(ed.Source.LineStarts)
		if !strings.HasSuffix(ed.Source.Text, "\n") {
			end++
		}
		ed.Insert(end, append([]string{"waivers:"}, block(2, 4)...))
		return
	}
	switch list := root.Pairs[i].Value; {
	case list.Kind == yamlx.Sequence && list.Style == yamlx.FlowStyle:
		at := yamlx.FlowEnd(ed.Source, list)
		entry := "{" + strings.Join(pairs(true), ", ") + "}"
		if len(list.Items) > 0 {
			// A list that ends in a comma has one already.
			if strings.HasSuffix(strings.TrimRight(ed.Source.Text[:at], " \t\n"), ",") {
				entry = " " + entry
			} else {
				entry = ", " + entry
			}
		}
		ed.Replace(at, at, entry)
	case list.Kind == yamlx.Sequence && len(list.Items) > 0:
		dash, key := yamlx.EntryIndent(ed.Source, list)
		ed.Insert(yamlx.LastLine(ed.Source, root, i)+1, block(dash, key))
	default:
		ed.Insert(root.Pairs[i].Key.Place.Line+1, block(2, 4))
	}
}
