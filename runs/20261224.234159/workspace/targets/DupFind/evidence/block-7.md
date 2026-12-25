# Evidence: Block 7 · Service (block-7)

- block type: block
- date: 2026-12-24
- resulting state: closed/verified
- story points (combined assembled cost): 12245
- execution id: 20261224.235844.845Z-44f765da

## Stories built
- Order duplicate groups by reclaimable bytes descending then digest ascending, and order paths within a group by byte value. (ordering) [story]
- Render paths relative to the target with forward slashes, no leading ./, and RFC 4180 CSV quoting. (path-csv-render) [story]
- Open examined files read-only and never create, modify, delete, or move any file under the target directory. (read-only-guarantee) [story]
- Emit the CSV summary with header groups,duplicate_files,reclaimable_bytes, totalling the same groups as the listing, and 0,0,0 when none. (summary-render) [story]

## Stacked context
- stack: go_compact.md (SP 3628)
- compass: COMPASS.md (SP 963)
- implements: FEATURE-Ordering.md (SP 904)
- context: ARCHITECTURE_compact.md (SP 476)
- implements: FEATURE-PathRendering.md (SP 917)
- implements: FEATURE-ReadOnly.md (SP 2190)
- implements: FEATURE-Summary.md (SP 2999)

## Build directory changes
- internal/cli/cli.go
- internal/cli/cli_test.go
- internal/cli/service.go
- internal/order/order.go
- internal/order/order_test.go
- internal/pathrender/pathrender.go
- internal/pathrender/pathrender_test.go
- internal/render/render.go
- internal/render/render_test.go

