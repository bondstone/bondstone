package views

import (
	"slices"
	"sort"
	"testing"
)

func TestLess(t *testing.T) {
	for _, want := range [][]string{
		{"ADR-1", "ADR-2", "ADR-10"},
		{"003-snooze", "BUG-001"},
		{"NOTE-01", "NOTE-1", "NOTE-002"},
		{"N-99999999999999999999999998", "N-99999999999999999999999999", "N-100000000000000000000000000"},
		{"1.0.0", "1.2.0", "1.10.0", "2.0.0"},
		{"A", "A-1", "AB"},
	} {
		got := slices.Clone(want)
		slices.Reverse(got)
		sort.Slice(got, func(i, j int) bool { return Less(got[i], got[j]) })
		if !slices.Equal(got, want) {
			t.Errorf("sorted = %v, want %v", got, want)
		}
	}
	if Less("ADR-1", "ADR-1") {
		t.Error("an id is less than itself")
	}
}
