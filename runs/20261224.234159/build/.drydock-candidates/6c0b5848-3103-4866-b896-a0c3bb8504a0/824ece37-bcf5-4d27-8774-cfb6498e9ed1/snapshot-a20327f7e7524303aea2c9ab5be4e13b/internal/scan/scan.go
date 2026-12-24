// Package scan enumerates the regular files beneath a directory. It reads metadata only: file
// contents are never opened, symbolic links are neither followed nor reported, and nothing under
// the examined directory is modified.
package scan

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
)

// Entry is one regular file found by RegularFiles. Path is relative to the examined root, uses
// forward slashes, and has no leading "./". Size is the file size in bytes.
type Entry struct {
	Path string
	Size int64
}

// RegularFiles walks root recursively, including entries whose names begin with ".". It returns
// every regular file sorted by the byte order of Path. Symbolic links, including links to
// directories, are skipped without being followed. Directories are descended into but never
// returned.
//
// A problem with an individual entry, such as a directory that cannot be read, writes one line to
// warn and the walk continues without it. An error is returned only when root itself cannot be
// walked. A nil warn discards diagnostics.
func RegularFiles(root string, warn io.Writer) ([]Entry, error) {
	if warn == nil {
		warn = io.Discard
	}

	// The root may legitimately be a symbolic link to a directory (the CLI follows it), so resolve
	// it once up front. Only entries beneath the resolved root are subject to the no-follow rule.
	base, err := filepath.EvalSymlinks(root)
	if err != nil {
		return nil, fmt.Errorf("scan: cannot resolve root %q: %w", root, err)
	}
	info, err := os.Stat(base)
	if err != nil {
		return nil, fmt.Errorf("scan: cannot access root %q: %w", root, err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("scan: root %q is not a directory", root)
	}

	entries := []Entry{}
	walkErr := filepath.WalkDir(base, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			if path == base {
				return err
			}
			fmt.Fprintf(warn, "scan: cannot read %s: %v\n", path, err)
			return nil
		}
		// DirEntry.Type reports the entry's own type and does not follow symbolic links, so a link
		// is neither a regular file nor a directory to descend into.
		if !d.Type().IsRegular() {
			return nil
		}
		fi, err := d.Info()
		if err != nil {
			fmt.Fprintf(warn, "scan: cannot stat %s: %v\n", path, err)
			return nil
		}
		if !fi.Mode().IsRegular() {
			return nil
		}
		rel, err := filepath.Rel(base, path)
		if err != nil {
			fmt.Fprintf(warn, "scan: cannot relate %s to root: %v\n", path, err)
			return nil
		}
		entries = append(entries, Entry{Path: filepath.ToSlash(rel), Size: fi.Size()})
		return nil
	})
	if walkErr != nil {
		return nil, errors.Join(errors.New("scan: walk failed"), walkErr)
	}

	sort.Slice(entries, func(i, j int) bool { return entries[i].Path < entries[j].Path })
	return entries, nil
}
