# Evidence: Block 6 · Service (block-6)

- block type: block
- date: 2026-12-24
- resulting state: closed/verified
- story points (combined assembled cost): 6281
- execution id: 20261224.235742.374Z-8d7b8bc3

## Stories built
- Group candidate files by size, read only files that share a size, and group them by SHA-256 digest into duplicate groups. (size-hash-grouping) [story]

## Stacked context
- stack: go_compact.md (SP 3628)
- compass: COMPASS.md (SP 963)
- implements: FEATURE-Grouping.md (SP 1163)
- context: ARCHITECTURE_compact.md (SP 476)

## Build directory changes
- internal/group/group.go
- internal/group/group_test.go

## Pre-build acceptance observation
- RED: c3f0837a-baa6-5719-96da-994c0f9e5662 (FEATURE-Grouping.md)
  intent: Only files that share a size and an identical digest appear together in a group, and a file matching no other file is absent from every group.
  return code: 1
  error: native acceptance: execution-error
  stdout:
    {"ImportPath":"./internal/group","Action":"build-output","Output":"# ./internal/group\n"}
    {"ImportPath":"./internal/group","Action":"build-output","Output":"stat /home/barlo/projects/drydock/uat/DupFind/runs/20261224.234159/build/.drydock-candidates/6c0b5848-3103-4866-b896-a0c3bb8504a0/824ece37-bcf5-4d27-8774-cfb6498e9ed1/application/internal/group: directory not found\n"}
    {"ImportPath":"./internal/group","Action":"build-fail"}
    {"Time":"2026-12-24T18:57:40.982233777-05:00","Action":"start","Package":"./internal/group"}
    {"Time":"2026-12-24T18:57:40.982270212-05:00","Action":"output","Package":"./internal/group","Output":"FAIL\t./internal/group [setup failed]\n"}
    {"Time":"2026-12-24T18:57:40.982276106-05:00","Action":"fail","Package":"./internal/group","Elapsed":0,"FailedBuild":"./internal/group"}
  stderr:
    DRYDOCK_NATIVE_RESULT={"status": "execution-error"}
    --- drydock: values at failure ---
      result = GoResult(passed=False, status='execution-error', return_code=1, stdout='{"ImportPath":"./internal/group","Action":"build-output","Output":"# ./internal/group\\n"}\n{"ImportPath":"./internal/group","Action":"build-output","Output":"stat /home/barlo/projects/drydock/uat/DupFind/runs/20261224.234159/build/.drydock-candidates/6c0b5848-3103-4866-b896-a0c3bb8504a0/824ece37-bcf5-4d27-8774-cfb6498e9ed1/ap… (+512 chars)
    --- drydock: end values ---
    Traceback (most recent call last):
      File "c3f0837a-baa6-5719-96da-994c0f9e5662.py", line 6, in <module>
        assert result.passed, (result.status, result.stdout, result.stderr)
               ^^^^^^^^^^^^^
    AssertionError: ('execution-error', '{"ImportPath":"./internal/group","Action":"build-output","Output":"# ./internal/group\\n"}\n{"ImportPath":"./internal/group","Action":"build-output","Output":"stat /home/barlo/projects/drydock/uat/DupFind/runs/20261224.234159/build/.drydock-candidates/6c0b5848-3103-4866-b896-a0c3bb8504a0/824ece37-bcf5-4d27-8774-cfb6498e9ed1/application/internal/group: directory not found\\n"}\n{"ImportPath":"./internal/group","Action":"build-fail"}\n{"Time":"2026-12-24T18:57:40.982233777-05:00","Action":"start","Package":"./internal/group"}\n{"Time":"2026-12-24T18:57:40.982270212-05:00","Action":"output","Package":"./internal/group","Output":"FAIL\\t./internal/group [setup failed]\\n"}\n{"Time":"2026-12-24T18:57:40.982276106-05:00","Action":"fail","Package":"./internal/group","Elapsed":0,"FailedBuild":"./internal/group"}\n', '')
- RED: feed2b73-ab88-50ea-b3bf-1fd6d811c13a (FEATURE-Grouping.md)
  intent: A candidate whose size no other candidate shares is never passed to the hasher, so its contents are never read.
  return code: 1
  error: native acceptance: execution-error
  stdout:
    {"ImportPath":"./internal/group","Action":"build-output","Output":"# ./internal/group\n"}
    {"ImportPath":"./internal/group","Action":"build-output","Output":"stat /home/barlo/projects/drydock/uat/DupFind/runs/20261224.234159/build/.drydock-candidates/6c0b5848-3103-4866-b896-a0c3bb8504a0/824ece37-bcf5-4d27-8774-cfb6498e9ed1/application/internal/group: directory not found\n"}
    {"ImportPath":"./internal/group","Action":"build-fail"}
    {"Time":"2026-12-24T18:57:41.4128332-05:00","Action":"start","Package":"./internal/group"}
    {"Time":"2026-12-24T18:57:41.412869283-05:00","Action":"output","Package":"./internal/group","Output":"FAIL\t./internal/group [setup failed]\n"}
    {"Time":"2026-12-24T18:57:41.412875379-05:00","Action":"fail","Package":"./internal/group","Elapsed":0,"FailedBuild":"./internal/group"}
  stderr:
    DRYDOCK_NATIVE_RESULT={"status": "execution-error"}
    --- drydock: values at failure ---
      result = GoResult(passed=False, status='execution-error', return_code=1, stdout='{"ImportPath":"./internal/group","Action":"build-output","Output":"# ./internal/group\\n"}\n{"ImportPath":"./internal/group","Action":"build-output","Output":"stat /home/barlo/projects/drydock/uat/DupFind/runs/20261224.234159/build/.drydock-candidates/6c0b5848-3103-4866-b896-a0c3bb8504a0/824ece37-bcf5-4d27-8774-cfb6498e9ed1/ap… (+510 chars)
    --- drydock: end values ---
    Traceback (most recent call last):
      File "feed2b73-ab88-50ea-b3bf-1fd6d811c13a.py", line 6, in <module>
        assert result.passed, (result.status, result.stdout, result.stderr)
               ^^^^^^^^^^^^^
    AssertionError: ('execution-error', '{"ImportPath":"./internal/group","Action":"build-output","Output":"# ./internal/group\\n"}\n{"ImportPath":"./internal/group","Action":"build-output","Output":"stat /home/barlo/projects/drydock/uat/DupFind/runs/20261224.234159/build/.drydock-candidates/6c0b5848-3103-4866-b896-a0c3bb8504a0/824ece37-bcf5-4d27-8774-cfb6498e9ed1/application/internal/group: directory not found\\n"}\n{"ImportPath":"./internal/group","Action":"build-fail"}\n{"Time":"2026-12-24T18:57:41.4128332-05:00","Action":"start","Package":"./internal/group"}\n{"Time":"2026-12-24T18:57:41.412869283-05:00","Action":"output","Package":"./internal/group","Output":"FAIL\\t./internal/group [setup failed]\\n"}\n{"Time":"2026-12-24T18:57:41.412875379-05:00","Action":"fail","Package":"./internal/group","Elapsed":0,"FailedBuild":"./internal/group"}\n', '')

## Post-build programmatic acceptance
- PASS: c3f0837a-baa6-5719-96da-994c0f9e5662 (FEATURE-Grouping.md)
  intent: Only files that share a size and an identical digest appear together in a group, and a file matching no other file is absent from every group.
  target interpreter: /home/barlo/projects/drydock/.venv/bin/python3
  provisioning: not required
  return code: 0
  stdout:
    {"Time":"2026-12-24T18:58:24.539463178-05:00","Action":"start","Package":"dupfind/internal/group"}
    {"Time":"2026-12-24T18:58:24.540808618-05:00","Action":"run","Package":"dupfind/internal/group","Test":"TestDuplicatesRequireSameSizeAndDigest"}
    {"Time":"2026-12-24T18:58:24.540838869-05:00","Action":"output","Package":"dupfind/internal/group","Test":"TestDuplicatesRequireSameSizeAndDigest","Output":"=== RUN   TestDuplicatesRequireSameSizeAndDigest\n"}
    {"Time":"2026-12-24T18:58:24.541330349-05:00","Action":"output","Package":"dupfind/internal/group","Test":"TestDuplicatesRequireSameSizeAndDigest","Output":"--- PASS: TestDuplicatesRequireSameSizeAndDigest (0.00s)\n"}
    {"Time":"2026-12-24T18:58:24.541340219-05:00","Action":"pass","Package":"dupfind/internal/group","Test":"TestDuplicatesRequireSameSizeAndDigest","Elapsed":0}
    {"Time":"2026-12-24T18:58:24.541344978-05:00","Action":"output","Package":"dupfind/internal/group","Output":"PASS\n"}
    {"Time":"2026-12-24T18:58:24.541527944-05:00","Action":"output","Package":"dupfind/internal/group","Output":"ok  \tdupfind/internal/group\t0.002s\n"}
    {"Time":"2026-12-24T18:58:24.541542622-05:00","Action":"pass","Package":"dupfind/internal/group","Elapsed":0.002}
  stderr:
    DRYDOCK_NATIVE_RESULT={"status": "pass"}
- PASS: feed2b73-ab88-50ea-b3bf-1fd6d811c13a (FEATURE-Grouping.md)
  intent: A candidate whose size no other candidate shares is never passed to the hasher, so its contents are never read.
  target interpreter: /home/barlo/projects/drydock/.venv/bin/python3
  provisioning: not required
  return code: 0
  stdout:
    {"Time":"2026-12-24T18:58:25.038974631-05:00","Action":"start","Package":"dupfind/internal/group"}
    {"Time":"2026-12-24T18:58:25.039919732-05:00","Action":"run","Package":"dupfind/internal/group","Test":"TestUniqueSizeIsNeverHashed"}
    {"Time":"2026-12-24T18:58:25.039950621-05:00","Action":"output","Package":"dupfind/internal/group","Test":"TestUniqueSizeIsNeverHashed","Output":"=== RUN   TestUniqueSizeIsNeverHashed\n"}
    {"Time":"2026-12-24T18:58:25.040496105-05:00","Action":"output","Package":"dupfind/internal/group","Test":"TestUniqueSizeIsNeverHashed","Output":"--- PASS: TestUniqueSizeIsNeverHashed (0.00s)\n"}
    {"Time":"2026-12-24T18:58:25.040507402-05:00","Action":"pass","Package":"dupfind/internal/group","Test":"TestUniqueSizeIsNeverHashed","Elapsed":0}
    {"Time":"2026-12-24T18:58:25.04051167-05:00","Action":"output","Package":"dupfind/internal/group","Output":"PASS\n"}
    {"Time":"2026-12-24T18:58:25.040841045-05:00","Action":"output","Package":"dupfind/internal/group","Output":"ok  \tdupfind/internal/group\t0.002s\n"}
    {"Time":"2026-12-24T18:58:25.040872832-05:00","Action":"pass","Package":"dupfind/internal/group","Elapsed":0.002}
  stderr:
    DRYDOCK_NATIVE_RESULT={"status": "pass"}

## Build summary
I'll start by inspecting the build directory and the existing files.The spec depends on `readable.Candidate`, so I need to read that package and the test harness before writing `internal/group`.The `readable.Candidate` type matches the spec. `cli.go` is not part of this block, so I'll implement only `internal/group`: the package code, a test file that covers the two declared acceptance tests, and extra tests for the edge cases.Next, the tests. The two declared acceptance tests come first, then edge-case tests. The oracle is the digest computed independently with `crypto/sha256` and the group structure read back from the return value.Now I'll run the gofmt, vet, and test checks on the new package, and the existing packages too, to confirm nothing else broke.The `internal/group` package is in place and its tests pass.

Both declared acceptance tests are present and pass: `TestDuplicatesRequireSameSizeAndDigest` and `TestUniqueSizeIsNeverHashed`. The full project suite is also green.

Checks I ran, all in the build directory:
- `gofmt -l ./internal/group`: no output, so formatting is clean.
- `go vet ./...`: clean.
- `go test -race -count=1 -v ./internal/group`: 15 tests, all PASS.
- `go test -count=1 ./...`: every package passes.

The package groups candidates by `Size`, hashes only sizes shared by two or more files, and keeps digests shared by two or more files. Files are opened read-only, and the test oracle computes digests independently with `crypto/sha256`.

<blueprint-decisions>
[{"spec":"FEATURE-Grouping.md","severity":"Low","subject":"Hasher failure handling in Duplicates","decision":"The Duplicates signature has no diagnostic writer, and the spec does not say what happens when the hasher returns an error. I left a file whose hash fails out of every group, so a group forms only from files that hashed successfully. The readable feature already filters unreadable files upstream, so this path should be rare. Is silent exclusion acceptable, or should a warning be surfaced through the interface on replan?"}]
</blueprint-decisions>

FILES CHANGED:
- internal/group/group.go
- internal/group/group_test.go

I did not run `git add` or `git commit`.

RESULT: SUCCESS

FILES CHANGED:
- internal/group/group.go
- internal/group/group_test.go

SUMMARY:
Implemented `internal/group` per FEATURE-Grouping.md: `Hasher`, `Group`, `SHA256File` (crypto/sha256 and encoding/hex, read-only), and `Duplicates(cs []readable.Candidate, hash Hasher) []Group`. Duplicates partition by size, skip unique sizes without hashing, group by digest within each size bucket, and keep groups of two or more. Output is ordered by size then digest, with paths in input order. The 15 tests include both declared acceptance tests and cover empty and single inputs, multiple groups, input-order paths, hash-failure exclusion, unchanged files, and determinism. gofmt, go vet, go test -race, and go test ./... all pass.

BLOCKERS:
- None.
