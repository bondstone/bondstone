package known

import (
	"testing"

	"github.com/bondstone/bondstone/internal/config"
	"github.com/bondstone/bondstone/internal/pins"
	"github.com/bondstone/bondstone/internal/semver"
)

// A component of a git source is in use at the base only when its pin there is its pin now: the
// same version, fingerprint and source.
func TestInUseFromAGitSource(t *testing.T) {
	version := semver.MustParseVersion("1.0.0")
	pin := pins.Pin{Kind: "pack", Name: "adr", Version: version, Source: pins.Git, URL: "file:///t", Ref: "main", Fingerprint: "a"}
	model := func(p pins.Pin) *config.Model {
		c := &config.Component{Kind: config.PackKind, Name: "adr", Source: config.FromGit, Version: version, HasVersion: true}
		return &config.Model{Pins: []pins.Pin{p}, Packs: map[string]*config.Component{"adr": c}}
	}
	for _, c := range []struct {
		name string
		then func(*pins.Pin)
		want bool
	}{
		{"the same pin", func(*pins.Pin) {}, true},
		{"other content", func(p *pins.Pin) { p.Fingerprint = "b" }, false},
		{"another ref", func(p *pins.Pin) { p.Ref = "v1" }, false},
		{"another path", func(p *pins.Pin) { p.Path = "a" }, false},
		{"another URL", func(p *pins.Pin) { p.URL = "file:///u" }, false},
		{"from the library", func(p *pins.Pin) { p.Source, p.URL, p.Ref = pins.Library, "", "" }, false},
	} {
		was := pin
		c.then(&was)
		now := model(pin)
		if got := inUse(now, model(was), now.Packs["adr"]); got != c.want {
			t.Errorf("%s: %v, want %v", c.name, got, c.want)
		}
	}
}
