package dist

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/bondstone/bondstone/internal/repo"
)

// Platforms are the platforms that the engine's package has an archive for, each <os>-<arch>.
var Platforms = []string{"linux-amd64", "linux-arm64", "darwin-amd64", "darwin-arm64", "windows-amd64", "windows-arm64"}

var engineConst = regexp.MustCompile(`(?m)^const Engine = "([^"]+)"`)

// EngineVersion gives the version of the engine at a commit: the const Engine of
// internal/version/version.go there.
// bondstone: REQ-SET-001
func EngineVersion(r *repo.Repo) (string, error) {
	const path = "internal/version/version.go"
	b, err := fileAt(r, path)
	if err != nil {
		return "", err
	}
	m := engineConst.FindSubmatch(b)
	if m == nil {
		return "", fmt.Errorf("%s declares no const Engine", path)
	}
	return string(m[1]), nil
}

// ownVersion refuses a version of the engine's package that is not the engine's own.
// bondstone: REQ-SET-001
func ownVersion(r *repo.Repo, version string) error {
	own, err := EngineVersion(r)
	if err != nil {
		return err
	}
	if version != own {
		return fmt.Errorf("%s is not the engine's version %s", version, own)
	}
	return nil
}

// engineArchives builds the engine of a commit for each platform and gives the archive of each
// by its name. It compiles in a temporary folder that holds the sources as the commit does.
// bondstone: REQ-SET-001
func engineArchives(src *source, version string) (map[string][]byte, error) {
	dir, err := os.MkdirTemp("", "bondstone-dist-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	paths := append(below(src.files, "cmd"), below(src.files, "internal")...)
	paths = append(paths, "go.mod", "go.sum")
	tree := filepath.Join(dir, "src")
	for _, path := range paths {
		b, err := fileAt(src.files, path)
		if err != nil {
			return nil, err
		}
		file := filepath.Join(tree, filepath.FromSlash(path))
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			return nil, err
		}
		if err := os.WriteFile(file, b, 0o644); err != nil {
			return nil, err
		}
	}
	skill, err := fileAt(src.files, "skill/bondstone/SKILL.md")
	if err != nil {
		return nil, err
	}
	license, err := fileAt(src.files, "LICENSE")
	if err != nil {
		return nil, err
	}
	out := map[string][]byte{}
	for _, platform := range Platforms {
		goos, goarch, _ := strings.Cut(platform, "-")
		name, pack := "bondstone", tarGz
		ext := ".tar.gz"
		if goos == "windows" {
			name, pack, ext = "bondstone.exe", zipped, ".zip"
		}
		exe, err := compile(tree, filepath.Join(dir, platform, name), goos, goarch)
		if err != nil {
			return nil, err
		}
		archive, err := pack(engineEntries(name, exe, skill, license), src.time)
		if err != nil {
			return nil, err
		}
		out["bondstone-"+version+"-"+platform+ext] = archive
	}
	return out, nil
}

// engineEntries are the three files of an archive of the engine.
func engineEntries(name string, exe, skill, license []byte) []Entry {
	return []Entry{
		{Path: "bin/" + name, Mode: 0o755, Body: exe},
		{Path: "share/bondstone/skill/bondstone/SKILL.md", Mode: 0o644, Body: skill},
		{Path: "share/doc/bondstone/LICENSE", Mode: 0o644, Body: license},
	}
}

// compile builds the engine of the sources in tree for one platform, without cgo and so that the
// same sources give the same bytes, and gives the executable.
// bondstone: REQ-SET-001
func compile(tree, out, goos, goarch string) ([]byte, error) {
	cmd := exec.Command("go", "build", "-trimpath", "-buildvcs=false", "-ldflags=-s -w -buildid=", "-o", out, "./cmd/bondstone")
	cmd.Dir = tree
	cmd.Env = append(os.Environ(), "CGO_ENABLED=0", "GOOS="+goos, "GOARCH="+goarch, "GOWORK=off", "GOFLAGS=",
		"GOAMD64=v1", "GOARM64=v8.0", "GOEXPERIMENT=")
	var said bytes.Buffer
	cmd.Stdout, cmd.Stderr = &said, &said
	started := time.Now()
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("the engine cannot be built for %s-%s after %s: %v\n%s", goos, goarch, time.Since(started).Round(time.Second), err, strings.TrimSpace(said.String()))
	}
	return os.ReadFile(out)
}

// EngineVersionAt gives the version of the engine at a commit of the repository at root.
func EngineVersionAt(root, commit string) (string, error) {
	src, err := openCommit(root, commit)
	if err != nil {
		return "", err
	}
	defer src.files.Close()
	return EngineVersion(src.files)
}
