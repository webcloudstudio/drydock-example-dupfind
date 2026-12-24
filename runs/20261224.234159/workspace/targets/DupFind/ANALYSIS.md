# Blueprint Analysis: drydock DupFind Uat Case

## Commander Expectations

- assert the product is a command-line tool that finds byte-for-byte duplicate regular files under a directory
- assert the tool never deletes, moves, or modifies any file it examines
- assert the supplied grader `sources/run.sh` is the sole acceptance verdict
- assert duplicate groups are reported in a deterministic order, with a CSV listing or CSV summary
- assert exit codes distinguish success (0), operational failure (1), and usage error (2)

## Crew

| Crew | Charge |
|---|---|
| Commander | Defines intent and decides what done means. |
| Team Lead | Confirms epic completeness and stakeholder expectations. |
| Planning Crew | Authors atomic specifications and the ordered Manifest. |
| Shipyard Crew | Builds the tickets without synchronous Commander access. |

## Story List

### Feature: Duplicate Detection

| ID | Story | High-level AC |
|---|---|---|
| DUP-001 | Walk the directory tree recursively, including hidden entries | Every regular file under the directory, including dot-prefixed names, is considered; symlinks are neither followed nor reported |
| DUP-002 | Ignore zero-byte and sub-minimum files | Files smaller than `--min-size` (default 1) are excluded before grouping |
| DUP-003 | Group candidate files by size, then by SHA-256 digest | Only files sharing a size are read; a group is two or more files with identical size and digest |
| DUP-004 | Skip unreadable files with a stderr warning | An unreadable file produces one stderr line and does not change the exit code |

### Feature: Listing Output

| ID | Story | High-level AC |
|---|---|---|
| LST-001 | Emit the CSV listing of duplicate groups | Header `group,size,sha256,path`; one row per file in each group; groups numbered from 1 |
| LST-002 | Order groups and paths deterministically | Groups sorted by reclaimable bytes descending then digest ascending; paths in byte order within a group |
| LST-003 | Render paths relative to the directory with CSV quoting | Paths use `/`, no leading `./`; fields with comma, quote, or newline are RFC 4180 quoted |
| LST-004 | Emit header-only output when no duplicates exist | Listing writes only the header row when no group qualifies |

### Feature: Summary Output

| ID | Story | High-level AC |
|---|---|---|
| SUM-001 | Emit the CSV summary with `--summary` | Header `groups,duplicate_files,reclaimable_bytes`; one row totalling the same listing |
| SUM-002 | Summary reports zeros when no duplicates exist | Row is `0,0,0` when no group qualifies |

### Feature: Command-Line Interface

| ID | Story | High-level AC |
|---|---|---|
| CLI-001 | Parse `--summary` and `--min-size <bytes>` options before the directory | Options precede the single directory argument; unknown options are usage errors |
| CLI-002 | Validate that exactly one directory argument is supplied | Missing or extra arguments exit 2 with empty stdout |
| CLI-003 | Validate `--min-size` as a positive integer | Non-integer or zero values exit 2 with empty stdout |
| CLI-004 | Map a missing or non-directory target to exit 1 | Nonexistent path or regular file exits 1 with empty stdout and one stderr line |
| CLI-005 | Resolve relative directory argument against the working directory | Relative and absolute forms produce identical output |

### Feature: Build and Test Harness

| ID | Story | High-level AC |
|---|---|---|
| BLD-001 | Provide a Go module whose main package builds with `go build ./cmd/dupfind` | Standard library only; `go build` succeeds from the application root |
| BLD-002 | Provide `bin/test.sh` running `go vet ./...` and `go test ./...` | Script exits zero only when both pass |
| BLD-003 | Provide automated tests covering each rule, output form, and exit code | Tests run against real temporary directories |

### Feature: Read-Only Guarantee

| ID | Story | High-level AC |
|---|---|---|
| RO-001 | Read files without writing, deleting, or moving anything | No file under the examined directory is created, modified, or removed |

## Story Guidance

Named stories planning must produce. Authoritative record: `STORY_GUIDANCE.json`.

None.

## Surfaced Acceptance Criteria

| ID | Story ID | Criterion |
|---|---|---|
| AC-001 | DUP-001 | The walker visits hidden files and hidden directories and skips symbolic links without following them |
| AC-002 | DUP-002 | Zero-byte files never appear in any group regardless of `--min-size` |
| AC-003 | DUP-003 | Files with a unique size are never read or hashed |
| AC-004 | DUP-004 | A read error on one file does not abort processing of other files |
| AC-005 | LST-001 | Output line endings are `\n` |
| AC-006 | LST-002 | Digest comparison is lowercase hexadecimal, ascending by byte value |
| AC-007 | SUM-001 | `--summary` output contains exactly one data row and no listing rows |
| AC-008 | CLI-001 | With no options, the default `--min-size` is 1 |
| AC-009 | CLI-004 | Error cases write nothing to standard output |
| AC-010 | RO-001 | The tool opens files read-only |

