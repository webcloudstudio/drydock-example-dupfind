// Package order fixes the sequence of duplicate groups and of the paths within each group. Sorting
// never adds, removes, or alters a group or a path; it only reorders them and assigns numbers.
package order

import (
	"sort"

	"dupfind/internal/group"
)

// Sort returns the groups ordered and numbered as described above. The input slice's groups have
// their Paths sorted in place.
//
// Groups are ordered by reclaimable bytes (Size × (len(Paths) − 1)) descending, then by digest
// ascending. Each group's Number is its one-based position in that order. Paths within each group
// are sorted ascending by the byte value of the relative path string.
func Sort(gs []group.Group) []group.Group {
	for i := range gs {
		sort.Strings(gs[i].Paths)
	}
	sort.SliceStable(gs, func(i, j int) bool {
		ri, rj := reclaimable(gs[i]), reclaimable(gs[j])
		if ri != rj {
			return ri > rj
		}
		return gs[i].Digest < gs[j].Digest
	})
	for i := range gs {
		gs[i].Number = i + 1
	}
	return gs
}

// reclaimable returns the bytes recovered by removing every copy but one.
func reclaimable(g group.Group) int64 {
	if len(g.Paths) < 1 {
		return 0
	}
	return g.Size * int64(len(g.Paths)-1)
}
