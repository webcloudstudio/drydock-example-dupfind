---
drydock_blueprint_id: ce540516-2c94-444b-83d9-b060f425c662
drydock_core_id: ce540516-2c94-444b-83d9-b060f425c662
---
# FEATURE: Duplicate Grouping

| Field       | Value |
|-------------|-------|
| Version     | 20261224 V1 |
| Description | Groups candidate files by size, reads only files that share a size, and groups those by SHA-256 digest into duplicate groups of two or more files. |

## Purpose

Two regular files are duplicates when their contents are byte-for-byte identical. Grouping must establish this with the fewest reads: a file whose size is unique is never opened for hashing.

## Behavior

- Partition the readable candidates by size.
- A size bucket containing fewer than two files is discarded without any hashing call.
- For each remaining bucket, compute the SHA-256 digest of every file through the supplied hasher. The digest is lowercase hexadecimal.
- Within the bucket, files with identical digests form a group. A group is kept only when it has two or more files.
- Each kept group carries its size, its digest, and the relative paths of its files. Groups are returned unordered; the ordering feature sorts them.
- A file that is not a duplicate of any other file is not reported.

## Interface

Package `internal/group`:

```go
type Hasher func(absPath string) (string, error)

type Group struct {
    Number int      // set by the ordering feature; zero here
    Size   int64
    Digest string   // lowercase hexadecimal SHA-256
    Paths  []string // relative paths
}

// SHA256File reads the file at absPath and returns its lowercase hexadecimal SHA-256 digest.
func SHA256File(absPath string) (string, error)

// Duplicates returns the duplicate groups among cs, hashing only files whose size is shared.
func Duplicates(cs []readable.Candidate, hash Hasher) []Group
```

## Programmatic Acceptance

=== AC grouping-size-then-digest ===
Intent: Only files that share a size and an identical digest appear together in a group, and a file matching no other file is absent from every group.

from drydock_go import run_test

result = run_test("./internal/group", "TestDuplicatesRequireSameSizeAndDigest")
print(result.stdout)
print(result.stderr)
assert result.passed, (result.status, result.stdout, result.stderr)
=== END AC grouping-size-then-digest ===

=== AC grouping-unique-size-unread ===
Intent: A candidate whose size no other candidate shares is never passed to the hasher, so its contents are never read.

from drydock_go import run_test

result = run_test("./internal/group", "TestUniqueSizeIsNeverHashed")
print(result.stdout)
print(result.stderr)
assert result.passed, (result.status, result.stdout, result.stderr)
=== END AC grouping-unique-size-unread ===

## User Acceptance

- None.

## Guardrails

- Standard library only; use `crypto/sha256` and `encoding/hex`.
- Read a file's contents only when another file has the same size.
- Open files read-only. Never create, modify, delete, or move any file.
- Do not read `sources/run.sh` and do not hardcode any digest, path, or total.
