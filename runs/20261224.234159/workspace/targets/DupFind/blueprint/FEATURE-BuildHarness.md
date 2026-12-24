---
drydock_blueprint_id: a3b02fe7-dfe3-4916-9098-ada4dd5e8fb3
drydock_core_id: a3b02fe7-dfe3-4916-9098-ada4dd5e8fb3
---
# FEATURE: Build Harness

| Field       | Value |
|-------------|-------|
| Version     | 20261224 V1 |
| Description | Provides the POSIX `bin/test.sh` gate that runs `go vet ./...` and `go test ./...` and the automated test suite for each rule, output form, and exit code. |
| Depends On  | ARCHITECTURE.md |
| Provides    | bin/test.sh |
| Phase       | 1 |

## Purpose

Supplies the single project gate for every behavioral story. The gate runs against real temporary
directories and never against fixtures that stand in for the application.

## Behavior

1. `bin/test.sh` is POSIX `sh`. It begins with `set -eu` and changes to the application root, which
   is the parent of its own directory, before running anything.
2. It runs `go vet ./...`, then `go test ./...`. It exits `0` only when both succeed, and any other
   status otherwise.
3. Each feature story writes the automated tests for the rules it implements, in its own package,
   using `t.TempDir()` for real directories. This story creates the runner and the harness-level
   test that confirms `bin/test.sh` returns non-zero when `go vet` fails.
4. The script does not reference `sources/run.sh`. The grader is run only by the terminal
   verification story.

## Required Test Names

- `TestHarnessRunnerExitsNonZeroOnVetFailure` in `internal/harness`, asserting that a copy of the
  script run against a module with a vet error returns a non-zero status.

## Programmatic Acceptance

=== AC harness-script-syntax ===
Intent: The harness script is valid POSIX shell syntax and is present in the application.
Requires: executable=sh; scope=test

import subprocess

assert __import__("os").path.isfile("bin/test.sh")
result = subprocess.run(["sh", "-n", "bin/test.sh"], capture_output=True, text=True)
print(result.stdout)
print(result.stderr)
assert result.returncode == 0
=== END AC harness-script-syntax ===

=== AC harness-gate-passes ===
Intent: The project gate runs go vet and the automated test suite over the finished application and reports success when both pass.
Requires: executable=go; scope=test
Requires: executable=sh; scope=test

import subprocess

result = subprocess.run(
    ["sh", "bin/test.sh"], capture_output=True, text=True, env={**__import__("os").environ},
)
print(result.stdout)
print(result.stderr)
assert result.returncode == 0
=== END AC harness-gate-passes ===

=== AC harness-vet-failure-detected ===
Intent: The harness runner reports failure when go vet reports an error in the module it checks.
Requires: executable=go; scope=test

from drydock_go import run_test

result = run_test("./internal/harness", "TestHarnessRunnerExitsNonZeroOnVetFailure")
assert result.passed, (result.status, result.stdout, result.stderr)
=== END AC harness-vet-failure-detected ===

## User Acceptance

- None.

## Guardrails

- `bin/test.sh` never modifies, deletes, or writes files under the examined directory.
- `bin/test.sh` never runs `sources/run.sh`.
- The harness never uses a vendored toolchain; it invokes the `go` found on the path.
