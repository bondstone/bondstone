package repo

import (
	"bufio"
	"bytes"
	"errors"
	"os"
	"os/exec"
	"runtime"
	"slices"
	"strings"
)

// localEnv are the variables by which git is told of a repository: a hook that sets them would
// turn a command on another repository into one on the repository it runs in.
var localEnv = []string{
	"GIT_DIR", "GIT_WORK_TREE", "GIT_INDEX_FILE", "GIT_OBJECT_DIRECTORY", "GIT_ALTERNATE_OBJECT_DIRECTORIES",
	"GIT_COMMON_DIR", "GIT_PREFIX", "GIT_SHALLOW_FILE", "GIT_GRAFT_FILE", "GIT_IMPLICIT_WORK_TREE",
	"GIT_REPLACE_REF_BASE", "GIT_NO_REPLACE_OBJECTS", "GIT_INTERNAL_SUPER_PREFIX",
}

// Environ gives the environment of the process without the variables named.
func Environ(without ...string) []string {
	return slices.DeleteFunc(os.Environ(), func(v string) bool {
		name, _, _ := strings.Cut(v, "=")
		return slices.ContainsFunc(without, func(w string) bool {
			// Windows does not tell the case of a variable's name apart.
			return name == w || runtime.GOOS == "windows" && strings.EqualFold(name, w)
		})
	})
}

// LongPaths lets Git for Windows reach a path longer than 260 characters, such as a file of a
// bare repository deep in the git folder of a clone; every other build of git ignores it.
var LongPaths = []string{"-c", "core.longpaths=true"}

// BareCommand gives a git command on a bare repository, which reads that repository whatever
// git's variables say, with nothing on its standard input and messages in English.
func BareCommand(gitDir string, args ...string) *exec.Cmd {
	cmd := exec.Command("git", slices.Concat(LongPaths, []string{"--no-replace-objects", "--git-dir=" + gitDir}, args)...)
	cmd.Env = append(Environ(append(localEnv, "LC_ALL")...), "LC_ALL=C")
	return cmd
}

// AtTree gives the files of a commit of a bare repository, those below the folder under, or all
// of them when under is "", keyed by their paths in the repository, as git stores them. Close it
// when done.
func AtTree(gitDir, commit, under string) (*Repo, error) {
	args := []string{"ls-tree", "-r", "-z", "--full-tree", commit}
	if under != "" {
		args = append(args, "--", under)
	}
	ls := BareCommand(gitDir, args...)
	// A folder whose name starts with : is no magic of a pathspec.
	ls.Args = slices.Insert(ls.Args, 1, "--literal-pathspecs")
	var stderr bytes.Buffer
	ls.Stderr = &stderr
	out, err := ls.Output()
	if err != nil {
		if msg := strings.TrimSpace(stderr.String()); msg != "" {
			return nil, errors.New(msg)
		}
		return nil, err
	}
	r := &Repo{Root: gitDir, Files: map[string]Entry{}}
	for _, rec := range split0(out) {
		// <mode> SP <type> SP <object> TAB <path>
		tab := strings.IndexByte(rec, '\t')
		if tab < 0 {
			continue
		}
		about, path := strings.Fields(rec[:tab]), rec[tab+1:]
		if len(about) != 3 || under != "" && !strings.HasPrefix(path, under+"/") {
			continue
		}
		r.Files[path] = Entry{Path: path, Symlink: about[0] == "120000", Gitlink: about[0] == "160000", Tracked: true, Object: about[2]}
	}
	// The process that reads the blobs is started here, with the environment of a bare
	// repository; reading then goes as for a commit of the repository itself.
	cat := BareCommand(gitDir, "cat-file", "--batch")
	in, err := cat.StdinPipe()
	if err != nil {
		return nil, err
	}
	pipe, err := cat.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := cat.Start(); err != nil {
		return nil, err
	}
	r.objects = &catFile{cmd: cat, in: in, out: bufio.NewReader(pipe)}
	return r, nil
}
