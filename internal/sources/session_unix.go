//go:build unix

package sources

import (
	"os/exec"
	"syscall"
)

// ownSession starts a command in a session of its own, which has no controlling terminal, so
// that neither git nor ssh has one to open.
// bondstone: REQ-CMP-017
func ownSession(cmd *exec.Cmd) { cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true} }
