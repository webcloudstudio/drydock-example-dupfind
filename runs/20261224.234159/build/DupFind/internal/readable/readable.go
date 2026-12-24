// Package readable removes candidate files that cannot be opened or read before they are hashed.
// It opens each candidate read-only and never creates, modifies, or removes any file.
package readable

import (
	"errors"
	"fmt"
	"io"
	"os"
)

// Candidate is one file considered for duplicate grouping.
type Candidate struct {
	AbsPath string // path used for opening and hashing
	RelPath string // path relative to the examined directory, forward slashes
	Size    int64  // size in bytes
}

// Filter returns the readable candidates in input order. A candidate is unreadable when it cannot
// be opened, or when a one-byte read fails with an error other than io.EOF. Each unreadable
// candidate is omitted from the result and writes exactly one newline-terminated warning line to
// warn. A nil warn discards diagnostics. The input slice is not modified.
func Filter(cs []Candidate, warn io.Writer) []Candidate {
	if warn == nil {
		warn = io.Discard
	}
	kept := make([]Candidate, 0, len(cs))
	for _, c := range cs {
		err := probe(c.AbsPath)
		if err != nil {
			fmt.Fprintf(warn, "readable: skipping unreadable file %s: %v\n", c.RelPath, err)
			continue
		}
		kept = append(kept, c)
	}
	return kept
}

// probe opens path read-only and performs a one-byte read. It returns nil when the file is
// readable, including when it is empty, and the first open or read error otherwise.
func probe(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	var buf [1]byte
	if _, err := f.Read(buf[:]); err != nil && !errors.Is(err, io.EOF) {
		return err
	}
	return nil
}
