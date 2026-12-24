---
drydock_blueprint_id: f95b0fb6-b731-4f8a-80b6-c6c4419762cc
drydock_core_id: f95b0fb6-b731-4f8a-80b6-c6c4419762cc
---
# FEATURE: Regular File Scan

| Field       | Value |
|-------------|-------|
| Version     | 20261224 V1 |
| Description | Walks the examined directory recursively, including hidden entries, and returns regular files only, never following or reporting symbolic links. |
| Depends On  | FEATURE-CLI.md |
| Provides    | regular file scan |
| Phase       | 1 |

## Purpose

Enumerates candidate files with their sizes. Later stories decide which files are duplicates; this
story decides only which entries are regular files.

## Behavior

1. The walk begins at the root and descends into every directory, including directories whose names
   begin with `.`.
2. Each entry's type is read without following links. Only regular files are returned.
3. A symbolic link is neither followed nor reported, including a link that points to a directory.
4. Directories are descended into but never returned.
5. A directory that cannot be read produces one line on `warn` and is skipped; the walk continues.
6. Only file metadata is read here. File contents are never read.
7. Returned paths are relative to the root, slash-separated, without a leading `./`, and sorted by
   byte order of the path string so the result is deterministic.

## Interface

```go
package scan

type Entry struct {
    Path string
    Size int64
}

func RegularFiles(root string, warn io.Writer) ([]Entry, error)
```

## Required Test Names

- `TestRegularFilesIncludesHiddenEntries` in `internal/scan`, using a temporary tree containing a
  dot-prefixed file and a dot-prefixed directory holding a regular file.
- `TestRegularFilesSkipsSymlinks` in `internal/scan`, asserting that a link to a file and a link to a
  directory are absent from the result.
- `TestRegularFilesRelativeSlashPaths` in `internal/scan`, asserting that nested paths use `/` and
  carry no leading `./`.

## Programmatic Acceptance

=== AC scan-hidden-entries ===
Intent: The scan visits dot-prefixed files and directories beneath the examined root.
Requires: executable=go; scope=test

from drydock_go import run_test

result = run_test("./internal/scan", "TestRegularFilesIncludesHiddenEntries")
assert result.passed, (result.status, result.stdout, result.stderr)
=== END AC scan-hidden-entries ===

=== AC scan-symlinks-excluded ===
Intent: Symbolic links to files and to directories are neither followed nor reported by the scan.
Requires: executable=go; scope=test

from drydock_go import run_test

result = run_test("./internal/scan", "TestRegularFilesSkipsSymlinks")
assert result.passed, (result.status, result.stdout, result.stderr)
=== END AC scan-symlinks-excluded ===

=== AC scan-relative-paths ===
Intent: Returned paths are relative to the root, use forward slashes, and carry no leading dot-slash.
Requires: executable=go; scope=test

from drydock_go import run_test

result = run_test("./internal/scan", "TestRegularFilesRelativeSlashPaths")
assert result.passed, (result.status, result.stdout, result.stderr)
=== END AC scan-relative-paths ===

## User Acceptance

- None.

## Guardrails

- The scan opens no file for writing and never removes or renames any entry.
- The scan never follows a symbolic link to any target.
- Directory read errors never abort the walk.
