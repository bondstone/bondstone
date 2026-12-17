package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/cgi"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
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

// startedAs is the path that this process was started as. testscript.Main replaces
// os.Args[0] with the bare name of the command, so it is kept first: the engine finds the
// library beside the path it was started at.
var startedAs string

func TestMain(m *testing.M) {
	startedAs = os.Args[0]
	testscript.Main(cleaning{m}, map[string]func(){"bondstone": bondstoneMain})
}

// cleaning removes what tests share once all of them have run: the packages of HEAD.
type cleaning struct{ m *testing.M }

func (c cleaning) Run() int {
	code := c.m.Run()
	if packagesOfHead.dir != "" {
		os.RemoveAll(packagesOfHead.dir)
	}
	return code
}

// bondstoneMain runs bondstone as a command of the scripts.
func bondstoneMain() {
	args := append([]string{startedAs}, os.Args[1:]...)
	code := cli.Main(args, os.Stdout, os.Stderr)
	if f := os.Getenv(hintsFileEnv); f != "" {
		checkHints(args, f)
	}
	if f := os.Getenv(statusFileEnv); f != "" {
		os.WriteFile(f, []byte(strconv.Itoa(code)), 0o644)
	}
	os.Exit(code)
}

// checkHints runs check, gen, context, profile check, update, packs, rules, explain, report, graph or
// pack test again with --format json, and records every diagnostic whose hint is empty, those that a fixture does
// not expect included. A second gen or update changes nothing, since the first one wrote the
// views or moved the pins, and context, update --restore, packs, rules, explain, report, graph
// and pack test never write. An editing command, init among them, is never run again: it would
// edit again, or refuse because it already did.
func checkHints(args []string, file string) {
	checks := len(args) >= 2 && (args[1] == "check" || args[1] == "gen" || args[1] == "update" || args[1] == "packs" ||
		args[1] == "rules" || args[1] == "explain" || args[1] == "context" || args[1] == "report" || args[1] == "graph") || len(args) >= 3 && args[1] == "pack" && args[2] == "test"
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
	if out.Len() == 0 {
		return // a command line that cannot be parsed writes nothing to standard output
	}
	var report struct {
		Diagnostics []hinted `json:"diagnostics"`
		Fixtures    []struct {
			Unexpected []hinted `json:"unexpected"`
		} `json:"fixtures"`
	}
	if err := json.Unmarshal(out.Bytes(), &report); err != nil {
		appendFile(file, fmt.Sprintf("the JSON output does not parse: %v\n", err))
		return
	}
	all := report.Diagnostics
	for _, f := range report.Fixtures {
		all = append(all, f.Unexpected...)
	}
	for _, d := range all {
		if strings.TrimSpace(d.Hint) == "" {
			appendFile(file, fmt.Sprintf("%s: %s: no hint\n", d.File, d.Message))
		}
	}
}

// hinted is the part of a diagnostic that checkHints reads.
type hinted struct {
	File    string `json:"file"`
	Message string `json:"message"`
	Hint    string `json:"hint"`
}

func appendFile(path, s string) {
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return
	}
	defer f.Close()
	f.WriteString(s)
}

// hintedScripts are the prefixes of the scripts whose diagnostics must each have a hint: those of the
// configuration, of the documents, of the components, of the code tags, of the rules, of the
// fixtures, of history, of the exemptions, of the views, of editing, of agents, of adoption, of
// the report, of the export of the graph, of the setup of a repository and of the acceptance
// scenarios.
var hintedScripts = []string{"req-cfg-", "req-doc-", "req-cmp-", "req-tag-", "req-rul-", "req-fxt-", "req-his-", "req-exm-",
	"req-vew-", "req-edt-", "req-agt-", "req-ado-", "req-rep-", "req-gra-", "req-set-", "acceptance-"}

