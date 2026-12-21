package dist

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
)

// semantic is a semantic version without a leading v: three numbers without leading zeros, and
// optionally a pre-release part.
var semantic = regexp.MustCompile(`^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)(-[0-9A-Za-z-]+(\.[0-9A-Za-z-]+)*)?$`)

// Build writes into the folder out the archives of the packages whose versions are given, "" for
// a package that is not built, from a commit of the repository at root, and SHA256SUMS over them.
// It gives the names of the files it wrote, SHA256SUMS last. The folder must be empty or not
// exist, and nothing is written into it before every archive is built.
func Build(root, commit, engine, library, out string) ([]string, error) {
	for _, v := range []string{engine, library} {
		if v != "" && !semantic.MatchString(v) {
			return nil, fmt.Errorf("%s is not a semantic version, such as 1.0.0 or 1.1.0-rc.1", v)
		}
	}
	entries, err := os.ReadDir(out)
	switch {
	case err == nil && len(entries) > 0:
		return nil, fmt.Errorf("%s is not empty", out)
	case err != nil && !os.IsNotExist(err):
		return nil, err
	}
	src, err := openCommit(root, commit)
	if err != nil {
		return nil, err
	}
	defer src.files.Close()
	if engine != "" {
		if err := ownVersion(src.files, engine); err != nil {
			return nil, err
		}
	}
	archives := map[string][]byte{}
	if engine != "" {
		built, err := engineArchives(src, engine)
		if err != nil {
			return nil, err
		}
		for name, b := range built {
			archives[name] = b
		}
	}
	if library != "" {
		built, err := libraryArchives(src, library)
		if err != nil {
			return nil, err
		}
		for name, b := range built {
			archives[name] = b
		}
	}
	if err := os.MkdirAll(out, 0o755); err != nil {
		return nil, err
	}
	written := namesOf(archives)
	for _, name := range written {
		if err := os.WriteFile(filepath.Join(out, name), archives[name], 0o644); err != nil {
			return nil, err
		}
	}
	if err := os.WriteFile(filepath.Join(out, SumsName), sums(archives), 0o644); err != nil {
		return nil, err
	}
	return append(written, SumsName), nil
}
