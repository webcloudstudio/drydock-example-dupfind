package cli

import (
	"bytes"
	"crypto/sha256"
	"encoding/csv"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// runCLI invokes Run and returns the exit code, the bytes written to stdout, and the
// non-empty lines written to stderr.
func runCLI(t *testing.T, args ...string) (int, string, []string) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	code := Run(args, &stdout, &stderr)
	return code, stdout.String(), nonEmptyLines(stderr.String())
}

func nonEmptyLines(s string) []string {
	var lines []string
	for _, line := range strings.Split(s, "\n") {
		if strings.TrimSpace(line) != "" {
			lines = append(lines, line)
		}
	}
	return lines
}

func makeDir(t *testing.T, parent, name string) string {
	t.Helper()
	dir := filepath.Join(parent, name)
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatalf("create directory %s: %v", dir, err)
	}
	return dir
}

func makeFile(t *testing.T, parent, name string) string {
	t.Helper()
	path := filepath.Join(parent, name)
	if err := os.WriteFile(path, []byte("x"), 0o644); err != nil {
		t.Fatalf("create file %s: %v", path, err)
	}
	return path
}

func chdir(t *testing.T, dir string) {
	t.Helper()
	old, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatalf("chdir %s: %v", dir, err)
	}
	t.Cleanup(func() {
		if err := os.Chdir(old); err != nil {
			t.Errorf("restore working directory %s: %v", old, err)
		}
	})
}

// --- Valid invocations ---

func TestRunDirectoryOnlyExitsZero(t *testing.T) {
	dir := makeDir(t, t.TempDir(), "tree")
	code, _, _ := runCLI(t, dir)
	if code != 0 {
		t.Fatalf("exit code = %d, want 0", code)
	}
}

func TestRunValidOptionCombinationsExitZero(t *testing.T) {
	cases := []struct {
		name string
		opts []string
	}{
		{"summary only", []string{"--summary"}},
		{"min-size only", []string{"--min-size", "20"}},
		{"summary and min-size", []string{"--summary", "--min-size", "20"}},
		{"min-size equals form", []string{"--min-size=1"}},
		{"min-size one byte", []string{"--min-size", "1"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := makeDir(t, t.TempDir(), "tree")
			args := append(append([]string{}, tc.opts...), dir)
			code, _, _ := runCLI(t, args...)
			if code != 0 {
				t.Fatalf("exit code = %d, want 0 for args %q", code, args)
			}
		})
	}
}

func TestRunEmptyTreeSummaryIsHeaderAndZeroRow(t *testing.T) {
	dir := makeDir(t, t.TempDir(), "tree")
	code, out, _ := runCLI(t, "--summary", "--min-size", "20", dir)
	if code != 0 {
		t.Fatalf("exit code = %d, want 0", code)
	}
	want := "groups,duplicate_files,reclaimable_bytes\n0,0,0\n"
	if out != want {
		t.Fatalf("stdout = %q, want %q", out, want)
	}
}

func TestRunListingWritesHeaderOnlyWhenNoDuplicates(t *testing.T) {
	dir := makeDir(t, t.TempDir(), "tree")
	makeFile(t, dir, "solo.txt")
	code, out, _ := runCLI(t, dir)
	if code != 0 {
		t.Fatalf("exit code = %d, want 0", code)
	}
	if want := "group,size,sha256,path\n"; out != want {
		t.Fatalf("stdout = %q, want %q", out, want)
	}
}

func TestRunListingReportsDuplicateGroupRows(t *testing.T) {
	dir := makeDir(t, t.TempDir(), "tree")
	for _, name := range []string{"a.txt", "b.txt"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("same"), 0o644); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}
	code, out, _ := runCLI(t, dir)
	if code != 0 {
		t.Fatalf("exit code = %d, want 0", code)
	}
	sum := sha256.Sum256([]byte("same"))
	wantDigest := hex.EncodeToString(sum[:])
	rows, err := csv.NewReader(strings.NewReader(out)).ReadAll()
	if err != nil {
		t.Fatalf("stdout is not CSV: %v (%q)", err, out)
	}
	want := [][]string{
		{"group", "size", "sha256", "path"},
		{"1", "4", wantDigest, "a.txt"},
		{"1", "4", wantDigest, "b.txt"},
	}
	if len(rows) != len(want) {
		t.Fatalf("rows = %v, want %v", rows, want)
	}
	for i := range want {
		for j := range want[i] {
			if rows[i][j] != want[i][j] {
				t.Fatalf("row %d field %d = %q, want %q", i, j, rows[i][j], want[i][j])
			}
		}
	}
}

