---
drydock_blueprint_id: cdc4f1b8-7e36-4ab4-9820-2b309876a67c
drydock_core_id: cdc4f1b8-7e36-4ab4-9820-2b309876a67c
---
# FEATURE: Verification

| Field       | Value |
|-------------|-------|
| Version     | 20261224 V1 |
| Description | Terminal verification that the supplied grader passes on the finished application. |

## Purpose

This is the terminal verification story. It runs after every other story. It runs the supplied
grader `sources/run.sh` from the application root, which is the sole acceptance verdict for
conformance, and it runs the application's own test script `bin/test.sh`.

## Programmatic Acceptance

=== AC verify-grader-passes ===
Intent: The finished application passes every check of the supplied grader when the grader is run from the application root.
Suite: full

import subprocess
import sys

result = subprocess.run(["sh", "sources/run.sh"], capture_output=True, text=True)
print(result.stdout)
print(result.stderr, file=sys.stderr)
assert result.returncode == 0, result.returncode
=== END AC verify-grader-passes ===

=== AC verify-test-script-passes ===
Intent: The application's own test script runs go vet and the automated test suite and both pass.

import subprocess
import sys

result = subprocess.run(["sh", "bin/test.sh"], capture_output=True, text=True)
print(result.stdout)
print(result.stderr, file=sys.stderr)
assert result.returncode == 0, result.returncode
=== END AC verify-test-script-passes ===

## User Acceptance

- None.

## Guardrails

- The supplied grader `sources/run.sh` is the sole acceptance verdict and is never modified, replaced, or regenerated.
- No check in this story replaces the grader's exit status with a substring of its output.
