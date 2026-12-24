# Evidence: Block 3 · Service (block-3)

- block type: block
- date: 2026-12-24
- resulting state: closed/verified
- story points (combined assembled cost): 6393
- execution id: 20261224.235552.451Z-ac0ceb82

## Stories built
- Walk the target directory recursively, including hidden entries, considering regular files only and never following or reporting symbolic links. (scan-walk) [story]

## Acceptance tooling authorization
- FEATURE-Scan.md#e9f1d88d-cfcb-5abc-88a8-c8f96597582b: executable=go; scope=test; authorization=existing Target environment
- FEATURE-Scan.md#67a0392f-9d1a-50b5-a389-cebf620c69fa: executable=go; scope=test; authorization=existing Target environment
- FEATURE-Scan.md#87737e8b-31d3-563e-a3e3-3a72bd771526: executable=go; scope=test; authorization=existing Target environment

## Stacked context
- stack: go_compact.md (SP 3628)
- compass: COMPASS.md (SP 963)
- implements: FEATURE-Scan.md (SP 1283)
- context: ARCHITECTURE_compact.md (SP 476)

## Build directory changes
- data/logs/test_2026-12-24_185626.log
- internal/scan/scan.go
- internal/scan/scan_test.go

## Pre-build acceptance observation
- RED: e9f1d88d-cfcb-5abc-88a8-c8f96597582b (FEATURE-Scan.md)
  intent: The scan visits dot-prefixed files and directories beneath the examined root.
  return code: 1
  error: native acceptance: execution-error
  stderr:
    DRYDOCK_NATIVE_RESULT={"status": "execution-error"}
    --- drydock: values at failure ---
      result = GoResult(passed=False, status='execution-error', return_code=1, stdout='{"ImportPath":"./internal/scan","Action":"build-output","Output":"# ./internal/scan\\n"}\n{"ImportPath":"./internal/scan","Action":"build-output","Output":"stat /home/barlo/projects/drydock/uat/DupFind/runs/20261224.234159/build/.drydock-candidates/6c0b5848-3103-4866-b896-a0c3bb8504a0/824ece37-bcf5-4d27-8774-cfb6498e9ed1/appli… (+502 chars)
    --- drydock: end values ---
    Traceback (most recent call last):
      File "e9f1d88d-cfcb-5abc-88a8-c8f96597582b.py", line 4, in <module>
        assert result.passed, (result.status, result.stdout, result.stderr)
               ^^^^^^^^^^^^^
    AssertionError: ('execution-error', '{"ImportPath":"./internal/scan","Action":"build-output","Output":"# ./internal/scan\\n"}\n{"ImportPath":"./internal/scan","Action":"build-output","Output":"stat /home/barlo/projects/drydock/uat/DupFind/runs/20261224.234159/build/.drydock-candidates/6c0b5848-3103-4866-b896-a0c3bb8504a0/824ece37-bcf5-4d27-8774-cfb6498e9ed1/application/internal/scan: directory not found\\n"}\n{"ImportPath":"./internal/scan","Action":"build-fail"}\n{"Time":"2026-12-24T18:55:50.867674662-05:00","Action":"start","Package":"./internal/scan"}\n{"Time":"2026-12-24T18:55:50.867714129-05:00","Action":"output","Package":"./internal/scan","Output":"FAIL\\t./internal/scan [setup failed]\\n"}\n{"Time":"2026-12-24T18:55:50.867720082-05:00","Action":"fail","Package":"./internal/scan","Elapsed":0,"FailedBuild":"./internal/scan"}\n', '')
- RED: 67a0392f-9d1a-50b5-a389-cebf620c69fa (FEATURE-Scan.md)
  intent: Symbolic links to files and to directories are neither followed nor reported by the scan.
  return code: 1
  error: native acceptance: execution-error
  stderr:
    DRYDOCK_NATIVE_RESULT={"status": "execution-error"}
    --- drydock: values at failure ---
      result = GoResult(passed=False, status='execution-error', return_code=1, stdout='{"ImportPath":"./internal/scan","Action":"build-output","Output":"# ./internal/scan\\n"}\n{"ImportPath":"./internal/scan","Action":"build-output","Output":"stat /home/barlo/projects/drydock/uat/DupFind/runs/20261224.234159/build/.drydock-candidates/6c0b5848-3103-4866-b896-a0c3bb8504a0/824ece37-bcf5-4d27-8774-cfb6498e9ed1/appli… (+501 chars)
    --- drydock: end values ---
    Traceback (most recent call last):
      File "67a0392f-9d1a-50b5-a389-cebf620c69fa.py", line 4, in <module>
        assert result.passed, (result.status, result.stdout, result.stderr)
               ^^^^^^^^^^^^^
    AssertionError: ('execution-error', '{"ImportPath":"./internal/scan","Action":"build-output","Output":"# ./internal/scan\\n"}\n{"ImportPath":"./internal/scan","Action":"build-output","Output":"stat /home/barlo/projects/drydock/uat/DupFind/runs/20261224.234159/build/.drydock-candidates/6c0b5848-3103-4866-b896-a0c3bb8504a0/824ece37-bcf5-4d27-8774-cfb6498e9ed1/application/internal/scan: directory not found\\n"}\n{"ImportPath":"./internal/scan","Action":"build-fail"}\n{"Time":"2026-12-24T18:55:51.093832614-05:00","Action":"start","Package":"./internal/scan"}\n{"Time":"2026-12-24T18:55:51.09387607-05:00","Action":"output","Package":"./internal/scan","Output":"FAIL\\t./internal/scan [setup failed]\\n"}\n{"Time":"2026-12-24T18:55:51.093882612-05:00","Action":"fail","Package":"./internal/scan","Elapsed":0,"FailedBuild":"./internal/scan"}\n', '')
- RED: 87737e8b-31d3-563e-a3e3-3a72bd771526 (FEATURE-Scan.md)
  intent: Returned paths are relative to the root, use forward slashes, and carry no leading dot-slash.
  return code: 1
  error: native acceptance: execution-error
  stderr:
    DRYDOCK_NATIVE_RESULT={"status": "execution-error"}
    --- drydock: values at failure ---
      result = GoResult(passed=False, status='execution-error', return_code=1, stdout='{"ImportPath":"./internal/scan","Action":"build-output","Output":"# ./internal/scan\\n"}\n{"ImportPath":"./internal/scan","Action":"build-output","Output":"stat /home/barlo/projects/drydock/uat/DupFind/runs/20261224.234159/build/.drydock-candidates/6c0b5848-3103-4866-b896-a0c3bb8504a0/824ece37-bcf5-4d27-8774-cfb6498e9ed1/appli… (+501 chars)
    --- drydock: end values ---
    Traceback (most recent call last):
      File "87737e8b-31d3-563e-a3e3-3a72bd771526.py", line 4, in <module>
        assert result.passed, (result.status, result.stdout, result.stderr)
               ^^^^^^^^^^^^^
    AssertionError: ('execution-error', '{"ImportPath":"./internal/scan","Action":"build-output","Output":"# ./internal/scan\\n"}\n{"ImportPath":"./internal/scan","Action":"build-output","Output":"stat /home/barlo/projects/drydock/uat/DupFind/runs/20261224.234159/build/.drydock-candidates/6c0b5848-3103-4866-b896-a0c3bb8504a0/824ece37-bcf5-4d27-8774-cfb6498e9ed1/application/internal/scan: directory not found\\n"}\n{"ImportPath":"./internal/scan","Action":"build-fail"}\n{"Time":"2026-12-24T18:55:51.398188649-05:00","Action":"start","Package":"./internal/scan"}\n{"Time":"2026-12-24T18:55:51.39823017-05:00","Action":"output","Package":"./internal/scan","Output":"FAIL\\t./internal/scan [setup failed]\\n"}\n{"Time":"2026-12-24T18:55:51.398236499-05:00","Action":"fail","Package":"./internal/scan","Elapsed":0,"FailedBuild":"./internal/scan"}\n', '')

## Post-build programmatic acceptance
- PASS: e9f1d88d-cfcb-5abc-88a8-c8f96597582b (FEATURE-Scan.md)
  intent: The scan visits dot-prefixed files and directories beneath the examined root.
  target interpreter: /home/barlo/projects/drydock/.venv/bin/python3
  provisioning: not required
  return code: 0
  stderr:
    DRYDOCK_NATIVE_RESULT={"status": "pass"}
- PASS: 67a0392f-9d1a-50b5-a389-cebf620c69fa (FEATURE-Scan.md)
  intent: Symbolic links to files and to directories are neither followed nor reported by the scan.
  target interpreter: /home/barlo/projects/drydock/.venv/bin/python3
  provisioning: not required
  return code: 0
  stderr:
    DRYDOCK_NATIVE_RESULT={"status": "pass"}
- PASS: 87737e8b-31d3-563e-a3e3-3a72bd771526 (FEATURE-Scan.md)
  intent: Returned paths are relative to the root, use forward slashes, and carry no leading dot-slash.
  target interpreter: /home/barlo/projects/drydock/.venv/bin/python3
  provisioning: not required
  return code: 0
  stderr:
    DRYDOCK_NATIVE_RESULT={"status": "pass"}

## Build summary
I'll start by checking what's already in the build directory.The module is `dupfind` (go 1.22, stdlib only) and `internal/scan` doesn't exist yet. I'll create the package per FEATURE-Scan.md, using `filepath.WalkDir` (which reads entry types without following links) and writing the tests beside it.Now the tests. Each one builds a real tree, calls the function, and checks the returned values against the expected ones.Next I'll run the formatter, vet, and the new tests with the race detector, then the project gate `sh bin/test.sh`.The gate passes. The `-race` run failed only because I had set `CGO_ENABLED=0`, so I'll rerun the scan tests verbosely with the race detector on.RESULT: SUCCESS

FILES CHANGED:
- internal/scan/scan.go
- internal/scan/scan_test.go

SUMMARY:
Implemented `internal/scan` per FEATURE-Scan.md. `RegularFiles(root, warn)` uses `filepath.WalkDir`, which reads each entry's type without following links, so symlinks (to files or directories) are never reported or descended into. Hidden entries are included. Only regular files are returned, with `Size` from metadata and contents never opened. `Path` is root-relative, slash-separated, and has no `./` prefix. Results are sorted by byte order. Per-entry problems (an unreadable directory, a failed stat) write one line to `warn` and the walk continues. An error is returned only when the root itself cannot be resolved, stat'd, or walked, or when it is not a directory. The root is resolved with `EvalSymlinks` first, since the CLI accepts a symlinked root directory. Only entries beneath it are subject to the no-follow rule.

Tests (`internal/scan/scan_test.go`) read back returned values and compare them to expectations:
- The three required names: `TestRegularFilesIncludesHiddenEntries`, `TestRegularFilesSkipsSymlinks`, `TestRegularFilesRelativeSlashPaths`.
- Extra coverage: empty directory, sizes and zero-byte files, byte-order sorting, missing root (error), root that is a file (error), unreadable subdirectory (warns and continues), nil `warn`, and the scan leaving the tree unmodified.

Checks run:
- `gofmt -l .`: no output.
- `go test -race -count=1 -v ./internal/scan/`: all 11 tests PASS, including the unreadable-directory test (it simulated the case rather than skipping).
- `go vet ./internal/scan/`: clean.
- `sh bin/test.sh`: exit 0. It ran `go vet ./...` and `go test ./...`, and all packages passed (cli, harness, scan).

Notes:
- `bin/test.sh` wrote a new log to `data/logs/` as part of its normal operation.
- I did not run `sources/run.sh`. COMPASS reserves it for the terminal story, and this block is `scan-walk`.
- Nothing was committed, and no protected paths were touched.

<blueprint-decisions>
[{"spec":"FEATURE-Scan.md","severity":"Low","subject":"Root that is a symbolic link","decision":"The root is resolved with filepath.EvalSymlinks before walking, because the CLI accepts a root given as a symlink to a directory and resolves it with os.Stat. The no-follow rule applies only to entries beneath the resolved root. The spec does not say how a symlinked root should behave."}]
</blueprint-decisions>