func TestRunLeavesExaminedTreeUnchanged(t *testing.T) {
	dir := makeDir(t, t.TempDir(), "tree")
	for _, name := range []string{"a.txt", "b.txt"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("same"), 0o644); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}
	before := readTree(t, dir)
	if code, _, _ := runCLI(t, dir); code != 0 {
		t.Fatalf("listing exit code = %d, want 0", code)
	}
	if code, _, _ := runCLI(t, "--summary", dir); code != 0 {
		t.Fatalf("summary exit code = %d, want 0", code)
	}
	after := readTree(t, dir)
	if len(before) != len(after) {
		t.Fatalf("tree changed: before %v, after %v", before, after)
	}
	for path, content := range before {
		if got, ok := after[path]; !ok || got != content {
			t.Fatalf("entry %q changed: before %q, after %q (present %v)", path, content, got, ok)
		}
	}
}

// readTree maps each entry under dir to its contents, or to "<dir>" for directories.
func readTree(t *testing.T, dir string) map[string]string {
	t.Helper()
	out := map[string]string{}
	err := filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(dir, path)
		if d.IsDir() {
			out[rel] = "<dir>"
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		out[rel] = string(data)
		return nil
	})
	if err != nil {
		t.Fatalf("read tree %s: %v", dir, err)
	}
	return out
}

func TestParseSummaryAndMinSizeAreRecorded(t *testing.T) {
	dir := makeDir(t, t.TempDir(), "tree")
	opts, err := parse([]string{"--summary", "--min-size", "20", dir})
	if err != nil {
		t.Fatalf("parse returned error: %v", err)
	}
	if !opts.Summary {
		t.Errorf("Summary = false, want true")
	}
	if opts.MinSize != 20 {
		t.Errorf("MinSize = %d, want 20", opts.MinSize)
	}
}

func TestParseDefaultsSummaryFalseAndMinSizeOne(t *testing.T) {
	dir := makeDir(t, t.TempDir(), "tree")
	opts, err := parse([]string{dir})
	if err != nil {
		t.Fatalf("parse returned error: %v", err)
	}
	if opts.Summary {
		t.Errorf("Summary = true, want false by default")
	}
	if opts.MinSize != 1 {
		t.Errorf("MinSize = %d, want 1 by default", opts.MinSize)
	}
}

func TestParseReturnsAbsoluteDirectory(t *testing.T) {
	base := t.TempDir()
	dir := makeDir(t, base, "tree")
	chdir(t, base)
	opts, err := parse([]string{"tree"})
	if err != nil {
		t.Fatalf("parse returned error: %v", err)
	}
	if !filepath.IsAbs(opts.Dir) {
		t.Fatalf("Dir = %q, want an absolute path", opts.Dir)
	}
	assertSameDirectory(t, opts.Dir, dir)
}

func TestRunRelativeAndAbsoluteDirectoryBehaveIdentically(t *testing.T) {
	base := t.TempDir()
	dir := makeDir(t, base, "tree")
	chdir(t, base)

	relCode, relOut, relErr := runCLI(t, "--summary", "tree")
	absCode, absOut, absErr := runCLI(t, "--summary", dir)
	if relCode != absCode {
		t.Fatalf("exit codes differ: relative %d, absolute %d", relCode, absCode)
	}
	if relOut != absOut {
		t.Fatalf("stdout differs: relative %q, absolute %q", relOut, absOut)
	}
	if len(relErr) != len(absErr) {
		t.Fatalf("stderr line counts differ: relative %d, absolute %d", len(relErr), len(absErr))
	}

	relOpts, err := parse([]string{"tree"})
	if err != nil {
		t.Fatalf("parse relative: %v", err)
	}
	absOpts, err := parse([]string{dir})
	if err != nil {
		t.Fatalf("parse absolute: %v", err)
	}
	assertSameDirectory(t, relOpts.Dir, absOpts.Dir)
}

// assertSameDirectory compares identity on disk, so symbolic links in temp paths do not matter.
func assertSameDirectory(t *testing.T, got, want string) {
	t.Helper()
	gotInfo, err := os.Stat(got)
	if err != nil {
		t.Fatalf("stat %s: %v", got, err)
	}
	wantInfo, err := os.Stat(want)
	if err != nil {
		t.Fatalf("stat %s: %v", want, err)
	}
	if !os.SameFile(gotInfo, wantInfo) {
		t.Fatalf("directory %s does not match %s", got, want)
	}
}

// --- Usage errors (exit 2) ---

func TestRunNoDirectoryIsUsageError(t *testing.T) {
	code, out, errLines := runCLI(t)
	if code != 2 {
		t.Fatalf("exit code = %d, want 2", code)
	}
	if out != "" {
		t.Fatalf("stdout = %q, want empty", out)
	}
	if len(errLines) != 1 {
		t.Fatalf("stderr lines = %d, want exactly 1: %q", len(errLines), errLines)
	}
}

