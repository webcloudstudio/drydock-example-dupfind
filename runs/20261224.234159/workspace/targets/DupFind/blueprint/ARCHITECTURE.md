---
drydock_blueprint_id: f45cc040-dc01-40ef-b148-e659ce4582b6
drydock_core_id: f45cc040-dc01-40ef-b148-e659ce4582b6
---
# ARCHITECTURE: DupFind

| Field       | Value |
|-------------|-------|
| Version     | 20261224 V1 |
| Description | Single-binary Go command-line duplicate file finder built as a standard-library-only pipeline. |
| Depends On  | — |
| Provides    | go module, cmd/dupfind main package |
| Phase       | 1 |

## Purpose

Defines the module layout, package boundaries, and shared types for the DupFind pipeline. The
application is one executable: parse arguments, scan regular files, filter by size, group by size
then SHA-256, order groups, and render CSV to standard output. The tool holds no state and performs
no writes.

## Module

- The application root is a Go module with module path `dupfind`.
- The `go` directive is `1.22` or newer. The module has no `require` entries; the standard library
  is the only dependency.
- The executable's main package is `./cmd/dupfind`. `go build -o <path> ./cmd/dupfind` from the
  application root produces the executable.

## Packages

| Package | Path | Owns | May access |
|---|---|---|---|
| Entry point | `cmd/dupfind` | `main`; calls `environment.Report`, then `cli.Run`, then `os.Exit` | `internal/cli`, `internal/environment` |
| Startup check | `internal/environment` | Copy of the Rigging `check_environment.go`; `Report` with no external requirements | standard library |
| CLI | `internal/cli` | Option parsing, usage and target validation, exit codes | `internal/scan`, `internal/minsize`, later output packages |
| Scan | `internal/scan` | Recursive enumeration of regular files and their sizes | file system, read-only metadata |
| Minimum size | `internal/minsize` | Size threshold filter | `internal/scan` types |
| Grouping | `internal/group` | Size-candidate selection, unreadable exclusion, SHA-256 grouping | `internal/scan`, `crypto/sha256`, file contents of size-shared files |
| Ordering | `internal/order` | Group and path ordering | `internal/group` types |
| Rendering | `internal/render` | Listing and summary CSV through `encoding/csv` | `internal/group` types |

Only `cmd/dupfind` calls `os.Exit`. `internal/cli.Run` returns the exit code.

## Shared Types and Signatures

```go
// internal/cli
func Run(args []string, stdout, stderr io.Writer) int

// internal/scan
type Entry struct {
    Path string // relative to the examined directory, slash-separated, no leading "./"
    Size int64  // bytes
}
func RegularFiles(root string, warn io.Writer) ([]Entry, error)

// internal/minsize
func Filter(entries []scan.Entry, min int64) []scan.Entry
```

`RegularFiles` returns an error only when `root` itself cannot be walked. Per-entry read problems
are written as one line to `warn` and skipped.

## Foundation Contract

- `source_root`: `internal/`
- `test_command`: `go test ./...`, run through `bin/test.sh`
- `environment`: the module declared in `go.mod`; no vendored toolchain
- `dependencies`: `go.mod`

The invocation requires no external program or file, so `environment.Report` receives an empty
requirement list and never fails.

## Data Flow

1. `cli.Run` parses options and validates exactly one directory.
2. `scan.RegularFiles` enumerates regular files with sizes.
3. `minsize.Filter` removes files below the threshold and all zero-byte files.
4. `group` reads only files that share a size, hashes them, and forms duplicate groups.
5. `order` sorts groups and paths.
6. `render` writes the listing or summary to standard output.

No persistence store exists. `DATABASE.md` is omitted.

## Programmatic Acceptance

=== AC foundation-builds ===
Intent: The application root is a Go module whose main package at ./cmd/dupfind builds into an executable using only the standard library.
Requires: executable=go; scope=test

import os
import subprocess
import tempfile

assert os.path.isfile("go.mod")
out_dir = tempfile.mkdtemp()
binary = os.path.join(out_dir, "dupfind")
result = subprocess.run(
    ["go", "build", "-o", binary, "./cmd/dupfind"],
    capture_output=True, text=True, env={**os.environ},
)
print(result.stdout)
print(result.stderr)
assert result.returncode == 0
assert os.path.isfile(binary)
=== END AC foundation-builds ===

## User Acceptance

- None.

## Guardrails

- The application never deletes, moves, creates, or modifies any file under the examined directory.
- `sources/run.sh` is never read, copied, or embedded by application code.
- No third-party module is added to `go.mod`.
- Diagnostics go to standard error only; standard output carries CSV only.
