package scan

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// writeFile creates path (and its parents) beneath root with the given content.
func writeFile(t *testing.T, root, rel, content string) {
	t.Helper()
	path := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("create parent of %s: %v", rel, err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", rel, err)
	}
}

// mustMkdir creates a directory beneath root.
func mustMkdir(t *testing.T, root, rel string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(root, filepath.FromSlash(rel)), 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", rel, err)
	}
}

// symlink creates a symbolic link at rel pointing at target (relative to root), skipping the test
// when the platform cannot create links.
func symlink(t *testing.T, root, target, rel string) {
	t.Helper()
	if err := os.Symlink(target, filepath.Join(root, filepath.FromSlash(rel))); err != nil {
		t.Skipf("symbolic links unavailable: %v", err)
	}
}

func TestRegularFilesIncludesHiddenEntries(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, ".hidden", "abc")
	writeFile(t, root, ".dothidden/inner.txt", "hello")

	got, err := RegularFiles(root, nil)
	if err != nil {
		t.Fatalf("RegularFiles returned error: %v", err)
	}
	want := []Entry{
		{Path: ".dothidden/inner.txt", Size: 5},
		{Path: ".hidden", Size: 3},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("RegularFiles = %+v, want %+v", got, want)
	}
}

func TestRegularFilesSkipsSymlinks(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "real.txt", "data")
	writeFile(t, root, "dir/inside.txt", "xyz")
	symlink(t, root, "real.txt", "link-to-file")
	symlink(t, root, "dir", "link-to-dir")

	got, err := RegularFiles(root, nil)
	if err != nil {
		t.Fatalf("RegularFiles returned error: %v", err)
	}
	want := []Entry{
		{Path: "dir/inside.txt", Size: 3},
		{Path: "real.txt", Size: 4},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("RegularFiles = %+v, want %+v (links must be absent)", got, want)
	}
	for _, e := range got {
		if strings.HasPrefix(e.Path, "link-to-dir/") || e.Path == "link-to-file" || e.Path == "link-to-dir" {
			t.Errorf("symbolic link reported or followed: %q", e.Path)
		}
	}
}

func TestRegularFilesRelativeSlashPaths(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "a/b/c.txt", "1")
	writeFile(t, root, "top.txt", "22")

	got, err := RegularFiles(root, nil)
	if err != nil {
		t.Fatalf("RegularFiles returned error: %v", err)
	}
	want := []string{"a/b/c.txt", "top.txt"}
	if len(got) != len(want) {
		t.Fatalf("got %d entries %+v, want %d", len(got), got, len(want))
	}
	for i, e := range got {
		if e.Path != want[i] {
			t.Errorf("entry %d path = %q, want %q", i, e.Path, want[i])
		}
		if strings.HasPrefix(e.Path, "./") || strings.HasPrefix(e.Path, "/") {
			t.Errorf("path %q has a leading ./ or /", e.Path)
		}
		if strings.Contains(e.Path, `\`) {
			t.Errorf("path %q contains a backslash", e.Path)
		}
	}
}

func TestRegularFilesEmptyDirectory(t *testing.T) {
	root := t.TempDir()
	mustMkdir(t, root, "empty/nested")

	got, err := RegularFiles(root, nil)
	if err != nil {
		t.Fatalf("RegularFiles returned error: %v", err)
	}
	if len(got) != 0 {
		t.Fatalf("RegularFiles = %+v, want no entries", got)
	}
}

func TestRegularFilesSizesAndZeroByteFiles(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "empty.bin", "")
	writeFile(t, root, "big.bin", strings.Repeat("x", 4096))

	got, err := RegularFiles(root, nil)
	if err != nil {
		t.Fatalf("RegularFiles returned error: %v", err)
	}
	want := []Entry{
		{Path: "big.bin", Size: 4096},
		{Path: "empty.bin", Size: 0},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("RegularFiles = %+v, want %+v", got, want)
	}
}

func TestRegularFilesSortedByteOrder(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"b.txt", "B.txt", "a/z.txt", "a.txt", "a0.txt"} {
		writeFile(t, root, name, "x")
	}

	got, err := RegularFiles(root, nil)
	if err != nil {
		t.Fatalf("RegularFiles returned error: %v", err)
	}
	want := []string{"B.txt", "a.txt", "a/z.txt", "a0.txt", "b.txt"}
	for i, e := range got {
		if i >= len(want) || e.Path != want[i] {
			t.Fatalf("order = %+v, want paths %v", got, want)
		}
	}
}

func TestRegularFilesMissingRootIsError(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "absent")

	if _, err := RegularFiles(missing, nil); err == nil {
		t.Fatal("RegularFiles on a missing root returned nil error")
	}
}

func TestRegularFilesRootIsFileIsError(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "plain.txt", "x")

	if _, err := RegularFiles(filepath.Join(root, "plain.txt"), nil); err == nil {
		t.Fatal("RegularFiles on a regular-file root returned nil error")
	}
}

func TestRegularFilesUnreadableDirectoryWarnsAndContinues(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "ok.txt", "fine")
	writeFile(t, root, "locked/secret.txt", "hidden")
	locked := filepath.Join(root, "locked")
	if err := os.Chmod(locked, 0o000); err != nil {
		t.Skipf("cannot change directory mode: %v", err)
	}
	t.Cleanup(func() { _ = os.Chmod(locked, 0o755) })
	if f, err := os.Open(locked); err == nil {
		f.Close()
		t.Skip("directory remains readable (likely running as root); cannot simulate")
	}

	var warn bytes.Buffer
	got, err := RegularFiles(root, &warn)
	if err != nil {
		t.Fatalf("RegularFiles returned error for an unreadable subdirectory: %v", err)
	}
	want := []Entry{{Path: "ok.txt", Size: 4}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("RegularFiles = %+v, want %+v", got, want)
	}
	if warn.Len() == 0 {
		t.Error("expected a diagnostic on warn for the unreadable directory")
	}
}

func TestRegularFilesNilWarnDoesNotPanic(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "x.txt", "y")

	got, err := RegularFiles(root, nil)
	if err != nil {
		t.Fatalf("RegularFiles returned error: %v", err)
	}
	if len(got) != 1 || got[0].Path != "x.txt" {
		t.Fatalf("RegularFiles = %+v, want [x.txt]", got)
	}
}

func TestRegularFilesDoesNotModifyTree(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "keep/one.txt", "content")

	if _, err := RegularFiles(root, nil); err != nil {
		t.Fatalf("RegularFiles returned error: %v", err)
	}
	data, err := os.ReadFile(filepath.Join(root, "keep", "one.txt"))
	if err != nil {
		t.Fatalf("file removed or unreadable after scan: %v", err)
	}
	if string(data) != "content" {
		t.Fatalf("file content = %q, want %q", data, "content")
	}
}
