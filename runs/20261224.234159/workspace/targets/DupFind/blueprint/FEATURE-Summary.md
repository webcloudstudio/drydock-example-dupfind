---
drydock_blueprint_id: 37e7ee7a-9c22-42fe-b5f3-0822872faeda
drydock_core_id: 37e7ee7a-9c22-42fe-b5f3-0822872faeda
---
# FEATURE: Summary Output

| Field       | Value |
|-------------|-------|
| Version     | 20261224 V1 |
| Description | The CSV summary emitted by `--summary`, totalling the duplicate groups that the listing reports. |

## Purpose

With `--summary`, dupfind writes one header row and exactly one data row. The header is
`groups,duplicate_files,reclaimable_bytes`. The data row gives the number of duplicate groups, the
sum of `files - 1` over those groups, and the sum of each group's reclaimable bytes, where a group's
reclaimable bytes are `size * (files - 1)`. The totals come from the same groups, computed with the
same options, as the listing. With no duplicates the data row is zeros.

## Programmatic Acceptance

=== AC summary-header-and-totals ===
Intent: With --summary, the output has the summary header and one data row whose totals match the duplicate groups derived from the fixture files.
Cite: sources/INSTRUCTIONS.md:66-95

import csv
import hashlib
import io
import os
import shutil
import sys
import tempfile

from drydock_go import cli_runner

HEADER = ["groups", "duplicate_files", "reclaimable_bytes"]


def write_file(root, rel, data):
    path = os.path.join(root, rel)
    os.makedirs(os.path.dirname(path), exist_ok=True)
    with open(path, "wb") as handle:
        handle.write(data)


def expected_groups(root):
    buckets = {}
    for dirpath, _dirs, names in os.walk(root):
        for name in names:
            path = os.path.join(dirpath, name)
            with open(path, "rb") as handle:
                data = handle.read()
            if len(data) == 0:
                continue
            key = (len(data), hashlib.sha256(data).hexdigest())
            buckets.setdefault(key, []).append(path)
    return [(size, len(paths)) for (size, _digest), paths in buckets.items() if len(paths) >= 2]


def totals(groups):
    return (
        len(groups),
        sum(count - 1 for _size, count in groups),
        sum(size * (count - 1) for size, count in groups),
    )


root = tempfile.mkdtemp(prefix="dupfind-summary-")
try:
    write_file(root, "a/one.txt", b"alpha-alpha")
    write_file(root, "b/two.txt", b"alpha-alpha")
    write_file(root, "c/three.txt", b"alpha-alpha")
    write_file(root, "x.bin", b"0123456")
    write_file(root, "sub/y.bin", b"0123456")
    write_file(root, "z.txt", b"unique-solo")
    expected = totals(expected_groups(root))
    code, out, err = cli_runner("--summary", root)
    print(out)
    print(err, file=sys.stderr)
    assert code == 0, (code, out, err)
    rows = list(csv.reader(io.StringIO(out)))
    assert rows[0] == HEADER, rows
    assert len(rows) == 2, rows
    assert [int(cell) for cell in rows[1]] == list(expected), (rows, expected)
finally:
    shutil.rmtree(root, ignore_errors=True)
=== END AC summary-header-and-totals ===

=== AC summary-matches-listing ===
Intent: The summary totals equal the totals of the listing produced for the same directory, and both equal the totals derived from the fixture files.

import csv
import hashlib
import io
import os
import shutil
import sys
import tempfile

from drydock_go import cli_runner


def write_file(root, rel, data):
    path = os.path.join(root, rel)
    os.makedirs(os.path.dirname(path), exist_ok=True)
    with open(path, "wb") as handle:
        handle.write(data)


def expected_groups(root):
    buckets = {}
    for dirpath, _dirs, names in os.walk(root):
        for name in names:
            path = os.path.join(dirpath, name)
            with open(path, "rb") as handle:
                data = handle.read()
            if len(data) == 0:
                continue
            key = (len(data), hashlib.sha256(data).hexdigest())
            buckets.setdefault(key, []).append(path)
    return [(size, len(paths)) for (size, _digest), paths in buckets.items() if len(paths) >= 2]


