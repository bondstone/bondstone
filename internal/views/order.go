package views

import (
	"slices"
	"sort"
	"strings"

	"github.com/bondstone/bondstone/internal/documents"
)

// Less orders ids naturally: run by run, where a run is a longest sequence of ASCII digits or
// of other characters, two runs of digits by their numbers and any other two by their bytes,
// and two ids that still compare equal by their bytes.
// bondstone: REQ-VEW-007
func Less(a, b string) bool {
	x, y := a, b
	for x != "" && y != "" {
		i, j := run(x), run(y)
		p, q := x[:i], y[:j]
		x, y = x[i:], y[j:]
		var c int
		if isDigit(p[0]) && isDigit(q[0]) {
			c = compareNumbers(p, q)
		} else {
			c = strings.Compare(p, q)
		}
		if c != 0 {
			return c < 0
		}
	}
	if (x == "") != (y == "") {
		return x == ""
	}
	return a < b
}

func isDigit(c byte) bool { return '0' <= c && c <= '9' }

// run gives the length of the first run of a text that is not empty.
func run(s string) int {
	i := 1
	for i < len(s) && isDigit(s[i]) == isDigit(s[0]) {
		i++
	}
	return i
}

// compareNumbers compares two runs of digits by their numbers, however long: without their
// leading zeros, the longer is the greater, and two of one length compare by their bytes.
func compareNumbers(a, b string) int {
	a, b = strings.TrimLeft(a, "0"), strings.TrimLeft(b, "0")
	if len(a) != len(b) {
		return len(a) - len(b)
	}
	return strings.Compare(a, b)
}

// inOrder sorts nodes by their ids, turned around with reverse: the order of the rows of a
// table and a matrix and of the first level of a tree. Nodes of one id keep their order.
// bondstone: REQ-VEW-007
func inOrder(nodes []*documents.Node, reverse bool) []*documents.Node {
	sort.SliceStable(nodes, func(i, j int) bool { return Less(nodes[i].ID, nodes[j].ID) })
	if reverse {
		slices.Reverse(nodes)
	}
	return nodes
}

// ascending sorts ids in their natural order, which reverse never turns around below the first
// level of a tree, in the columns of a matrix or within a cell.
// bondstone: REQ-VEW-007
func ascending(ids []string) []string {
	sort.Slice(ids, func(i, j int) bool { return Less(ids[i], ids[j]) })
	return ids
}
