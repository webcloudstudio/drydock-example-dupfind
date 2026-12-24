---
drydock_blueprint_id: bdda6853-ecf0-4137-91dd-5427f28e2f48
drydock_core_id: bdda6853-ecf0-4137-91dd-5427f28e2f48
---
# FEATURE: Unreadable File Exclusion

| Field       | Value |
|-------------|-------|
| Version     | 20261224 V1 |
| Description | Excludes candidate files that cannot be opened or read from their size group before hashing, writing one stderr warning line for each. |

## Purpose

A file that cannot be read must not stop the run, must not change the exit code, and must not take part in grouping. Its size group continues to be evaluated with the remaining files.

## Behavior

- Runs after the minimum size filter and before grouping.
- For each candidate, opens the file read-only and performs a one-byte read. An open error or a read error other than `io.EOF` marks the candidate unreadable.
- An unreadable candidate is removed from the set. It is never hashed and never appears in any group.
- Each unreadable candidate writes exactly one newline-terminated warning line to the supplied stderr writer.
- Readable candidates keep their input order.
- Processing continues for every other candidate. The exit code is not affected by this feature.

## Interface

Package `internal/readable`:

```go
type Candidate struct {
    AbsPath string // path used for opening and hashing
    RelPath string // path relative to the examined directory, forward slashes
    Size    int64  // size in bytes
}

// Filter returns the readable candidates in input order. Each unreadable candidate
// writes one warning line to warn.
func Filter(cs []Candidate, warn io.Writer) []Candidate
```

## Programmatic Acceptance

=== AC unreadable-excluded ===
Intent: A candidate whose path cannot be opened is absent from the returned set, and every readable candidate is returned in its original order.

from drydock_go import run_test

result = run_test("./internal/readable", "TestFilterExcludesUnreadable")
print(result.stdout)
print(result.stderr)
assert result.passed, (result.status, result.stdout, result.stderr)
=== END AC unreadable-excluded ===

=== AC unreadable-one-warning ===
Intent: Each unreadable candidate produces exactly one warning line on the warning writer, and a candidate that is readable produces none.

from drydock_go import run_test

result = run_test("./internal/readable", "TestFilterWritesOneWarningPerUnreadable")
print(result.stdout)
print(result.stderr)
assert result.passed, (result.status, result.stdout, result.stderr)
=== END AC unreadable-one-warning ===

## User Acceptance

- None.

## Guardrails

- Standard library only.
- Open files read-only. Never create, modify, delete, or move any file.
- Do not read `sources/run.sh` and do not hardcode any path, digest, or total.
- Warning text is diagnostic and is never compared by any criterion.
