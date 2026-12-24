---
drydock_blueprint_id: 9a461953-59a6-4a80-9f60-e776603deea9
drydock_core_id: 9a461953-59a6-4a80-9f60-e776603deea9
---
# FEATURE: Minimum Size Filter

| Field       | Value |
|-------------|-------|
| Version     | 20261224 V1 |
| Description | Removes files smaller than the minimum size, and always removes zero-byte files. |
| Depends On  | FEATURE-Scan.md |
| Provides    | minimum size filter |
| Phase       | 1 |

## Purpose

Applies the `--min-size` threshold to scanned entries before any file is read. Zero-byte files never
reach grouping, whatever threshold is supplied.

## Behavior

1. An entry is kept when its size is at least the minimum and is greater than zero.
2. The threshold is inclusive: a file whose size equals the minimum is kept.
3. A zero-byte file is removed regardless of the minimum, so `--min-size` cannot admit one.
4. Kept entries retain their input order. The filter does not sort, read contents, or change entries.
5. The CLI guarantees the minimum is a positive integer, defaulting to `1`. The filter applies the
   threshold it receives.

## Interface

```go
package minsize

func Filter(entries []scan.Entry, min int64) []scan.Entry
```

## Required Test Names

- `TestFilterKeepsAtLeastMinimum` in `internal/minsize`, with entries below, equal to, and above the
  minimum.
- `TestFilterExcludesZeroByteFiles` in `internal/minsize`, with a zero-byte entry and a minimum of
  `1`.

## Programmatic Acceptance

=== AC minsize-threshold ===
Intent: Files at least the minimum size are kept and smaller files are removed, with the threshold inclusive.
Requires: executable=go; scope=test

from drydock_go import run_test

result = run_test("./internal/minsize", "TestFilterKeepsAtLeastMinimum")
assert result.passed, (result.status, result.stdout, result.stderr)
=== END AC minsize-threshold ===

=== AC minsize-zero-byte-excluded ===
Intent: Zero-byte files are removed by the filter, so they never appear in any group.
Requires: executable=go; scope=test

from drydock_go import run_test

result = run_test("./internal/minsize", "TestFilterExcludesZeroByteFiles")
assert result.passed, (result.status, result.stdout, result.stderr)
=== END AC minsize-zero-byte-excluded ===

## User Acceptance

- None.

## Guardrails

- The filter never reads, writes, or removes any file.
- The filter never admits a zero-byte file.
