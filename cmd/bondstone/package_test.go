package main

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/bondstone/bondstone/internal/dist"
	"github.com/bondstone/bondstone/internal/semver"
	"github.com/bondstone/bondstone/internal/version"
)

// The packages of this repository's HEAD for the engine's version, both built once for all the
// tests that read them.
var packagesOfHead struct {
	once sync.Once
	dir  string
	err  error
}

// headPackages gives a folder with the archives and SHA256SUMS of both packages, built from this
// repository's HEAD. The folder is shared: a test that changes a file copies it first.
func headPackages(t *testing.T) string {
	t.Helper()
	if testing.Short() {
		t.Skip("builds the packages of this repository")
	}
	p := &packagesOfHead
	p.once.Do(func() {
		dir, err := os.MkdirTemp("", "bondstone-packages-")
		if err != nil {
			p.err = err
			return
		}
		p.dir = dir
		_, p.err = dist.Build(filepath.Join("..", ".."), "HEAD", version.Engine, version.Engine, dir)
	})
	if p.err != nil {
		t.Fatal(p.err)
	}
	return p.dir
}

// archived is one file of an archive.
type archived struct {
	body []byte
	mode os.FileMode
}

// readArchive gives the files of a .tar.gz or a .zip by their paths.
func readArchive(t *testing.T, path string) map[string]archived {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]archived{}
	if strings.HasSuffix(path, ".zip") {
		zr, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
		if err != nil {
			t.Fatal(err)
		}
		for _, f := range zr.File {
			rc, err := f.Open()
			if err != nil {
				t.Fatal(err)
			}
			body, err := io.ReadAll(rc)
			rc.Close()
			if err != nil {
				t.Fatal(err)
			}
			out[f.Name] = archived{body, f.Mode()}
		}
		return out
	}
	gz, err := gzip.NewReader(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	tr := tar.NewReader(gz)
	for {
		h, err := tr.Next()
		if err == io.EOF {
			return out
		}
		if err != nil {
			t.Fatal(err)
		}
		body, err := io.ReadAll(tr)
		if err != nil {
			t.Fatal(err)
		}
		out[h.Name] = archived{body, os.FileMode(h.Mode)}
	}
}

// unpack writes the files of an archive below a folder.
func unpack(t *testing.T, path, into string) {
	t.Helper()
	for name, f := range readArchive(t, path) {
		to := filepath.Join(into, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(to, f.body, f.mode.Perm()); err != nil {
			t.Fatal(err)
		}
	}
}

// engineArchive names the engine's archive of a version for the platform of the test, and skips
// the test on a platform that no archive is built for.
func engineArchive(t *testing.T, v string) string {
	t.Helper()
	platform := runtime.GOOS + "-" + runtime.GOARCH
	if !slices.Contains(dist.Platforms, platform) {
		t.Skipf("no archive is built for %s", platform)
	}
	if runtime.GOOS == "windows" {
		return "bondstone-" + v + "-" + platform + ".zip"
	}
	return "bondstone-" + v + "-" + platform + ".tar.gz"
}

// gitOf runs git in a folder and gives what it printed.
func gitOf(t *testing.T, dir string, args ...string) []byte {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, stderr.String())
	}
	return out
}

// filesAtHead lists the files of this repository's HEAD below a folder.
func filesAtHead(t *testing.T, dir string) []string {
	t.Helper()
	out := gitOf(t, filepath.Join("..", ".."), "ls-tree", "-r", "-z", "--name-only", "--full-tree", "HEAD", "--", dir)
	return strings.FieldsFunc(string(out), func(r rune) bool { return r == 0 })
}

func blobAtHead(t *testing.T, path string) []byte {
	t.Helper()
	return gitOf(t, filepath.Join("..", ".."), "cat-file", "blob", "HEAD:"+path)
}

