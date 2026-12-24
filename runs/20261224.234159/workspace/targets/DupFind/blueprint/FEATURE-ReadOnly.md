---
drydock_blueprint_id: b842db16-c050-4728-9683-6c4c64c4cba9
drydock_core_id: b842db16-c050-4728-9683-6c4c64c4cba9
---
# FEATURE: Read-Only Guarantee

| Field       | Value |
|-------------|-------|
| Version     | 20261224 V1 |
| Description | dupfind opens every examined file read-only and never creates, modifies, deletes, or moves anything under the examined directory. |

## Purpose

dupfind reads the regular files under the directory it examines. It opens each file for reading
only. A run leaves the directory tree unchanged: every entry keeps its name, its contents, its
permission bits, and its modification time, and no entry is added to or removed from any directory.

## Programmatic Acceptance

=== AC readonly-listing-leaves-tree-unchanged ===
Intent: A listing run over a directory with duplicate files leaves every file's bytes, mode, and modification time and every directory's entries and modification time unchanged.

import hashlib
import os
import shutil
import stat
import sys
import tempfile

from drydock_go import cli_runner

FIXED_NS = 1700000000 * 1000000000


def write_file(root, rel, data):
    path = os.path.join(root, rel)
    os.makedirs(os.path.dirname(path), exist_ok=True)
    with open(path, "wb") as handle:
        handle.write(data)


def snapshot(root):
    entries = {}
    for dirpath, dirnames, filenames in os.walk(root):
        rel_dir = os.path.relpath(dirpath, root)
        dir_stat = os.lstat(dirpath)
        entries[("dir", rel_dir)] = (
            tuple(sorted(dirnames)),
            tuple(sorted(filenames)),
            dir_stat.st_mtime_ns,
            stat.S_IMODE(dir_stat.st_mode),
        )
        for name in filenames:
            path = os.path.join(dirpath, name)
            st = os.lstat(path)
            with open(path, "rb") as handle:
                digest = hashlib.sha256(handle.read()).hexdigest()
            entries[("file", os.path.relpath(path, root))] = (
                st.st_size,
                st.st_mtime_ns,
                stat.S_IMODE(st.st_mode),
                digest,
            )
    return entries


root = tempfile.mkdtemp(prefix="dupfind-readonly-")
try:
    write_file(root, "a/report.txt", b"quarterly report\n")
    write_file(root, "b/report-copy.txt", b"quarterly report\n")
    write_file(root, "solo.txt", b"only one of me\n")
    for dirpath, _dirs, names in os.walk(root):
        for name in names:
            os.utime(os.path.join(dirpath, name), ns=(FIXED_NS, FIXED_NS))
    for dirpath, _dirs, _names in os.walk(root):
        os.utime(dirpath, ns=(FIXED_NS, FIXED_NS))
    before = snapshot(root)
    assert any(key[0] == "file" for key in before), before
    code, out, err = cli_runner(root)
    print(out)
    print(err, file=sys.stderr)
    assert code == 0, (code, out, err)
    after = snapshot(root)
    assert after == before, (before, after)
finally:
    shutil.rmtree(root, ignore_errors=True)
=== END AC readonly-listing-leaves-tree-unchanged ===

=== AC readonly-summary-readonly-modes-unchanged ===
Intent: A summary run over a directory whose files and directories are read-only leaves the tree unchanged and still completes successfully.

import hashlib
import os
import shutil
import stat
import sys
import tempfile

from drydock_go import cli_runner

FIXED_NS = 1700000000 * 1000000000


def write_file(root, rel, data):
    path = os.path.join(root, rel)
    os.makedirs(os.path.dirname(path), exist_ok=True)
    with open(path, "wb") as handle:
        handle.write(data)


def snapshot(root):
    entries = {}
    for dirpath, dirnames, filenames in os.walk(root):
        rel_dir = os.path.relpath(dirpath, root)
        dir_stat = os.lstat(dirpath)
        entries[("dir", rel_dir)] = (
            tuple(sorted(dirnames)),
            tuple(sorted(filenames)),
            dir_stat.st_mtime_ns,
            stat.S_IMODE(dir_stat.st_mode),
        )
        for name in filenames:
            path = os.path.join(dirpath, name)
            st = os.lstat(path)
            with open(path, "rb") as handle:
                digest = hashlib.sha256(handle.read()).hexdigest()
            entries[("file", os.path.relpath(path, root))] = (
                st.st_size,
                st.st_mtime_ns,
                stat.S_IMODE(st.st_mode),
                digest,
            )
    return entries


root = tempfile.mkdtemp(prefix="dupfind-readonly-modes-")
try:
    write_file(root, "a/report.txt", b"quarterly report\n")
    write_file(root, "b/report-copy.txt", b"quarterly report\n")
    write_file(root, "solo.txt", b"only one of me\n")
    for dirpath, _dirs, names in os.walk(root):
        for name in names:
            os.utime(os.path.join(dirpath, name), ns=(FIXED_NS, FIXED_NS))
    for dirpath, _dirs, _names in os.walk(root):
        os.utime(dirpath, ns=(FIXED_NS, FIXED_NS))
    for dirpath, _dirs, names in os.walk(root):
        for name in names:
            os.chmod(os.path.join(dirpath, name), 0o444)
        os.chmod(dirpath, 0o555)
    before = snapshot(root)
    code, out, err = cli_runner("--summary", root)
    print(out)
    print(err, file=sys.stderr)
    assert code == 0, (code, out, err)
    after = snapshot(root)
    assert after == before, (before, after)
finally:
    for dirpath, _dirs, _names in os.walk(root):
        os.chmod(dirpath, 0o755)
    shutil.rmtree(root, ignore_errors=True)
=== END AC readonly-summary-readonly-modes-unchanged ===

## User Acceptance

- None.

## Guardrails

- No write, create, delete, rename, move, or permission change is performed under the examined directory.
- Every examined file is opened for reading only.
- A run never alters the modification time or the entries of any directory it examines.
