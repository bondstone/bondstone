package sources

import (
	"bytes"
	"os/exec"
	"runtime"
	"slices"
	"strings"

	"github.com/bondstone/bondstone/internal/repo"
)

// command gives the git command of a source on its bare repository.
func command(bare string, args ...string) *exec.Cmd {
	return repo.BareCommand(bare, args...)
}

// reaching gives a git command that may reach a URL: it has no terminal to read from and no
// program to ask for a credential with, so that it uses only the credentials git already has,
// and fails instead of asking for any.
// bondstone: REQ-CMP-017
func reaching(bare string, args ...string) *exec.Cmd {
	cmd := command(bare, args...)
	cmd.Env = append(without(cmd.Env, "GIT_TERMINAL_PROMPT", "GIT_ASKPASS", "SSH_ASKPASS",
		"SSH_ASKPASS_REQUIRE", "GIT_ALLOW_PROTOCOL", "GCM_INTERACTIVE"),
		"GIT_TERMINAL_PROMPT=0",
		// Set and empty, it keeps git from core.askPass and SSH_ASKPASS too.
		"GIT_ASKPASS=",
		"SSH_ASKPASS_REQUIRE=never",
		// Git Credential Manager asks in a window of its own.
		"GCM_INTERACTIVE=never",
		// No url.<base>.insteadOf leads to a transport that runs a command.
		"GIT_ALLOW_PROTOCOL=https:http:ssh:git:file",
	)
	ownSession(cmd)
	return cmd
}

// without removes the variables named from an environment.
func without(env []string, names ...string) []string {
	return slices.DeleteFunc(env, func(v string) bool {
		name, _, _ := strings.Cut(v, "=")
		return slices.ContainsFunc(names, func(n string) bool {
			// Windows does not tell the case of a variable's name apart.
			return name == n || runtime.GOOS == "windows" && strings.EqualFold(name, n)
		})
	})
}

// run runs a command of git and gives its standard output, and what it reported when it failed.
func run(cmd *exec.Cmd) (out, reported string, ok bool) {
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		reported = stderr.String()
		if strings.TrimSpace(reported) == "" {
			reported = err.Error()
		}
		return stdout.String(), reported, false
	}
	return stdout.String(), "", true
}

// said gives what git reported as one line: its lines, without the advice it closes a failed
// connection with, and without the user info of the source.
func said(src Source, reported string) string {
	var lines []string
	for _, line := range strings.Split(Redact(src, reported), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || line == "Please make sure you have the correct access rights" || line == "and the repository exists." {
			continue
		}
		lines = append(lines, line)
	}
	return strings.TrimSuffix(strings.Join(lines, " "), ".")
}
