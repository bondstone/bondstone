package repo

import (
	"errors"
	"fmt"
	"os/exec"
	"strings"

	"github.com/bondstone/bondstone/internal/diag"
)

// Base is the commit that a check compares the repository with.
type Base struct {
	Ref    string // as the output names it
	Commit string // its full id
}

// FindBase gives the base of the repository at root: the commit where HEAD left the commit that
// rev names, when named says that a revision was given, and otherwise the commit where HEAD left
// the copy of the target branch that counts. Only refs and objects are read, never the network.
// bondstone: REQ-HIS-003
func FindBase(root, rev, target string, named bool) (Base, *diag.EnvError) {
	if _, ok := commitOf(root, "HEAD"); !ok {
		return Base{}, &diag.EnvError{
			Message: "the repository has no commit to compare with",
			Hint:    "Commit the work first, or run bondstone check without --base.",
		}
	}
	ref, commit := rev, ""
	if named {
		var ok bool
		if commit, ok = commitOf(root, rev); !ok {
			return Base{}, &diag.EnvError{
				Message: rev + " names no commit of this repository",
				Hint:    "Name a branch, a tag or a commit that this repository has, such as --base=HEAD.",
			}
		}
	} else {
		var env *diag.EnvError
		if ref, commit, env = targetCopy(root, target); env != nil {
			return Base{}, env
		}
	}
	left, err := mergeBase(root, "HEAD", commit)
	var exit *exec.ExitError
	switch {
	case err == nil:
		return Base{Ref: ref, Commit: left}, nil
	// git ends with status 1, and says nothing, when the two have no commit in common.
	case !errors.As(err, &exit) || exit.ExitCode() != 1:
		return Base{}, &diag.EnvError{
			Message: fmt.Sprintf("git could not find where HEAD left %s: %v", ref, err),
			Hint:    "Make sure that git works in this repository, such as with git log.",
		}
	}
	head := "HEAD"
	if branch, ok := strings.CutPrefix(headBranch(root), "refs/heads/"); ok {
		head = branch
	}
	if out, err := git(root, "rev-parse", "--is-shallow-repository"); err == nil && strings.TrimSpace(string(out)) == "true" {
		return Base{}, &diag.EnvError{
			Message: fmt.Sprintf("%s and %s have no commit in common in this clone", head, ref),
			Hint:    "Fetch the full history, such as with git fetch --unshallow, and run again.",
		}
	}
	return Base{}, &diag.EnvError{
		Message: fmt.Sprintf("%s and %s have no commit in common", head, ref),
		Hint:    fmt.Sprintf("Name a base that shares history with %s, or run bondstone check without --base.", head),
	}
}

// targetCopy gives the copy of the target branch that counts, as the output names it, and the
// commit it is at. The local copy is refs/heads/<target>; the remote one is the branch that the
// local one tracks, or else that of origin. With both, the one that the work left later counts,
// and the remote one when neither was; on the target branch itself only the remote one does.
// bondstone: REQ-HIS-002
func targetCopy(root, target string) (ref, commit string, env *diag.EnvError) {
	local, hasLocal := commitOf(root, "refs/heads/"+target)
	remoteRef, remote := "", ""
	if hasLocal {
		out, err := git(root, "for-each-ref", "--format=%(upstream)", "refs/heads/"+target)
		if upstream := strings.TrimSpace(string(out)); err == nil && strings.HasPrefix(upstream, "refs/remotes/") {
			if c, ok := commitOf(root, upstream); ok {
				remoteRef, remote = upstream, c
			}
		}
	}
	if remoteRef == "" {
		if c, ok := commitOf(root, "refs/remotes/origin/"+target); ok {
			remoteRef, remote = "refs/remotes/origin/"+target, c
		}
	}
	hasRemote := remoteRef != ""
	remoteName := strings.TrimPrefix(remoteRef, "refs/remotes/")
	switch {
	case headBranch(root) == "refs/heads/"+target:
		if !hasRemote {
			return "", "", &diag.EnvError{
				Message: fmt.Sprintf("the target branch %s has no remote copy to compare with, and this is %s", target, target),
				Hint:    "Name a base with --base=<rev>, or run bondstone check without --base.",
			}
		}
		return remoteName, remote, nil
	case !hasLocal && !hasRemote:
		return "", "", &diag.EnvError{
			Message: fmt.Sprintf("the target branch %s has neither a local nor a remote copy", target),
			Hint: fmt.Sprintf("Fetch or create %s, name a base with --base=<rev>, or correct target in %s/profile.yaml.",
				target, ConfigDir),
		}
	case !hasRemote:
		return target, local, nil
	case !hasLocal:
		return remoteName, remote, nil
	}
	fromLocal, errLocal := mergeBase(root, "HEAD", local)
	fromRemote, errRemote := mergeBase(root, "HEAD", remote)
	if errLocal == nil && (errRemote != nil || fromLocal != fromRemote && isAncestor(root, fromRemote, fromLocal)) {
		return target, local, nil
	}
	return remoteName, remote, nil
}

