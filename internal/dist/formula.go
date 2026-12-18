package dist

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/bondstone/bondstone/internal/text"
)

var sumsLine = regexp.MustCompile(`^([0-9a-f]{64})  (\S+)$`)

// ParseSums reads the text of SHA256SUMS: the checksum of each archive by its name. It reads it
// as every reader of bondstone reads text, without a byte-order mark and with LF for CRLF and CR.
func ParseSums(b []byte) (map[string]string, error) {
	src, err := text.NewSource(SumsName, b)
	if err != nil {
		return nil, fmt.Errorf("%s: %v", SumsName, err)
	}
	out := map[string]string{}
	for i, line := range strings.Split(src.Text, "\n") {
		if line == "" {
			continue
		}
		m := sumsLine.FindStringSubmatch(line)
		if m == nil {
			return nil, fmt.Errorf("line %d is not a SHA-256, two spaces and a file name", i+1)
		}
		out[m[2]] = m[1]
	}
	return out, nil
}

const engineFormula = `class Bondstone < Formula
  desc "Checks that the documents, the code and the rules of a repository agree"
  homepage "https://github.com/bondstone/bondstone"
  version "{version}"
  license "MIT"

  on_macos do
    on_arm do
      url "{base}/{darwin-arm64}"
      sha256 "{sha:darwin-arm64}"
    end
    on_intel do
      url "{base}/{darwin-amd64}"
      sha256 "{sha:darwin-amd64}"
    end
  end

  on_linux do
    on_arm do
      url "{base}/{linux-arm64}"
      sha256 "{sha:linux-arm64}"
    end
    on_intel do
      url "{base}/{linux-amd64}"
      sha256 "{sha:linux-amd64}"
    end
  end

  def install
    bin.install "bin/bondstone"
    (share/"bondstone").install "share/bondstone/skill"
    (share/"doc/bondstone").install "share/doc/bondstone/LICENSE"
  end

  test do
    assert_predicate share/"bondstone/skill/bondstone/SKILL.md", :exist?
  end
end
`

const libraryFormula = `class BondstoneLibrary < Formula
  desc "Packs, bridges, adapters and presets for bondstone"
  homepage "https://github.com/bondstone/bondstone"
  url "{base}/{library}"
  version "{version}"
  sha256 "{sha:library}"
  license "MIT"

  depends_on "bondstone"

  def install
    # Homebrew unpacks into the only folder at the top of an archive, which is share/ here.
    top = File.directory?("share") ? "share/" : ""
    (share/"bondstone").install "#{top}bondstone/library"
    (share/"doc/bondstone-library").install "#{top}doc/bondstone-library/LICENSE"
  end

  test do
    assert_predicate share/"bondstone/library/presets", :exist?
  end
end
`

// Formula gives the Homebrew formula of a package, engine or library, of a version: it installs
// the package's archives for macOS and Linux from below urlBase, each with the SHA-256 that sums
// gives its name, the engine into the prefix and the library beside it, where the engine looks.
// bondstone: REQ-SET-006
func Formula(pkg, version string, sums map[string]string, urlBase string) (string, error) {
	var template string
	archives := map[string]string{}
	switch pkg {
	case "engine":
		template = engineFormula
		for _, platform := range Platforms {
			if !strings.HasPrefix(platform, "windows-") {
				archives[platform] = "bondstone-" + version + "-" + platform + ".tar.gz"
			}
		}
	case "library":
		template = libraryFormula
		archives["library"] = "bondstone-library-" + version + ".tar.gz"
	default:
		return "", fmt.Errorf("%s is neither engine nor library", pkg)
	}
	values := []string{"{version}", version, "{base}", strings.TrimRight(urlBase, "/")}
	for _, key := range append(Platforms, "library") {
		name, ok := archives[key]
		if !ok {
			continue
		}
		sum, ok := sums[name]
		if !ok {
			return "", fmt.Errorf("SHA256SUMS lists no %s", name)
		}
		values = append(values, "{"+key+"}", name, "{sha:"+key+"}", sum)
	}
	return strings.NewReplacer(values...).Replace(template), nil
}
