package semver

import "testing"

func TestParseVersion(t *testing.T) {
	for _, s := range []string{"0.0.0", "1.0.0", "1.2.3", "10.20.30"} {
		if _, err := ParseVersion(s); err != nil {
			t.Errorf("ParseVersion(%q): %v", s, err)
		}
	}
	for _, s := range []string{"1.0", "1", "01.0.0", "1.00.0", "1.0.0-rc.1", "1.0.0+build", "v1.0.0", "1.0.0.0", "", "a.b.c", "1..0"} {
		if _, err := ParseVersion(s); err == nil {
			t.Errorf("ParseVersion(%q) gave no error", s)
		}
	}
}

func TestRanges(t *testing.T) {
	for _, c := range []struct {
		rng     string
		accepts []string
		refuses []string
	}{
		{"^1.0", []string{"1.0.0", "1.9.9"}, []string{"0.9.9", "2.0.0"}},
		{"^1.2", []string{"1.2.0", "1.9.0"}, []string{"1.1.9", "2.0.0"}},
		{"^0.3", []string{"0.3.0", "0.3.9"}, []string{"0.2.9", "0.4.0", "1.0.0"}},
		{"^1", []string{"1.0.0", "1.5.0"}, []string{"2.0.0"}},
		{"~1.2", []string{"1.2.0", "1.2.9"}, []string{"1.3.0", "1.1.0"}},
		{"=1.2.3", []string{"1.2.3"}, []string{"1.2.4"}},
		{"=1.2", []string{"1.2.0"}, []string{"1.2.1"}},
		{">1.2", []string{"1.2.1", "2.0.0"}, []string{"1.2.0"}},
		{">=1.2", []string{"1.2.0"}, []string{"1.1.9"}},
		{"<2", []string{"1.9.9"}, []string{"2.0.0"}},
		{"<=2.1", []string{"2.1.0"}, []string{"2.1.1"}},
		{"*", []string{"0.0.0", "99.0.0"}, nil},
		{">=1.0, <1.5", []string{"1.0.0", "1.4.2"}, []string{"1.5.0", "0.9.0"}},
		{">=1.0,<1.5", []string{"1.4.2"}, []string{"1.5.0"}},
	} {
		r, err := ParseRange(c.rng)
		if err != nil {
			t.Errorf("ParseRange(%q): %v", c.rng, err)
			continue
		}
		for _, v := range c.accepts {
			if !r.Accepts(MustParseVersion(v)) {
				t.Errorf("%q does not accept %s", c.rng, v)
			}
		}
		for _, v := range c.refuses {
			if r.Accepts(MustParseVersion(v)) {
				t.Errorf("%q accepts %s", c.rng, v)
			}
		}
	}
}

func TestRangesThatCannotBeRead(t *testing.T) {
	for _, s := range []string{"", "1.x", "1.0", "one", "^", "^1.2.3.4", ">=1.0,", "^01.0", "1.0 - 2.0", "^1.0 || ^2.0", "x"} {
		if _, err := ParseRange(s); err == nil {
			t.Errorf("ParseRange(%q) gave no error", s)
		}
	}
}

func TestParseRef(t *testing.T) {
	r, err := ParseRef("adr@^1.0", Ref{}.Place)
	if err != nil || r.Name != "adr" || r.Range.Text != "^1.0" {
		t.Errorf("ParseRef(adr@^1.0) = %+v, %v", r, err)
	}
	if _, err := ParseRef("adr", Ref{}.Place); err != ErrNoRange {
		t.Errorf("ParseRef(adr): %v, want ErrNoRange", err)
	}
	if _, err := ParseRef("adr@1.x", Ref{}.Place); err == nil || err == ErrNoRange {
		t.Errorf("ParseRef(adr@1.x): %v, want a range error", err)
	}
}
