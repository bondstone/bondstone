package sources

import (
	"strings"
	"testing"
)

// A command that may reach a URL can ask for no credential.
func TestReachingEnvironment(t *testing.T) {
	t.Setenv("GIT_DIR", "/elsewhere")
	t.Setenv("SSH_ASKPASS", "/ask")
	t.Setenv("GIT_ASKPASS", "/ask")
	cmd := reaching("/bare", "ls-remote", "x")
	env := map[string]string{}
	for _, v := range cmd.Env {
		name, value, _ := strings.Cut(v, "=")
		// Windows holds variables without a name, such as =C:.
		if _, twice := env[name]; twice && name != "" {
			t.Errorf("%s is set twice", name)
		}
		env[name] = value
	}
	for name, want := range map[string]string{
		"GIT_TERMINAL_PROMPT": "0", "GIT_ASKPASS": "", "SSH_ASKPASS_REQUIRE": "never",
		"GIT_ALLOW_PROTOCOL": "https:http:ssh:git:file", "LC_ALL": "C",
	} {
		if got, ok := env[name]; !ok || got != want {
			t.Errorf("%s is %q, %v, want %q", name, got, ok, want)
		}
	}
	for _, name := range []string{"SSH_ASKPASS", "GIT_DIR"} {
		if _, ok := env[name]; ok {
			t.Errorf("%s is set", name)
		}
	}
	if cmd.Stdin != nil {
		t.Error("standard input is not empty")
	}
}
