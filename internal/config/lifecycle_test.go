package config

import "testing"

func TestAllows(t *testing.T) {
	adr := &Lifecycle{Statuses: []string{"proposed", "accepted", "rejected", "deprecated", "superseded"},
		Steps: map[string][]string{"proposed": {"accepted", "rejected"}, "accepted": {"deprecated", "superseded"}, "deprecated": {"superseded"}}}
	requirement := &Lifecycle{Statuses: []string{"planned", "active", "removed"},
		Steps: map[string][]string{"planned": {"active", "removed"}, "active": {"removed"}}}
	free := &Lifecycle{Statuses: []string{"open", "closed"}, Steps: map[string][]string{}}
	for _, c := range []struct {
		lc       *Lifecycle
		from, to string
		want     bool
	}{
		{adr, "proposed", "accepted", true},
		{adr, "accepted", "proposed", false},
		{adr, "accepted", "superseded", true},
		{adr, "rejected", "accepted", false},
		{adr, "superseded", "deprecated", false},
		{requirement, "planned", "removed", true},
		{requirement, "removed", "active", false},
		{requirement, "", "active", false},
		{free, "closed", "open", true},
		{free, "", "open", true},
	} {
		if got := c.lc.Allows(c.from, c.to); got != c.want {
			t.Errorf("Allows(%q, %q) = %v, want %v", c.from, c.to, got, c.want)
		}
	}
}