// The scenarios of REQ-SET-001: The archives and Another version.
func TestEnginePackage(t *testing.T) {
	dir := headPackages(t)
	t.Run("The archives", func(t *testing.T) {
		v := version.Engine
		var archives []string
		entries, err := os.ReadDir(dir)
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range entries {
			if name := e.Name(); strings.HasPrefix(name, "bondstone-"+v+"-") {
				archives = append(archives, name)
			}
		}
		want := []string{"bondstone-" + v + "-darwin-amd64.tar.gz", "bondstone-" + v + "-darwin-arm64.tar.gz",
			"bondstone-" + v + "-linux-amd64.tar.gz", "bondstone-" + v + "-linux-arm64.tar.gz",
			"bondstone-" + v + "-windows-amd64.zip", "bondstone-" + v + "-windows-arm64.zip"}
		if !slices.Equal(archives, want) {
			t.Fatalf("archives %v, want %v", archives, want)
		}
		skill := blobAtHead(t, "skill/bondstone/SKILL.md")
		for _, name := range archives {
			exe := "bin/bondstone"
			if strings.HasSuffix(name, ".zip") {
				exe += ".exe"
			}
			files := readArchive(t, filepath.Join(dir, name))
			var paths []string
			for p := range files {
				paths = append(paths, p)
			}
			slices.Sort(paths)
			if want := []string{exe, "share/bondstone/skill/bondstone/SKILL.md", "share/doc/bondstone/LICENSE"}; !slices.Equal(paths, want) {
				t.Errorf("%s holds %v, want %v", name, paths, want)
				continue
			}
			if files[exe].mode.Perm() != 0o755 {
				t.Errorf("%s: %s has the mode %s", name, exe, files[exe].mode)
			}
			if !bytes.Equal(files["share/bondstone/skill/bondstone/SKILL.md"].body, skill) {
				t.Errorf("%s: the skill is not that of the commit", name)
			}
		}

		prefix := t.TempDir()
		unpack(t, filepath.Join(dir, engineArchive(t, v)), prefix)
		exe := filepath.Join(prefix, "bin", "bondstone"+exeSuffix())
		// A range names no pre-release part, and accepts the engine as the version without its own.
		own := semver.MustParseVersion(v)
		for _, c := range []struct {
			engine string
			status int
		}{{own.String(), 0}, {fmt.Sprintf("%d.%d.%d", own.Major, own.Minor, own.Patch+1), 3}} {
			root := t.TempDir()
			gitOf(t, root, "init", "-q")
			if err := os.MkdirAll(filepath.Join(root, ".bondstone"), 0o755); err != nil {
				t.Fatal(err)
			}
			profile := "engine: \"=" + c.engine + "\"\ntarget: main\n"
			if err := os.WriteFile(filepath.Join(root, ".bondstone", "profile.yaml"), []byte(profile), 0o644); err != nil {
				t.Fatal(err)
			}
			out, err := exec.Command(exe, "profile", "check", "-C", root).CombinedOutput()
			status := 0
			var exit *exec.ExitError
			if errors.As(err, &exit) {
				status = exit.ExitCode()
			} else if err != nil {
				t.Fatal(err)
			}
			if status != c.status {
				t.Errorf("with engine: =%s the exit status is %d, want %d\n%s", c.engine, status, c.status, out)
			}
		}
	})
	t.Run("Another version", func(t *testing.T) {
		own := semver.MustParseVersion(version.Engine)
		other := fmt.Sprintf("%d.%d.%d", own.Major, own.Minor, own.Patch+1)
		out := filepath.Join(t.TempDir(), "out")
		written, err := dist.Build(filepath.Join("..", ".."), "HEAD", other, "", out)
		if err == nil || err.Error() != other+" is not the engine's version "+version.Engine {
			t.Errorf("got %v", err)
		}
		if entries, _ := os.ReadDir(out); len(written) != 0 || len(entries) != 0 {
			t.Errorf("it wrote %v and %d files", written, len(entries))
		}
	})
}

