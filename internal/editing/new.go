package editing

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/bondstone/bondstone/internal/config"
	"github.com/bondstone/bondstone/internal/diag"
	"github.com/bondstone/bondstone/internal/documents"
	"github.com/bondstone/bondstone/internal/repo"
	"github.com/bondstone/bondstone/internal/text"
)

// NewArgs is what new, and the successor of supersede, are given.
type NewArgs struct {
	Type, Title string
	Status      *string  // --status, or nil
	Owner       *string  // --owner, or nil
	Set         []string // each --set as given, in the order given
	Date        string   // the date of the run, which today stands for

	replaces bool // set by Supersede, whose successor names the document it replaces
}

// New creates one document of a document type, with the next id, at the place that its type
// gives, with its template.
func New(r *repo.Repo, m *config.Model, g *documents.Graph, a NewArgs) (*Plan, *Refusal) {
	t, no := documentType(m, a.Type)
	if no != nil {
		return nil, no
	}
	if no := checkText("title", a.Title); no != nil {
		return nil, no
	}
	if strings.TrimSpace(a.Title) == "" {
		return nil, refuse("Give the title as the second argument.", "the title is empty")
	}
	values, no := setValues(m, g, t, a.Set)
	if no != nil {
		return nil, no
	}
	if !a.replaces {
		if no := notReplaced(t, g, values); no != nil {
			return nil, no
		}
	}
	status, no := startStatus(m, t, a.Status)
	if no != nil {
		return nil, no
	}
	owner, no := ownerOf(r, m, t, a.Owner)
	if no != nil {
		return nil, no
	}
	id, path, no := placeOf(r, m, g, t, a.Title, values, a.Date)
	if no != nil {
		return nil, no
	}
	b, err := m.Template(t)
	var template *text.Source
	if err == nil {
		template, err = text.NewSource(path, b)
	}
	if err != nil {
		return nil, refuse("Make the template readable, then run the command again.", "the template of %s cannot be read: %v", typeName(m, t), err)
	}
	d := newText{id: id, typeName: typeName(m, t), title: a.Title, status: status, owner: owner, values: values, date: a.Date}
	doc := &diag.NewDocument{ID: id, Type: t.QualifiedName(), Title: a.Title, Status: status, Owner: owner, File: path,
		Placeholders: documents.Placeholders(template.Text)}
	plan := &Plan{
		Created: []File{{Path: path, Bytes: content(t, d, template.Text), Nodes: []string{id}}},
		Part:    diag.EditPart{Document: doc, Line: diag.NewLine(doc)},
	}
	if a.Status != nil && t.FirstStatus() != "" {
		plan.Hint = "Start it as " + t.FirstStatus() + ", or fix what is listed first."
	}
	return plan, nil
}

// documentType gives the document type of a pack that a name names, short or as
// component/type, or refuses a name that names none, more than one, an item type or a type of
// an adapter.
// bondstone: REQ-EDT-008
func documentType(m *config.Model, name string) (*config.Type, *Refusal) {
	t, all := m.DocumentType(name)
	if len(all) > 1 {
		var names []string
		for _, a := range all {
			names = append(names, a.QualifiedName())
		}
		return nil, refuse("Give it as <component>/<type>.", "%s names the document types %s", name, and(names))
	}
	if len(all) == 1 {
		one := all[0]
		switch {
		case one.Adapted():
			return nil, refuse("Create it with the tool that owns those files.",
				"%s is a type of the adapter %s, whose files are written by their tool, not by bondstone", name, one.Pack.Name)
		case one.Kind == config.ItemType:
			of := strings.TrimPrefix(one.ItemOf.Text, one.Pack.Name+"/")
			return nil, refuse("Add the heading in the document, then give the item its first status with bondstone status if it needs another.",
				"%s is an item type: its items are added by hand as headings %s in the section %s of a %s", name, one.Heading.Text, one.Section, of)
		}
	}
	if t != nil {
		return t, nil
	}
	var names []string
	for _, d := range m.Types() {
		if d.Kind == config.DocumentType && !d.Adapted() {
			names = append(names, typeName(m, d))
		}
	}
	return nil, refuse("Give one of them, by its short name or as <component>/<type>.",
		"no document type is named %s; the document types in use are %s", name, and(names))
}

// startStatus gives the status of a new document: the first of its lifecycle, or the one that
// --status gives when the lifecycle allows it for new ones; "" without a lifecycle.
// bondstone: REQ-EDT-008
func startStatus(m *config.Model, t *config.Type, status *string) (string, *Refusal) {
	lc := t.Traits.Lifecycle
	if status == nil {
		return t.FirstStatus(), nil
	}
	if lc == nil {
		return "", refuse("Leave out --status.", "%s has no lifecycle, so a new one has no status", typeName(m, t))
	}
	allowed := lc.New
	if len(allowed) == 0 {
		allowed = []string{t.FirstStatus()}
	}
	if !slices.Contains(allowed, *status) {
		return "", refuse("Leave out --status, or give one of them.", "%s may start only as %s, not as %s", typeName(m, t), or(allowed), *status)
	}
	return *status, nil
}

