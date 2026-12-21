package code

// MergeTouched gives the ids that a merge touches in one file, sorted, each once, given the file
// in each parent, an empty one where the parent lacks it, and in the merge. Only what differs
// from every parent counts: a line that the merge adds against each of them touches the tags
// whose region in the merge holds it, and lines that it removes at one place against each of
// them touch the tags whose region in each parent holds them. So a clean merge touches nothing.
// bondstone: REQ-EXM-004
func MergeTouched(parents []*File, merge *File) []string {
	added := map[int]int{}   // a line of the merge, and against how many parents it is added
	removed := map[int]int{} // a place in the merge, and against how many parents lines are removed there
	lost := map[int][]string{}
	for _, parent := range parents {
		gone, come := diffLines(parent.Lines, merge.Lines)
		for _, n := range come {
			added[n]++
		}
		tags := tagsByLine(parent)
		at := removalPlaces(gone, come, len(parent.Lines))
		here := map[int]bool{}
		for i, n := range gone {
			place := at[i]
			if !here[place] {
				here[place] = true
				removed[place]++
			}
			if t := tags[n]; t != nil {
				lost[place] = appendIDs(lost[place], t)
			} else {
				lost[place] = appendHolding(lost[place], parent, n)
			}
		}
	}
	var ids []string
	tags := tagsByLine(merge)
	for n, against := range added {
		if against == len(parents) && tags[n] == nil {
			ids = appendHolding(ids, merge, n)
		}
	}
	for place, against := range removed {
		if against == len(parents) {
			ids = append(ids, lost[place]...)
		}
	}
	return distinct(ids)
}

// removalPlaces gives for each removed line, by its number in the old version, the number of the
// line of the new version before which it was removed, given the added lines of the new one,
// both sorted, and how many lines the old version has.
// bondstone: REQ-EXM-004
func removalPlaces(removed, added []int, lines int) []int {
	places := make([]int, 0, len(removed))
	i, j := 0, 0 // the removals and additions passed
	for old, now := 1, 1; old <= lines && i < len(removed); {
		switch {
		case removed[i] == old:
			places = append(places, now)
			i, old = i+1, old+1
		case j < len(added) && added[j] == now:
			j, now = j+1, now+1
		default:
			old, now = old+1, now+1
		}
	}
	return places
}
