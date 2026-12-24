---
drydock_blueprint_id: 81f07c0d-e50c-4fa2-a84a-2c78d4343b0b
drydock_core_id: 81f07c0d-e50c-4fa2-a84a-2c78d4343b0b
---
# FEATURE: Duplicate Group Ordering

| Field       | Value |
|-------------|-------|
| Version     | 20261224 V1 |
| Description | Orders duplicate groups by reclaimable bytes descending then digest ascending, numbers them from 1 in that order, and orders paths within each group by byte value. |

## Purpose

The listing and the summary must be deterministic for the same directory contents. This feature fixes the group sequence and the path sequence within each group.

## Behavior

- Reclaimable bytes of a group are `Size × (len(Paths) − 1)`.
- Sort groups by reclaimable bytes, descending. Ties are broken by digest, ascending by byte value.
- Assign `Number` to each group as its one-based position in that order.
- Within each group, sort `Paths` ascending by byte value of the relative path string as UTF-8 bytes.
- Sorting does not add, remove, or alter any group or path.

## Interface

Package `internal/order`:

```go
// Sort returns the groups ordered and numbered as described above. The input slice's
// groups have their Paths sorted in place.
func Sort(gs []group.Group) []group.Group
```

## Programmatic Acceptance

=== AC ordering-group-keys ===
Intent: Groups appear in descending reclaimable bytes, with equal reclaimable bytes ordered by ascending digest, and their numbers run from 1 in that sequence.

from drydock_go import run_test

result = run_test("./internal/order", "TestSortByReclaimableThenDigest")
print(result.stdout)
print(result.stderr)
assert result.passed, (result.status, result.stdout, result.stderr)
=== END AC ordering-group-keys ===

=== AC ordering-path-bytes ===
Intent: Paths within each group are in ascending byte order of their relative path strings, including names that differ only in punctuation.

from drydock_go import run_test

result = run_test("./internal/order", "TestSortPathsByteOrder")
print(result.stdout)
print(result.stderr)
assert result.passed, (result.status, result.stdout, result.stderr)
=== END AC ordering-path-bytes ===

## User Acceptance

- None.

## Guardrails

- Standard library only; use `sort` with byte-wise string comparison.
- Do not alter group contents while ordering.
- Do not read `sources/run.sh` and do not hardcode any digest, path, or total.