## Source Inventory

| Path | Content kind | Disposition | Reason |
|---|---|---|---|
| `sources/INSTRUCTIONS.md` | markdown | analyzed | readable UTF-8 |
| `sources/run.sh` | code | analyzed | readable UTF-8 |

## Relationship Model

| Source or group | Relationship type | Related source or group | Evidence | Delivery implication |
|---|---|---|---|---|
| `sources/run.sh` | test-kit-to-implementation | `cmd/dupfind` executable | `check` invocations of `$BIN` with the exact expected stdout and exit codes (A1–U5) | Build the executable first; the grader is the terminal acceptance gate |
| `sources/INSTRUCTIONS.md` | instruction-to-test | `sources/run.sh` | Rules 1–6, Output, and Exit codes map to checks A1–U5 | Each rule must have a focused story test |
| `sources/INSTRUCTIONS.md` | dependency | Go 1.22 standard library | "Implement in Go 1.22 or newer using only the standard library" | No third-party modules in `go.mod` |
| Duplicate Detection feature | dependency | Listing and Summary features | Summary totals the listing (st-006) | Build the grouping engine before the output renderers |

## Source Roles

| Path | Role | Plan disposition | Build disposition |
|---|---|---|---|
| `sources/INSTRUCTIONS.md` | author intent | compass | prompt-only |
| `sources/run.sh` | conformance harness | context | stage |

## Planning Instructions

### Delivery Shape

The system is a single-binary CLI pipeline: parse arguments, walk the directory, filter by size, group by size then SHA-256, order groups, and render either a CSV listing or a CSV summary to stdout. Inputs are a directory path and two options. Outputs are CSV on stdout and a diagnostic line on stderr for failures. The tool performs no writes.

### Story Realization Map

- DUP-001 to DUP-004: `sources/INSTRUCTIONS.md` Scope, Empty files, Duplicate test, Unreadable files rules; `sources/run.sh` checks A1, A2, C1–C3.
- LST-001 to LST-004: `sources/INSTRUCTIONS.md` Listing output and Order rules; `sources/run.sh` checks A1, A2, D1.
- SUM-001 to SUM-002: `sources/INSTRUCTIONS.md` Summary output; `sources/run.sh` checks B1, C2, D2.
- CLI-001 to CLI-005: `sources/INSTRUCTIONS.md` Command and Exit codes; `sources/run.sh` checks E1, E2, U1–U5.
- BLD-001 to BLD-003: `sources/INSTRUCTIONS.md` Stack and Tests; `sources/run.sh` build step.
- RO-001: `sources/INSTRUCTIONS.md` Objective and Rule 1; Sea Trial st-008.

### Test and Acceptance Strategy

Focused story tests run under `go test` via `bin/test.sh` scoped to each feature's package slice. The terminal verification story runs `sh sources/run.sh` as the full acceptance gate. The grader is the sole acceptance verdict for conformance.

### Sequencing and Dependencies

Build the module and CLI parsing first (BLD-001, CLI-001 to CLI-005). Then duplicate detection (DUP-001 to DUP-004). Then listing and summary renderers (LST, SUM). Then the read-only guarantee check. Terminal story: run the grader.

### Source Conflicts and Gaps

- Cross-source conflict test: `sources/INSTRUCTIONS.md` and `sources/run.sh` agree on all shared definitions (paths, order, exit codes, output format). No conflict found.
- Gap: the grader's `make_tree` fixture defines the expected output; the instruction text does not state whether `--min-size` applies before or after the zero-byte rule. Resolved narrowly: zero-byte files are excluded by the default minimum and by the `--min-size` filter regardless.

## Analysis Notes
generated: 2026-12-24
blueprint: /home/barlo/projects/drydock/uat/DupFind/runs/20261224.234159/workspace/targets/DupFind/blueprint

Quality: Ready
  blockers: 0
  questions: 0
  features: 5
  stories: 17
  stack: Go 1.22 or newer, standard library only
  display_name: not proposed
  short_description: not proposed

Selected behaviors (unattended UAT policy):
- Sort key for paths within a group is byte-wise comparison of the relative path string.
- Summary `reclaimable_bytes` is computed from the same groups as the listing.
- A `--min-size` value applies to file size in bytes; files whose size is at least the minimum are eligible.
- Unreadable files are excluded from their size group before hashing; the remaining files are grouped normally.
