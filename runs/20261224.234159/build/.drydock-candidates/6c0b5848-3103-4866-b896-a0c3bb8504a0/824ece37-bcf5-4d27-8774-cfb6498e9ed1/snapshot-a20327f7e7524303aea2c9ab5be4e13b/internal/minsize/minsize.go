// Package minsize removes scanned entries below a minimum size. It never reads, writes, or removes
// any file; it only inspects the sizes already recorded by the scan.
package minsize

import "dupfind/internal/scan"

// Filter returns the entries whose size is at least min and greater than zero. The threshold is
// inclusive, and zero-byte entries are always removed, whatever min is. Kept entries retain their
// input order, and the input slice is not modified.
func Filter(entries []scan.Entry, min int64) []scan.Entry {
	kept := make([]scan.Entry, 0, len(entries))
	for _, e := range entries {
		if e.Size > 0 && e.Size >= min {
			kept = append(kept, e)
		}
	}
	return kept
}
