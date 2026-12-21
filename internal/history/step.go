package history

import "github.com/bondstone/bondstone/internal/repo"

// Step gives what one commit of the change, or the work that is not committed, did to the files:
// those of head compared with those of one of its parents, as the whole change compares files.
// Its graphs, and how its nodes changed, are those of the whole change, so that what its code
// traces to is found among the nodes of the working tree.
// bondstone: REQ-EXM-004
func Step(whole *Change, head, parent *repo.Repo) *Change {
	c := *whole
	c.HeadRepo, c.BaseRepo = withoutShared(head, parent), withoutShared(parent, head)
	c.Files = changedFiles(c.disk, c.HeadRepo, c.BaseRepo)
	return &c
}

// withoutShared gives a repository without the files that both hold as the same blob, which
// differ in nothing, so that comparing two commits does not read every file of them.
// bondstone: REQ-EXM-004
func withoutShared(r, other *repo.Repo) *repo.Repo {
	out := *r
	out.Files = map[string]repo.Entry{}
	for path, e := range r.Files {
		if o, ok := other.Files[path]; ok && e.Object != "" && o == e {
			continue
		}
		out.Files[path] = e
	}
	return &out
}
