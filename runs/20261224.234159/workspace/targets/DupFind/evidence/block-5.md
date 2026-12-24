# Evidence: Block 5 · Service (block-5)

- block type: block
- date: 2026-12-24
- resulting state: closed/verified
- story points (combined assembled cost): 6189
- execution id: 20261224.235704.211Z-ed976173

## Stories built
- Skip unreadable files before hashing with one stderr warning line, without changing the exit code. (unreadable-skip) [story]

## Stacked context
- stack: go_compact.md (SP 3628)
- compass: COMPASS.md (SP 963)
- implements: FEATURE-Unreadable.md (SP 1069)
- context: ARCHITECTURE_compact.md (SP 476)

## Build directory changes
- data/logs/test_2026-12-24_185732.log
- internal/readable/readable.go
- internal/readable/readable_test.go

## Pre-build acceptance observation
- RED: b0ac045a-f416-56cc-8d63-c90648d1b93d (FEATURE-Unreadable.md)
  intent: A candidate whose path cannot be opened is absent from the returned set, and every readable candidate is returned in its original order.
  return code: 1
  error: native acceptance: execution-error
  stdout:
    {"ImportPath":"./internal/readable","Action":"build-output","Output":"# ./internal/readable\n"}
    {"ImportPath":"./internal/readable","Action":"build-output","Output":"stat /home/barlo/projects/drydock/uat/DupFind/runs/20261224.234159/build/.drydock-candidates/6c0b5848-3103-4866-b896-a0c3bb8504a0/824ece37-bcf5-4d27-8774-cfb6498e9ed1/application/internal/readable: directory not found\n"}
    {"ImportPath":"./internal/readable","Action":"build-fail"}
    {"Time":"2026-12-24T18:57:03.140310095-05:00","Action":"start","Package":"./internal/readable"}
    {"Time":"2026-12-24T18:57:03.14034767-05:00","Action":"output","Package":"./internal/readable","Output":"FAIL\t./internal/readable [setup failed]\n"}
    {"Time":"2026-12-24T18:57:03.140360447-05:00","Action":"fail","Package":"./internal/readable","Elapsed":0,"FailedBuild":"./internal/readable"}
  stderr:
    DRYDOCK_NATIVE_RESULT={"status": "execution-error"}
    --- drydock: values at failure ---
      result = GoResult(passed=False, status='execution-error', return_code=1, stdout='{"ImportPath":"./internal/readable","Action":"build-output","Output":"# ./internal/readable\\n"}\n{"ImportPath":"./internal/readable","Action":"build-output","Output":"stat /home/barlo/projects/drydock/uat/DupFind/runs/20261224.234159/build/.drydock-candidates/6c0b5848-3103-4866-b896-a0c3bb8504a0/824ece37-bcf5-4d27-8774-cfb649… (+541 chars)
    --- drydock: end values ---
    Traceback (most recent call last):
      File "b0ac045a-f416-56cc-8d63-c90648d1b93d.py", line 6, in <module>
        assert result.passed, (result.status, result.stdout, result.stderr)
               ^^^^^^^^^^^^^
    AssertionError: ('execution-error', '{"ImportPath":"./internal/readable","Action":"build-output","Output":"# ./internal/readable\\n"}\n{"ImportPath":"./internal/readable","Action":"build-output","Output":"stat /home/barlo/projects/drydock/uat/DupFind/runs/20261224.234159/build/.drydock-candidates/6c0b5848-3103-4866-b896-a0c3bb8504a0/824ece37-bcf5-4d27-8774-cfb6498e9ed1/application/internal/readable: directory not found\\n"}\n{"ImportPath":"./internal/readable","Action":"build-fail"}\n{"Time":"2026-12-24T18:57:03.140310095-05:00","Action":"start","Package":"./internal/readable"}\n{"Time":"2026-12-24T18:57:03.14034767-05:00","Action":"output","Package":"./internal/readable","Output":"FAIL\\t./internal/readable [setup failed]\\n"}\n{"Time":"2026-12-24T18:57:03.140360447-05:00","Action":"fail","Package":"./internal/readable","Elapsed":0,"FailedBuild":"./internal/readable"}\n', '')
- RED: 6e6f9605-e25b-5b94-9b0b-a247154e5bb7 (FEATURE-Unreadable.md)
  intent: Each unreadable candidate produces exactly one warning line on the warning writer, and a candidate that is readable produces none.
  return code: 1
  error: native acceptance: execution-error
  stdout:
    {"ImportPath":"./internal/readable","Action":"build-output","Output":"# ./internal/readable\n"}
    {"ImportPath":"./internal/readable","Action":"build-output","Output":"stat /home/barlo/projects/drydock/uat/DupFind/runs/20261224.234159/build/.drydock-candidates/6c0b5848-3103-4866-b896-a0c3bb8504a0/824ece37-bcf5-4d27-8774-cfb6498e9ed1/application/internal/readable: directory not found\n"}
    {"ImportPath":"./internal/readable","Action":"build-fail"}
    {"Time":"2026-12-24T18:57:03.501707154-05:00","Action":"start","Package":"./internal/readable"}
    {"Time":"2026-12-24T18:57:03.501749495-05:00","Action":"output","Package":"./internal/readable","Output":"FAIL\t./internal/readable [setup failed]\n"}
    {"Time":"2026-12-24T18:57:03.501757332-05:00","Action":"fail","Package":"./internal/readable","Elapsed":0,"FailedBuild":"./internal/readable"}
  stderr:
    DRYDOCK_NATIVE_RESULT={"status": "execution-error"}
    --- drydock: values at failure ---
      result = GoResult(passed=False, status='execution-error', return_code=1, stdout='{"ImportPath":"./internal/readable","Action":"build-output","Output":"# ./internal/readable\\n"}\n{"ImportPath":"./internal/readable","Action":"build-output","Output":"stat /home/barlo/projects/drydock/uat/DupFind/runs/20261224.234159/build/.drydock-candidates/6c0b5848-3103-4866-b896-a0c3bb8504a0/824ece37-bcf5-4d27-8774-cfb649… (+542 chars)
    --- drydock: end values ---
    Traceback (most recent call last):
      File "6e6f9605-e25b-5b94-9b0b-a247154e5bb7.py", line 6, in <module>
        assert result.passed, (result.status, result.stdout, result.stderr)
               ^^^^^^^^^^^^^
    AssertionError: ('execution-error', '{"ImportPath":"./internal/readable","Action":"build-output","Output":"# ./internal/readable\\n"}\n{"ImportPath":"./internal/readable","Action":"build-output","Output":"stat /home/barlo/projects/drydock/uat/DupFind/runs/20261224.234159/build/.drydock-candidates/6c0b5848-3103-4866-b896-a0c3bb8504a0/824ece37-bcf5-4d27-8774-cfb6498e9ed1/application/internal/readable: directory not found\\n"}\n{"ImportPath":"./internal/readable","Action":"build-fail"}\n{"Time":"2026-12-24T18:57:03.501707154-05:00","Action":"start","Package":"./internal/readable"}\n{"Time":"2026-12-24T18:57:03.501749495-05:00","Action":"output","Package":"./internal/readable","Output":"FAIL\\t./internal/readable [setup failed]\\n"}\n{"Time":"2026-12-24T18:57:03.501757332-05:00","Action":"fail","Package":"./internal/readable","Elapsed":0,"FailedBuild":"./internal/readable"}\n', '')

## Post-build programmatic acceptance
- PASS: b0ac045a-f416-56cc-8d63-c90648d1b93d (FEATURE-Unreadable.md)
  intent: A candidate whose path cannot be opened is absent from the returned set, and every readable candidate is returned in its original order.
  target interpreter: /home/barlo/projects/drydock/.venv/bin/python3
  provisioning: not required
  return code: 0
  stdout:
    {"Time":"2026-12-24T18:57:39.636969449-05:00","Action":"start","Package":"dupfind/internal/readable"}
    {"Time":"2026-12-24T18:57:39.63811409-05:00","Action":"run","Package":"dupfind/internal/readable","Test":"TestFilterExcludesUnreadable"}
    {"Time":"2026-12-24T18:57:39.638142451-05:00","Action":"output","Package":"dupfind/internal/readable","Test":"TestFilterExcludesUnreadable","Output":"=== RUN   TestFilterExcludesUnreadable\n"}
    {"Time":"2026-12-24T18:57:39.638619657-05:00","Action":"output","Package":"dupfind/internal/readable","Test":"TestFilterExcludesUnreadable","Output":"--- PASS: TestFilterExcludesUnreadable (0.00s)\n"}
    {"Time":"2026-12-24T18:57:39.638693284-05:00","Action":"pass","Package":"dupfind/internal/readable","Test":"TestFilterExcludesUnreadable","Elapsed":0}
    {"Time":"2026-12-24T18:57:39.638700041-05:00","Action":"output","Package":"dupfind/internal/readable","Output":"PASS\n"}
    {"Time":"2026-12-24T18:57:39.638794311-05:00","Action":"output","Package":"dupfind/internal/readable","Output":"ok  \tdupfind/internal/readable\t0.002s\n"}
    {"Time":"2026-12-24T18:57:39.638803144-05:00","Action":"pass","Package":"dupfind/internal/readable","Elapsed":0.002}
  stderr:
    DRYDOCK_NATIVE_RESULT={"status": "pass"}
- PASS: 6e6f9605-e25b-5b94-9b0b-a247154e5bb7 (FEATURE-Unreadable.md)
  intent: Each unreadable candidate produces exactly one warning line on the warning writer, and a candidate that is readable produces none.
  target interpreter: /home/barlo/projects/drydock/.venv/bin/python3
  provisioning: not required
  return code: 0
  stdout:
    {"Time":"2026-12-24T18:57:40.202521141-05:00","Action":"start","Package":"dupfind/internal/readable"}
    {"Time":"2026-12-24T18:57:40.203677597-05:00","Action":"run","Package":"dupfind/internal/readable","Test":"TestFilterWritesOneWarningPerUnreadable"}
    {"Time":"2026-12-24T18:57:40.203716244-05:00","Action":"output","Package":"dupfind/internal/readable","Test":"TestFilterWritesOneWarningPerUnreadable","Output":"=== RUN   TestFilterWritesOneWarningPerUnreadable\n"}
    {"Time":"2026-12-24T18:57:40.204629444-05:00","Action":"output","Package":"dupfind/internal/readable","Test":"TestFilterWritesOneWarningPerUnreadable","Output":"--- PASS: TestFilterWritesOneWarningPerUnreadable (0.00s)\n"}
    {"Time":"2026-12-24T18:57:40.2046739-05:00","Action":"pass","Package":"dupfind/internal/readable","Test":"TestFilterWritesOneWarningPerUnreadable","Elapsed":0}
    {"Time":"2026-12-24T18:57:40.204697151-05:00","Action":"output","Package":"dupfind/internal/readable","Output":"PASS\n"}
    {"Time":"2026-12-24T18:57:40.206198821-05:00","Action":"output","Package":"dupfind/internal/readable","Output":"ok  \tdupfind/internal/readable\t0.003s\n"}
    {"Time":"2026-12-24T18:57:40.206262676-05:00","Action":"pass","Package":"dupfind/internal/readable","Elapsed":0.004}
  stderr:
    DRYDOCK_NATIVE_RESULT={"status": "pass"}

## Build summary
The spec is clear and self-contained: a new `internal/readable` package with `Filter`, plus the two named acceptance tests. I'll write the implementation and tests, then run the gate.Now the tests. The two named acceptance tests come first, with extra boundary cases beside them.Targeted and full Go gates pass. The COMPASS verification protocol names `sh bin/test.sh`, so I'll run that too.Implemented the unreadable-file exclusion as specified in `FEATURE-Unreadable.md`, in a new package `internal/readable`. Both declared acceptance tests pass, along with the project gate.

**What I built**
- `internal/readable/readable.go`: `Candidate` type and `Filter(cs, warn) []Candidate`. Each candidate is opened read-only and given a one-byte read. An open error, or a read error other than `io.EOF`, marks it unreadable. Unreadable candidates are dropped and write one newline-terminated line to `warn`. Readable candidates keep their input order, and the input slice is not modified.
- `internal/readable/readable_test.go`: the two declared tests, `TestFilterExcludesUnreadable` and `TestFilterWritesOneWarningPerUnreadable`, plus tests for empty input, an empty readable file, a directory (open succeeds, read fails), order and input preservation, a nil warning writer, and files left unchanged. Each test reads back the returned set or the warning output, not just a status.

**Verification**
- `gofmt -l internal/readable`: no output.
- `go vet ./...`: clean.
- `go test -race -count=1 -v ./internal/readable`: all 8 tests pass.
- `go test -count=1 ./...`: all packages pass.
- `sh bin/test.sh`: exit 0.
- Not run: `sh sources/run.sh`. It is the terminal story and is meant to run last. It also depends on the unreadable filter being wired into the scan → group flow, which this block does not do.

**Choices I made**
- The package is `internal/readable`, following the feature spec. `ARCHITECTURE_compact.md` lists unreadable exclusion under `internal/group`, so the two documents disagree. I followed the feature spec, which is the authoritative one for this step.
- I did not wire `Filter` into `cli` or `group`. The spec says it runs between minsize and grouping, but no wiring was specified for this block. Connecting it is a follow-on step.
- A nil warning writer is treated as "discard", matching `scan.RegularFiles`.

**FILES CHANGED**
- internal/readable/readable.go
- internal/readable/readable_test.go

RESULT: SUCCESS

FILES CHANGED:
- internal/readable/readable.go
- internal/readable/readable_test.go

SUMMARY:
Added `internal/readable.Filter`, which drops candidates that fail an open or a one-byte read (other than EOF) and writes one stderr-style warning line per dropped candidate. It never changes the exit code and never hashes or modifies files. Declared acceptance tests `TestFilterExcludesUnreadable` and `TestFilterWritesOneWarningPerUnreadable` pass, alongside additional boundary tests. `go vet`, `go test ./...`, and `sh bin/test.sh` all pass. The filter is not yet wired into the CLI or group flow.
