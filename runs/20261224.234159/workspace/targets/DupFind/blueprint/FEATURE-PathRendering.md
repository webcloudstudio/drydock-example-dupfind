---
drydock_blueprint_id: 05e23dc8-4a8d-411f-b531-aea51ec58622
drydock_core_id: 05e23dc8-4a8d-411f-b531-aea51ec58622
---
# FEATURE: Relative Path Rendering

| Field       | Value |
|-------------|-------|
| Version     | 20261224 V1 |
| Description | Renders each examined file's path relative to the examined directory with forward slashes and no leading `./`. |

## Purpose

Every path in the output must name the file relative to the directory given on the command line, in the same form whether that directory was given as a relative or an absolute name.

## Behavior

- Given the examined directory root and a file path under it, return the path relative to root.
- Use `/` as the separator on every platform, with no leading `./` and no leading `/`.
- The result for a relative root and the result for its absolute form are identical.
- CSV quoting is not performed here. The listing writes the path through `encoding/csv`, which applies RFC 4180 quoting to any field containing a comma, a double quote, or a newline.

## Interface

Package `internal/pathrender`:

```go
// Relative returns the path of abs relative to root, using forward slashes and no leading "./".
func Relative(root, abs string) (string, error)
```

## Programmatic Acceptance

=== AC pathrender-form ===
Intent: A file under the examined directory renders as a forward-slash path with no leading dot segment, and the result does not depend on whether the directory was given relatively or absolutely.

from drydock_go import run_test

result = run_test("./internal/pathrender", "TestRelativeForwardSlashNoDotPrefix")
print(result.stdout)
print(result.stderr)
assert result.passed, (result.status, result.stdout, result.stderr)
=== END AC pathrender-form ===

=== AC pathrender-relative-absolute ===
Intent: Rendering a file with a relative root and with the root's absolute form produces the same path string.

from drydock_go import run_test

result = run_test("./internal/pathrender", "TestRelativeAndAbsoluteRootsAgree")
print(result.stdout)
print(result.stderr)
assert result.passed, (result.status, result.stdout, result.stderr)
=== END AC pathrender-relative-absolute ===

## User Acceptance

- None.

## Guardrails

- Standard library only; use `path/filepath` and `filepath.ToSlash`.
- Never write any file under the examined directory.
- Do not read `sources/run.sh` and do not hardcode any path or total.
