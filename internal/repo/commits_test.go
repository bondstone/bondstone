package repo

import (
	"slices"
	"strings"
	"testing"
)

// ids gives the id of each commit.
func ids(commits []Commit) []string {
	var out []string
	for _, c := range commits {
		out = append(out, c.ID)
	}
	return out
}

// The commits of a change are those that HEAD reaches and the base does not, each before those
// that descend from it and otherwise by id.
func TestChangeCommits(t *testing.T) {
	dir := newRepo(t, t.TempDir())
	commit(t, dir, "before")
	base := commit(t, dir, "base")
	gitIn(t, dir, "checkout", "-q", "-b", "side")
	side := commit(t, dir, "side")
	gitIn(t, dir, "checkout", "-q", "-b", "work", base)
	work := commit(t, dir, "work")
	gitIn(t, dir, "merge", "-q", "--no-ff", "side", "-m", "merge")
	merge := gitIn(t, dir, "rev-parse", "HEAD")
	last := commit(t, dir, "last")
	// A commit on the base's branch after the change left it is none of the change.
	gitIn(t, dir, "checkout", "-q", "main")
	later := commit(t, dir, "later")
	gitIn(t, dir, "checkout", "-q", "work")

	head, commits, env := ChangeCommits(dir, later)
	if env != nil {
		t.Fatal(env.Message)
	}
	if head != last {
		t.Errorf("head %s, want %s", head, last)
	}
	sides := []string{side, work}
	slices.Sort(sides)
	want := []string{sides[0], sides[1], merge, last}
	if got := ids(commits); !slices.Equal(got, want) {
		t.Fatalf("commits %v, want %v", got, want)
	}
	if got := commits[2].Parents; !slices.Equal(got, []string{work, side}) {
		t.Errorf("the parents of the merge %v, want %v", got, []string{work, side})
	}
	if got := commits[3].Message; got != "last\n" {
		t.Errorf("message %q", got)
	}

	if _, none, env := ChangeCommits(dir, last); env != nil || len(none) != 0 {
		t.Errorf("from HEAD itself: %v, %v", none, env)
	}
}

// A message is read from the commit as stored, never through a replace ref, with every line
// ending in LF and without a byte-order mark at its start.
func TestChangeCommitsReadsMessagesAsStored(t *testing.T) {
	dir := newRepo(t, t.TempDir())
	base := commit(t, dir, "base")
	put(t, dir, ".git/message", "\xEF\xBB\xBFSubject\r\n\r\n  Spec-Impact: caf\xe9\r\n")
	// git rewrites bytes that are not UTF-8 unless it is told another encoding.
	gitIn(t, dir, "-c", "i18n.commitEncoding=ISO-8859-1", "commit", "-q", "--allow-empty", "--cleanup=verbatim", "-F", ".git/message")
	id := gitIn(t, dir, "rev-parse", "HEAD")
	gitIn(t, dir, "checkout", "-q", "-b", "other", base)
	other := commit(t, dir, "another message")
	gitIn(t, dir, "checkout", "-q", "main")
	gitIn(t, dir, "replace", id, other)

	_, commits, env := ChangeCommits(dir, base)
	if env != nil {
		t.Fatal(env.Message)
	}
	if got := ids(commits); !slices.Equal(got, []string{id}) {
		t.Fatalf("commits %v, want %v", got, id)
	}
	if got, want := commits[0].Message, "Subject\n\n  Spec-Impact: caf\xe9\n"; !strings.HasPrefix(got, want) {
		t.Errorf("message %q, want %q", got, want)
	}
}