// ownerOf gives the owner of a new document of an owned type: the one that --owner gives, or
// else git config user.name; "" for a type that is not owned.
// bondstone: REQ-EDT-008
func ownerOf(r *repo.Repo, m *config.Model, t *config.Type, owner *string) (string, *Refusal) {
	name := ""
	if owner != nil {
		if no := checkText("--owner", *owner); no != nil {
			return "", no
		}
		name = *owner
	}
	if !t.Traits.Owned {
		return "", nil
	}
	if owner == nil {
		name = r.UserName()
		if no := checkText("--owner", name); no != nil {
			return "", no
		}
	}
	if strings.TrimSpace(name) == "" {
		return "", refuse("Give --owner <name>.", "%s is owned, and no owner was given and git config user.name is not set", typeName(m, t))
	}
	return name, nil
}

// placeOf gives the id and the path of a new document, and refuses an id that a node has
// already, and a place where something stands.
// bondstone: REQ-EDT-008
func placeOf(r *repo.Repo, m *config.Model, g *documents.Graph, t *config.Type, title string, set []*given, date string) (id, path string, no *Refusal) {
	values := map[string]string{"slug": Slug(title)}
	for _, name := range t.FieldOrder {
		if d := t.Fields[name].Default; len(d) > 0 {
			values[name] = d[0]
			if d[0] == "today" && t.Fields[name].Type == "date" {
				values[name] = date
			}
		}
	}
	for _, o := range set {
		if o.field != nil {
			values[o.field.Name] = o.values[0]
		}
	}
	needsSlug := ""
	if slices.ContainsFunc(t.ID.Parts, func(p config.IDPart) bool { return p.Kind == config.IDSlug }) {
		needsSlug = "id"
	} else if slices.Contains(t.Path.Parts, "{slug}") {
		needsSlug = "path"
	}
	if needsSlug != "" && values["slug"] == "" {
		return "", "", refuse("Give a title that holds a letter or a digit from A to Z or 0 to 9.",
			"the title %s gives no slug of ASCII letters and digits, which the %s of %s needs", title, needsSlug, typeName(m, t))
	}
	id = NextID(t.ID, g, values)
	if nodes := g.ByID[id]; len(nodes) > 0 {
		return "", "", refuse("Give another value to the field it comes from, or change "+id+" instead.",
			"%s is the id of %s in %s already", id, id, nodes[0].Document.Path)
	}
	for _, part := range t.Path.Parts {
		switch part {
		case "{id}":
			part = id
		case "{slug}":
			part = values["slug"]
		}
		path += part
	}
	// A value of a field is part of the id, and must not lead the document elsewhere.
	if strings.ContainsAny(id, `/\`) || !t.Path.Fits(path, id) {
		return "", "", refuse("Give a value without / to the field that the id comes from.",
			"the id %s does not fit the place %s of %s", id, t.Path.Glob.Text, typeName(m, t))
	}
	return id, path, taken(r, path)
}

// taken refuses a place that holds a file, a symbolic link or a folder, in the file set or on
// disk, lies below a symbolic link or a file, or lies in another repository.
// bondstone: REQ-EDT-008
func taken(r *repo.Repo, path string) *Refusal {
	refused := func(what string) *Refusal {
		return refuse("Move what stands there, or give another title.", "the place of the new document, %s, %s", path, what)
	}
	for _, dir := range r.Others {
		if strings.HasPrefix(path, dir+"/") {
			return refused("lies in " + dir + ", another repository")
		}
	}
	parts := strings.Split(path, "/")
	for i := 1; i <= len(parts); i++ {
		at := strings.Join(parts[:i], "/")
		e, listed := r.Lookup(at)
		fi, err := os.Lstat(filepath.Join(r.Root, filepath.FromSlash(at)))
		if err != nil && !errors.Is(err, fs.ErrNotExist) && i == len(parts) {
			return refused("cannot be looked at")
		}
		link := listed && e.Symlink || err == nil && fi.Mode()&fs.ModeSymlink != 0
		folder := err == nil && fi.IsDir() || listed && e.Gitlink
		file := !link && !folder && (listed || err == nil)
		last := i == len(parts)
		switch {
		case link && last:
			return refused("holds a symbolic link")
		case link:
			return refused("lies below the symbolic link " + at)
		case last && (folder || r.HasDir(at)):
			return refused("holds a folder")
		case last && file:
			return refused("holds a file")
		case file:
			return refused("lies below the file " + at)
		}
	}
	return nil
}
