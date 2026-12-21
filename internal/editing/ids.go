package editing

import (
	"regexp"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"

	"github.com/bondstone/bondstone/internal/config"
	"github.com/bondstone/bondstone/internal/documents"
)

var notSlugRe = regexp.MustCompile(`[^a-z0-9]+`)

// Slug gives the slug of a title: every letter decomposed and its marks dropped, in lowercase,
// with every run of other characters than ASCII letters and digits as -, and without - at
// either end. It is empty for a title without such a letter or digit.
// bondstone: REQ-EDT-007
func Slug(title string) string {
	bare := strings.Map(func(r rune) rune {
		if unicode.Is(unicode.Mn, r) {
			return -1
		}
		return r
	}, norm.NFD.String(title))
	return strings.Trim(notSlugRe.ReplaceAllString(strings.ToLower(bare), "-"), "-")
}

// NextID fills in the pattern of an id: {n:K} with the number after the highest one of the ids
// in use that agree with the pattern in every other part, with at least K digits, {slug} and
// each field with its value. The ids in use are those of every node and those that the places
// of documents that are not loaded name.
// bondstone: REQ-EDT-007
func NextID(p *config.IDPattern, g *documents.Graph, values map[string]string) string {
	fill := func(part config.IDPart) string {
		switch part.Kind {
		case config.IDSlug:
			return values["slug"]
		case config.IDField:
			return values[part.Text]
		}
		return part.Text
	}
	expr := "^"
	digits := 0
	for _, part := range p.Parts {
		if part.Kind == config.IDNumber {
			expr += "([0-9]+)"
			digits = max(digits, part.Digits)
		} else {
			expr += regexp.QuoteMeta(fill(part))
		}
	}
	number := ""
	if digits > 0 {
		re := regexp.MustCompile(expr + "$")
		highest := ""
		use := func(id string) {
			if m := re.FindStringSubmatch(id); m != nil && higher(m[1], highest) {
				highest = strings.TrimLeft(m[1], "0")
			}
		}
		for id := range g.ByID {
			use(id)
		}
		for id := range g.Known {
			use(id)
		}
		number = after(highest)
	}
	var id strings.Builder
	for _, part := range p.Parts {
		if part.Kind == config.IDNumber {
			id.WriteString(strings.Repeat("0", max(part.Digits-len(number), 0)) + number)
		} else {
			id.WriteString(fill(part))
		}
	}
	return id.String()
}

// higher tells whether a number, written in digits, is higher than another. Numbers are
// compared as text, so that one with more digits than an integer holds counts too.
// bondstone: REQ-EDT-007
func higher(a, b string) bool {
	a, b = strings.TrimLeft(a, "0"), strings.TrimLeft(b, "0")
	if len(a) != len(b) {
		return len(a) > len(b)
	}
	return a > b
}

// after gives the number after one written in digits; "" stands for 0.
// bondstone: REQ-EDT-007
func after(n string) string {
	d := []byte(n)
	for i := len(d) - 1; i >= 0; i-- {
		if d[i] != '9' {
			d[i]++
			return string(d)
		}
		d[i] = '0'
	}
	return "1" + string(d)
}
