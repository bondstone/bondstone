package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"unicode/utf16"

	"github.com/rogpeppe/go-internal/testscript"

	"github.com/bondstone/bondstone/internal/cli"
	"github.com/bondstone/bondstone/internal/version"
)

// Environment variables that the harness gives the bondstone command.
const (
	statusFileEnv = "BONDSTONE_TEST_STATUS_FILE" // where the command writes its exit status
	hintsFileEnv  = "BONDSTONE_TEST_HINTS_FILE"  // where the command writes diagnostics without a hint
)

func TestMain(m *testing.M) {
	testscript.Main(m, map[string]func(){"bondstone": bondstoneMain})
}

// bondstoneMain runs bondstone as a command of the scripts.
func bondstoneMain() {
	code := cli.Main(os.Args, os.Stdout, os.Stderr)
	if f := os.Getenv(hintsFileEnv); f != "" {
		checkHints(os.Args, f)
	}
	if f := os.Getenv(statusFileEnv); f != "" {
		os.WriteFile(f, []byte(strconv.Itoa(code)), 0o644)
	}
	os.Exit(code)
}

// checkHints runs check or profile check again with --format json, and records every
// diagnostic whose hint is empty.
func checkHints(args []string, file string) {
	checks := len(args) >= 2 && args[1] == "check"
	profileChecks := len(args) >= 3 && args[1] == "profile" && args[2] == "check"
	if !checks && !profileChecks {
		return
	}
	for _, a := range args {
		if a == "json" || a == "--format=json" || a == "-format=json" {
			return
		}
	}
	var out bytes.Buffer
	cli.Main(append(append([]string(nil), args...), "--format", "json"), &out, io.Discard)
	var report struct {
		Diagnostics []struct {
			File    string `json:"file"`
			Message string `json:"message"`
			Hint    string `json:"hint"`
		} `json:"diagnostics"`
	}
	if err := json.Unmarshal(out.Bytes(), &report); err != nil {
		appendFile(file, fmt.Sprintf("the JSON output does not parse: %v\n", err))
		return
	}
	for _, d := range report.Diagnostics {
		if strings.TrimSpace(d.Hint) == "" {
			appendFile(file, fmt.Sprintf("%s: %s: no hint\n", d.File, d.Message))
		}
	}
}

func appendFile(path, s string) {
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return
	}
	defer f.Close()
	f.WriteString(s)
}

func TestScripts(t *testing.T) {
	testscript.Run(t, scriptParams(filepath.Join("..", "..", "testdata", "scripts")))
}

// scriptParams gives the harness of the scenario scripts.
func scriptParams(dir string) testscript.Params {
	return testscript.Params{
		Dir:   dir,
		Setup: setup,
		Cmds: map[string]func(*testscript.TestScript, bool, []string){
			"status":   cmdStatus,
			"crlf":     eachFile(func(b []byte) []byte { return bytes.ReplaceAll(b, []byte("\n"), []byte("\r\n")) }),
			"cr":       eachFile(func(b []byte) []byte { return bytes.ReplaceAll(b, []byte("\n"), []byte("\r")) }),
			"mixedeol": eachFile(mixedEOL),
			"bom":      eachFile(func(b []byte) []byte { return append([]byte{0xEF, 0xBB, 0xBF}, b...) }),
			"utf16le":  eachFile(toUTF16LE),
			"latin1":   eachFile(toLatin1),
			"gitlink":  cmdGitlink,
		},
	}
}

// setup gives each script a home of its own, a git that reads no system or user
// configuration but the script's own, and the engine's version as $ENGINE.
func setup(env *testscript.Env) error {
	home := filepath.Join(env.WorkDir, ".home")
	if err := os.MkdirAll(filepath.Join(home, ".config"), 0o755); err != nil {
		return err
	}
	gitconfig := "[user]\n\tname = Bondstone Test\n\temail = test@example.com\n" +
		"[core]\n\tautocrlf = false\n[init]\n\tdefaultBranch = main\n"
	if err := os.WriteFile(filepath.Join(home, ".gitconfig"), []byte(gitconfig), 0o644); err != nil {
		return err
	}
	env.Setenv("HOME", home)
	env.Setenv("USERPROFILE", home)
	env.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	env.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	env.Setenv("GIT_CEILING_DIRECTORIES", filepath.Dir(env.WorkDir))
	env.Setenv("ENGINE", version.Engine)
	env.Setenv(statusFileEnv, filepath.Join(home, "status"))
	return nil
}

