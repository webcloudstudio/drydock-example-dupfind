package readable

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// writeFile creates a file under dir with the given content and returns a candidate for it.
func writeFile(t *testing.T, dir, rel, content string) Candidate {
	t.Helper()
	abs := filepath.Join(dir, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(abs), 0o755); err != nil {
		t.Fatalf("mkdir for %s: %v", rel, err)
	}
	if err := os.WriteFile(abs, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", rel, err)
	}
	return Candidate{AbsPath: abs, RelPath: rel, Size: int64(len(content))}
}

// missing returns a candidate whose path cannot be opened because it does not exist.
func missing(dir, rel string) Candidate {
	return Candidate{AbsPath: filepath.Join(dir, "does-not-exist", rel), RelPath: rel, Size: 5}
}

// warnLines reports the number of newline-terminated lines written to buf and whether buf is
// empty or ends with a newline.
func warnLines(buf *bytes.Buffer) (int, bool) {
	s := buf.String()
	if s == "" {
		return 0, true
	}
	return strings.Count(s, "\n"), strings.HasSuffix(s, "\n")
}

func TestFilterExcludesUnreadable(t *testing.T) {
	dir := t.TempDir()
	a := writeFile(t, dir, "a.txt", "alpha")
	gone := missing(dir, "gone.txt")
	b := writeFile(t, dir, "b.txt", "bravo")
	var warn bytes.Buffer

	got := Filter([]Candidate{a, gone, b}, &warn)
	want := []Candidate{a, b}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Filter = %+v, want %+v", got, want)
	}
}

func TestFilterWritesOneWarningPerUnreadable(t *testing.T) {
	dir := t.TempDir()
	readableOne := writeFile(t, dir, "ok.txt", "content")
	bad1 := missing(dir, "bad1.txt")
	bad2 := missing(dir, "bad2.txt")

	var warn bytes.Buffer
	Filter([]Candidate{bad1, readableOne, bad2}, &warn)

	lines, terminated := warnLines(&warn)
	if lines != 2 {
		t.Fatalf("warning lines = %d, want 2 (one per unreadable); output: %q", lines, warn.String())
	}
	if !terminated {
		t.Fatalf("warning output is not newline-terminated: %q", warn.String())
	}

	var clean bytes.Buffer
	Filter([]Candidate{readableOne}, &clean)
	if n, _ := warnLines(&clean); n != 0 {
		t.Fatalf("readable candidate produced %d warning lines, want 0; output: %q", n, clean.String())
	}
}

func TestFilterEmptyInput(t *testing.T) {
	var warn bytes.Buffer
	if got := Filter(nil, &warn); len(got) != 0 {
		t.Fatalf("Filter(nil) = %+v, want empty", got)
	}
	if n, _ := warnLines(&warn); n != 0 {
		t.Fatalf("Filter(nil) wrote %d warning lines, want 0", n)
	}
}

func TestFilterKeepsEmptyReadableFile(t *testing.T) {
	dir := t.TempDir()
	empty := writeFile(t, dir, "empty.txt", "")
	var warn bytes.Buffer

	got := Filter([]Candidate{empty}, &warn)
	if !reflect.DeepEqual(got, []Candidate{empty}) {
		t.Fatalf("Filter kept %+v, want the empty readable file", got)
	}
	if n, _ := warnLines(&warn); n != 0 {
		t.Fatalf("empty readable file produced %d warning lines, want 0", n)
	}
}

func TestFilterExcludesDirectoryThatCannotBeRead(t *testing.T) {
	dir := t.TempDir()
	// Opening a directory succeeds, but reading from it fails, so it counts as unreadable.
	subdir := filepath.Join(dir, "subdir")
	if err := os.Mkdir(subdir, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	asDir := Candidate{AbsPath: subdir, RelPath: "subdir", Size: 4096}
	ok := writeFile(t, dir, "ok.txt", "x")
	var warn bytes.Buffer

	got := Filter([]Candidate{asDir, ok}, &warn)
	if !reflect.DeepEqual(got, []Candidate{ok}) {
		t.Fatalf("Filter = %+v, want only the readable file %+v", got, ok)
	}
	if n, _ := warnLines(&warn); n != 1 {
		t.Fatalf("warning lines = %d, want 1; output: %q", n, warn.String())
	}
}

func TestFilterPreservesOrderAndInput(t *testing.T) {
	dir := t.TempDir()
	c := writeFile(t, dir, "c.txt", "c")
	a := writeFile(t, dir, "a.txt", "a")
	bad := missing(dir, "x.txt")
	b := writeFile(t, dir, "b.txt", "b")
	input := []Candidate{c, bad, a, b}
	snapshot := append([]Candidate(nil), input...)
	var warn bytes.Buffer

	got := Filter(input, &warn)
	want := []Candidate{c, a, b}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Filter = %+v, want %+v", got, want)
	}
	if !reflect.DeepEqual(input, snapshot) {
		t.Fatalf("Filter modified its input: %+v, want %+v", input, snapshot)
	}
}

func TestFilterNilWriterDoesNotPanic(t *testing.T) {
	dir := t.TempDir()
	ok := writeFile(t, dir, "ok.txt", "x")
	got := Filter([]Candidate{missing(dir, "bad.txt"), ok}, nil)
	if !reflect.DeepEqual(got, []Candidate{ok}) {
		t.Fatalf("Filter(nil warn) = %+v, want %+v", got, []Candidate{ok})
	}
}

func TestFilterLeavesFilesUnchanged(t *testing.T) {
	dir := t.TempDir()
	ok := writeFile(t, dir, "keep.txt", "unchanged")
	var warn bytes.Buffer
	Filter([]Candidate{ok, missing(dir, "bad.txt")}, &warn)

	data, err := os.ReadFile(ok.AbsPath)
	if err != nil {
		t.Fatalf("read back: %v", err)
	}
	if string(data) != "unchanged" {
		t.Fatalf("file content = %q, want %q", data, "unchanged")
	}
}