// CommitOf gives the id of the commit that a revision names, and whether it names one.
func CommitOf(root, rev string) (string, bool) { return commitOf(root, rev) }

// IsAncestor tells whether a commit is an ancestor of another, or that commit itself.
func IsAncestor(root, ancestor, of string) bool { return isAncestor(root, ancestor, of) }

// OnTarget tells whether the local copy of the target branch, or its remote copy, the branch that
// the local one tracks or else that of origin, reaches a commit.
func OnTarget(root, target, commit string) bool {
	if local, ok := commitOf(root, "refs/heads/"+target); ok {
		if isAncestor(root, commit, local) {
			return true
		}
		out, err := git(root, "for-each-ref", "--format=%(upstream)", "refs/heads/"+target)
		if upstream := strings.TrimSpace(string(out)); err == nil && strings.HasPrefix(upstream, "refs/remotes/") {
			if remote, ok := commitOf(root, upstream); ok {
				return isAncestor(root, commit, remote)
			}
		}
	}
	remote, ok := commitOf(root, "refs/remotes/origin/"+target)
	return ok && isAncestor(root, commit, remote)
}

// commitOf gives the id of the commit that a revision names. A revision that starts with a dash
// names none, so that git never takes it as an option.
func commitOf(root, rev string) (string, bool) {
	if rev == "" || strings.HasPrefix(rev, "-") {
		return "", false
	}
	out, err := git(root, "rev-parse", "--verify", "-q", rev+"^{commit}")
	id := strings.TrimSpace(string(out))
	return id, err == nil && id != ""
}

// headBranch gives the full name of the branch that HEAD is on, or "" when it is detached.
func headBranch(root string) string {
	out, err := git(root, "symbolic-ref", "-q", "HEAD")
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

// mergeBase gives the commit where two commits left each other.
func mergeBase(root, a, b string) (string, error) {
	out, err := git(root, "merge-base", a, b)
	return strings.TrimSpace(string(out)), err
}

// isAncestor tells whether a commit is an ancestor of another.
func isAncestor(root, ancestor, of string) bool {
	_, err := git(root, "merge-base", "--is-ancestor", ancestor, of)
	return err == nil
}

// TargetBranch gives the branch that changes of the repository at root are merged into, as far as
// it can be told without the network: the branch that refs/remotes/origin/HEAD names, from
// origin, else the branch that HEAD is on, from current; "" from "" when neither exists, as with
// a detached HEAD and no remote.
// bondstone: REQ-SET-008
func TargetBranch(root string) (branch, from string) {
	if out, err := git(root, "symbolic-ref", "-q", "refs/remotes/origin/HEAD"); err == nil {
		if named, ok := strings.CutPrefix(strings.TrimSpace(string(out)), "refs/remotes/origin/"); ok && named != "" {
			return named, "origin"
		}
	}
	if current, ok := strings.CutPrefix(headBranch(root), "refs/heads/"); ok && current != "" {
		return current, "current"
	}
	return "", ""
}
