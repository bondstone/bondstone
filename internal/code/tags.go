package code

import (
	"strings"

	"github.com/bondstone/bondstone/internal/config"
)

// BuiltinMarks are the comment marks that every file has, in this order.
var BuiltinMarks = []string{"#", "//", "--", ";", "%", "*", "/*", "*/", "<!--", "-->"}

// tagWord is what a comment holds to be a tag, before its ids.
const tagWord = "bondstone:"

// Marks gives the comment marks of a file: the built-in ones, then those of every entry of
// code.comments in the profile whose files match the path.
// bondstone: REQ-TAG-002
func Marks(m *config.Model, path string) []string {
	marks := append([]string(nil), BuiltinMarks...)
	comments := m.Profile.Code.Comments
	for i := range comments {
		if comments[i].Files.Match(path) {
			marks = append(marks, comments[i].Marks...)
		}
	}
	return marks
}

// readTag reads a line as a tag: the first bondstone: counts; what stands between the
// indentation and it is one run or more, split at spaces and tabs, each made of marks alone;
// after it come the ids, split at spaces, tabs, commas and CR, once the runs at the end that
// are marks alone are dropped, at least one. It gives nil when the line is no tag, and leaves
// the line of the tag to the caller.
// bondstone: REQ-TAG-002, REQ-TAG-003
func readTag(s string, marks []string) *Tag {
	at := strings.Index(s, tagWord)
	if at < 0 {
		return nil
	}
	before := strings.FieldsFunc(s[:at], func(r rune) bool { return r == ' ' || r == '\t' })
	if len(before) == 0 {
		return nil
	}
	for _, run := range before {
		if !marksAlone(run, marks) {
			return nil
		}
	}
	rest := at + len(tagWord)
	var ids []ID
	for i := rest; i < len(s); {
		if isSeparator(s[i]) {
			i++
			continue
		}
		j := i
		for j < len(s) && !isSeparator(s[j]) {
			j++
		}
		ids = append(ids, ID{Text: s[i:j], Column: i + 1})
		i = j
	}
	for len(ids) > 0 && marksAlone(ids[len(ids)-1].Text, marks) {
		ids = ids[:len(ids)-1]
	}
	if len(ids) == 0 {
		return nil
	}
	return &Tag{Column: at + 1, IDs: ids}
}

func isSeparator(c byte) bool { return c == ' ' || c == '\t' || c == ',' || c == '\r' }

// marksAlone tells whether a run can be cut, from its start to its end, into marks.
func marksAlone(run string, marks []string) bool {
	if run == "" {
		return false
	}
	can := make([]bool, len(run)+1)
	can[0] = true
	for i := 0; i < len(run); i++ {
		if !can[i] {
			continue
		}
		for _, m := range marks {
			if m != "" && strings.HasPrefix(run[i:], m) {
				can[i+len(m)] = true
			}
		}
	}
	return can[len(run)]
}
