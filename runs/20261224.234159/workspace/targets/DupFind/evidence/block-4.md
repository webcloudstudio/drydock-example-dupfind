# Evidence: Block 4 · Service (block-4)

- block type: block
- date: 2026-12-24
- resulting state: closed/verified
- story points (combined assembled cost): 6016
- execution id: 20261224.235639.731Z-6fa2c86c

## Stories built
- Exclude files smaller than the minimum size, so zero-byte files are never reported. (min-size-filter) [story]

## Acceptance tooling authorization
- FEATURE-MinSize.md#0446f672-3319-54ad-a28a-cc3dccd742ff: executable=go; scope=test; authorization=existing Target environment
- FEATURE-MinSize.md#5664a1e4-339e-584a-95bd-f3cf323b8ef6: executable=go; scope=test; authorization=existing Target environment

## Stacked context
- stack: go_compact.md (SP 3628)
- compass: COMPASS.md (SP 963)
- implements: FEATURE-MinSize.md (SP 904)
- context: ARCHITECTURE_compact.md (SP 476)

## Build directory changes
- data/logs/test_2026-12-24_185655.log
- internal/minsize/minsize.go
- internal/minsize/minsize_test.go

## Pre-build acceptance observation
- RED: 0446f672-3319-54ad-a28a-cc3dccd742ff (FEATURE-MinSize.md)
  intent: Files at least the minimum size are kept and smaller files are removed, with the threshold inclusive.
  return code: 1
  error: native acceptance: execution-error
  stderr:
    DRYDOCK_NATIVE_RESULT={"status": "execution-error"}
    --- drydock: values at failure ---
      result = GoResult(passed=False, status='execution-error', return_code=1, stdout='{"ImportPath":"./internal/minsize","Action":"build-output","Output":"# ./internal/minsize\\n"}\n{"ImportPath":"./internal/minsize","Action":"build-output","Output":"stat /home/barlo/projects/drydock/uat/DupFind/runs/20261224.234159/build/.drydock-candidates/6c0b5848-3103-4866-b896-a0c3bb8504a0/824ece37-bcf5-4d27-8774-cfb6498e9… (+532 chars)
    --- drydock: end values ---
    Traceback (most recent call last):
      File "0446f672-3319-54ad-a28a-cc3dccd742ff.py", line 4, in <module>
        assert result.passed, (result.status, result.stdout, result.stderr)
               ^^^^^^^^^^^^^
    AssertionError: ('execution-error', '{"ImportPath":"./internal/minsize","Action":"build-output","Output":"# ./internal/minsize\\n"}\n{"ImportPath":"./internal/minsize","Action":"build-output","Output":"stat /home/barlo/projects/drydock/uat/DupFind/runs/20261224.234159/build/.drydock-candidates/6c0b5848-3103-4866-b896-a0c3bb8504a0/824ece37-bcf5-4d27-8774-cfb6498e9ed1/application/internal/minsize: directory not found\\n"}\n{"ImportPath":"./internal/minsize","Action":"build-fail"}\n{"Time":"2026-12-24T18:56:37.801925851-05:00","Action":"start","Package":"./internal/minsize"}\n{"Time":"2026-12-24T18:56:37.801966742-05:00","Action":"output","Package":"./internal/minsize","Output":"FAIL\\t./internal/minsize [setup failed]\\n"}\n{"Time":"2026-12-24T18:56:37.801974584-05:00","Action":"fail","Package":"./internal/minsize","Elapsed":0,"FailedBuild":"./internal/minsize"}\n', '')
- RED: 5664a1e4-339e-584a-95bd-f3cf323b8ef6 (FEATURE-MinSize.md)
  intent: Zero-byte files are removed by the filter, so they never appear in any group.
  return code: 1
  error: native acceptance: execution-error
  stderr:
    DRYDOCK_NATIVE_RESULT={"status": "execution-error"}
    --- drydock: values at failure ---
      result = GoResult(passed=False, status='execution-error', return_code=1, stdout='{"ImportPath":"./internal/minsize","Action":"build-output","Output":"# ./internal/minsize\\n"}\n{"ImportPath":"./internal/minsize","Action":"build-output","Output":"stat /home/barlo/projects/drydock/uat/DupFind/runs/20261224.234159/build/.drydock-candidates/6c0b5848-3103-4866-b896-a0c3bb8504a0/824ece37-bcf5-4d27-8774-cfb6498e9… (+531 chars)
    --- drydock: end values ---
    Traceback (most recent call last):
      File "5664a1e4-339e-584a-95bd-f3cf323b8ef6.py", line 4, in <module>
        assert result.passed, (result.status, result.stdout, result.stderr)
               ^^^^^^^^^^^^^
    AssertionError: ('execution-error', '{"ImportPath":"./internal/minsize","Action":"build-output","Output":"# ./internal/minsize\\n"}\n{"ImportPath":"./internal/minsize","Action":"build-output","Output":"stat /home/barlo/projects/drydock/uat/DupFind/runs/20261224.234159/build/.drydock-candidates/6c0b5848-3103-4866-b896-a0c3bb8504a0/824ece37-bcf5-4d27-8774-cfb6498e9ed1/application/internal/minsize: directory not found\\n"}\n{"ImportPath":"./internal/minsize","Action":"build-fail"}\n{"Time":"2026-12-24T18:56:38.568160991-05:00","Action":"start","Package":"./internal/minsize"}\n{"Time":"2026-12-24T18:56:38.568225458-05:00","Action":"output","Package":"./internal/minsize","Output":"FAIL\\t./internal/minsize [setup failed]\\n"}\n{"Time":"2026-12-24T18:56:38.56823494-05:00","Action":"fail","Package":"./internal/minsize","Elapsed":0,"FailedBuild":"./internal/minsize"}\n', '')

## Post-build programmatic acceptance
- PASS: 0446f672-3319-54ad-a28a-cc3dccd742ff (FEATURE-MinSize.md)
  intent: Files at least the minimum size are kept and smaller files are removed, with the threshold inclusive.
  target interpreter: /home/barlo/projects/drydock/.venv/bin/python3
  provisioning: not required
  return code: 0
  stderr:
    DRYDOCK_NATIVE_RESULT={"status": "pass"}
- PASS: 5664a1e4-339e-584a-95bd-f3cf323b8ef6 (FEATURE-MinSize.md)
  intent: Zero-byte files are removed by the filter, so they never appear in any group.
  target interpreter: /home/barlo/projects/drydock/.venv/bin/python3
  provisioning: not required
  return code: 0
  stderr:
    DRYDOCK_NATIVE_RESULT={"status": "pass"}

## Build summary
The package spec is clear, so I'll write the `minsize` package and its two required tests.Block 4 is implemented: the `minsize` filter and its tests. The declared gate `sh bin/test.sh` exits 0.

**What I built**

- `internal/minsize/minsize.go`: `Filter(entries []scan.Entry, min int64) []scan.Entry`. It keeps an entry when `Size > 0 && Size >= min`, so the threshold is inclusive and zero-byte files are always dropped. Kept entries keep their input order, and the input slice is not modified.
- `internal/minsize/minsize_test.go`: the two tests named in the spec, `TestFilterKeepsAtLeastMinimum` and `TestFilterExcludesZeroByteFiles`, plus `TestFilterEmptyInput` and `TestFilterPreservesOrderAndInput` for the empty-input and no-mutation boundaries. All tests read the returned value back and compare it with `reflect.DeepEqual`.

**Verification run**

- `gofmt -l ./internal ./cmd`: no output.
- `go vet ./...`: clean.
- `go test -race -count=1 -v ./internal/minsize/`: all 4 tests PASS.
- `go test -count=1 ./...`: all packages pass.
- `sh bin/test.sh`: exit 0. It logged a new file under `data/logs/`.

**Not done**

- I did not run `sh sources/run.sh`. COMPASS says it runs once, as the terminal story. This block only adds the filter, not the CLI wiring that feeds it, so I left the terminal check for the block that wires the pipeline. If you want it run here, say so.
- The filter is not yet connected to the CLI. `cli.Run` still only validates arguments, so no zero-byte file can be reported end-to-end yet.

**Choices I made**

- `Filter` returns a fresh slice instead of filtering in place, so callers' data is never changed.
- Non-positive thresholds still drop zero-byte files. The CLI guarantees a positive minimum, so this only matters for direct callers.

**Git:** nothing was committed or staged. `internal/minsize/` is untracked.

RESULT: SUCCESS

FILES CHANGED:
- internal/minsize/minsize.go
- internal/minsize/minsize_test.go

SUMMARY:
Added `internal/minsize` with `Filter`, which keeps entries whose size is at least the inclusive minimum and always removes zero-byte entries, preserving input order without mutating input. Two spec-named tests plus two boundary tests were added. gofmt, go vet, `go test -race` on the package, full `go test ./...`, and `sh bin/test.sh` all pass. `sh sources/run.sh` was not run because it is the terminal story check, reserved for the final block.

BLOCKERS:
- None.
