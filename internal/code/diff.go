package code

// diffLines compares the lines of two versions of a file and gives the numbers, from 1, of the
// lines of a that are removed and of the lines of b that are added by a shortest edit script:
// the one that Myers' algorithm finds going forward from the start, once the lines that both
// share at the start and at the end are set aside, taking a deletion before an insertion
// wherever both cost the same.
// bondstone: REQ-RUL-029
func diffLines(a, b []Line) (removed, added []int) {
	start := 0
	for start < len(a) && start < len(b) && a[start].Text == b[start].Text {
		start++
	}
	endA, endB := len(a), len(b)
	for endA > start && endB > start && a[endA-1].Text == b[endB-1].Text {
		endA, endB = endA-1, endB-1
	}
	deletions, insertions := shortestEdit(a[start:endA], b[start:endB])
	for _, i := range deletions {
		removed = append(removed, start+i+1)
	}
	for _, j := range insertions {
		added = append(added, start+j+1)
	}
	return removed, added
}

// shortestEdit is Myers' O((N+M)D) algorithm: it gives the indexes of the lines of a that the
// script deletes and of the lines of b that it inserts. To find the script again once the end
// is reached, it keeps one bit for each number of edits d and diagonal k, whether the furthest
// path there came by an insertion, so that its memory stays small however much changed.
// bondstone: REQ-RUL-029
func shortestEdit(a, b []Line) (deleted, inserted []int) {
	n, m := len(a), len(b)
	limit := n + m
	if limit == 0 {
		return nil, nil
	}
	// furthest[limit+k] is how far in a the furthest path on the diagonal k = x-y has come.
	furthest := make([]int, 2*limit+2)
	var byInsertion [][]uint64 // byInsertion[d] has the bit (k+d)/2 for the diagonal k
	edits := -1
	for d := 0; edits < 0; d++ {
		bits := make([]uint64, d/64+1)
		byInsertion = append(byInsertion, bits)
		for k := -d; k <= d; k += 2 {
			var x int
			if k == -d || k != d && furthest[limit+k-1] < furthest[limit+k+1] {
				x = furthest[limit+k+1]
				i := (k + d) / 2
				bits[i/64] |= 1 << (i % 64)
			} else {
				x = furthest[limit+k-1] + 1
			}
			for x < n && x-k < m && a[x].Text == b[x-k].Text {
				x++
			}
			furthest[limit+k] = x
			if x >= n && x-k >= m {
				edits = d
				break
			}
		}
	}
	// The diagonals of the path, from its end back to its start.
	insertion := make([]bool, edits+1)
	for d, k := edits, n-m; d > 0; d-- {
		i := (k + d) / 2
		insertion[d] = byInsertion[d][i/64]&(1<<(i%64)) != 0
		if insertion[d] {
			k++
		} else {
			k--
		}
	}
	// Walk the path forward again.
	x, y := 0, 0
	follow := func() {
		for x < n && y < m && a[x].Text == b[y].Text {
			x, y = x+1, y+1
		}
	}
	follow()
	for d := 1; d <= edits; d++ {
		if insertion[d] {
			inserted = append(inserted, y)
			y++
		} else {
			deleted = append(deleted, x)
			x++
		}
		follow()
	}
	return deleted, inserted
}
