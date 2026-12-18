package dist

import (
	"strings"
	"testing"
)

func TestFormula(t *testing.T) {
	sums := map[string]string{
		"bondstone-1.2.3-darwin-amd64.tar.gz":  strings.Repeat("1", 64),
		"bondstone-1.2.3-darwin-arm64.tar.gz":  strings.Repeat("2", 64),
		"bondstone-1.2.3-linux-amd64.tar.gz":   strings.Repeat("3", 64),
		"bondstone-1.2.3-linux-arm64.tar.gz":   strings.Repeat("4", 64),
		"bondstone-library-1.2.3.tar.gz":       strings.Repeat("5", 64),
		"bondstone-library-1.2.3.zip":          strings.Repeat("6", 64),
		"bondstone-1.2.3-windows-amd64.zip":    strings.Repeat("7", 64),
		"bondstone-1.2.3-windows-arm64.zip":    strings.Repeat("8", 64),
		"bondstone-9.9.9-darwin-arm64.tar.gz":  strings.Repeat("9", 64),
		"something-else-1.2.3-linux-amd.tar.z": strings.Repeat("a", 64),
	}
	const base = "https://example.test/releases/v1.2.3"
	got, err := Formula("engine", "1.2.3", sums, base)
	if err != nil {
		t.Fatal(err)
	}
	want := `class Bondstone < Formula
  desc "Checks that the documents, the code and the rules of a repository agree"
  homepage "https://github.com/bondstone/bondstone"
  version "1.2.3"
  license "MIT"

  on_macos do
    on_arm do
      url "https://example.test/releases/v1.2.3/bondstone-1.2.3-darwin-arm64.tar.gz"
      sha256 "` + strings.Repeat("2", 64) + `"
    end
    on_intel do
      url "https://example.test/releases/v1.2.3/bondstone-1.2.3-darwin-amd64.tar.gz"
      sha256 "` + strings.Repeat("1", 64) + `"
    end
  end

  on_linux do
    on_arm do
      url "https://example.test/releases/v1.2.3/bondstone-1.2.3-linux-arm64.tar.gz"
      sha256 "` + strings.Repeat("4", 64) + `"
    end
    on_intel do
      url "https://example.test/releases/v1.2.3/bondstone-1.2.3-linux-amd64.tar.gz"
      sha256 "` + strings.Repeat("3", 64) + `"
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
	if got != want {
		t.Errorf("the engine's formula:\n%s\nwant\n%s", got, want)
	}

	got, err = Formula("library", "1.2.3", sums, base+"/")
	if err != nil {
		t.Fatal(err)
	}
	want = `class BondstoneLibrary < Formula
  desc "Packs, bridges, adapters and presets for bondstone"
  homepage "https://github.com/bondstone/bondstone"
  url "https://example.test/releases/v1.2.3/bondstone-library-1.2.3.tar.gz"
  version "1.2.3"
  sha256 "` + strings.Repeat("5", 64) + `"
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
	if got != want {
		t.Errorf("the library's formula:\n%s\nwant\n%s", got, want)
	}

	if _, err := Formula("engine", "2.0.0", sums, base); err == nil || !strings.Contains(err.Error(), "SHA256SUMS lists no bondstone-2.0.0-") {
		t.Errorf("an archive that SHA256SUMS does not list: got %v", err)
	}
	if _, err := Formula("skill", "1.2.3", sums, base); err == nil {
		t.Error("a package that does not exist was written")
	}
}

func TestParseSums(t *testing.T) {
	sums := strings.Repeat("a", 64) + "  a.tar.gz\n" + strings.Repeat("b", 64) + "  b.zip\n"
	for name, text := range map[string]string{
		"LF":       sums,
		"CRLF":     strings.ReplaceAll(sums, "\n", "\r\n"),
		"CRLF+BOM": "\ufeff" + strings.ReplaceAll(sums, "\n", "\r\n"),
		"CR":       strings.ReplaceAll(sums, "\n", "\r"),
	} {
		got, err := ParseSums([]byte(text))
		if err != nil || len(got) != 2 || got["a.tar.gz"] != strings.Repeat("a", 64) || got["b.zip"] != strings.Repeat("b", 64) {
			t.Errorf("%s: got %v, %v", name, got, err)
		}
	}
	for _, bad := range []string{"abc  a.zip\n", strings.Repeat("a", 64) + "\n", strings.Repeat("a", 64) + "  a\xff.zip\n"} {
		if _, err := ParseSums([]byte(bad)); err == nil {
			t.Errorf("%q was read", bad)
		}
	}
}