def totals(groups):
    return (
        len(groups),
        sum(count - 1 for _size, count in groups),
        sum(size * (count - 1) for size, count in groups),
    )


def listing_totals(text):
    body = list(csv.reader(io.StringIO(text)))[1:]
    sizes = {}
    counts = {}
    for row in body:
        group = row[0]
        sizes[group] = int(row[1])
        counts[group] = counts.get(group, 0) + 1
    groups = list(counts)
    return (
        len(groups),
        sum(counts[g] - 1 for g in groups),
        sum(sizes[g] * (counts[g] - 1) for g in groups),
    )


root = tempfile.mkdtemp(prefix="dupfind-summary-match-")
try:
    write_file(root, "a/one.txt", b"alpha-alpha")
    write_file(root, "b/two.txt", b"alpha-alpha")
    write_file(root, "c/three.txt", b"alpha-alpha")
    write_file(root, "x.bin", b"0123456")
    write_file(root, "sub/y.bin", b"0123456")
    write_file(root, "z.txt", b"unique-solo")
    expected = totals(expected_groups(root))
    code, out, err = cli_runner(root)
    print(out)
    print(err, file=sys.stderr)
    assert code == 0, (code, out, err)
    assert listing_totals(out) == expected, (out, expected)
    code, out, err = cli_runner("--summary", root)
    print(out)
    print(err, file=sys.stderr)
    assert code == 0, (code, out, err)
    rows = list(csv.reader(io.StringIO(out)))
    assert len(rows) == 2, rows
    assert [int(cell) for cell in rows[1]] == list(expected), (rows, expected)
finally:
    shutil.rmtree(root, ignore_errors=True)
=== END AC summary-matches-listing ===

=== AC summary-zero-without-duplicates ===
Intent: With --summary over a directory whose files share no content, the header is written and the single data row reports zero groups, zero duplicate files, and zero reclaimable bytes.
Cite: sources/INSTRUCTIONS.md:66-95

import csv
import hashlib
import io
import os
import shutil
import sys
import tempfile

from drydock_go import cli_runner

HEADER = ["groups", "duplicate_files", "reclaimable_bytes"]


def write_file(root, rel, data):
    path = os.path.join(root, rel)
    os.makedirs(os.path.dirname(path), exist_ok=True)
    with open(path, "wb") as handle:
        handle.write(data)


def expected_groups(root):
    buckets = {}
    for dirpath, _dirs, names in os.walk(root):
        for name in names:
            path = os.path.join(dirpath, name)
            with open(path, "rb") as handle:
                data = handle.read()
            if len(data) == 0:
                continue
            key = (len(data), hashlib.sha256(data).hexdigest())
            buckets.setdefault(key, []).append(path)
    return [(size, len(paths)) for (size, _digest), paths in buckets.items() if len(paths) >= 2]


def totals(groups):
    return (
        len(groups),
        sum(count - 1 for _size, count in groups),
        sum(size * (count - 1) for size, count in groups),
    )


root = tempfile.mkdtemp(prefix="dupfind-summary-zero-")
try:
    write_file(root, "p/one.bin", b"first")
    write_file(root, "q/two.bin", b"second-different")
    write_file(root, "r/three.bin", b"third")
    expected = totals(expected_groups(root))
    assert expected == (0, 0, 0), expected
    code, out, err = cli_runner("--summary", root)
    print(out)
    print(err, file=sys.stderr)
    assert code == 0, (code, out, err)
    rows = list(csv.reader(io.StringIO(out)))
    assert rows[0] == HEADER, rows
    assert len(rows) == 2, rows
    assert [int(cell) for cell in rows[1]] == list(expected), (rows, expected)
finally:
    shutil.rmtree(root, ignore_errors=True)
=== END AC summary-zero-without-duplicates ===

## User Acceptance

- None.

## Guardrails

- The summary output contains exactly one data row and no listing rows.
- The summary totals are computed from the same duplicate groups as the listing for the same options.
- Standard error is never part of the summary output.