// TestScripts runs every scenario script. It holds Every diagnostic has a hint too, in the same
// run: in a script that hintedScripts names, after each check, gen, context, profile check, update,
// packs, rules, explain, report, graph or pack test, the command runs again as JSON, with --base or --base=<rev> as the script
// gave it, and records any diagnostic whose hint is empty, those of a fixture that it does not
// expect included, and the script fails on one. An editing command, init among them, does not run
// again, since it would edit again; the check that its script runs after it does.
func TestScripts(t *testing.T) {
	p := scriptParams(filepath.Join("..", "..", "testdata", "scripts"))
	setupScript := p.Setup
	p.Setup = func(env *testscript.Env) error {
		if err := setupScript(env); err != nil {
			return err
		}
		// testscript runs a script in the folder script-<name>.
		name := strings.TrimPrefix(filepath.Base(env.WorkDir), "script-")
		if !slices.ContainsFunc(hintedScripts, func(prefix string) bool { return strings.HasPrefix(name, prefix) }) {
			return nil
		}
		hints := filepath.Join(env.WorkDir, ".home", "hints")
		env.Setenv(hintsFileEnv, hints)
		env.Defer(func() {
			if b, err := os.ReadFile(hints); err == nil && len(b) > 0 {
				env.T().Fatal("diagnostics without a hint:\n" + string(b))
			}
		})
		return nil
	}
	testscript.Run(t, p)
}

// fileURL gives the file:// URL of a folder, with / between folders, file:///C:/… on Windows.
func fileURL(dir string) string {
	p := filepath.ToSlash(dir)
	if !strings.HasPrefix(p, "/") {
		p = "/" + p
	}
	return "file://" + p
}

// cmdGitServe serves the git repositories of a folder over HTTP on 127.0.0.1 with git
// http-backend, to requests that carry the credentials alone, sets $NAME to its port, and stops
// when the script ends: gitserve NAME DIR USER:PASSWORD. The server asks for a password, so
// that a test sees what git does when it is asked.
func cmdGitServe(ts *testscript.TestScript, neg bool, args []string) {
	if neg || len(args) != 3 {
		ts.Fatalf("usage: gitserve NAME DIR USER:PASSWORD")
	}
	execPath, err := exec.Command("git", "--exec-path").Output()
	ts.Check(err)
	user, password, _ := strings.Cut(args[2], ":")
	backend := &cgi.Handler{
		Path: filepath.Join(strings.TrimSpace(string(execPath)), "git-http-backend"+exeSuffix()),
		Env: []string{
			"GIT_PROJECT_ROOT=" + ts.MkAbs(args[1]), "GIT_HTTP_EXPORT_ALL=1",
			"HOME=" + ts.Getenv("HOME"), "GIT_CONFIG_NOSYSTEM=1",
		},
		InheritEnv: []string{"PATH", "SystemRoot"},
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if u, p, ok := r.BasicAuth(); !ok || u != user || p != password {
			w.Header().Set("WWW-Authenticate", `Basic realm="git"`)
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		backend.ServeHTTP(w, r)
	}))
	ts.Defer(server.Close)
	ts.Setenv(args[0], server.URL[strings.LastIndexByte(server.URL, ':')+1:])
}

// scriptParams gives the harness of the scenario scripts.
func scriptParams(dir string) testscript.Params {
	return testscript.Params{
		Dir:   dir,
		Setup: setup,
		Cmds: map[string]func(*testscript.TestScript, bool, []string){
			"status": cmdStatus,
			// A file that source copies from a checkout may have CRLF already, as on Windows,
			// so each of these first ends every line in LF.
			"crlf":     eachFile(func(b []byte) []byte { return bytes.ReplaceAll(lf(b), []byte("\n"), []byte("\r\n")) }),
			"cr":       eachFile(func(b []byte) []byte { return bytes.ReplaceAll(lf(b), []byte("\n"), []byte("\r")) }),
			"mixedeol": eachFile(func(b []byte) []byte { return mixedEOL(lf(b)) }),
			"bom":      eachFile(func(b []byte) []byte { return append([]byte{0xEF, 0xBB, 0xBF}, b...) }),
			// An archive ends every file in LF, so only a command writes one without it.
			"noeol":    eachFile(func(b []byte) []byte { return bytes.TrimSuffix(b, []byte("\n")) }),
			"utf16le":  eachFile(toUTF16LE),
			"latin1":   eachFile(toLatin1),
			"gitlink":  cmdGitlink,
			"engine":   cmdEngine,
			"library":  cmdLibrary,
			"source":   cmdSource,
			"empty":    cmdEmpty,
			"expand":   cmdExpand,
			"settime":  cmdSetTime,
			"sametime": cmdSameTime,
			"rev":      cmdRev,
			"envfile":  cmdEnvFile,
			"gitserve": cmdGitServe,
			"append":   cmdAppend,
			"replace":  cmdReplace,
		},
	}
}