func TestRunTwoDirectoriesIsUsageError(t *testing.T) {
	base := t.TempDir()
	first := makeDir(t, base, "first")
	second := makeDir(t, base, "second")
	code, out, errLines := runCLI(t, first, second)
	if code != 2 {
		t.Fatalf("exit code = %d, want 2", code)
	}
	if out != "" {
		t.Fatalf("stdout = %q, want empty", out)
	}
	if len(errLines) != 1 {
		t.Fatalf("stderr lines = %d, want exactly 1: %q", len(errLines), errLines)
	}
}

func TestRunUnknownOptionIsUsageError(t *testing.T) {
	dir := makeDir(t, t.TempDir(), "tree")
	code, out, errLines := runCLI(t, "--frobnicate", dir)
	if code != 2 {
		t.Fatalf("exit code = %d, want 2", code)
	}
	if out != "" {
		t.Fatalf("stdout = %q, want empty", out)
	}
	if len(errLines) != 1 {
		t.Fatalf("stderr lines = %d, want exactly 1: %q", len(errLines), errLines)
	}
}

func TestRunOptionAfterDirectoryIsUsageError(t *testing.T) {
	dir := makeDir(t, t.TempDir(), "tree")
	code, _, _ := runCLI(t, dir, "--summary")
	if code != 2 {
		t.Fatalf("exit code = %d, want 2: options must precede the directory", code)
	}
}

func TestRunMinSizeMissingValueIsUsageError(t *testing.T) {
	dir := makeDir(t, t.TempDir(), "tree")
	cases := []struct {
		name string
		args []string
	}{
		{"value absent at end", []string{dir, "--min-size"}},
		{"option as the value", []string{"--min-size", "--summary", dir}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			code, out, _ := runCLI(t, tc.args...)
			if code != 2 {
				t.Fatalf("exit code = %d, want 2", code)
			}
			if out != "" {
				t.Fatalf("stdout = %q, want empty", out)
			}
		})
	}
}

func TestRunInvalidMinSizeIsUsageError(t *testing.T) {
	dir := makeDir(t, t.TempDir(), "tree")
	values := []string{"abc", "0", "-1", "1.5", "", "9223372036854775808", " 5"}
	for _, value := range values {
		t.Run("value="+value, func(t *testing.T) {
			code, out, errLines := runCLI(t, "--min-size", value, dir)
			if code != 2 {
				t.Fatalf("exit code = %d, want 2", code)
			}
			if out != "" {
				t.Fatalf("stdout = %q, want empty", out)
			}
			if len(errLines) != 1 {
				t.Fatalf("stderr lines = %d, want exactly 1: %q", len(errLines), errLines)
			}
		})
	}
}

func TestRunHelpFlagIsUsageError(t *testing.T) {
	code, out, _ := runCLI(t, "--help")
	if code != 2 {
		t.Fatalf("exit code = %d, want 2", code)
	}
	if out != "" {
		t.Fatalf("stdout = %q, want empty", out)
	}
}

// --- Operational failures (exit 1) ---

func TestRunMissingDirectoryIsOperationalFailure(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "no-such-directory")
	code, out, errLines := runCLI(t, missing)
	if code != 1 {
		t.Fatalf("exit code = %d, want 1", code)
	}
	if out != "" {
		t.Fatalf("stdout = %q, want empty", out)
	}
	if len(errLines) != 1 {
		t.Fatalf("stderr lines = %d, want exactly 1: %q", len(errLines), errLines)
	}
}

func TestRunRegularFileIsOperationalFailure(t *testing.T) {
	plain := makeFile(t, t.TempDir(), "plain.txt")
	code, out, errLines := runCLI(t, plain)
	if code != 1 {
		t.Fatalf("exit code = %d, want 1", code)
	}
	if out != "" {
		t.Fatalf("stdout = %q, want empty", out)
	}
	if len(errLines) != 1 {
		t.Fatalf("stderr lines = %d, want exactly 1: %q", len(errLines), errLines)
	}
}

func TestRunEmptyDirectoryArgumentIsOperationalFailure(t *testing.T) {
	code, out, _ := runCLI(t, "")
	if code != 1 {
		t.Fatalf("exit code = %d, want 1: an empty path must not resolve to the working directory", code)
	}
	if out != "" {
		t.Fatalf("stdout = %q, want empty", out)
	}
}

func TestRunDanglingSymlinkIsOperationalFailure(t *testing.T) {
	base := t.TempDir()
	link := filepath.Join(base, "dangling")
	if err := os.Symlink(filepath.Join(base, "absent"), link); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	code, _, _ := runCLI(t, link)
	if code != 1 {
		t.Fatalf("exit code = %d, want 1", code)
	}
}

func TestRunSymlinkToDirectoryIsAccepted(t *testing.T) {
	base := t.TempDir()
	dir := makeDir(t, base, "tree")
	link := filepath.Join(base, "link")
	if err := os.Symlink(dir, link); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	code, _, _ := runCLI(t, link)
	if code != 0 {
		t.Fatalf("exit code = %d, want 0 for a symbolic link to a directory", code)
	}
}
