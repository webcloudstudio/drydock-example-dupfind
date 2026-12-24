package group

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"testing"

	"dupfind/internal/readable"
)

// writeFile creates a file under dir with the given content and returns a candidate for it.
func writeFile(t *testing.T, dir, rel, content string) readable.Candidate {
	t.Helper()
	abs := filepath.Join(dir, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(abs), 0o755); err != nil {
		t.Fatalf("mkdir for %s: %v", rel, err)
	}
	if err := os.WriteFile(abs, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", rel, err)
	}
	return readable.Candidate{AbsPath: abs, RelPath: rel, Size: int64(len(content))}
}

// digestOf is an independent oracle for the SHA-256 hex digest of content.
func digestOf(content string) string {
	sum := sha256.Sum256([]byte(content))
	return hex.EncodeToString(sum[:])
}

// recordingHasher wraps SHA256File and records every absolute path it was asked to hash.
type recordingHasher struct {
	calls []string
}

func (r *recordingHasher) hash(absPath string) (string, error) {
	r.calls = append(r.calls, absPath)
	return SHA256File(absPath)
}

// groupPaths returns the sorted relative paths of a group, for order-independent comparison.
func groupPaths(g Group) []string {
	out := append([]string(nil), g.Paths...)
	sort.Strings(out)
	return out
}

func TestDuplicatesRequireSameSizeAndDigest(t *testing.T) {
	dir := t.TempDir()
	// Two files share size 5 and content: a duplicate pair.
	a := writeFile(t, dir, "a.txt", "alpha")
	b := writeFile(t, dir, "sub/b.txt", "alpha")
	// Same size, different content: must not be grouped with the pair above.
	c := writeFile(t, dir, "c.txt", "bravo")
	// Unique size: matches nothing.
	d := writeFile(t, dir, "d.txt", "delta-longer")

	got := Duplicates([]readable.Candidate{a, b, c, d}, SHA256File)

	want := []Group{{Size: 5, Digest: digestOf("alpha"), Paths: []string{"a.txt", "sub/b.txt"}}}
	if len(got) != len(want) {
		t.Fatalf("Duplicates returned %d groups, want %d: %+v", len(got), len(want), got)
	}
	if got[0].Size != want[0].Size || got[0].Digest != want[0].Digest {
		t.Fatalf("group size/digest = %d/%s, want %d/%s", got[0].Size, got[0].Digest, want[0].Size, want[0].Digest)
	}
	if !reflect.DeepEqual(groupPaths(got[0]), want[0].Paths) {
		t.Fatalf("group paths = %v, want %v", groupPaths(got[0]), want[0].Paths)
	}
	for _, g := range got {
		for _, p := range g.Paths {
			if p == "c.txt" || p == "d.txt" {
				t.Fatalf("non-duplicate %q appeared in group %+v", p, g)
			}
		}
	}
}

func TestUniqueSizeIsNeverHashed(t *testing.T) {
	dir := t.TempDir()
	// Only the two size-3 files share a size; the size-7 file must never be hashed.
	x := writeFile(t, dir, "x.txt", "abc")
	y := writeFile(t, dir, "y.txt", "abc")
	solo := writeFile(t, dir, "solo.txt", "unique!")

	var rec recordingHasher
	Duplicates([]readable.Candidate{x, solo, y}, rec.hash)

	for _, p := range rec.calls {
		if p == solo.AbsPath {
			t.Fatalf("hasher was called on unique-size file %s", solo.AbsPath)
		}
	}
	if len(rec.calls) != 2 {
		t.Fatalf("hasher calls = %v, want exactly the two shared-size files", rec.calls)
	}
}

func TestSHA256FileMatchesKnownDigest(t *testing.T) {
	dir := t.TempDir()
	c := writeFile(t, dir, "f.bin", "hello world")

	got, err := SHA256File(c.AbsPath)
	if err != nil {
		t.Fatalf("SHA256File: %v", err)
	}
	if want := digestOf("hello world"); got != want {
		t.Fatalf("SHA256File = %s, want %s", got, want)
	}
}

