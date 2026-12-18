package repo

import (
	"errors"
	"strconv"
	"strings"
	"time"
)

// CommitTime gives the time at which a commit of the repository at root was committed, in UTC,
// as its object stores it.
// bondstone: REQ-SET-003
func CommitTime(root, commit string) (time.Time, error) {
	id, ok := commitOf(root, commit)
	if !ok {
		return time.Time{}, errors.New(commit + " names no commit of this repository")
	}
	objects := &catFile{root: root}
	defer objects.close()
	b, err := objects.read(id)
	if err != nil {
		return time.Time{}, err
	}
	headers, _, _ := strings.Cut(string(b), "\n\n")
	for _, line := range strings.Split(headers, "\n") {
		if !strings.HasPrefix(line, "committer ") {
			continue
		}
		// committer <name> <email> <seconds> <zone>
		fields := strings.Fields(line)
		if len(fields) < 3 {
			break
		}
		seconds, err := strconv.ParseInt(fields[len(fields)-2], 10, 64)
		if err != nil {
			break
		}
		return time.Unix(seconds, 0).UTC(), nil
	}
	return time.Time{}, errors.New("the commit " + id + " has no time of commit")
}
