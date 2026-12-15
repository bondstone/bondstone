package sources

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/bondstone/bondstone/internal/diag"
	"github.com/bondstone/bondstone/internal/repo"
)

// Fetch fetches the ref of a source into its bare repository and gives the commit that the ref
// names, or the commit itself when the ref is one. A source is fetched once in a run.
// bondstone: REQ-CMP-015
func (s *Store) Fetch(src Source) (string, *diag.EnvError) {
	once := src.URL + "\x00" + src.Ref
	if commit, ok := s.heads[once]; ok {
		return commit, nil
	}
	bare, envErr := s.ensure(src)
	if envErr != nil {
		return "", envErr
	}
	rev := src.Ref
	if IsCommit(src.Ref) {
		// git 2.25 fetches a commit by its id from any server only with what holds it.
		if reported := fetchAll(bare, src); reported != "" {
			return "", couldNotFetch(src, reported)
		}
	} else {
		full, reported := advertised(bare, src)
		if reported != "" {
			return "", couldNotFetch(src, reported)
		}
		if full == "" {
			return "", namesNothing(src)
		}
		if reported := fetchRef(bare, src, full); reported != "" {
			return "", couldNotFetch(src, reported)
		}
		rev = "FETCH_HEAD"
	}
	commit, ok := resolve(bare, rev)
	if !ok {
		return "", namesNothing(src)
	}
	if envErr := keep(bare, src, commit); envErr != nil {
		return "", envErr
	}
	s.heads[once] = commit
	return commit, nil
}

// ensure makes the bare repository of a source when it is not there.
func (s *Store) ensure(src Source) (string, *diag.EnvError) {
	dir, found := s.Folder()
	if !found {
		return "", cannotWrite(errors.New("git names no common folder of the repository"))
	}
	bare := s.bare(src.URL)
	if _, err := os.Stat(filepath.Join(bare, "HEAD")); err == nil {
		return bare, nil
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", cannotWrite(err)
	}
	cmd := exec.Command("git", slices.Concat(repo.LongPaths, []string{"init", "--bare", "-q", bare})...)
	cmd.Env = repo.BareCommand(bare).Env
	if _, reported, ok := run(cmd); !ok {
		return "", cannotWrite(errors.New(said(src, reported)))
	}
	return bare, nil
}

// advertised gives the ref of the source's server that its name stands for, or "" when the
// server has none, and what git reported when the server could not be asked.
func advertised(bare string, src Source) (full, reported string) {
	out, reported, ok := run(reaching(bare, "ls-remote", src.Git))
	if !ok {
		return "", reported
	}
	var names []string
	for _, line := range strings.Split(out, "\n") {
		if _, name, ok := strings.Cut(strings.TrimRight(line, "\r"), "\t"); ok {
			names = append(names, name)
		}
	}
	return choose(names, src.Ref), ""
}

// choose gives the ref that a name stands for among those a server lists, as git fetch chooses
// it: a tag comes before a branch of the same name.
// bondstone: REQ-CMP-015
func choose(listed []string, ref string) string {
	for _, full := range []string{ref, "refs/" + ref, "refs/tags/" + ref, "refs/heads/" + ref, "refs/remotes/" + ref, "refs/remotes/" + ref + "/HEAD"} {
		if slices.Contains(listed, full) {
			return full
		}
	}
	return ""
}

// fetchRef fetches one ref, and gives what git reported when it failed.
func fetchRef(bare string, src Source, refspecs ...string) string {
	args := append([]string{"-c", "gc.auto=0", "fetch", "--no-tags", "-q", src.Git}, refspecs...)
	if _, reported, ok := run(reaching(bare, args...)); !ok {
		return reported
	}
	return ""
}

// fetchAll fetches every branch and tag, and gives what git reported when it failed.
func fetchAll(bare string, src Source) string {
	return fetchRef(bare, src, "+refs/heads/*:refs/bondstone/heads/*", "+refs/tags/*:refs/bondstone/tags/*")
}

// keep keeps a fetched commit by a ref of its own, so that no gc prunes a commit that a branch
// or a worktree pins.
// bondstone: REQ-CMP-015
func keep(bare string, src Source, commit string) *diag.EnvError {
	if _, reported, ok := run(command(bare, "update-ref", "refs/bondstone/"+commit, commit)); !ok {
		return cannotWrite(errors.New(said(src, reported)))
	}
	return nil
}

func couldNotFetch(src Source, reported string) *diag.EnvError {
	return &diag.EnvError{
		Message: src.Name() + " could not be fetched: " + said(src, reported),
		Hint: "Check that the URL reaches the repository with git ls-remote, with the credentials that git " +
			"already has, and run bondstone update again.",
	}
}

func namesNothing(src Source) *diag.EnvError {
	return &diag.EnvError{
		Message: src.Name() + ": the source has no tag, branch or commit " + src.Ref,
		Hint:    "Name a tag, a branch or a commit that the source has.",
	}
}

func cannotWrite(err error) *diag.EnvError {
	return &diag.EnvError{
		Message: "the folder of fetched sources cannot be written: " + strings.TrimSuffix(err.Error(), "."),
		Hint:    "Make the git folder of the repository writable and run bondstone update again.",
	}
}

// FetchPinned fetches a commit that pins a source and that is not fetched yet, whatever the
// source's ref names by now.
// bondstone: REQ-CMP-010
func (s *Store) FetchPinned(src Source, commit string) *diag.EnvError {
	bare, envErr := s.ensure(src)
	if envErr != nil {
		return envErr
	}
	reported := fetchAll(bare, src)
	if _, ok := resolve(bare, commit); !ok && reported == "" && !IsCommit(src.Ref) {
		// A ref such as refs/pull/1/head is neither a branch nor a tag.
		var full string
		if full, reported = advertised(bare, src); reported == "" && full != "" {
			reported = fetchRef(bare, src, full)
		}
	}
	if _, ok := resolve(bare, commit); !ok {
		msg := "the commit " + commit[:min(12, len(commit))] + " of " + src.Name() + " that is pinned cannot be fetched"
		if reported != "" {
			msg += ": " + said(src, reported)
		}
		return &diag.EnvError{Message: msg, Hint: "Only the user can agree to move the pin, with bondstone update."}
	}
	return keep(bare, src, commit)
}
