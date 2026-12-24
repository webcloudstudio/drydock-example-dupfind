package harness

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// scriptSource is the real project gate, read from the application's bin directory.
func scriptSource(t *testing.T) []byte {
	t.Helper()
	src, err := os.ReadFile(filepath.Join("..", "..", "bin", "test.sh"))
	if err != nil {
		t.Fatalf("read bin/test.sh: %v", err)
	}
	return src
}

// stageModule creates a temporary application root containing a copy of bin/test.sh and the
// given Go files, keyed by relative path. It returns the root directory.
func stageModule(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "bin", "test.sh"), string(scriptSource(t)), 0o755)
	writeFile(t, filepath.Join(root, "go.mod"), "module harnessfixture\n\ngo 1.22\n", 0o644)
	for rel, content := range files {
		writeFile(t, filepath.Join(root, rel), content, 0o644)
	}
	return root
}

func writeFile(t *testing.T, path, content string, mode os.FileMode) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("create directory for %s: %v", path, err)
	}
	if err := os.WriteFile(path, []byte(content), mode); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

// runGate executes the staged script from the given working directory and returns its exit code.
func runGate(t *testing.T, root, cwd string) int {
	t.Helper()
	cmd := exec.Command("sh", filepath.Join(root, "bin", "test.sh"))
	cmd.Dir = cwd
	err := cmd.Run()
	if err == nil {
		return 0
	}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		return exitErr.ExitCode()
	}
	t.Fatalf("run gate: %v", err)
	return -1
}

const cleanSource = `package app

func Add(a, b int) int { return a + b }
`

const cleanTest = `package app

import "testing"

func TestAdd(t *testing.T) {
	if got := Add(2, 3); got != 5 {
		t.Fatalf("Add(2, 3) = %d, want 5", got)
	}
}
`

func TestHarnessRunnerExitsNonZeroOnVetFailure(t *testing.T) {
	root := stageModule(t, map[string]string{
		"app.go": `package app

import "fmt"

func Show() { fmt.Printf("%d\n", "not a number") }
`,
	})
	if code := runGate(t, root, root); code == 0 {
		t.Fatalf("gate exit code = 0, want non-zero when go vet reports an error")
	}
}

func TestHarnessRunnerExitsNonZeroOnTestFailure(t *testing.T) {
	root := stageModule(t, map[string]string{
		"app.go": cleanSource,
		"app_test.go": `package app

import "testing"

func TestAlwaysFails(t *testing.T) { t.Fatal("deliberate failure") }
`,
	})
	if code := runGate(t, root, root); code == 0 {
		t.Fatalf("gate exit code = 0, want non-zero when go test fails")
	}
}

func TestHarnessRunnerExitsZeroOnCleanModule(t *testing.T) {
	root := stageModule(t, map[string]string{
		"app.go":      cleanSource,
		"app_test.go": cleanTest,
	})
	if code := runGate(t, root, root); code != 0 {
		t.Fatalf("gate exit code = %d, want 0 for a module that passes vet and tests", code)
	}
}

func TestHarnessRunnerChangesToApplicationRootFromAnyWorkingDirectory(t *testing.T) {
	root := stageModule(t, map[string]string{
		"app.go":      cleanSource,
		"app_test.go": cleanTest,
	})
	// A directory with no go.mod: the gate can only pass if it changes to the application root.
	elsewhere := t.TempDir()
	if code := runGate(t, root, elsewhere); code != 0 {
		t.Fatalf("gate exit code = %d from an unrelated working directory, want 0", code)
	}
}
