// Package render writes the duplicate listing and the summary as CSV. Quoting follows RFC 4180 via
// encoding/csv. Rendering reads nothing from the file system.
package render

import (
	"encoding/csv"
	"io"
	"strconv"

	"dupfind/internal/group"
)

// Totals returns the number of groups, the sum of files-minus-one over those groups, and the sum
// of each group's reclaimable bytes.
func Totals(gs []group.Group) (groups, duplicateFiles int, reclaimableBytes int64) {
	for _, g := range gs {
		extra := len(g.Paths) - 1
		if extra < 0 {
			extra = 0
		}
		groups++
		duplicateFiles += extra
		reclaimableBytes += g.Size * int64(extra)
	}
	return groups, duplicateFiles, reclaimableBytes
}

// Listing writes the header group,size,sha256,path followed by one row per path of every group, in
// the order given. With no groups only the header is written.
func Listing(w io.Writer, gs []group.Group) error {
	cw := csv.NewWriter(w)
	if err := cw.Write([]string{"group", "size", "sha256", "path"}); err != nil {
		return err
	}
	for _, g := range gs {
		for _, p := range g.Paths {
			row := []string{
				strconv.Itoa(g.Number),
				strconv.FormatInt(g.Size, 10),
				g.Digest,
				p,
			}
			if err := cw.Write(row); err != nil {
				return err
			}
		}
	}
	cw.Flush()
	return cw.Error()
}

// Summary writes the header groups,duplicate_files,reclaimable_bytes and exactly one data row
// totalling the same groups the listing reports. With no groups the data row is 0,0,0.
func Summary(w io.Writer, gs []group.Group) error {
	groups, files, reclaim := Totals(gs)
	cw := csv.NewWriter(w)
	if err := cw.Write([]string{"groups", "duplicate_files", "reclaimable_bytes"}); err != nil {
		return err
	}
	if err := cw.Write([]string{
		strconv.Itoa(groups),
		strconv.Itoa(files),
		strconv.FormatInt(reclaim, 10),
	}); err != nil {
		return err
	}
	cw.Flush()
	return cw.Error()
}
