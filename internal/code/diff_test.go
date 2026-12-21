package code

import (
	"fmt"
	"math/rand"
	"slices"
	"strings"
	"testing"
)

// linesOf gives one line for each letter.
func linesOf(s string) []Line {
	var out []Line
	for _, r := range s {
		out = append(out, newLine(string(r)))
	}
	return out
}

func TestDiffLines(t *testing.T) {
	for _, c := range []struct {
		name, a, b     string
		removed, added []int
	}{
		{"equal", "abc", "abc", nil, nil},
		{"both empty", "", "", nil, nil},
		{"all added", "", "ab", nil, []int{1, 2}},
		{"all removed", "ab", "", []int{1, 2}, nil},
		{"an insertion at the top and a deletion at the bottom", "abcdz", "xabcd", []int{5}, []int{1}},
		{"a deletion at the top and an insertion at the bottom", "zabcd", "abcdx", []int{1}, []int{5}},
		{"a replaced line is a deletion and an insertion", "abc", "axc", []int{2}, []int{2}},
		// Either line could be kept; the deletion is taken first, so the second one stays.
		{"a deletion before an insertion at equal cost", "ab", "ba", []int{1}, []int{2}},
		{"one of two equal lines removed", "abbc", "abc", []int{3}, nil},
	} {
		removed, added := diffLines(linesOf(c.a), linesOf(c.b))
		if !slices.Equal(removed, c.removed) || !slices.Equal(added, c.added) {
			t.Errorf("%s: diffLines(%q, %q) = %v, %v, want %v, %v", c.name, c.a, c.b, removed, added, c.removed, c.added)
		}
	}
}

// lcs gives the length of a longest common subsequence, by the plain table.
func lcs(a, b []Line) int {
	prev := make([]int, len(b)+1)
	for i := range a {
		cur := make([]int, len(b)+1)
		for j := range b {
			if a[i].Text == b[j].Text {
				cur[j+1] = prev[j] + 1
			} else {
				cur[j+1] = max(prev[j+1], cur[j])
			}
		}
		prev = cur
	}
	return prev[len(b)]
}

// kept gives the lines that are left once those numbered are taken out.
func kept(lines []Line, numbered []int) string {
	var b strings.Builder
	for i, l := range lines {
		if !slices.Contains(numbered, i+1) {
			b.WriteString(l.Text + "\n")
		}
	}
	return b.String()
}

// On files of a few hundred lines the script is a shortest one, leaves the same lines on both
// sides, and is the same on every run.
func TestDiffLinesIsShortest(t *testing.T) {
	random := rand.New(rand.NewSource(1))
	for run := range 60 {
		var a, b []Line
		alphabet := 2 + run%20
		for range random.Intn(300) {
			a = append(a, newLine(fmt.Sprint(random.Intn(alphabet))))
		}
		if run%2 == 0 {
			for range random.Intn(300) {
				b = append(b, newLine(fmt.Sprint(random.Intn(alphabet))))
			}
		} else {
			// A few edits of a.
			b = slices.Clone(a)
			for range random.Intn(8) {
				at := random.Intn(len(b) + 1)
				if at < len(b) && random.Intn(2) == 0 {
					b = slices.Delete(b, at, at+1)
				} else {
					b = slices.Insert(b, at, newLine("new"))
				}
			}
		}
		removed, added := diffLines(a, b)
		if want := len(a) + len(b) - 2*lcs(a, b); len(removed)+len(added) != want {
			t.Fatalf("run %d: %d lines changed, want %d", run, len(removed)+len(added), want)
		}
		if kept(a, removed) != kept(b, added) {
			t.Fatalf("run %d: the lines kept differ", run)
		}
		again, andAgain := diffLines(a, b)
		if !slices.Equal(removed, again) || !slices.Equal(added, andAgain) {
			t.Fatalf("run %d: two runs differ", run)
		}
	}
}
