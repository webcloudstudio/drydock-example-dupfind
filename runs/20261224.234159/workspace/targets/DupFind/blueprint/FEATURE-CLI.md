---
drydock_blueprint_id: f84ad1e7-60f5-495f-934a-7c8bed17beaa
drydock_core_id: f84ad1e7-60f5-495f-934a-7c8bed17beaa
---
# FEATURE: CLI Options

| Field       | Value |
|-------------|-------|
| Version     | 20261224 V1 |
| Description | Parses `--summary` and `--min-size` before a single directory argument and maps usage and target errors to exit codes. |
| Depends On  | ARCHITECTURE.md |
| Provides    | dupfind argument parsing, dupfind target resolution |
| Phase       | 1 |

## Purpose

Establishes the command contract. Every later feature runs only after this story has validated the
invocation.

## Command

```text
dupfind [--summary] [--min-size <bytes>] <directory>
```

## Behavior

1. Options precede the directory. `--summary` is a boolean. `--min-size` takes one value and
   defaults to `1`.
2. Any unrecognized option is a usage error (exit 2).
3. An option missing its required value is a usage error (exit 2).
4. Exactly one directory argument is required. Zero or more than one is a usage error (exit 2).
5. `--min-size` must be a positive base-10 integer. Non-integers, zero, and negative values are
   usage errors (exit 2).
6. The directory must exist and be a directory. A missing path or a regular file is an operational
   failure (exit 1).
7. A relative directory resolves against the process working directory. Relative and absolute forms
   of the same directory produce identical behavior and output.
8. Usage and operational failures write nothing to standard output and exactly one diagnostic line to
   standard error.
9. After validation succeeds, `Run` returns `0`. Downstream stories supply the output; until then a
   valid invocation writes nothing to standard output.

## Interface

`cli.Run(args []string, stdout, stderr io.Writer) int` uses a local `flag.FlagSet` created with
`flag.ContinueOnError`. The flag set's output is discarded so the flag package writes no usage text;
`Run` writes the single diagnostic line itself. Only `cmd/dupfind` calls `os.Exit`.

## Exit Codes

| Code | Condition |
|---|---|
| 0 | Valid invocation |
| 1 | Directory missing or not a directory |
| 2 | Missing or extra arguments, unknown option, missing option value, invalid `--min-size` |

## Programmatic Acceptance

=== AC cli-no-directory-usage ===
Intent: Invoking dupfind with no directory argument is a usage error that writes nothing to standard output and one line to standard error.

from drydock_go import cli_runner

code, out, err = cli_runner()
print(out)
print(err)
assert code == 2, (code, out, err)
assert out == "", out
assert len([line for line in err.splitlines() if line.strip()]) == 1, err
=== END AC cli-no-directory-usage ===

=== AC cli-extra-arguments ===
Intent: Supplying two directory arguments is a usage error that writes nothing to standard output.

import os
import shutil
import tempfile

from drydock_go import cli_runner

work = tempfile.mkdtemp()
try:
    first = os.path.join(work, "first")
    second = os.path.join(work, "second")
    os.mkdir(first)
    os.mkdir(second)
    code, out, err = cli_runner(first, second)
    print(out)
    print(err)
    assert code == 2, (code, out, err)
    assert out == "", out
finally:
    shutil.rmtree(work)
=== END AC cli-extra-arguments ===

=== AC cli-unknown-option ===
Intent: An unrecognized option is a usage error that writes nothing to standard output.

import os
import shutil
import tempfile

from drydock_go import cli_runner

work = tempfile.mkdtemp()
try:
    target = os.path.join(work, "tree")
    os.mkdir(target)
    code, out, err = cli_runner("--frobnicate", target)
    print(out)
    print(err)
    assert code == 2, (code, out, err)
    assert out == "", out
finally:
    shutil.rmtree(work)
=== END AC cli-unknown-option ===

=== AC cli-min-size-invalid ===
Intent: A non-integer, zero, or fractional --min-size value is a usage error that writes nothing to standard output.

import os
import shutil
import tempfile

from drydock_go import cli_runner

work = tempfile.mkdtemp()
try:
    target = os.path.join(work, "tree")
    os.mkdir(target)
    for value in ["abc", "0", "1.5"]:
        code, out, err = cli_runner("--min-size", value, target)
        print(value, out, err)
        assert code == 2, (value, code, out, err)
        assert out == "", (value, out)