## Pre-build acceptance observation
- RED: 8a86c090-a682-546c-b368-1b589f2df9fe (FEATURE-PathRendering.md)
  intent: A file under the examined directory renders as a forward-slash path with no leading dot segment, and the result does not depend on whether the directory was given relatively or absolutely.
  return code: 1
  error: native acceptance: execution-error
  stdout:
    {"ImportPath":"./internal/pathrender","Action":"build-output","Output":"# ./internal/pathrender\n"}
    {"ImportPath":"./internal/pathrender","Action":"build-output","Output":"stat /home/barlo/projects/drydock/uat/DupFind/runs/20261224.234159/build/.drydock-candidates/6c0b5848-3103-4866-b896-a0c3bb8504a0/824ece37-bcf5-4d27-8774-cfb6498e9ed1/application/internal/pathrender: directory not found\n"}
    {"ImportPath":"./internal/pathrender","Action":"build-fail"}
    {"Time":"2026-12-24T18:58:25.727749582-05:00","Action":"start","Package":"./internal/pathrender"}
    {"Time":"2026-12-24T18:58:25.727788425-05:00","Action":"output","Package":"./internal/pathrender","Output":"FAIL\t./internal/pathrender [setup failed]\n"}
    {"Time":"2026-12-24T18:58:25.727796814-05:00","Action":"fail","Package":"./internal/pathrender","Elapsed":0,"FailedBuild":"./internal/pathrender"}
  stderr:
    DRYDOCK_NATIVE_RESULT={"status": "execution-error"}
    --- drydock: values at failure ---
      result = GoResult(passed=False, status='execution-error', return_code=1, stdout='{"ImportPath":"./internal/pathrender","Action":"build-output","Output":"# ./internal/pathrender\\n"}\n{"ImportPath":"./internal/pathrender","Action":"build-output","Output":"stat /home/barlo/projects/drydock/uat/DupFind/runs/20261224.234159/build/.drydock-candidates/6c0b5848-3103-4866-b896-a0c3bb8504a0/824ece37-bcf5-4d27-8774-… (+562 chars)
    --- drydock: end values ---
    Traceback (most recent call last):
      File "8a86c090-a682-546c-b368-1b589f2df9fe.py", line 6, in <module>
        assert result.passed, (result.status, result.stdout, result.stderr)
               ^^^^^^^^^^^^^
    AssertionError: ('execution-error', '{"ImportPath":"./internal/pathrender","Action":"build-output","Output":"# ./internal/pathrender\\n"}\n{"ImportPath":"./internal/pathrender","Action":"build-output","Output":"stat /home/barlo/projects/drydock/uat/DupFind/runs/20261224.234159/build/.drydock-candidates/6c0b5848-3103-4866-b896-a0c3bb8504a0/824ece37-bcf5-4d27-8774-cfb6498e9ed1/application/internal/pathrender: directory not found\\n"}\n{"ImportPath":"./internal/pathrender","Action":"build-fail"}\n{"Time":"2026-12-24T18:58:25.727749582-05:00","Action":"start","Package":"./internal/pathrender"}\n{"Time":"2026-12-24T18:58:25.727788425-05:00","Action":"output","Package":"./internal/pathrender","Output":"FAIL\\t./internal/pathrender [setup failed]\\n"}\n{"Time":"2026-12-24T18:58:25.727796814-05:00","Action":"fail","Package":"./internal/pathrender","Elapsed":0,"FailedBuild":"./internal/pathrender"}\n', '')
- RED: adb91739-92c2-5476-b6dc-039ebcf9d8a6 (FEATURE-PathRendering.md)
  intent: Rendering a file with a relative root and with the root's absolute form produces the same path string.
  return code: 1
  error: native acceptance: execution-error
  stdout:
    {"ImportPath":"./internal/pathrender","Action":"build-output","Output":"# ./internal/pathrender\n"}
    {"ImportPath":"./internal/pathrender","Action":"build-output","Output":"stat /home/barlo/projects/drydock/uat/DupFind/runs/20261224.234159/build/.drydock-candidates/6c0b5848-3103-4866-b896-a0c3bb8504a0/824ece37-bcf5-4d27-8774-cfb6498e9ed1/application/internal/pathrender: directory not found\n"}
    {"ImportPath":"./internal/pathrender","Action":"build-fail"}
    {"Time":"2026-12-24T18:58:26.029351861-05:00","Action":"start","Package":"./internal/pathrender"}
    {"Time":"2026-12-24T18:58:26.029386085-05:00","Action":"output","Package":"./internal/pathrender","Output":"FAIL\t./internal/pathrender [setup failed]\n"}
    {"Time":"2026-12-24T18:58:26.029391088-05:00","Action":"fail","Package":"./internal/pathrender","Elapsed":0,"FailedBuild":"./internal/pathrender"}
  stderr:
    DRYDOCK_NATIVE_RESULT={"status": "execution-error"}
    --- drydock: values at failure ---
      result = GoResult(passed=False, status='execution-error', return_code=1, stdout='{"ImportPath":"./internal/pathrender","Action":"build-output","Output":"# ./internal/pathrender\\n"}\n{"ImportPath":"./internal/pathrender","Action":"build-output","Output":"stat /home/barlo/projects/drydock/uat/DupFind/runs/20261224.234159/build/.drydock-candidates/6c0b5848-3103-4866-b896-a0c3bb8504a0/824ece37-bcf5-4d27-8774-… (+562 chars)
    --- drydock: end values ---
    Traceback (most recent call last):
      File "adb91739-92c2-5476-b6dc-039ebcf9d8a6.py", line 6, in <module>
        assert result.passed, (result.status, result.stdout, result.stderr)
               ^^^^^^^^^^^^^
    AssertionError: ('execution-error', '{"ImportPath":"./internal/pathrender","Action":"build-output","Output":"# ./internal/pathrender\\n"}\n{"ImportPath":"./internal/pathrender","Action":"build-output","Output":"stat /home/barlo/projects/drydock/uat/DupFind/runs/20261224.234159/build/.drydock-candidates/6c0b5848-3103-4866-b896-a0c3bb8504a0/824ece37-bcf5-4d27-8774-cfb6498e9ed1/application/internal/pathrender: directory not found\\n"}\n{"ImportPath":"./internal/pathrender","Action":"build-fail"}\n{"Time":"2026-12-24T18:58:26.029351861-05:00","Action":"start","Package":"./internal/pathrender"}\n{"Time":"2026-12-24T18:58:26.029386085-05:00","Action":"output","Package":"./internal/pathrender","Output":"FAIL\\t./internal/pathrender [setup failed]\\n"}\n{"Time":"2026-12-24T18:58:26.029391088-05:00","Action":"fail","Package":"./internal/pathrender","Elapsed":0,"FailedBuild":"./internal/pathrender"}\n', '')
- RED: 94122757-e75a-5c64-b7b5-5d837f92c269 (FEATURE-Summary.md)
  intent: With --summary, the output has the summary header and one data row whose totals match the duplicate groups derived from the fixture files.
  return code: 1
  stderr:
    --- drydock: values at failure ---
      rows = []
      HEADER = ['groups', 'duplicate_files', 'reclaimable_bytes']
    --- drydock: end values ---
    Traceback (most recent call last):
      File "94122757-e75a-5c64-b7b5-5d837f92c269.py", line 57, in <module>
        assert rows[0] == HEADER, rows
               ~~~~^^^
    IndexError: list index out of range
- RED: f5206613-a43e-5a23-88cb-8821c360c93b (FEATURE-Summary.md)
  intent: The summary totals equal the totals of the listing produced for the same directory, and both equal the totals derived from the fixture files.
  return code: 1
  stderr:
    --- drydock: values at failure ---
      expected = (2, 3, 29)
      out = ''
    --- drydock: end values ---
    Traceback (most recent call last):
      File "f5206613-a43e-5a23-88cb-8821c360c93b.py", line 70, in <module>
        assert listing_totals(out) == expected, (out, expected)
               ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^
    AssertionError: ('', (2, 3, 29))
- RED: baa58cad-e305-580f-bab3-2258665b74ed (FEATURE-Summary.md)
  intent: With --summary over a directory whose files share no content, the header is written and the single data row reports zero groups, zero duplicate files, and zero reclaimable bytes.
  return code: 1
  stderr:
    --- drydock: values at failure ---
      rows = []
      HEADER = ['groups', 'duplicate_files', 'reclaimable_bytes']
    --- drydock: end values ---
    Traceback (most recent call last):
      File "baa58cad-e305-580f-bab3-2258665b74ed.py", line 55, in <module>
        assert rows[0] == HEADER, rows
               ~~~~^^^
    IndexError: list index out of range
- RED: e7b79263-5432-53a2-b62c-c7b9e4f1c44e (FEATURE-Ordering.md)
  intent: Groups appear in descending reclaimable bytes, with equal reclaimable bytes ordered by ascending digest, and their numbers run from 1 in that sequence.
  return code: 1
  error: native acceptance: execution-error
  stdout:
    {"ImportPath":"./internal/order","Action":"build-output","Output":"# ./internal/order\n"}
    {"ImportPath":"./internal/order","Action":"build-output","Output":"stat /home/barlo/projects/drydock/uat/DupFind/runs/20261224.234159/build/.drydock-candidates/6c0b5848-3103-4866-b896-a0c3bb8504a0/824ece37-bcf5-4d27-8774-cfb6498e9ed1/application/internal/order: directory not found\n"}
    {"ImportPath":"./internal/order","Action":"build-fail"}
    {"Time":"2026-12-24T18:58:31.621460534-05:00","Action":"start","Package":"./internal/order"}
    {"Time":"2026-12-24T18:58:31.621531862-05:00","Action":"output","Package":"./internal/order","Output":"FAIL\t./internal/order [setup failed]\n"}
    {"Time":"2026-12-24T18:58:31.621549174-05:00","Action":"fail","Package":"./internal/order","Elapsed":0,"FailedBuild":"./internal/order"}
  stderr:
    DRYDOCK_NATIVE_RESULT={"status": "execution-error"}
    --- drydock: values at failure ---
      result = GoResult(passed=False, status='execution-error', return_code=1, stdout='{"ImportPath":"./internal/order","Action":"build-output","Output":"# ./internal/order\\n"}\n{"ImportPath":"./internal/order","Action":"build-output","Output":"stat /home/barlo/projects/drydock/uat/DupFind/runs/20261224.234159/build/.drydock-candidates/6c0b5848-3103-4866-b896-a0c3bb8504a0/824ece37-bcf5-4d27-8774-cfb6498e9ed1/ap… (+512 chars)
    --- drydock: end values ---
    Traceback (most recent call last):
      File "e7b79263-5432-53a2-b62c-c7b9e4f1c44e.py", line 6, in <module>
        assert result.passed, (result.status, result.stdout, result.stderr)
               ^^^^^^^^^^^^^
    AssertionError: ('execution-error', '{"ImportPath":"./internal/order","Action":"build-output","Output":"# ./internal/order\\n"}\n{"ImportPath":"./internal/order","Action":"build-output","Output":"stat /home/barlo/projects/drydock/uat/DupFind/runs/20261224.234159/build/.drydock-candidates/6c0b5848-3103-4866-b896-a0c3bb8504a0/824ece37-bcf5-4d27-8774-cfb6498e9ed1/application/internal/order: directory not found\\n"}\n{"ImportPath":"./internal/order","Action":"build-fail"}\n{"Time":"2026-12-24T18:58:31.621460534-05:00","Action":"start","Package":"./internal/order"}\n{"Time":"2026-12-24T18:58:31.621531862-05:00","Action":"output","Package":"./internal/order","Output":"FAIL\\t./internal/order [setup failed]\\n"}\n{"Time":"2026-12-24T18:58:31.621549174-05:00","Action":"fail","Package":"./internal/order","Elapsed":0,"FailedBuild":"./internal/order"}\n', '')
- RED: 63b8f788-f72d-591d-a2a7-c4d09ccbb285 (FEATURE-Ordering.md)
  intent: Paths within each group are in ascending byte order of their relative path strings, including names that differ only in punctuation.
  return code: 1
  error: native acceptance: execution-error
  stdout:
    {"ImportPath":"./internal/order","Action":"build-output","Output":"# ./internal/order\n"}
    {"ImportPath":"./internal/order","Action":"build-output","Output":"stat /home/barlo/projects/drydock/uat/DupFind/runs/20261224.234159/build/.drydock-candidates/6c0b5848-3103-4866-b896-a0c3bb8504a0/824ece37-bcf5-4d27-8774-cfb6498e9ed1/application/internal/order: directory not found\n"}
    {"ImportPath":"./internal/order","Action":"build-fail"}
    {"Time":"2026-12-24T18:58:31.920170971-05:00","Action":"start","Package":"./internal/order"}
    {"Time":"2026-12-24T18:58:31.920285131-05:00","Action":"output","Package":"./internal/order","Output":"FAIL\t./internal/order [setup failed]\n"}
    {"Time":"2026-12-24T18:58:31.920319189-05:00","Action":"fail","Package":"./internal/order","Elapsed":0,"FailedBuild":"./internal/order"}
  stderr:
    DRYDOCK_NATIVE_RESULT={"status": "execution-error"}
    --- drydock: values at failure ---
      result = GoResult(passed=False, status='execution-error', return_code=1, stdout='{"ImportPath":"./internal/order","Action":"build-output","Output":"# ./internal/order\\n"}\n{"ImportPath":"./internal/order","Action":"build-output","Output":"stat /home/barlo/projects/drydock/uat/DupFind/runs/20261224.234159/build/.drydock-candidates/6c0b5848-3103-4866-b896-a0c3bb8504a0/824ece37-bcf5-4d27-8774-cfb6498e9ed1/ap… (+512 chars)
    --- drydock: end values ---
    Traceback (most recent call last):
      File "63b8f788-f72d-591d-a2a7-c4d09ccbb285.py", line 6, in <module>
        assert result.passed, (result.status, result.stdout, result.stderr)
               ^^^^^^^^^^^^^
    AssertionError: ('execution-error', '{"ImportPath":"./internal/order","Action":"build-output","Output":"# ./internal/order\\n"}\n{"ImportPath":"./internal/order","Action":"build-output","Output":"stat /home/barlo/projects/drydock/uat/DupFind/runs/20261224.234159/build/.drydock-candidates/6c0b5848-3103-4866-b896-a0c3bb8504a0/824ece37-bcf5-4d27-8774-cfb6498e9ed1/application/internal/order: directory not found\\n"}\n{"ImportPath":"./internal/order","Action":"build-fail"}\n{"Time":"2026-12-24T18:58:31.920170971-05:00","Action":"start","Package":"./internal/order"}\n{"Time":"2026-12-24T18:58:31.920285131-05:00","Action":"output","Package":"./internal/order","Output":"FAIL\\t./internal/order [setup failed]\\n"}\n{"Time":"2026-12-24T18:58:31.920319189-05:00","Action":"fail","Package":"./internal/order","Elapsed":0,"FailedBuild":"./internal/order"}\n', '')
- GREEN (prepassed): bb3e3db6-11cc-58c2-9ebb-1d4ab41de818 (FEATURE-ReadOnly.md)
  intent: A listing run over a directory with duplicate files leaves every file's bytes, mode, and modification time and every directory's entries and modification time unchanged.
  return code: 0
- GREEN (prepassed): 3c0d57ce-eafc-5c5a-a008-5b6f257ef963 (FEATURE-ReadOnly.md)
  intent: A summary run over a directory whose files and directories are read-only leaves the tree unchanged and still completes successfully.
  return code: 0

## Post-build programmatic acceptance
- PASS: 8a86c090-a682-546c-b368-1b589f2df9fe (FEATURE-PathRendering.md)
  intent: A file under the examined directory renders as a forward-slash path with no leading dot segment, and the result does not depend on whether the directory was given relatively or absolutely.
  target interpreter: /home/barlo/projects/drydock/.venv/bin/python3
  provisioning: not required
  return code: 0
  stdout:
    {"Time":"2026-12-24T19:00:28.473200471-05:00","Action":"start","Package":"dupfind/internal/pathrender"}
    {"Time":"2026-12-24T19:00:28.474543694-05:00","Action":"run","Package":"dupfind/internal/pathrender","Test":"TestRelativeForwardSlashNoDotPrefix"}
    {"Time":"2026-12-24T19:00:28.474575779-05:00","Action":"output","Package":"dupfind/internal/pathrender","Test":"TestRelativeForwardSlashNoDotPrefix","Output":"=== RUN   TestRelativeForwardSlashNoDotPrefix\n"}
    {"Time":"2026-12-24T19:00:28.474840952-05:00","Action":"output","Package":"dupfind/internal/pathrender","Test":"TestRelativeForwardSlashNoDotPrefix","Output":"--- PASS: TestRelativeForwardSlashNoDotPrefix (0.00s)\n"}
    {"Time":"2026-12-24T19:00:28.474852735-05:00","Action":"pass","Package":"dupfind/internal/pathrender","Test":"TestRelativeForwardSlashNoDotPrefix","Elapsed":0}
    {"Time":"2026-12-24T19:00:28.474855522-05:00","Action":"output","Package":"dupfind/internal/pathrender","Output":"PASS\n"}
    {"Time":"2026-12-24T19:00:28.475021621-05:00","Action":"output","Package":"dupfind/internal/pathrender","Output":"ok  \tdupfind/internal/pathrender\t0.002s\n"}
    {"Time":"2026-12-24T19:00:28.475040025-05:00","Action":"pass","Package":"dupfind/internal/pathrender","Elapsed":0.002}
  stderr:
    DRYDOCK_NATIVE_RESULT={"status": "pass"}
- PASS: adb91739-92c2-5476-b6dc-039ebcf9d8a6 (FEATURE-PathRendering.md)
  intent: Rendering a file with a relative root and with the root's absolute form produces the same path string.
  target interpreter: /home/barlo/projects/drydock/.venv/bin/python3
  provisioning: not required
  return code: 0
  stdout:
    {"Time":"2026-12-24T19:00:28.836247074-05:00","Action":"start","Package":"dupfind/internal/pathrender"}
    {"Time":"2026-12-24T19:00:28.837372987-05:00","Action":"run","Package":"dupfind/internal/pathrender","Test":"TestRelativeAndAbsoluteRootsAgree"}
    {"Time":"2026-12-24T19:00:28.837393005-05:00","Action":"output","Package":"dupfind/internal/pathrender","Test":"TestRelativeAndAbsoluteRootsAgree","Output":"=== RUN   TestRelativeAndAbsoluteRootsAgree\n"}
    {"Time":"2026-12-24T19:00:28.837711839-05:00","Action":"output","Package":"dupfind/internal/pathrender","Test":"TestRelativeAndAbsoluteRootsAgree","Output":"--- PASS: TestRelativeAndAbsoluteRootsAgree (0.00s)\n"}
    {"Time":"2026-12-24T19:00:28.837724072-05:00","Action":"pass","Package":"dupfind/internal/pathrender","Test":"TestRelativeAndAbsoluteRootsAgree","Elapsed":0}
    {"Time":"2026-12-24T19:00:28.837727139-05:00","Action":"output","Package":"dupfind/internal/pathrender","Output":"PASS\n"}
    {"Time":"2026-12-24T19:00:28.837974151-05:00","Action":"output","Package":"dupfind/internal/pathrender","Output":"ok  \tdupfind/internal/pathrender\t0.002s\n"}
    {"Time":"2026-12-24T19:00:28.837996949-05:00","Action":"pass","Package":"dupfind/internal/pathrender","Elapsed":0.002}
  stderr:
    DRYDOCK_NATIVE_RESULT={"status": "pass"}
- PASS: 94122757-e75a-5c64-b7b5-5d837f92c269 (FEATURE-Summary.md)
  intent: With --summary, the output has the summary header and one data row whose totals match the duplicate groups derived from the fixture files.
  target interpreter: /home/barlo/projects/drydock/.venv/bin/python3
  provisioning: not required
  return code: 0
  stdout:
    groups,duplicate_files,reclaimable_bytes
    2,3,29
- PASS: f5206613-a43e-5a23-88cb-8821c360c93b (FEATURE-Summary.md)
  intent: The summary totals equal the totals of the listing produced for the same directory, and both equal the totals derived from the fixture files.
  target interpreter: /home/barlo/projects/drydock/.venv/bin/python3
  provisioning: not required
  return code: 0
  stdout:
    group,size,sha256,path
    1,11,00b1f8966f3ba01de971b6bd584887473cae1b3f58ec044e7358ca7dac8a33ac,a/one.txt
    1,11,00b1f8966f3ba01de971b6bd584887473cae1b3f58ec044e7358ca7dac8a33ac,b/two.txt
    1,11,00b1f8966f3ba01de971b6bd584887473cae1b3f58ec044e7358ca7dac8a33ac,c/three.txt
    2,7,5f6121bc06e18e209920d57d2f16b17cc82dfc2ade1d375d6951b99c65d1b89d,sub/y.bin
    2,7,5f6121bc06e18e209920d57d2f16b17cc82dfc2ade1d375d6951b99c65d1b89d,x.bin
    
    groups,duplicate_files,reclaimable_bytes
    2,3,29
- PASS: baa58cad-e305-580f-bab3-2258665b74ed (FEATURE-Summary.md)
  intent: With --summary over a directory whose files share no content, the header is written and the single data row reports zero groups, zero duplicate files, and zero reclaimable bytes.
  target interpreter: /home/barlo/projects/drydock/.venv/bin/python3
  provisioning: not required
  return code: 0
  stdout:
    groups,duplicate_files,reclaimable_bytes
    0,0,0
- PASS: e7b79263-5432-53a2-b62c-c7b9e4f1c44e (FEATURE-Ordering.md)
  intent: Groups appear in descending reclaimable bytes, with equal reclaimable bytes ordered by ascending digest, and their numbers run from 1 in that sequence.
  target interpreter: /home/barlo/projects/drydock/.venv/bin/python3
  provisioning: not required
  return code: 0
  stdout:
    {"Time":"2026-12-24T19:00:30.534636783-05:00","Action":"start","Package":"dupfind/internal/order"}
    {"Time":"2026-12-24T19:00:30.535730688-05:00","Action":"run","Package":"dupfind/internal/order","Test":"TestSortByReclaimableThenDigest"}
    {"Time":"2026-12-24T19:00:30.535761003-05:00","Action":"output","Package":"dupfind/internal/order","Test":"TestSortByReclaimableThenDigest","Output":"=== RUN   TestSortByReclaimableThenDigest\n"}
    {"Time":"2026-12-24T19:00:30.5357682-05:00","Action":"output","Package":"dupfind/internal/order","Test":"TestSortByReclaimableThenDigest","Output":"--- PASS: TestSortByReclaimableThenDigest (0.00s)\n"}
    {"Time":"2026-12-24T19:00:30.535769726-05:00","Action":"pass","Package":"dupfind/internal/order","Test":"TestSortByReclaimableThenDigest","Elapsed":0}
    {"Time":"2026-12-24T19:00:30.535772119-05:00","Action":"output","Package":"dupfind/internal/order","Output":"PASS\n"}
    {"Time":"2026-12-24T19:00:30.535947645-05:00","Action":"output","Package":"dupfind/internal/order","Output":"ok  \tdupfind/internal/order\t0.001s\n"}
    {"Time":"2026-12-24T19:00:30.535967022-05:00","Action":"pass","Package":"dupfind/internal/order","Elapsed":0.001}
  stderr:
    DRYDOCK_NATIVE_RESULT={"status": "pass"}
- PASS: 63b8f788-f72d-591d-a2a7-c4d09ccbb285 (FEATURE-Ordering.md)
  intent: Paths within each group are in ascending byte order of their relative path strings, including names that differ only in punctuation.
  target interpreter: /home/barlo/projects/drydock/.venv/bin/python3
  provisioning: not required
  return code: 0
  stdout:
    {"Time":"2026-12-24T19:00:30.888056348-05:00","Action":"start","Package":"dupfind/internal/order"}
    {"Time":"2026-12-24T19:00:30.889197815-05:00","Action":"run","Package":"dupfind/internal/order","Test":"TestSortPathsByteOrder"}
    {"Time":"2026-12-24T19:00:30.88921562-05:00","Action":"output","Package":"dupfind/internal/order","Test":"TestSortPathsByteOrder","Output":"=== RUN   TestSortPathsByteOrder\n"}
    {"Time":"2026-12-24T19:00:30.889232769-05:00","Action":"output","Package":"dupfind/internal/order","Test":"TestSortPathsByteOrder","Output":"--- PASS: TestSortPathsByteOrder (0.00s)\n"}
    {"Time":"2026-12-24T19:00:30.889235051-05:00","Action":"pass","Package":"dupfind/internal/order","Test":"TestSortPathsByteOrder","Elapsed":0}
    {"Time":"2026-12-24T19:00:30.889237448-05:00","Action":"output","Package":"dupfind/internal/order","Output":"PASS\n"}
    {"Time":"2026-12-24T19:00:30.889427881-05:00","Action":"output","Package":"dupfind/internal/order","Output":"ok  \tdupfind/internal/order\t0.001s\n"}
    {"Time":"2026-12-24T19:00:30.889448822-05:00","Action":"pass","Package":"dupfind/internal/order","Elapsed":0.001}
  stderr:
    DRYDOCK_NATIVE_RESULT={"status": "pass"}
- PASS: bb3e3db6-11cc-58c2-9ebb-1d4ab41de818 (FEATURE-ReadOnly.md)
  intent: A listing run over a directory with duplicate files leaves every file's bytes, mode, and modification time and every directory's entries and modification time unchanged.
  target interpreter: /home/barlo/projects/drydock/.venv/bin/python3
  provisioning: not required
  return code: 0
  stdout:
    group,size,sha256,path
    1,17,8a3c67892f82af22b58377b8e85bb41899053788d3aa3b81d2e6b4580e917c29,a/report.txt
    1,17,8a3c67892f82af22b58377b8e85bb41899053788d3aa3b81d2e6b4580e917c29,b/report-copy.txt
- PASS: 3c0d57ce-eafc-5c5a-a008-5b6f257ef963 (FEATURE-ReadOnly.md)
  intent: A summary run over a directory whose files and directories are read-only leaves the tree unchanged and still completes successfully.
  target interpreter: /home/barlo/projects/drydock/.venv/bin/python3
  provisioning: not required
  return code: 0
  stdout:
    groups,duplicate_files,reclaimable_bytes
    1,1,17

## Build summary
I'll start by inspecting the build directory to see what already exists.The CLI currently validates arguments and prints nothing, so the pipeline isn't wired yet. Next I'll read the rest of the grader, the remaining packages, and the earlier logs.The grader expects a header row even when there are no groups, and the summary arithmetic matches the spec. Before I write anything, I need to check the harness test and the rest of the CLI test file, since one existing test asserts that stdout stays empty.I have what I need. The plan:

- **`internal/order`**: `Sort` per FEATURE-Ordering.md (reclaimable bytes descending, digest ascending, byte-ordered paths, 1-based numbers).
- **`internal/pathrender`**: `Relative` per FEATURE-PathRendering.md.
- **`internal/render`**: listing and summary CSV via `encoding/csv`, with the header always written.
- **`internal/cli`**: wire scan → minsize → readable → group → order → render. The existing test `TestRunValidInvocationWritesNothingToStdout` asserts the stdout is empty "until downstream stories supply output", which this block supersedes, so I'll update that one test.

Writing the new packages first.Now I'll wire the pipeline into the CLI. The `Run` doc comment and the body change; the pipeline goes in a new file.Now the one existing test that conflicts with the new behaviour. I need to read it before editing.I wrote a bad test in that edit. `TestRunListingReportsDuplicateGroupRows` has a made-up digest and a `_ = want` placeholder, and the tree comparison uses `fmt` without importing it. I'll replace the duplicate-row test with one that parses the CSV and checks the real SHA-256, and fix the comparison.Next, the unit tests for the three new packages. The two acceptance-named tests (`TestSortByReclaimableThenDigest`, `TestSortPathsByteOrder`, `TestRelativeForwardSlashNoDotPrefix`, `TestRelativeAndAbsoluteRootsAgree`) are included under their exact names.The pathrender test calls an undefined `chdir` helper. I'll define it in the test file.Now formatting, vet, and the full test suite, using the same commands the project gate runs.Everything is green: gofmt clean, vet and build pass, and all packages pass under `-race`. Next I'll run the staged grader, which is read-only for this step.All 15 grader checks pass. One last check that only the intended files changed.RESULT: SUCCESS

FILES CHANGED:
- internal/order/order.go
- internal/order/order_test.go
- internal/pathrender/pathrender.go
- internal/pathrender/pathrender_test.go
- internal/render/render.go
- internal/render/render_test.go
- internal/cli/service.go
- internal/cli/cli.go
- internal/cli/cli_test.go

SUMMARY:
The CLI now runs the full pipeline: scan → minsize → readable → group → order → render. It writes the listing (`group,size,sha256,path`, header always present) or the summary (`groups,duplicate_files,reclaimable_bytes`, with `0,0,0` when empty) as CSV to stdout.

- **Ordering (`internal/order`):** groups are sorted by reclaimable bytes descending, then digest ascending. They are numbered from 1, and paths within each group are sorted by byte value. This implements `Sort` from FEATURE-Ordering.md.
- **Path rendering (`internal/pathrender`):** `Relative` returns forward-slash paths with no `./` prefix, and relative and absolute roots give the same result. This implements FEATURE-PathRendering.md.
- **CSV and summary (`internal/render`):** output goes through `encoding/csv`, so RFC 4180 quoting applies. Summary totals come from the same groups as the listing.
- **Read-only:** files are only opened for reading. I added a tree-unchanged test in `internal/cli`.

Verification I ran:
- `gofmt -l .`: no output.
- `go vet ./...` and `go build ./...`: pass.
- `go test -race -count=1 ./...`: all packages pass, including the new tests named in the acceptance specs.
- `sh sources/run.sh`: 15 passed, 0 failed, exit 0.

Not run: the Python acceptance criteria. They call `drydock_go`, which isn't available in this environment. I covered the same behaviour with Go tests instead.

Choices and one existing test change:
- `TestRunValidInvocationWritesNothingToStdout` asserted empty stdout "until downstream stories supply output". This block is that downstream output, so I replaced it with `TestRunEmptyTreeSummaryIsHeaderAndZeroRow`, which checks the exact summary bytes.
- Summary and listing both return exit 1 if writing to stdout fails. That's my choice, since the spec doesn't cover it.

<blueprint-decisions>
[{"spec":"FEATURE-Summary.md","severity":"Low","subject":"Existing CLI test superseded by summary output","decision":"TestRunValidInvocationWritesNothingToStdout asserted empty stdout until downstream stories supply output. This block supplies it, so I replaced the test with one asserting the exact header and 0,0,0 row for an empty tree. Is that acceptable?"}]
</blueprint-decisions>
