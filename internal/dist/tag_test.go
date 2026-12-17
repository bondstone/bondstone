package dist

import "testing"

func TestTag(t *testing.T) {
	for _, c := range []struct {
		tag, engine string
		want        Plan
		says        string
	}{
		{tag: "v1.0.0", engine: "1.0.0", want: Plan{Package: "engine", Version: "1.0.0"}},
		{tag: "library-v1.0.0", engine: "1.0.0", want: Plan{Package: "library", Version: "1.0.0"}},
		{tag: "library-v1.1.0-rc.1", engine: "1.0.0", want: Plan{Package: "library", Version: "1.1.0-rc.1", Prerelease: true}},
		{tag: "v1.1.0-rc.1", engine: "1.1.0-rc.1", want: Plan{Package: "engine", Version: "1.1.0-rc.1", Prerelease: true}},
		{tag: "v1.0.1", engine: "1.0.0", says: "the tag v1.0.1 names 1.0.1, which is not the engine's version 1.0.0"},
		{tag: "v1.1.0-rc.1", engine: "1.1.0", says: "the tag v1.1.0-rc.1 names 1.1.0-rc.1, which is not the engine's version 1.1.0"},
		{tag: "v1", engine: "1.0.0", says: "v1 is neither v<version> nor library-v<version>"},
		{tag: "release-1.0.0", engine: "1.0.0", says: "release-1.0.0 is neither v<version> nor library-v<version>"},
		{tag: "library-v1.0", engine: "1.0.0", says: "library-v1.0 is neither v<version> nor library-v<version>"},
	} {
		got, err := Tag(c.tag, c.engine)
		switch {
		case c.says != "" && (err == nil || err.Error() != c.says):
			t.Errorf("%s at %s: got %v, want %s", c.tag, c.engine, err, c.says)
		case c.says == "" && (err != nil || got != c.want):
			t.Errorf("%s at %s: got %+v, %v; want %+v", c.tag, c.engine, got, err, c.want)
		}
	}
}
