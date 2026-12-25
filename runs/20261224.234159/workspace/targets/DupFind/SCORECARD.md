# Scorecard: DupFind

## Specification

> **NOT YET RUN**
> drydock score spec DupFind

## Acceptance

> **PASSED**
> drydock score ac DupFind · 2026-12-25T00:00:57.239+00:00

PASS 29   FAIL 0   UNVERIFIED 0   PREPASSED 6   (35 AC total)

## Build

> **RECORDED**
> drydock score build DupFind

Blocks: 9   Repaired: 0   Failed: 0
Tokens: 1,938,080 (cached 1,850,259, output 87,709)   Cache hit rate: 100.0%

## Release

> **RELEASED**
> drydock score release DupFind · 2026-12-25T00:01:30.689+00:00

- Verdict: PASSED

DupFind: PASSED — 8 of 8

  st-001  MET       ["sh", "sources/run.sh"] exited 0; governed_gate full: PASS, return_code 0, stdout 'DupFind: 15 passed, 0 failed (of 15)'; sources/run.sh:117-119 ends with `[ "$FAILED" -eq 0 ]`
  st-002  MET       bin/test.sh is `#!/bin/sh` with `set -eu` and uses only POSIX constructs (sh functions, `$(...)`, tee, rm -f); ran `sh bin/test.sh`: 'PASS: go vet ./...', 'PASS: go test ./...', 'completed: go vet and go test passed', rc=0; all internal packages reported ok; cmd/dupfind has no test files
  st-003  MET       go.mod: `module dupfind`, `go 1.22`; go build -o <tmp>/dupfind ./cmd/dupfind returned success; import scan of cmd/ and internal/ non-test files shows only stdlib packages (encoding/csv, crypto/sha256, encoding/hex, flag, io/fs, os/exec, etc.) plus internal dupfind/* packages
  st-004  MET       governed gate A1/A2 pinned PASS: groups 1..5 ordered 1000, 128, 34, 18, 6 reclaimable bytes with paths sorted (e.g. 'music/song,live.mp3' before 'music/song.mp3'); probe in .drydock-probe/t: `dupfind t` listed 'real/B.txt', 'real/a.txt', 'real/sub/z.txt', 'x.txt' — uppercase 'B' sorts before lowercase 'a' as byte order requires; internal/order/order.go:21-33 sorts by reclaimable desc, then Digest asc; internal/group/group.go:58-80 groups only identical size+SHA-256 with ≥2 paths
  st-005  MET       governed gate A1 pinned PASS: empty/one and empty/two absent, notes/report-link.txt (symlink to a/report.txt) absent from the 3-member group, so the link is not counted; probe: `dupfind t` with t/linkfile.txt -> real/a.txt, t/linkdir -> real/, and t/tie/xlink.txt -> x.txt produced no rows for any link, and the linkdir/ tree was not descended; internal/scan/scan.go:55-60 skips non-regular DirEntry types without following; internal/minsize/minsize.go:14 drops Size==0
  st-006  MET       governed gate B1, C2, D2 pinned PASS: `--summary tree` -> 5,6,1177; `--summary --min-size 20 tree` -> 2,2,1128; empty tree -> 0,0,0; probe: `dupfind t` listing had 4 rows in one group of 5 bytes; `--summary t` returned 1,3,15 (3 extra files × 5 bytes); internal/render/render.go:13-25 Totals computes from the same groups passed to Listing
  st-007  MET       governed gate E1, E2 (exit 1) and U1–U5 (exit 2) pinned PASS, each with want-empty stdout; probe: `dupfind t/x.txt` -> 'dupfind: target: "t/x.txt" is not a directory', rc=1; `dupfind nosuch` -> 'cannot access ... no such file or directory', rc=1; internal/cli/cli.go:31-44 maps usage errors to exit 2 and target errors to exit 1, writing only to stderr
  st-008  MET       grep for os.Create/Remove/RemoveAll/Rename/WriteFile/Mkdir/Chmod/OpenFile/Symlink/O_CREATE found no matches in non-test code; only os.Open calls exist: internal/group/group.go:31 (SHA256File, read-only) and internal/readable/readable.go:42 (one-byte probe); probe run over a tree with an unreadable file: the tool warned and skipped it without modifying the tree (the probe's own files were the only changes)

## Project acceptance

| ID | Type | Criterion | Verdict | Observed |
|---|---|---|---|---|
| st-001 | technical | The completed dupfind shall make sh sources/run.sh exit zero; that script's exit status is the sole acceptance verdict. | MET | ["sh", "sources/run.sh"] exited 0; governed_gate full: PASS, return_code 0, stdout 'DupFind: 15 passed, 0 failed (of 15)'; sources/run.sh:117-119 ends with `[ "$FAILED" -eq 0 ]` |
| st-002 | technical | The application shall provide a POSIX-compatible bin/test.sh that exits zero when go vet and every automated test pass. | MET | bin/test.sh is `#!/bin/sh` with `set -eu` and uses only POSIX constructs (sh functions, `$(...)`, tee, rm -f); ran `sh bin/test.sh`: 'PASS: go vet ./...', 'PASS: go test ./...', 'completed: go vet and go test passed', rc=0; all internal packages reported ok; cmd/dupfind has no test files |
| st-003 | technical | The application root shall be a Go module from which go build ./cmd/dupfind produces the dupfind executable using only the standard library. | MET | go.mod: `module dupfind`, `go 1.22`; go build -o <tmp>/dupfind ./cmd/dupfind returned success; import scan of cmd/ and internal/ non-test files shows only stdlib packages (encoding/csv, crypto/sha256, encoding/hex, flag, io/fs, os/exec, etc.) plus internal dupfind/* packages |
| st-004 | behavioral | When dupfind lists a directory, the application shall report every group of two or more regular files with identical size and SHA-256 digest, ordered by reclaimable bytes descending then digest ascending, with paths relative to the directory in byte order. | MET | governed gate A1/A2 pinned PASS: groups 1..5 ordered 1000, 128, 34, 18, 6 reclaimable bytes with paths sorted (e.g. 'music/song,live.mp3' before 'music/song.mp3'); probe in .drydock-probe/t: `dupfind t` listed 'real/B.txt', 'real/a.txt', 'real/sub/z.txt', 'x.txt' — uppercase 'B' sorts before lowercase 'a' as byte order requires; internal/order/order.go:21-33 sorts by reclaimable desc, then Digest asc; internal/group/group.go:58-80 groups only identical size+SHA-256 with ≥2 paths |
| st-005 | behavioral | The application shall ignore zero-byte files and shall neither follow nor report symbolic links. | MET | governed gate A1 pinned PASS: empty/one and empty/two absent, notes/report-link.txt (symlink to a/report.txt) absent from the 3-member group, so the link is not counted; probe: `dupfind t` with t/linkfile.txt -> real/a.txt, t/linkdir -> real/, and t/tie/xlink.txt -> x.txt produced no rows for any link, and the linkdir/ tree was not descended; internal/scan/scan.go:55-60 skips non-regular DirEntry types without following; internal/minsize/minsize.go:14 drops Size==0 |
| st-006 | behavioral | When --summary is given, the application shall write the group count, the duplicate file count, and the reclaimable bytes of the listing that the same options would produce. | MET | governed gate B1, C2, D2 pinned PASS: `--summary tree` -> 5,6,1177; `--summary --min-size 20 tree` -> 2,2,1128; empty tree -> 0,0,0; probe: `dupfind t` listing had 4 rows in one group of 5 bytes; `--summary t` returned 1,3,15 (3 extra files × 5 bytes); internal/render/render.go:13-25 Totals computes from the same groups passed to Listing |
| st-007 | behavioral | If the directory is missing or is not a directory, then the application shall exit 1; if the arguments are malformed, then the application shall exit 2; in both cases it shall write nothing to standard output. | MET | governed gate E1, E2 (exit 1) and U1–U5 (exit 2) pinned PASS, each with want-empty stdout; probe: `dupfind t/x.txt` -> 'dupfind: target: "t/x.txt" is not a directory', rc=1; `dupfind nosuch` -> 'cannot access ... no such file or directory', rc=1; internal/cli/cli.go:31-44 maps usage errors to exit 2 and target errors to exit 1, writing only to stderr |
| st-008 | technical | The application shall only read the files it examines and shall never delete, move, or write any file under the directory. | MET | grep for os.Create/Remove/RemoveAll/Rename/WriteFile/Mkdir/Chmod/OpenFile/Symlink/O_CREATE found no matches in non-test code; only os.Open calls exist: internal/group/group.go:31 (SHA256File, read-only) and internal/readable/readable.go:42 (one-byte probe); probe run over a tree with an unreadable file: the tool warned and skipped it without modifying the tree (the probe's own files were the only changes) |

**Ranked improvements:**
1. Make st-004's digest tie-break observable: the governed fixtures never have two groups with equal reclaimable bytes, so the digest ascending rule is only verified by reading order.go. Add a fixture with equal-size groups to the grader.
2. Make st-005's symlink-to-directory case explicit in the grader: the fixture has a symlink to a file but none to a directory, so non-descent into linked directories is only covered by the scan source and my probe.
3. Make st-007's empty-stdout requirement cover the summary and the error path stdout together in the grader, which it already does; the stdout capture in my probe was not separated from stderr, so a dedicated check would be stronger.
4. Consider a separate read-only grader check (e.g. snapshot mtimes and modes before/after a run) so st-008 becomes observable by command rather than judged from source.

**Material decisions:**

- Minimum size comparison — 
- Path sort key — 
- Unreadable files in grouping — 
