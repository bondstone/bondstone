package repo

import "strings"

// UserName gives git config user.name as git resolves it in this repository, or "" when it is
// not set or git cannot say.
// bondstone: REQ-EDT-008
func (r *Repo) UserName() string {
	out, err := git(r.Root, "config", "user.name")
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}