// setup gives each script a home of its own, a git that reads no system or user
// configuration but the script's own, the engine's version as $ENGINE, and the file:// URL of
// the work folder as $WORKURL, by which a script names the git repositories that it writes as
// sources; no script reaches the network.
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
	env.Setenv("WORKURL", fileURL(env.WorkDir))
	now := time.Now().UTC()
	env.Setenv("TODAY", now.Format("2006-01-02"))
	env.Setenv("YESTERDAY", now.AddDate(0, 0, -1).Format("2006-01-02"))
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

// lf ends in LF every line that ends in CRLF.
func lf(b []byte) []byte { return bytes.ReplaceAll(b, []byte("\r\n"), []byte("\n")) }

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

// cmdRev sets the script variable NAME to the full id of the commit that REVISION names in
// the script's current folder, and NAME_SHORT to its first 12 digits, as bondstone writes a
// commit for people: rev NAME REVISION.
func cmdRev(ts *testscript.TestScript, neg bool, args []string) {
	if neg || len(args) != 2 {
		ts.Fatalf("usage: rev NAME REVISION")
	}
	cmd := exec.Command("git", "rev-parse", "--verify", "-q", args[1]+"^{commit}")
	cmd.Dir = ts.MkAbs(".")
	out, err := cmd.Output()
	if err != nil {
		ts.Fatalf("%s names no commit: %v", args[1], err)
	}
	id := strings.TrimSpace(string(out))
	ts.Setenv(args[0], id)
	ts.Setenv(args[0]+"_SHORT", id[:12])
}

// cmdEnvFile sets the script variable NAME to what a file holds, without its last LF, so that
// a command gets an argument that holds a line break, which a script cannot write: envfile NAME
// FILE.
func cmdEnvFile(ts *testscript.TestScript, neg bool, args []string) {
	if neg || len(args) != 2 {
		ts.Fatalf("usage: envfile NAME FILE")
	}
	b, err := os.ReadFile(ts.MkAbs(args[1]))
	ts.Check(err)
	ts.Setenv(args[0], strings.TrimSuffix(string(lf(b)), "\n"))
}

// cmdEngine installs the engine as users do: engine PREFIX places a copy of the test binary
// at PREFIX/bin/bondstone and puts PREFIX/bin first on the script's PATH.
func cmdEngine(ts *testscript.TestScript, neg bool, args []string) {
	if neg || len(args) != 1 {
		ts.Fatalf("usage: engine PREFIX")
	}
	ts.Check(installEngine(ts.MkAbs(args[0])))
	bin := filepath.Join(ts.MkAbs(args[0]), "bin")
	ts.Setenv("PATH", bin+string(filepath.ListSeparator)+ts.Getenv("PATH"))
}

// installEngine places a copy of the running test binary at prefix/bin/bondstone.
func installEngine(prefix string) error {
	self, err := os.Executable()
	if err != nil {
		return err
	}
	bin := filepath.Join(prefix, "bin")
	if err := os.MkdirAll(bin, 0o755); err != nil {
		return err
	}
	dst := filepath.Join(bin, "bondstone"+exeSuffix())
	os.Remove(dst)
	if err := os.Link(self, dst); err == nil {
		return nil
	}
	return copyFile(self, dst, 0o755)
}

func exeSuffix() string {
	if runtime.GOOS == "windows" {
		return ".exe"
	}
	return ""
}

// cmdLibrary installs the library of this repository: library PREFIX copies the manifest
// and the templates of each component of library/ to PREFIX/share/bondstone/library/.
func cmdLibrary(ts *testscript.TestScript, neg bool, args []string) {
	if neg || len(args) != 1 {
		ts.Fatalf("usage: library PREFIX")
	}
	ts.Check(installLibrary(ts.MkAbs(args[0])))
}

// installLibrary copies the manifests and templates of library/ to
// prefix/share/bondstone/library/.
func installLibrary(prefix string) error {
	return installLibraryFrom(filepath.Join("..", "..", "library"), prefix)
}

// installLibraryFrom copies the manifests and templates of a library's sources to
// prefix/share/bondstone/library/.
func installLibraryFrom(src, prefix string) error {
	dst := filepath.Join(prefix, "share", "bondstone", "library")
	for _, kind := range []string{"packs", "bridges", "adapters", "presets"} {
		comps, err := os.ReadDir(filepath.Join(src, kind))
		if err != nil {
			return err
		}
		for _, c := range comps {
			if !c.IsDir() {
				continue
			}
			from, to := filepath.Join(src, kind, c.Name()), filepath.Join(dst, kind, c.Name())
			manifest := strings.TrimSuffix(kind, "s") + ".yaml"
			if err := copyFile(filepath.Join(from, manifest), filepath.Join(to, manifest), 0o644); err != nil {
				return err
			}
			err := filepath.WalkDir(filepath.Join(from, "templates"), func(p string, d os.DirEntry, err error) error {
				if err != nil {
					if os.IsNotExist(err) {
						return nil
					}
					return err
				}
				if d.IsDir() {
					return nil
				}
				rel, _ := filepath.Rel(from, p)
				return copyFile(p, filepath.Join(to, rel), 0o644)
			})
			if err != nil {
				return err
			}
		}
	}
	return nil
}

