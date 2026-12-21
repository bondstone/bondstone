package athand

import (
	"os"
	"path/filepath"
	"slices"
	"sync"

	"github.com/bondstone/bondstone/internal/code"
	"github.com/bondstone/bondstone/internal/config"
	"github.com/bondstone/bondstone/internal/diag"
	"github.com/bondstone/bondstone/internal/history"
	"github.com/bondstone/bondstone/internal/repo"
)

// Files gives the files at hand, one for each path of the input, in its order: its kind of
// change, whether the profile reads it as code, which document it is, which view generates it,
// and the tags of a code file. A file that does not exist yet is code when the profile will
// read it as such once it is written: it matches the globs of code, lies below no other
// repository, and .gitignore does not ignore it. The error is git's.
// bondstone: REQ-AGT-002
func Files(in Input) ([]File, *diag.EnvError) {
	codeFiles := map[string]bool{}
	for _, path := range code.Files(in.Repo, in.Model) {
		codeFiles[path] = true
	}
	views := map[string]string{}
	for _, v := range in.Made {
		views[v.File] = v.Name
	}
	// The code files of the base, listed once when a deleted file first asks.
	codeAtBase := sync.OnceValue(func() []string { return code.Files(in.Change.BaseRepo, in.Model) })
	files := make([]File, len(in.Paths))
	var unwritten []string // paths that no file is at, and that the profile would read as code
	for i, path := range in.Paths {
		there := exists(in.Repo, path)
		f := File{Path: path, Change: history.Added, View: views[path], Code: codeFiles[path]}
		if there {
			f.Change = history.Modified
		}
		if d := in.Graph.Path[path]; d != nil {
			f.Document = d.Node.ID
		}
		if !there && f.Change == history.Added && wouldBeCode(in.Model, path) && !in.Repo.InOther(path) {
			unwritten = append(unwritten, path)
		}
		if f.Code {
			f.Tags = tagsOf(in.Repo, in.Model, path)
		}
		if in.Change != nil {
			againstBase(in, &f, there, codeAtBase)
		}
		files[i] = f
	}
	ignored, envErr := in.Repo.Ignored(unwritten)
	if envErr != nil {
		return nil, envErr
	}
	for _, path := range unwritten {
		for i := range files {
			if files[i].Path == path {
				files[i].Code = !ignored[path]
			}
		}
	}
	return files, nil
}

// againstBase gives a file at hand its kind of change since the base: added when the base does
// not have it, deleted when the working tree no longer does, and modified otherwise. A deleted
// file is read as the base has it: its document, whether it is code, and its tags.
// bondstone: REQ-AGT-007
func againstBase(in Input, f *File, there bool, codeAtBase func() []string) {
	base := in.Change.BaseRepo
	switch {
	case !base.Present(f.Path):
		f.Change = history.Added
	case there:
		f.Change = history.Modified
	default:
		f.Change = history.Deleted
		if d := in.Change.BaseGraph.Path[f.Path]; d != nil {
			f.Document = d.Node.ID
		}
		if _, ok := slices.BinarySearch(codeAtBase(), f.Path); ok {
			f.Code, f.Tags = true, tagsOf(base, in.Model, f.Path)
		}
	}
}

// exists tells whether something is at a path of the working tree.
func exists(r *repo.Repo, path string) bool {
	_, err := os.Lstat(filepath.Join(r.Root, filepath.FromSlash(path)))
	return err == nil
}

// wouldBeCode tells whether a path matches a glob of code.include and none of code.exclude.
func wouldBeCode(m *config.Model, path string) bool {
	matches := func(globs []config.PathGlob) bool {
		for i := range globs {
			if globs[i].Match(path) {
				return true
			}
		}
		return false
	}
	return matches(m.Profile.Code.Include) && !matches(m.Profile.Code.Exclude)
}

// tagsOf reads the tags of a code file at hand from the bytes that the check reads, with their
// lines, so that line endings, a byte-order mark and the encoding of other text change nothing.
// bondstone: REQ-AGT-003
func tagsOf(r *repo.Repo, m *config.Model, path string) []Tag {
	b, err := r.Read(path)
	if err != nil {
		return nil // not read, as by the check
	}
	var out []Tag
	for _, t := range code.Parse(b, code.Marks(m, path)).Tags {
		tag := Tag{Line: t.Line}
		for _, id := range t.IDs {
			tag.IDs = append(tag.IDs, id.Text)
		}
		out = append(out, tag)
	}
	return out
}