// The scenarios of REQ-SET-002: The archives and The pins of this repository hold.
func TestLibraryPackage(t *testing.T) {
	dir := headPackages(t)
	base := filepath.Join(dir, "bondstone-library-"+version.Engine)
	t.Run("The archives", func(t *testing.T) {
		want := map[string][]byte{"share/doc/bondstone-library/LICENSE": blobAtHead(t, "LICENSE")}
		for _, path := range filesAtHead(t, "library") {
			want["share/bondstone/"+path] = blobAtHead(t, path)
		}
		for _, part := range []string{"extension", "preset"} {
			for _, path := range filesAtHead(t, "companion/spec-kit/"+part) {
				inside := strings.TrimPrefix(path, "companion/spec-kit/")
				want["share/bondstone/library/adapters/speckit/companion/"+inside] = blobAtHead(t, path)
			}
		}
		for _, ext := range []string{".tar.gz", ".zip"} {
			got := readArchive(t, base+ext)
			for path, body := range want {
				if f, ok := got[path]; !ok {
					t.Errorf("%s lacks %s", ext, path)
				} else if !bytes.Equal(f.body, body) {
					t.Errorf("%s: %s has other bytes than the commit", ext, path)
				}
			}
			for path := range got {
				if _, ok := want[path]; !ok {
					t.Errorf("%s holds %s", ext, path)
				}
			}
		}
	})
	t.Run("The pins of this repository hold", func(t *testing.T) {
		prefix := t.TempDir()
		unpack(t, filepath.Join(dir, engineArchive(t, version.Engine)), prefix)
		unpack(t, base+".tar.gz", prefix)
		exe := filepath.Join(prefix, "bin", "bondstone"+exeSuffix())

		root := filepath.Join("..", "..")
		worktree := filepath.Join(t.TempDir(), "here")
		gitOf(t, root, "worktree", "add", "-q", "--detach", worktree, "HEAD")
		t.Cleanup(func() { gitOf(t, root, "worktree", "remove", "--force", worktree) })

		example := filepath.Join(t.TempDir(), "example")
		for _, path := range filesAtHead(t, "example") {
			to := filepath.Join(filepath.Dir(example), filepath.FromSlash(path))
			if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(to, blobAtHead(t, path), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		gitOf(t, example, "init", "-q")
		gitOf(t, example, "add", "-A")
		gitOf(t, example, "-c", "user.name=Test", "-c", "user.email=test@example.com", "-c", "commit.gpgsign=false", "commit", "-qm", "example")

		for _, root := range []string{worktree, example} {
			out, err := exec.Command(exe, "update", "--restore", "-C", root).CombinedOutput()
			if err != nil || !strings.Contains(string(out), "Every pinned component is installed as pinned:") {
				t.Errorf("update --restore in %s: %v\n%s", root, err, out)
			}
		}
	})
}

// The scenarios of REQ-SET-003: CRLF and a byte-order mark in the checkout, and Built twice.
func TestPackagesFromTheCommit(t *testing.T) {
	if testing.Short() {
		t.Skip("builds the packages of this repository three times")
	}
	root := filepath.Join("..", "..")
	head := strings.TrimSpace(string(gitOf(t, root, "rev-parse", "HEAD")))
	abs, err := filepath.Abs(root)
	if err != nil {
		t.Fatal(err)
	}
	clone := func(t *testing.T, settings ...string) string {
		t.Helper()
		dir := filepath.Join(t.TempDir(), "clone")
		gitOf(t, root, "init", "-q", dir)
		for _, s := range settings {
			key, value, _ := strings.Cut(s, "=")
			gitOf(t, dir, "config", key, value)
		}
		gitOf(t, dir, "fetch", "-q", "--no-tags", abs, "HEAD")
		gitOf(t, dir, "checkout", "-q", "--detach", head)
		return dir
	}
	build := func(t *testing.T, dir string) map[string][]byte {
		t.Helper()
		out := filepath.Join(t.TempDir(), "out")
		written, err := dist.Build(dir, "HEAD", version.Engine, version.Engine, out)
		if err != nil {
			t.Fatal(err)
		}
		files := map[string][]byte{}
		for _, name := range written {
			b, err := os.ReadFile(filepath.Join(out, name))
			if err != nil {
				t.Fatal(err)
			}
			files[name] = b
		}
		return files
	}
	same := func(t *testing.T, a, b map[string][]byte) {
		t.Helper()
		if len(a) != 9 || len(b) != len(a) {
			t.Fatalf("%d and %d files, want 9 of each", len(a), len(b))
		}
		for name, bytesOf := range a {
			if !bytes.Equal(bytesOf, b[name]) {
				t.Errorf("%s differs between the two builds", name)
			}
		}
	}
	lf := clone(t, "core.autocrlf=false")
	first := build(t, lf)
	t.Run("Built twice", func(t *testing.T) {
		same(t, first, build(t, lf))
	})
	t.Run("CRLF and a byte-order mark in the checkout", func(t *testing.T) {
		crlf := clone(t, "core.autocrlf=true")
		for _, path := range []string{"skill/bondstone/SKILL.md", "library/packs/adr/pack.yaml", "companion/spec-kit/extension/extension.yml"} {
			file := filepath.Join(crlf, filepath.FromSlash(path))
			b, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Contains(b, []byte("\r\n")) {
				t.Fatalf("%s was not checked out with CRLF", path)
			}
			if err := os.WriteFile(file, append([]byte("\xEF\xBB\xBF"), b...), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		if err := os.WriteFile(filepath.Join(crlf, "library", "packs", "adr", "notes.md"), []byte("Untracked.\r\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		second := build(t, crlf)
		same(t, first, second)
		out := t.TempDir()
		for name, b := range second {
			if name == "SHA256SUMS" {
				continue
			}
			if err := os.WriteFile(filepath.Join(out, name), b, 0o644); err != nil {
				t.Fatal(err)
			}
			for path, f := range readArchive(t, filepath.Join(out, name)) {
				if strings.HasSuffix(path, "/notes.md") && strings.Contains(path, "packs/adr/") {
					t.Errorf("%s holds %s", name, path)
				}
				if strings.HasPrefix(path, "bin/") {
					continue
				}
				if bytes.Contains(f.body, []byte("\r\n")) || bytes.HasPrefix(f.body, []byte("\xEF\xBB\xBF")) {
					t.Errorf("%s: %s has CRLF or a byte-order mark", name, path)
				}
			}
		}
	})
}

// The scenario The checksums of REQ-SET-004.
func TestChecksums(t *testing.T) {
	dir := headPackages(t)
	b, err := os.ReadFile(filepath.Join(dir, "SHA256SUMS"))
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(b, []byte("\r")) || !bytes.HasSuffix(b, []byte("\n")) {
		t.Error("SHA256SUMS does not end its lines in LF")
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var archives []string
	for _, e := range entries {
		if e.Name() != "SHA256SUMS" {
			archives = append(archives, e.Name())
		}
	}
	var cmd *exec.Cmd
	if _, err := exec.LookPath("sha256sum"); err == nil {
		cmd = exec.Command("sha256sum", "-c", "SHA256SUMS")
	} else if _, err := exec.LookPath("shasum"); err == nil {
		cmd = exec.Command("shasum", "-a", "256", "-c", "SHA256SUMS")
	} else {
		t.Skip("neither sha256sum nor shasum is on PATH")
	}
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "LC_ALL=C")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	var want strings.Builder
	for _, name := range archives {
		want.WriteString(name + ": OK\n")
	}
	if got := strings.ReplaceAll(string(out), "\r\n", "\n"); got != want.String() {
		t.Errorf("got\n%s\nwant\n%s", got, want.String())
	}
}

// The scenarios of REQ-SET-005: Engine and library from a folder, A newer library replaces the
// older one, A checksum that does not match, Checksums with CRLF and a byte-order mark, and
// PowerShell on Windows. The four of install.sh run on Linux and macOS, the last on Windows.
func TestInstallScripts(t *testing.T) {
	dir := headPackages(t)
	v := version.Engine
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	// packs runs the installed bondstone in a new repository and gives what packs lists.
	packs := func(t *testing.T, prefix string) string {
		t.Helper()
		repository := t.TempDir()
		gitOf(t, repository, "init", "-q")
		cmd := exec.Command(filepath.Join(prefix, "bin", "bondstone"+exeSuffix()), "packs", "-C", repository)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("bondstone packs: %v\n%s", err, out)
		}
		return string(out)
	}
	listsLibraryOf := func(t *testing.T, prefix, out string) {
		t.Helper()
		resolved, err := filepath.EvalSymlinks(prefix)
		if err != nil {
			t.Fatal(err)
		}
		first, _, _ := strings.Cut(out, "\n")
		for _, p := range []string{prefix, resolved} {
			if first == "Library: "+filepath.ToSlash(p)+"/share/bondstone/library" {
				if !strings.Contains(out, "starter-cli") {
					t.Errorf("packs lists no preset starter-cli:\n%s", out)
				}
				return
			}
		}
		t.Errorf("packs did not read the library of %s:\n%s", prefix, out)
	}

	t.Run("Engine and library from a folder", func(t *testing.T) {
		install := shInstaller(t, root)
		prefix := filepath.Join(t.TempDir(), "prefix")
		if out, err := install("", "--version", v, "--from", dir, "--prefix", prefix); err != nil {
			t.Fatalf("the engine: %v\n%s", err, out)
		}
		if out, err := install(filepath.Join(prefix, "bin"), "library", "--version", v, "--from", dir); err != nil {
			t.Fatalf("the library: %v\n%s", err, out)
		}
		for _, path := range []string{"bin/bondstone", "share/bondstone/skill/bondstone/SKILL.md", "share/bondstone/library/presets/starter-cli/preset.yaml"} {
			if _, err := os.Stat(filepath.Join(prefix, filepath.FromSlash(path))); err != nil {
				t.Error(err)
			}
		}
		listsLibraryOf(t, prefix, packs(t, prefix))
	})

	t.Run("A newer library replaces the older one", func(t *testing.T) {
		install := shInstaller(t, root)
		prefix := filepath.Join(t.TempDir(), "prefix")
		for _, args := range [][]string{{"--version", v, "--from", dir, "--prefix", prefix}, {"library", "--version", v, "--from", dir, "--prefix", prefix}} {
			if out, err := install("", args...); err != nil {
				t.Fatalf("%v: %v\n%s", args, err, out)
			}
		}
		if !strings.Contains(packs(t, prefix), "change-cli") {
			t.Fatal("the library installed first has no bridge change-cli")
		}
		clone := filepath.Join(t.TempDir(), "clone")
		gitOf(t, root, "init", "-q", clone)
		gitOf(t, clone, "config", "core.autocrlf", "false")
		gitOf(t, clone, "fetch", "-q", "--no-tags", root, "HEAD")
		gitOf(t, clone, "checkout", "-q", "--detach", "FETCH_HEAD")
		gitOf(t, clone, "rm", "-r", "-q", "library/bridges/change-cli")
		gitOf(t, clone, "-c", "user.name=Test", "-c", "user.email=test@example.com", "-c", "commit.gpgsign=false", "commit", "-qm", "without change-cli")
		newer := filepath.Join(t.TempDir(), "newer")
		if _, err := dist.Build(clone, "HEAD", "", "1.1.0", newer); err != nil {
			t.Fatal(err)
		}
		if out, err := install("", "library", "--version", "1.1.0", "--from", newer, "--prefix", prefix); err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		if _, err := os.Stat(filepath.Join(prefix, "share", "bondstone", "library", "bridges", "change-cli")); !os.IsNotExist(err) {
			t.Errorf("the bridge change-cli is still installed: %v", err)
		}
		if out := packs(t, prefix); strings.Contains(out, "change-cli") {
			t.Errorf("packs still lists change-cli:\n%s", out)
		}
	})

	t.Run("A checksum that does not match", func(t *testing.T) {
		install := shInstaller(t, root)
		prefix := filepath.Join(t.TempDir(), "prefix")
		if out, err := install("", "--version", v, "--from", dir, "--prefix", prefix); err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		archive := engineArchive(t, v)
		changed := t.TempDir()
		for _, name := range []string{archive, "SHA256SUMS"} {
			b, err := os.ReadFile(filepath.Join(dir, name))
			if err != nil {
				t.Fatal(err)
			}
			if name == archive {
				b[len(b)/2] ^= 0xFF
			}
			if err := os.WriteFile(filepath.Join(changed, name), b, 0o644); err != nil {
				t.Fatal(err)
			}
		}
		before := snapshot(t, prefix)
		out, err := install("", "--version", v, "--from", changed, "--prefix", prefix)
		if err == nil {
			t.Fatalf("it ended with status 0\n%s", out)
		}
		if want := "install: " + archive + " does not match its checksum"; !strings.Contains(out, want) {
			t.Errorf("it said\n%s\nwant %s", out, want)
		}
		if after := snapshot(t, prefix); !slices.Equal(before, after) {
			t.Errorf("the prefix changed:\n%s\nwas\n%s", strings.Join(after, "\n"), strings.Join(before, "\n"))
		}
	})

	t.Run("Checksums with CRLF and a byte-order mark", func(t *testing.T) {
		install := shInstaller(t, root)
		archive := engineArchive(t, v)
		b, err := os.ReadFile(filepath.Join(dir, "SHA256SUMS"))
		if err != nil {
			t.Fatal(err)
		}
		// The line of the archive first, where a byte-order mark would stick to its checksum.
		var first, others []string
		for _, line := range strings.Split(strings.TrimSuffix(string(b), "\n"), "\n") {
			if strings.HasSuffix(line, "  "+archive) {
				first = append(first, line)
			} else {
				others = append(others, line)
			}
		}
		if len(first) != 1 {
			t.Fatalf("SHA256SUMS lists %s %d times", archive, len(first))
		}
		changed := t.TempDir()
		sums := "\ufeff" + strings.Join(append(first, others...), "\r\n") + "\r\n"
		if err := os.WriteFile(filepath.Join(changed, "SHA256SUMS"), []byte(sums), 0o644); err != nil {
			t.Fatal(err)
		}
		a, err := os.ReadFile(filepath.Join(dir, archive))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(changed, archive), a, 0o644); err != nil {
			t.Fatal(err)
		}
		prefix := filepath.Join(t.TempDir(), "prefix")
		if out, err := install("", "--version", v, "--from", changed, "--prefix", prefix); err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		if _, err := os.Stat(filepath.Join(prefix, "bin", "bondstone")); err != nil {
			t.Error(err)
		}
	})

	t.Run("PowerShell on Windows", func(t *testing.T) {
		if runtime.GOOS != "windows" {
			t.Skip("install.ps1 is for Windows")
		}
		prefix := filepath.Join(t.TempDir(), "prefix")
		script := filepath.Join(root, "install", "install.ps1")
		run := func(path string, args ...string) {
			t.Helper()
			cmd := exec.Command("powershell", append([]string{"-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-File", script}, args...)...)
			// A PSModulePath inherited from PowerShell 7 keeps Windows PowerShell from its own modules.
			for _, e := range os.Environ() {
				key, _, _ := strings.Cut(e, "=")
				if !strings.EqualFold(key, "PATH") && !strings.EqualFold(key, "PSModulePath") {
					cmd.Env = append(cmd.Env, e)
				}
			}
			cmd.Env = append(cmd.Env, "PATH="+path)
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("%v: %v\n%s", args, err, out)
			}
		}
		run(os.Getenv("PATH"), "-Version", v, "-From", dir, "-Prefix", prefix)
		run(filepath.Join(prefix, "bin")+";"+os.Getenv("PATH"), "library", "-Version", v, "-From", dir)
		listsLibraryOf(t, prefix, packs(t, prefix))
	})
}

// shInstaller gives a function that runs install.sh, with a folder first on PATH when one is
// given, and skips the test where the script does not install.
func shInstaller(t *testing.T, root string) func(first string, args ...string) (string, error) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("install.sh is for Linux and macOS")
	}
	if _, err := exec.LookPath("sh"); err != nil {
		t.Skip("sh is not on PATH")
	}
	return func(first string, args ...string) (string, error) {
		cmd := exec.Command("sh", append([]string{filepath.Join(root, "install", "install.sh")}, args...)...)
		if first != "" {
			cmd.Env = append(os.Environ(), "PATH="+first+string(filepath.ListSeparator)+os.Getenv("PATH"))
		}
		out, err := cmd.CombinedOutput()
		return string(out), err
	}
}

// snapshot lists every file below a folder with its bytes and its time of modification.
func snapshot(t *testing.T, root string) []string {
	t.Helper()
	var out []string
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		fi, err := d.Info()
		if err != nil {
			return err
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		out = append(out, fmt.Sprintf("%s %d %x", path, fi.ModTime().UnixNano(), b[:min(len(b), 64)]))
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}
