package repo

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"strconv"
	"strings"

	"github.com/bondstone/bondstone/internal/diag"
)

// AtCommit gives the files of a commit of the repository at root: every file that the commit
// holds, and nothing of the working tree or of git's ignore rules. Close it when done.
// bondstone: REQ-HIS-005
func AtCommit(root, commit string) (*Repo, *diag.EnvError) {
	out, err := git(root, "ls-tree", "-r", "-z", "--full-tree", commit)
	if err != nil {
		return nil, &diag.EnvError{
			Message: fmt.Sprintf("git could not list the files of the commit %s: %v", commit, err),
			Hint:    "Make sure that this clone holds the commit, such as with git fetch --unshallow, and run again.",
		}
	}
	r := &Repo{Root: root, Files: map[string]Entry{}, objects: &catFile{root: root}}
	for _, rec := range split0(out) {
		// <mode> SP <type> SP <object> TAB <path>
		tab := strings.IndexByte(rec, '\t')
		if tab < 0 {
			continue
		}
		about, path := strings.Fields(rec[:tab]), rec[tab+1:]
		if len(about) != 3 {
			continue
		}
		r.Files[path] = Entry{Path: path, Symlink: about[0] == "120000", Gitlink: about[0] == "160000", Tracked: true, Object: about[2]}
	}
	r.findOthers(nil)
	return r, nil
}

// catFile reads blobs through one git cat-file process, started on the first read, so that a
// thousand files do not cost a thousand processes.
type catFile struct {
	root string
	cmd  *exec.Cmd
	in   io.WriteCloser
	out  *bufio.Reader
}

func (c *catFile) start() error {
	if c.cmd != nil {
		return nil
	}
	cmd := exec.Command("git", "--no-replace-objects", "-C", c.root, "cat-file", "--batch")
	in, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	c.cmd, c.in, c.out = cmd, in, bufio.NewReader(out)
	return nil
}

// read gives the bytes of a blob as git stores them: no filter, no line-ending conversion, no
// replace ref.
// bondstone: REQ-HIS-005
func (c *catFile) read(object string) ([]byte, error) {
	if err := c.start(); err != nil {
		return nil, err
	}
	if _, err := io.WriteString(c.in, object+"\n"); err != nil {
		return nil, err
	}
	// <object> SP <type> SP <size> LF <bytes> LF, or <object> SP missing LF
	header, err := c.out.ReadString('\n')
	if err != nil {
		return nil, err
	}
	about := strings.Fields(header)
	if len(about) != 3 {
		return nil, errors.New("git does not hold the object " + object)
	}
	size, err := strconv.Atoi(about[2])
	if err != nil {
		return nil, err
	}
	content := make([]byte, size+1)
	if _, err := io.ReadFull(c.out, content); err != nil {
		return nil, err
	}
	return bytes.Clone(content[:size]), nil
}

// close ends the process, if one was started.
func (c *catFile) close() error {
	if c.cmd == nil {
		return nil
	}
	cmd := c.cmd
	c.cmd = nil
	c.in.Close()
	return cmd.Wait()
}
