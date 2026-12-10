package history

import (
	"testing"

	"github.com/bondstone/bondstone/internal/config"
)

// A status reaches another by a chain of one or more steps.
func TestReachable(t *testing.T) {
	lc := &config.Lifecycle{
		Statuses: []string{"proposed", "accepted", "rejected", "deprecated", "superseded", "open", "closed"},
		Steps: map[string][]string{
			"proposed":   {"accepted", "rejected"},
			"accepted":   {"deprecated", "superseded"},
			"deprecated": {"superseded"},
			"open":       {"closed"},
			"closed":     {"open"},
		},
	}
	for _, c := range []struct {
		name     string
		from, to string
		want     bool
	}{
		{"one step", "proposed", "accepted", true},
		{"a chain of several", "proposed", "superseded", true},
		{"against the steps", "accepted", "proposed", false},
		{"a status with no next step", "rejected", "accepted", false},
		{"round a cycle", "closed", "open", true},
		{"out of a cycle that does not lead there", "open", "accepted", false},
	} {
		if got := reachable(lc, c.from, c.to); got != c.want {
			t.Errorf("%s: from %s to %s: %v, want %v", c.name, c.from, c.to, got, c.want)
		}
	}
	stepless := &config.Lifecycle{Statuses: []string{"draft", "filed"}}
	if !reachable(stepless, "filed", "draft") {
		t.Error("a lifecycle without steps lets every status follow every other")
	}
}
