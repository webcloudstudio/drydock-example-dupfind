package pathrender

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRelativeForwardSlashNoDotPrefix(t *testing.T) {
	root := t.TempDir()
	abs := filepath.Join(root, "sub", "file.txt")
	got, err := Relative(root, abs)
	if err != nil {
		t.Fatalf("Relative returned error: %v", err)
	}
	if got != "sub/file.txt" {
		t.Fatalf("Relative = %q, want %q", got, "sub/file.txt")
	}
	if strings.HasPrefix(got, "./") || strings.HasPrefix(got, "/") {
		t.Fatalf("Relative = %q has a leading ./ or /", got)
	}
}

func TestRelativeAndAbsoluteRootsAgree(t *testing.T) {
	base := t.TempDir()
	root := filepath.Join(base, "tree")
	abs := filepath.Join(root, "deep", "f.bin")
	chdirForTest(t, base)

	fromRelative, err := Relative("tree", abs)
	if err != nil {
		t.Fatalf("relative root: %v", err)
	}
	rootAbs, err := filepath.Abs(root)
	if err != nil {
		t.Fatalf("abs root: %v", err)
	}
	fromAbsolute, err := Relative(rootAbs, abs)
	if err != nil {
		t.Fatalf("absolute root: %v", err)
	}
	if fromRelative != fromAbsolute {
		t.Fatalf("relative root gave %q, absolute root gave %q", fromRelative, fromAbsolute)
	}
	if fromRelative != "deep/f.bin" {
		t.Fatalf("result = %q, want %q", fromRelative, "deep/f.bin")
	}
}

func TestRelativeRelativeFilePath(t *testing.T) {
	base := t.TempDir()
	chdirForTest(t, base)
	got, err := Relative(".", filepath.Join("a", "b.txt"))
	if err != nil {
		t.Fatalf("Relative returned error: %v", err)
	}
	if got != "a/b.txt" {
		t.Fatalf("Relative = %q, want %q", got, "a/b.txt")
	}
}

func TestRelativeOutsideRootIsError(t *testing.T) {
	base := t.TempDir()
	if _, err := Relative(filepath.Join(base, "tree"), filepath.Join(base, "other", "x")); err == nil {
		t.Fatal("Relative returned no error for a path outside the root")
	}
}

func TestRelativeRootItselfIsError(t *testing.T) {
	root := t.TempDir()
	if _, err := Relative(root, root); err == nil {
		t.Fatal("Relative returned no error for the root itself")
	}
}

func TestRelativeNamesWithPunctuationArePreserved(t *testing.T) {
	root := t.TempDir()
	got, err := Relative(root, filepath.Join(root, "music", "song,live.mp3"))
	if err != nil {
		t.Fatalf("Relative returned error: %v", err)
	}
	if got != "music/song,live.mp3" {
		t.Fatalf("Relative = %q, want %q", got, "music/song,live.mp3")
	}
}

func chdir(dir string) error {
	return os.Chdir(dir)
}

func chdirForTest(t *testing.T, dir string) {
	t.Helper()
	old, err := filepath.Abs(".")
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	if err := chdir(dir); err != nil {
		t.Fatalf("chdir %s: %v", dir, err)
	}
	t.Cleanup(func() {
		if err := chdir(old); err != nil {
			t.Errorf("restore %s: %v", old, err)
		}
	})
}