// cmdStatus checks the exit status of the last bondstone command: status N.
func cmdStatus(ts *testscript.TestScript, neg bool, args []string) {
	if len(args) != 1 || neg {
		ts.Fatalf("usage: status N")
	}
	b, err := os.ReadFile(ts.Getenv(statusFileEnv))
	if err != nil {
		ts.Fatalf("no bondstone command ran: %v", err)
	}
	if got := strings.TrimSpace(string(b)); got != args[0] {
		ts.Fatalf("exit status %s, want %s", got, args[0])
	}
}

// eachFile makes a command that rewrites each file it names.
func eachFile(f func([]byte) []byte) func(*testscript.TestScript, bool, []string) {
	return func(ts *testscript.TestScript, neg bool, args []string) {
		if neg || len(args) == 0 {
			ts.Fatalf("usage: FILE...")
		}
		for _, a := range args {
			path := ts.MkAbs(a)
			b, err := os.ReadFile(path)
			ts.Check(err)
			ts.Check(os.WriteFile(path, f(b), 0o644))
		}
	}
}

// mixedEOL ends the lines alternately in LF and CRLF.
func mixedEOL(b []byte) []byte {
	var out []byte
	lines := bytes.SplitAfter(b, []byte("\n"))
	for i, line := range lines {
		if i%2 == 1 && bytes.HasSuffix(line, []byte("\n")) {
			line = append(bytes.TrimSuffix(line, []byte("\n")), '\r', '\n')
		}
		out = append(out, line...)
	}
	return out
}

// toUTF16LE re-encodes UTF-8 as UTF-16LE with its byte-order mark.
func toUTF16LE(b []byte) []byte {
	out := []byte{0xFF, 0xFE}
	for _, u := range utf16.Encode([]rune(string(b))) {
		out = append(out, byte(u), byte(u>>8))
	}
	return out
}

// toLatin1 re-encodes UTF-8 as Latin-1.
func toLatin1(b []byte) []byte {
	var out []byte
	for _, r := range string(b) {
		out = append(out, byte(r))
	}
	return out
}

// cmdGitlink records LINK in the index as a symbolic link to TARGET, and writes it in the
// working tree as git checks one out there, so that a script runs alike everywhere.
func cmdGitlink(ts *testscript.TestScript, neg bool, args []string) {
	if neg || len(args) != 2 {
		ts.Fatalf("usage: gitlink LINK TARGET")
	}
	link, target := args[0], args[1]
	dir := ts.MkAbs(".")
	hash := exec.Command("git", "hash-object", "-w", "--stdin")
	hash.Dir = dir
	hash.Stdin = strings.NewReader(target)
	out, err := hash.Output()
	if err != nil {
		ts.Fatalf("git hash-object: %v", err)
	}
	add := exec.Command("git", "update-index", "--add", "--cacheinfo", "120000,"+strings.TrimSpace(string(out))+","+link)
	add.Dir = dir
	if out, err := add.CombinedOutput(); err != nil {
		ts.Fatalf("git update-index: %v\n%s", err, out)
	}
	os.RemoveAll(ts.MkAbs(link))
	ts.Check(os.MkdirAll(filepath.Dir(ts.MkAbs(link)), 0o755))
	if runtime.GOOS == "windows" {
		// As git checks out a link where core.symlinks is false: a file that holds the target.
		ts.Check(os.WriteFile(ts.MkAbs(link), []byte(target), 0o644))
		return
	}
	ts.Check(os.Symlink(target, ts.MkAbs(link)))
}
