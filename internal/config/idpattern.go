package config

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/bondstone/bondstone/internal/diag"
	"github.com/bondstone/bondstone/internal/yamlx"
)

// IDPartKind is the kind of a part of an id pattern.
type IDPartKind int

const (
	IDLiteral  IDPartKind = iota
	IDNumber              // {n} or {n:K}
	IDSlug                // {slug}
	IDField               // {<field>}
	IDDocField            // {document.<field>}
)

// IDPart is one part of an id pattern.
type IDPart struct {
	Kind   IDPartKind
	Text   string // the literal text, or the field
	Digits int    // for {n:K}
}

// IDPattern is the pattern of the ids of a type.
type IDPattern struct {
	Text  string
	Parts []IDPart
}

// splitPlaceholders splits a pattern into literal text and the names of placeholders. It
// fails on a brace that opens no placeholder or closes none.
func splitPlaceholders(s string) (parts []string, placeholders []bool, err error) {
	for s != "" {
		open, close := strings.IndexByte(s, '{'), strings.IndexByte(s, '}')
		switch {
		case open < 0 && close < 0:
			return append(parts, s), append(placeholders, false), nil
		case close >= 0 && (open < 0 || close < open):
			return nil, nil, fmt.Errorf("a } that closes no placeholder")
		}
		if open > 0 {
			parts, placeholders = append(parts, s[:open]), append(placeholders, false)
		}
		end := strings.IndexByte(s[open:], '}')
		if end < 0 {
			return nil, nil, fmt.Errorf("a { that opens no placeholder")
		}
		inner := s[open+1 : open+end]
		if strings.ContainsRune(inner, '{') {
			return nil, nil, fmt.Errorf("a { that opens no placeholder")
		}
		parts, placeholders = append(parts, inner), append(placeholders, true)
		s = s[open+end+1:]
	}
	return parts, placeholders, nil
}

// idPattern reads the id pattern of a type: literal text with no placeholders but {n},
// {n:K} with K of 1 or more, {slug}, {<field>} for a required field of the type, and, in an
// item type only, {document.<field>} for a required field of its document type.
// bondstone: REQ-CFG-013
func (l *loader) idPattern(t *Type) {
	n := t.IDNode
	if n == nil {
		return
	}
	subject := yamlx.In("id", t.describe())
	s, ok := l.r.NonEmptyText(n, subject)
	if !ok {
		return
	}
	fail := func(format string, args ...any) {
		l.sink.Invalid(n.Place, diag.ProblemIDPattern, "%s is %q, which %s", subject, s, fmt.Sprintf(format, args...))
	}
	parts, ph, err := splitPlaceholders(s)
	if err != nil {
		fail("holds %v; expected every brace to open or close a placeholder", err)
		return
	}
	p := &IDPattern{Text: s}
	for i, part := range parts {
		if !ph[i] {
			p.Parts = append(p.Parts, IDPart{Kind: IDLiteral, Text: part})
			continue
		}
		switch {
		case part == "n":
			p.Parts = append(p.Parts, IDPart{Kind: IDNumber, Digits: 1})
		case strings.HasPrefix(part, "n:"):
			k, err := strconv.Atoi(part[2:])
			if err != nil || k < 1 || part[2:] != strconv.Itoa(k) {
				fail("holds {%s}; expected {n:K} with K a number of 1 or more", part)
				return
			}
			p.Parts = append(p.Parts, IDPart{Kind: IDNumber, Digits: k})
		case part == "slug":
			p.Parts = append(p.Parts, IDPart{Kind: IDSlug})
		case strings.HasPrefix(part, "document."):
			field := strings.TrimPrefix(part, "document.")
			if t.Kind == DocumentType {
				fail("holds {%s}, which only an item type may hold; expected {n}, {n:K}, {slug} or a required field of the type", part)
				return
			}
			doc := t.ItemOf.target()
			if doc != nil {
				f := doc.Fields[field]
				if f == nil || !f.Required {
					fail("holds {%s}, which needs a required field %s of the document type %s; expected a placeholder of a required field", part, field, doc.Name)
					return
				}
			}
			p.Parts = append(p.Parts, IDPart{Kind: IDDocField, Text: field})
		default:
			f := t.Fields[part]
			switch {
			case f == nil:
				fail("holds {%s}, which names no field of the type; expected {n}, {n:K}, {slug} or a required field of the type", part)
				return
			case !f.Required:
				fail("holds {%s}, which needs a required field, and the field %s is not required; expected a placeholder of a required field", part, part)
				return
			}
			p.Parts = append(p.Parts, IDPart{Kind: IDField, Text: part})
		}
	}
	t.ID = p
}
