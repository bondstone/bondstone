package dist

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"
)

// The rules of REQ-SET-007 that hold without credentials, read from the workflow itself: what
// runs it, what each job waits for, and where it publishes.
func TestReleaseWorkflow(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "..", ".github", "workflows", "release.yml"))
	if err != nil {
		t.Fatal(err)
	}
	type job struct {
		Needs any               `yaml:"needs"`
		If    string            `yaml:"if"`
		Uses  string            `yaml:"uses"`
		Env   map[string]string `yaml:"env"`
		// Concurrency is the group of a job that runs one at a time.
		Concurrency struct {
			Group            string `yaml:"group"`
			CancelInProgress bool   `yaml:"cancel-in-progress"`
		} `yaml:"concurrency"`
		Steps []struct {
			Run  string            `yaml:"run"`
			Env  map[string]string `yaml:"env"`
			With map[string]string `yaml:"with"`
		} `yaml:"steps"`
	}
	var w struct {
		On   map[string]map[string]any `yaml:"on"`
		Jobs map[string]job            `yaml:"jobs"`
	}
	if err := yaml.Unmarshal(b, &w); err != nil {
		t.Fatal(err)
	}

	if len(w.On) != 1 || len(w.On["push"]) != 1 {
		t.Fatalf("the workflow runs on %v, want only a push of tags", w.On)
	}
	tags, _ := w.On["push"]["tags"].([]any)
	if len(tags) != 2 || tags[0] != "v*" || tags[1] != "library-v*" {
		t.Errorf("the workflow runs on the tags %v, want v* and library-v*", tags)
	}

	needs := func(name string) []string {
		switch v := w.Jobs[name].Needs.(type) {
		case string:
			return []string{v}
		case []any:
			var out []string
			for _, n := range v {
				out = append(out, n.(string))
			}
			return out
		}
		return nil
	}
	all := func(name string) string {
		j := w.Jobs[name]
		var s strings.Builder
		for _, v := range j.Env {
			s.WriteString(v + "\n")
		}
		for _, step := range j.Steps {
			s.WriteString(step.Run + "\n")
			for _, v := range step.Env {
				s.WriteString(v + "\n")
			}
			for _, v := range step.With {
				s.WriteString(v + "\n")
			}
		}
		return s.String()
	}
	says := func(name string, texts ...string) {
		t.Helper()
		for _, text := range texts {
			if !strings.Contains(all(name), text) {
				t.Errorf("the job %s does not say %q", name, text)
			}
		}
	}

	says("plan", "go run ./cmd/dist tag", "gh release view")
	if !slices.Contains(needs("packages"), "plan") || w.Jobs["packages"].Uses != "./.github/workflows/packages.yml" {
		t.Error("the job packages does not call packages.yml after plan")
	}
	if !slices.Contains(needs("publish"), "packages") {
		t.Error("the job publish does not wait for the installation on every platform")
	}
	if w.Jobs["publish"].If != "" || w.Jobs["packages"].If != "" {
		t.Error("publish or packages has a condition of its own, which could run it after a failure")
	}
	says("publish", "gh release create", "${{ vars.RELEASE_REPOSITORY || github.repository }}",
		"SHA256SUMS", "install.sh", "install.ps1", "--prerelease")
	if !slices.Contains(needs("tap"), "publish") {
		t.Error("the job tap does not wait for the release")
	}
	if want := "needs.plan.outputs.prerelease == 'false'"; w.Jobs["tap"].If != want {
		t.Errorf("the job tap runs if %q, want %q", w.Jobs["tap"].If, want)
	}
	says("tap", "${{ vars.TAP_REPOSITORY || 'bondstone/homebrew-tap' }}", "${{ secrets.TAP_TOKEN }}", "go run ./cmd/dist formula")
	// The engine's and the library's tags pushed together write the tap one after the other.
	if c := w.Jobs["tap"].Concurrency; c.Group == "" || c.CancelInProgress {
		t.Errorf("the job tap runs beside another of its kind: concurrency %+v", c)
	}
	for name := range w.Jobs {
		if name != "tap" && strings.Contains(all(name), "TAP_TOKEN") {
			t.Errorf("the job %s reads the tap's token", name)
		}
	}
}