// cmdSource copies a folder of this repository, such as library/packs/adr, with every file
// below it, fixtures included, byte for byte to DIR in the script's work folder: source PATH DIR.
func cmdSource(ts *testscript.TestScript, neg bool, args []string) {
	if neg || len(args) != 2 {
		ts.Fatalf("usage: source PATH DIR")
	}
	ts.Check(copyTree(filepath.Join("..", "..", filepath.FromSlash(args[0])), ts.MkAbs(args[1])))
}

// cmdEmpty fails unless a folder holds nothing: empty DIR.
func cmdEmpty(ts *testscript.TestScript, neg bool, args []string) {
	if neg || len(args) != 1 {
		ts.Fatalf("usage: empty DIR")
	}
	entries, err := os.ReadDir(ts.MkAbs(args[0]))
	ts.Check(err)
	if len(entries) > 0 {
		ts.Fatalf("%s holds %s", args[0], entries[0].Name())
	}
}

func copyFile(from, to string, mode os.FileMode) error {
	b, err := os.ReadFile(from)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
		return err
	}
	return os.WriteFile(to, b, mode)
}

// cmdExpand replaces $NAME in each file with the script's variable NAME.
func cmdExpand(ts *testscript.TestScript, neg bool, args []string) {
	if neg || len(args) == 0 {
		ts.Fatalf("usage: expand FILE...")
	}
	for _, a := range args {
		path := ts.MkAbs(a)
		b, err := os.ReadFile(path)
		ts.Check(err)
		out := os.Expand(string(b), func(name string) string {
			if v := ts.Getenv(name); v != "" {
				return v
			}
			return "$" + name
		})
		ts.Check(os.WriteFile(path, []byte(out), 0o644))
	}
}

// cmdAppend appends what one file holds to another: append FILE FROM.
func cmdAppend(ts *testscript.TestScript, neg bool, args []string) {
	if neg || len(args) != 2 {
		ts.Fatalf("usage: append FILE FROM")
	}
	b, err := os.ReadFile(ts.MkAbs(args[0]))
	ts.Check(err)
	more, err := os.ReadFile(ts.MkAbs(args[1]))
	ts.Check(err)
	ts.Check(os.WriteFile(ts.MkAbs(args[0]), append(b, more...), 0o644))
}

// cmdReplace replaces a text that a file holds once: replace FILE OLD NEW.
func cmdReplace(ts *testscript.TestScript, neg bool, args []string) {
	if neg || len(args) != 3 {
		ts.Fatalf("usage: replace FILE OLD NEW")
	}
	b, err := os.ReadFile(ts.MkAbs(args[0]))
	ts.Check(err)
	if n := strings.Count(string(b), args[1]); n != 1 {
		ts.Fatalf("%s holds %q %d times", args[0], args[1], n)
	}
	ts.Check(os.WriteFile(ts.MkAbs(args[0]), []byte(strings.Replace(string(b), args[1], args[2], 1)), 0o644))
}

// the time that settime gives a file, for scripts that check that a file is not written.
var fixedTime = time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)

// cmdSetTime sets the time of modification of a file to 2000-01-01T00:00:00Z.
func cmdSetTime(ts *testscript.TestScript, neg bool, args []string) {
	if neg || len(args) != 1 {
		ts.Fatalf("usage: settime FILE")
	}
	ts.Check(os.Chtimes(ts.MkAbs(args[0]), fixedTime, fixedTime))
}

// cmdSameTime fails unless the file still has the time that settime gave it.
func cmdSameTime(ts *testscript.TestScript, neg bool, args []string) {
	if neg || len(args) != 1 {
		ts.Fatalf("usage: sametime FILE")
	}
	fi, err := os.Stat(ts.MkAbs(args[0]))
	ts.Check(err)
	if !fi.ModTime().Equal(fixedTime) {
		ts.Fatalf("%s was written: its time is %s, want %s", args[0], fi.ModTime().UTC(), fixedTime)
	}
}
