// Package code reads the code of a repository: the files that the profile calls code, the
// tags in them, and the region of code that each tag covers.
package code

// File is what Parse gives for one file.
type File struct {
	Lines []Line // Lines[i] is line i+1
	Tags  []*Tag
}

// Line is one line of a file, as its bytes are.
type Line struct {
	Text   string // without the LF and the CR directly before it
	Indent int    // the spaces and tabs before the first other byte, each counting one
	Blank  bool   // only spaces and tabs
}

// Tag is a line that carries ids of nodes, and the region of code that it covers.
type Tag struct {
	Line        int // from 1
	Column      int // of bondstone:, in bytes from 1
	IDs         []ID
	First, Last int // the region is lines First to Last; empty when Last < First
}

// Covers tells whether the region of the tag holds a line.
func (t *Tag) Covers() bool { return t.Last >= t.First }

// ID is an id that a tag names.
type ID struct {
	Text   string
	Column int // of its first byte, from 1
}

// Parse reads the bytes of one file: its lines, its tags and the region of each tag.
func Parse(b []byte, marks []string) *File {
	f := &File{Lines: splitLines(b)}
	for i, l := range f.Lines {
		if t := readTag(l.Text, marks); t != nil {
			t.Line = i + 1
			f.Tags = append(f.Tags, t)
		}
	}
	findRegions(f, marks)
	return f
}
