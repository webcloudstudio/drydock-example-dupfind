---
drydock_blueprint_id: c35c9ba8-6fc9-4a02-bef5-9cda596790fe
drydock_core_id: c35c9ba8-6fc9-4a02-bef5-9cda596790fe
---
# FEATURE: CSV Duplicate Listing

| Field       | Value |
|-------------|-------|
| Version     | 20261224 V1 |
| Description | Writes the default CSV listing to standard output with header `group,size,sha256,path`, one row per file in each duplicate group, and only the header when no group exists. |

## Purpose

The listing is the default output of `dupfind`. It is the full record of which files are duplicates, in the deterministic order fixed by the ordering feature.

## Behavior

- Runs when `--summary` is not given. Option parsing, the directory argument, and its resolution come from the accepted CLI feature.
- Pipeline: walk the directory, filter by minimum size, skip unreadable files, group by size and digest, order, then write.
- Writes through `encoding/csv` with `\n` line endings to standard output.
- Header row: `group,size,sha256,path`.
- For each group in order, writes one row per path in that group's order: `Number`, `Size`, `Digest`, and the relative path.
- When no duplicate group exists, writes only the header row.
- Exit code `0` on success. Diagnostic output goes only to standard error.

## Interface

Package `internal/listing`:

```go
// WriteListing writes the header and one row per file of each group to w as CSV with "\n" endings.
func WriteListing(w io.Writer, gs []group.Group) error
```

The CLI in `internal/cli` calls `WriteListing` for the default mode and connects the upstream walk, filter, skip, grouping, and ordering interfaces as the accepted Blueprints define them. It does not redefine those interfaces.

## Programmatic Acceptance

=== AC listing-csv-exact ===
Intent: For a fixture with three duplicate groups and one unique file, the listing equals the CSV rendering of the expected rows, which are derived from the fixture bytes and ordered by reclaimable bytes then digest, with relative paths in byte order within each group.

import csv
import hashlib
import io
import os
import tempfile

from drydock_go import cli_runner

root = tempfile.mkdtemp()
fixtures = {
    "a/report.txt": b"quarterly report\n",
    "b/report-copy.txt": b"quarterly report\n",
    "c/deep/x/report.txt": b"quarterly report\n",
    "big/blob-a.bin": b"z" * 1000,
    "big/blob-b.bin": b"z" * 1000,
    "music/song.mp3": b"la la la\n",
    "music/song,live.mp3": b"la la la\n",
    "unique/solo.txt": b"only one of me\n",
}
for rel, data in fixtures.items():
    path = os.path.join(root, rel)
    os.makedirs(os.path.dirname(path), exist_ok=True)
    with open(path, "wb") as fh:
        fh.write(data)

by_content = {}
for rel, data in fixtures.items():
    digest = hashlib.sha256(data).hexdigest()
    by_content.setdefault((len(data), digest), []).append(rel)

groups = []
for (size, digest), paths in by_content.items():
    if len(paths) >= 2:
        groups.append((size * (len(paths) - 1), digest, size, sorted(paths)))
groups.sort(key=lambda g: (-g[0], g[1]))

expected = io.StringIO()
writer = csv.writer(expected, lineterminator="\n")
writer.writerow(["group", "size", "sha256", "path"])
for number, (_, digest, size, paths) in enumerate(groups, start=1):
    for rel in paths:
        writer.writerow([number, size, digest, rel])

code, out, err = cli_runner(root)
print(out)
print(err)
assert code == 0
assert out == expected.getvalue()
=== END AC listing-csv-exact ===

=== AC listing-header-only ===
Intent: When the examined directory contains no duplicate group, the listing is exactly the header row and the exit status is zero.

import csv
import io
import os
import tempfile

from drydock_go import cli_runner

root = tempfile.mkdtemp()
with open(os.path.join(root, "solo.txt"), "wb") as fh:
    fh.write(b"only one of me\n")

expected = io.StringIO()
csv.writer(expected, lineterminator="\n").writerow(["group", "size", "sha256", "path"])

code, out, err = cli_runner(root)
print(out)
print(err)
assert code == 0
assert out == expected.getvalue()
=== END AC listing-header-only ===

## User Acceptance

- None.

## Guardrails

- Standard library only; use `encoding/csv` with `\n` line endings.
- Output is CSV on standard output only. Diagnostics go to standard error and are never compared.
- Never write, create, modify, delete, or move any file under the examined directory.
- Do not read `sources/run.sh` and do not hardcode any digest, path, or total.