func TestSHA256FileEmptyFile(t *testing.T) {
	dir := t.TempDir()
	c := writeFile(t, dir, "empty.bin", "")

	got, err := SHA256File(c.AbsPath)
	if err != nil {
		t.Fatalf("SHA256File: %v", err)
	}
	if want := digestOf(""); got != want {
		t.Fatalf("SHA256File(empty) = %s, want %s", got, want)
	}
}

func TestSHA256FileMissingFileReturnsError(t *testing.T) {
	dir := t.TempDir()
	if _, err := SHA256File(filepath.Join(dir, "absent")); err == nil {
		t.Fatal("SHA256File on a missing file returned nil error")
	}
}

func TestSHA256FileLeavesFileUnchanged(t *testing.T) {
	dir := t.TempDir()
	c := writeFile(t, dir, "keep.txt", "untouched")

	if _, err := SHA256File(c.AbsPath); err != nil {
		t.Fatalf("SHA256File: %v", err)
	}
	data, err := os.ReadFile(c.AbsPath)
	if err != nil {
		t.Fatalf("read back: %v", err)
	}
	if string(data) != "untouched" {
		t.Fatalf("content = %q, want %q", data, "untouched")
	}
}

func TestDuplicatesEmptyInput(t *testing.T) {
	if got := Duplicates(nil, SHA256File); len(got) != 0 {
		t.Fatalf("Duplicates(nil) = %+v, want none", got)
	}
}

func TestDuplicatesSingleFileHasNoGroup(t *testing.T) {
	dir := t.TempDir()
	one := writeFile(t, dir, "one.txt", "lonely")

	var rec recordingHasher
	if got := Duplicates([]readable.Candidate{one}, rec.hash); len(got) != 0 {
		t.Fatalf("Duplicates(single) = %+v, want none", got)
	}
	if len(rec.calls) != 0 {
		t.Fatalf("single file was hashed: %v", rec.calls)
	}
}

func TestDuplicatesSameSizeDifferentContentNoGroup(t *testing.T) {
	dir := t.TempDir()
	a := writeFile(t, dir, "a.txt", "aaaa")
	b := writeFile(t, dir, "b.txt", "bbbb")

	if got := Duplicates([]readable.Candidate{a, b}, SHA256File); len(got) != 0 {
		t.Fatalf("Duplicates = %+v, want none for same-size different content", got)
	}
}

func TestDuplicatesGroupsEveryMember(t *testing.T) {
	dir := t.TempDir()
	a := writeFile(t, dir, "one.txt", "same")
	b := writeFile(t, dir, "two.txt", "same")
	c := writeFile(t, dir, "three.txt", "same")

	got := Duplicates([]readable.Candidate{a, b, c}, SHA256File)
	if len(got) != 1 {
		t.Fatalf("Duplicates returned %d groups, want 1: %+v", len(got), got)
	}
	want := []string{"one.txt", "three.txt", "two.txt"}
	if !reflect.DeepEqual(groupPaths(got[0]), want) {
		t.Fatalf("group paths = %v, want %v", groupPaths(got[0]), want)
	}
	if got[0].Size != 4 {
		t.Fatalf("group size = %d, want 4", got[0].Size)
	}
}

func TestDuplicatesMultipleGroupsSameSize(t *testing.T) {
	dir := t.TempDir()
	// Two distinct duplicate pairs, both of size 3.
	a := writeFile(t, dir, "a1.txt", "foo")
	b := writeFile(t, dir, "a2.txt", "foo")
	c := writeFile(t, dir, "b1.txt", "bar")
	d := writeFile(t, dir, "b2.txt", "bar")

	got := Duplicates([]readable.Candidate{a, b, c, d}, SHA256File)
	if len(got) != 2 {
		t.Fatalf("Duplicates returned %d groups, want 2: %+v", len(got), got)
	}
	digests := map[string][]string{}
	for _, g := range got {
		digests[g.Digest] = groupPaths(g)
	}
	if !reflect.DeepEqual(digests[digestOf("foo")], []string{"a1.txt", "a2.txt"}) {
		t.Fatalf("foo group = %v", digests[digestOf("foo")])
	}
	if !reflect.DeepEqual(digests[digestOf("bar")], []string{"b1.txt", "b2.txt"}) {
		t.Fatalf("bar group = %v", digests[digestOf("bar")])
	}
}

