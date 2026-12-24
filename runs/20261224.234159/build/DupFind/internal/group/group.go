// Package group finds duplicate regular files. Candidates are partitioned by size first; only files
// whose size is shared with another candidate are opened and hashed, and files with identical
// SHA-256 digests within a size bucket form duplicate groups. Files are opened read-only and never
// created, modified, or removed.
package group

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
	"sort"

	"dupfind/internal/readable"
)

// Hasher returns the lowercase hexadecimal SHA-256 digest of the file at absPath.
type Hasher func(absPath string) (string, error)

// Group is a set of two or more files with identical size and digest.
type Group struct {
	Number int      // set by the ordering feature; zero here
	Size   int64    // size in bytes shared by every path in the group
	Digest string   // lowercase hexadecimal SHA-256
	Paths  []string // relative paths, in candidate input order
}

// SHA256File reads the file at absPath and returns its lowercase hexadecimal SHA-256 digest.
// The file is opened read-only.
func SHA256File(absPath string) (string, error) {
	f, err := os.Open(absPath)
	if err != nil {
		return "", err
	}
	defer f.Close()

	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// Duplicates returns the duplicate groups among cs, hashing only files whose size is shared with
// at least one other candidate. A candidate whose size is unique is never passed to hash. A
// candidate that the hasher fails to digest cannot be shown to match any other file, so it is left
// out of every group. Groups are returned sorted by size, then by digest, and each group's paths
// keep their input order.
func Duplicates(cs []readable.Candidate, hash Hasher) []Group {
	bySize := make(map[int64][]readable.Candidate)
	for _, c := range cs {
		bySize[c.Size] = append(bySize[c.Size], c)
	}

	sizes := make([]int64, 0, len(bySize))
	for size, bucket := range bySize {
		if len(bucket) >= 2 {
			sizes = append(sizes, size)
		}
	}
	sort.Slice(sizes, func(i, j int) bool { return sizes[i] < sizes[j] })

	var groups []Group
	for _, size := range sizes {
		byDigest := make(map[string][]string)
		var digests []string
		for _, c := range bySize[size] {
			digest, err := hash(c.AbsPath)
			if err != nil {
				continue
			}
			if _, seen := byDigest[digest]; !seen {
				digests = append(digests, digest)
			}
			byDigest[digest] = append(byDigest[digest], c.RelPath)
		}
		sort.Strings(digests)
		for _, digest := range digests {
			paths := byDigest[digest]
			if len(paths) < 2 {
				continue
			}
			groups = append(groups, Group{Size: size, Digest: digest, Paths: paths})
		}
	}
	return groups
}
