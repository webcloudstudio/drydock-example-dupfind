<!-- drydock: generated README -->
# drydock DupFind Uat Case

Drydock uat - DupFind is the simplest Go kit and exercises go build end to end. The source is an original brief for a command-line duplicate file finder that groups regular files by size and SHA-256 digest and reports each group or a summary of reclaimable bytes. The supplied grader, sources/run.sh, builds ./cmd/dupfind with go build, creates a fixed directory tree (hidden files, a symbolic link, empty files, a path with a comma), and runs 15 checks of exit code and output. Standard library only, no database. Run with drydock uat DupFind. Source Repo: none, the brief is original to this kit.

## Intent

Build a command-line duplicate file finder, the Go executable `./cmd/dupfind`, as described in
`sources/INSTRUCTIONS.md`. It walks a directory, groups regular files by size and then by SHA-256
digest, and reports each duplicate group or a one-row summary of the space that removing the
copies would recover.

Correctness is measured by `sources/run.sh`: it builds the executable with `go build` and makes
15 checks of exit code and standard output against a fixed directory tree. The goal is every check
passing.

## What It Does

Supplies the single project gate for every behavioral story. The gate runs against real temporary
directories and never against fixtures that stand in for the application.

Establishes the command contract. Every later feature runs only after this story has validated the
invocation.

Two regular files are duplicates when their contents are byte-for-byte identical. Grouping must establish this with the fewest reads: a file whose size is unique is never opened for hashing.

The listing is the default output of `dupfind`. It is the full record of which files are duplicates, in the deterministic order fixed by the ordering feature.

Applies the `--min-size` threshold to scanned entries before any file is read. Zero-byte files never
reach grouping, whatever threshold is supplied.

The listing and the summary must be deterministic for the same directory contents. This feature fixes the group sequence and the path sequence within each group.

Every path in the output must name the file relative to the directory given on the command line, in the same form whether that directory was given as a relative or an absolute name.

dupfind reads the regular files under the directory it examines. It opens each file for reading
only. A run leaves the directory tree unchanged: every entry keeps its name, its contents, its
permission bits, and its modification time, and no entry is added to or removed from any directory.

Enumerates candidate files with their sizes. Later stories decide which files are duplicates; this
story decides only which entries are regular files.

With `--summary`, dupfind writes one header row and exactly one data row. The header is
`groups,duplicate_files,reclaimable_bytes`. The data row gives the number of duplicate groups, the
sum of `files - 1` over those groups, and the sum of each group's reclaimable bytes, where a group's
reclaimable bytes are `size * (files - 1)`. The totals come from the same groups, computed with the
same options, as the listing. With no duplicates the data row is zeros.

A file that cannot be read must not stop the run, must not change the exit code, and must not take part in grouping. Its size group continues to be evaluated with the remaining files.

## Stack

Go

## Verification

```bash
bash bin/test.sh
```

## Next Steps

- Complete the first-run checks above.
- Run `bash bin/test.sh` before making release or deployment changes.