finally:
    shutil.rmtree(work)
=== END AC cli-min-size-invalid ===

=== AC cli-min-size-missing-value ===
Intent: An option that requires a value but receives none is a usage error that writes nothing to standard output.

import os
import shutil
import tempfile

from drydock_go import cli_runner

work = tempfile.mkdtemp()
try:
    target = os.path.join(work, "tree")
    os.mkdir(target)
    code, out, err = cli_runner(target, "--min-size")
    print(out)
    print(err)
    assert code == 2, (code, out, err)
    assert out == "", out
finally:
    shutil.rmtree(work)
=== END AC cli-min-size-missing-value ===

=== AC cli-valid-options-exit-zero ===
Intent: A valid --summary and --min-size combination before one existing directory exits 0.

import os
import shutil
import tempfile

from drydock_go import cli_runner

work = tempfile.mkdtemp()
try:
    target = os.path.join(work, "tree")
    os.mkdir(target)
    code, out, err = cli_runner("--summary", "--min-size", "20", target)
    print(out)
    print(err)
    assert code == 0, (code, out, err)
finally:
    shutil.rmtree(work)
=== END AC cli-valid-options-exit-zero ===

=== AC cli-missing-target ===
Intent: A directory path that does not exist is an operational failure that writes nothing to standard output and one line to standard error.

import os
import shutil
import tempfile

from drydock_go import cli_runner

work = tempfile.mkdtemp()
try:
    missing = os.path.join(work, "no-such-directory")
    code, out, err = cli_runner(missing)
    print(out)
    print(err)
    assert code == 1, (code, out, err)
    assert out == "", out
    assert len([line for line in err.splitlines() if line.strip()]) == 1, err
finally:
    shutil.rmtree(work)
=== END AC cli-missing-target ===

=== AC cli-regular-file-target ===
Intent: A regular file supplied as the target is an operational failure that writes nothing to standard output and one line to standard error.

import os
import shutil
import tempfile

from drydock_go import cli_runner

work = tempfile.mkdtemp()
try:
    plain = os.path.join(work, "plain.txt")
    with open(plain, "w") as handle:
        handle.write("x")
    code, out, err = cli_runner(plain)
    print(out)
    print(err)
    assert code == 1, (code, out, err)
    assert out == "", out
    assert len([line for line in err.splitlines() if line.strip()]) == 1, err
finally:
    shutil.rmtree(work)
=== END AC cli-regular-file-target ===

=== AC cli-relative-absolute-identical ===
Intent: A relative directory name and its absolute path produce the same exit status and standard output.
Requires: executable=go; scope=test

import os
import shutil
import subprocess
import tempfile

# Build from the application root so ./cmd/dupfind resolves; the working directory is not yet changed.
app_root = os.getcwd()
out_dir = tempfile.mkdtemp()
binary = os.path.join(out_dir, "dupfind")
build = subprocess.run(
    ["go", "build", "-o", binary, "./cmd/dupfind"],
    capture_output=True, text=True, cwd=app_root,
)
print(build.stderr)
assert build.returncode == 0, (build.returncode, build.stdout, build.stderr)
warm = subprocess.run([binary], capture_output=True, text=True, cwd=app_root)
assert warm.returncode == 2, (warm.returncode, warm.stdout, warm.stderr)

work = tempfile.mkdtemp()
try:
    target = os.path.join(work, "tree")
    os.mkdir(target)
    rel = subprocess.run([binary, "tree"], capture_output=True, text=True, cwd=work)
    print(rel.stderr)
    assert rel.returncode == 0, (rel.returncode, rel.stdout, rel.stderr)
    absolute = subprocess.run([binary, target], capture_output=True, text=True, cwd=work)
    print(absolute.stderr)
    assert absolute.returncode == 0, (absolute.returncode, absolute.stdout, absolute.stderr)
    assert rel.stdout == absolute.stdout, (rel.stdout, absolute.stdout)
finally:
    shutil.rmtree(work)
    shutil.rmtree(out_dir)
=== END AC cli-relative-absolute-identical ===

## User Acceptance

- None.

## Guardrails

- Usage and operational failures never write to standard output.
- `Run` never calls `os.Exit`; only `cmd/dupfind` exits the process.
- No option beyond `--summary` and `--min-size` is accepted.
- The CLI never modifies, creates, or deletes any file under the examined directory.
