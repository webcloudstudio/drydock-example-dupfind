package cli

import (
	"io"
	"path/filepath"

	"dupfind/internal/group"
	"dupfind/internal/minsize"
	"dupfind/internal/order"
	"dupfind/internal/pathrender"
	"dupfind/internal/readable"
	"dupfind/internal/render"
	"dupfind/internal/scan"
)

// execute runs the pipeline scan → minsize → readable → group → order → render for a validated
// invocation. Files are opened read-only; nothing under the examined directory is written.
// Diagnostics go to stderr; stdout receives only CSV.
func execute(opts Options, stdout, stderr io.Writer) error {
	entries, err := scan.RegularFiles(opts.Dir, stderr)
	if err != nil {
		return err
	}
	entries = minsize.Filter(entries, opts.MinSize)

	cands := make([]readable.Candidate, 0, len(entries))
	for _, e := range entries {
		abs := filepath.Join(opts.Dir, filepath.FromSlash(e.Path))
		rel, err := pathrender.Relative(opts.Dir, abs)
		if err != nil {
			return err
		}
		cands = append(cands, readable.Candidate{AbsPath: abs, RelPath: rel, Size: e.Size})
	}
	cands = readable.Filter(cands, stderr)

	groups := order.Sort(group.Duplicates(cands, group.SHA256File))
	if opts.Summary {
		return render.Summary(stdout, groups)
	}
	return render.Listing(stdout, groups)
}
