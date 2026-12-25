// Package pathrender renders examined-file paths relative to the examined directory. It performs
// no I/O and never touches the file system beyond resolving names to absolute form.
package pathrender

import (
	"fmt"
	"path/filepath"
	"strings"
)

// Relative returns the path of abs relative to root, using forward slashes and no leading "./".
// Both arguments are made absolute first, so a relative root and its absolute form produce the same
// result. An error is returned when abs is not beneath root, or when it is root itself.
func Relative(root, abs string) (string, error) {
	r, err := filepath.Abs(root)
	if err != nil {
		return "", fmt.Errorf("pathrender: cannot resolve root %q: %w", root, err)
	}
	a, err := filepath.Abs(abs)
	if err != nil {
		return "", fmt.Errorf("pathrender: cannot resolve path %q: %w", abs, err)
	}
	rel, err := filepath.Rel(r, a)
	if err != nil {
		return "", fmt.Errorf("pathrender: cannot relate %q to %q: %w", abs, root, err)
	}
	if rel == "." {
		return "", fmt.Errorf("pathrender: %q is the root itself", abs)
	}
	if rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("pathrender: %q is outside %q", abs, root)
	}
	return filepath.ToSlash(rel), nil
}