func TestDuplicatesPathsKeepInputOrder(t *testing.T) {
	dir := t.TempDir()
	z := writeFile(t, dir, "z.txt", "dup")
	m := writeFile(t, dir, "m.txt", "dup")
	a := writeFile(t, dir, "a.txt", "dup")

	got := Duplicates([]readable.Candidate{z, m, a}, SHA256File)
	if len(got) != 1 {
		t.Fatalf("Duplicates returned %d groups, want 1", len(got))
	}
	if want := []string{"z.txt", "m.txt", "a.txt"}; !reflect.DeepEqual(got[0].Paths, want) {
		t.Fatalf("Paths = %v, want input order %v", got[0].Paths, want)
	}
}

func TestDuplicatesExcludesFileWhoseHashFails(t *testing.T) {
	dir := t.TempDir()
	a := writeFile(t, dir, "a.txt", "pair")
	b := writeFile(t, dir, "b.txt", "pair")
	c := writeFile(t, dir, "c.txt", "pair")

	failing := func(absPath string) (string, error) {
		if absPath == c.AbsPath {
			return "", errors.New("simulated read failure")
		}
		return SHA256File(absPath)
	}
	got := Duplicates([]readable.Candidate{a, b, c}, failing)
	if len(got) != 1 {
		t.Fatalf("Duplicates returned %d groups, want 1: %+v", len(got), got)
	}
	if want := []string{"a.txt", "b.txt"}; !reflect.DeepEqual(groupPaths(got[0]), want) {
		t.Fatalf("group paths = %v, want %v (failed hash excluded)", groupPaths(got[0]), want)
	}
}

func TestDuplicatesHashErrorLeavesNoGroupWhenOnlyOneSucceeds(t *testing.T) {
	dir := t.TempDir()
	a := writeFile(t, dir, "a.txt", "pair")
	b := writeFile(t, dir, "b.txt", "pair")

	failing := func(absPath string) (string, error) {
		if absPath == a.AbsPath {
			return "", errors.New("simulated read failure")
		}
		return SHA256File(absPath)
	}
	if got := Duplicates([]readable.Candidate{a, b}, failing); len(got) != 0 {
		t.Fatalf("Duplicates = %+v, want none when only one file hashes", got)
	}
}

func TestDuplicatesLeavesFilesUnchanged(t *testing.T) {
	dir := t.TempDir()
	a := writeFile(t, dir, "a.txt", "same")
	b := writeFile(t, dir, "b.txt", "same")

	Duplicates([]readable.Candidate{a, b}, SHA256File)

	for _, c := range []readable.Candidate{a, b} {
		data, err := os.ReadFile(c.AbsPath)
		if err != nil {
			t.Fatalf("read back %s: %v", c.RelPath, err)
		}
		if string(data) != "same" {
			t.Fatalf("%s content = %q, want %q", c.RelPath, data, "same")
		}
	}
}

func TestDuplicatesIsDeterministic(t *testing.T) {
	dir := t.TempDir()
	cs := []readable.Candidate{
		writeFile(t, dir, "p.txt", "x1"),
		writeFile(t, dir, "q.txt", "x1"),
		writeFile(t, dir, "r.txt", "y2"),
		writeFile(t, dir, "s.txt", "y2"),
		writeFile(t, dir, "t.txt", "longer-one"),
		writeFile(t, dir, "u.txt", "longer-two"),
	}
	first := Duplicates(cs, SHA256File)
	second := Duplicates(cs, SHA256File)
	if !reflect.DeepEqual(first, second) {
		t.Fatalf("repeated Duplicates differ:\nfirst:  %+v\nsecond: %+v", first, second)
	}
}
