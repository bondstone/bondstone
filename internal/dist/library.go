package dist

import (
	"fmt"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/bondstone/bondstone/internal/repo"
)

// libraryEntries gives the files of the library's package at a commit: every file of library/,
// the companion of each adapter beside it, and the license. The companion of a tool lies in the
// folder of companion/ that is named as the tool, and goes with the adapter whose manifest names
// that tool; a folder of companion/ that no adapter names is left out.
// bondstone: REQ-SET-002
func libraryEntries(r *repo.Repo) ([]Entry, error) {
	var out []Entry
	add := func(from, to string) error {
		b, err := fileAt(r, from)
		if err != nil {
			return err
		}
		out = append(out, Entry{Path: to, Mode: 0o644, Body: b})
		return nil
	}
	for _, path := range below(r, "library") {
		if err := add(path, "share/bondstone/"+path); err != nil {
			return nil, err
		}
		parts := strings.Split(path, "/")
		if len(parts) != 4 || parts[1] != "adapters" || parts[3] != "adapter.yaml" {
			continue
		}
		tool, err := toolOf(r, path)
		if err != nil {
			return nil, err
		}
		if tool == "" {
			continue
		}
		for _, part := range []string{"extension", "preset"} {
			folder := "companion/" + tool + "/" + part
			for _, file := range below(r, folder) {
				to := "share/bondstone/library/adapters/" + parts[2] + "/companion/" + part + strings.TrimPrefix(file, folder)
				if err := add(file, to); err != nil {
					return nil, err
				}
			}
		}
	}
	if err := add("LICENSE", "share/doc/bondstone-library/LICENSE"); err != nil {
		return nil, err
	}
	return out, nil
}

// toolOf gives the name of the tool whose files the adapter of a manifest reads.
func toolOf(r *repo.Repo, manifest string) (string, error) {
	b, err := fileAt(r, manifest)
	if err != nil {
		return "", err
	}
	var m struct {
		Tool struct {
			Name string `yaml:"name"`
		} `yaml:"tool"`
	}
	if err := yaml.Unmarshal(b, &m); err != nil {
		return "", fmt.Errorf("%s: %v", manifest, err)
	}
	return m.Tool.Name, nil
}

// libraryArchives gives both archives of the library's package by their names.
// bondstone: REQ-SET-002
func libraryArchives(src *source, version string) (map[string][]byte, error) {
	entries, err := libraryEntries(src.files)
	if err != nil {
		return nil, err
	}
	out := map[string][]byte{}
	for ext, pack := range map[string]func() ([]byte, error){
		".tar.gz": func() ([]byte, error) { return tarGz(entries, src.time) },
		".zip":    func() ([]byte, error) { return zipped(entries, src.time) },
	} {
		if out["bondstone-library-"+version+ext], err = pack(); err != nil {
			return nil, err
		}
	}
	return out, nil
}
