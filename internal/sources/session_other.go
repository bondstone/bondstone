//go:build !unix

package sources

import "os/exec"

// ownSession does nothing where there is no session to start.
func ownSession(*exec.Cmd) {}
