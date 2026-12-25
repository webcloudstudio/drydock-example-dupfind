# Evidence: Block 9 · Feature (block-9)

- block type: block
- date: 2026-12-24
- resulting state: closed/verified
- story points (combined assembled cost): 6930
- execution id: -

## Stories built
- Terminal verification that the supplied grader sh sources/run.sh passes on the finished application. (verify-full) [story]

## Stacked context
- stack: go_compact.md (SP 3628)
- compass: COMPASS.md (SP 963)
- implements: VERIFICATION.md (SP 653)
- stack: common_compact.md (SP 1653)

## Pre-build acceptance observation
- GREEN (prepassed): cd360d93-747c-5253-8ed3-0436ab68847a (VERIFICATION.md)
  intent: The finished application passes every check of the supplied grader when the grader is run from the application root.
  return code: 0
  stdout:
    PASS A1: dupfind tree
    PASS A2: dupfind /tmp/tmp.axLQ8CIxPv/tree
    PASS B1: dupfind --summary tree
    PASS C1: dupfind --min-size 20 tree
    PASS C2: dupfind --summary --min-size 20 tree
    PASS C3: dupfind --min-size 200 tree
    PASS D1: dupfind tree/unique
    PASS D2: dupfind --summary tree/empty
    PASS E1: dupfind tree/no-such-directory
    PASS E2: dupfind tree/env.bak
    PASS U1: dupfind 
    PASS U2: dupfind tree tree/a
    PASS U3: dupfind --min-size abc tree
    PASS U4: dupfind --min-size 0 tree
    PASS U5: dupfind --frobnicate tree
    DupFind: 15 passed, 0 failed (of 15)
- GREEN (prepassed): b98237f9-cc1a-58c8-bc1e-c94561935a67 (VERIFICATION.md)
  intent: The application's own test script runs go vet and the automated test suite and both pass.
  return code: 0
  stdout:
    timestamp: 2026-12-24 19:00:38
    arguments: 
    working directory: /home/barlo/projects/drydock/uat/DupFind/runs/20261224.234159/build/.drydock-candidates/6c0b5848-3103-4866-b896-a0c3bb8504a0/824ece37-bcf5-4d27-8774-cfb6498e9ed1/application
    + go vet ./...
    PASS: go vet ./...
    + go test ./...
    ?   	dupfind/cmd/dupfind	[no test files]
    ok  	dupfind/internal/cli	0.010s
    ?   	dupfind/internal/environment	[no test files]
    ok  	dupfind/internal/group	0.008s
    ok  	dupfind/internal/harness	(cached)
    ok  	dupfind/internal/minsize	0.001s
    ok  	dupfind/internal/order	0.001s
    ok  	dupfind/internal/pathrender	0.004s
    ok  	dupfind/internal/readable	0.003s
    ok  	dupfind/internal/render	0.001s
    ok  	dupfind/internal/scan	0.005s
    PASS: go test ./...
    completed: go vet and go test passed

## Post-build programmatic acceptance
- PASS: cd360d93-747c-5253-8ed3-0436ab68847a (VERIFICATION.md)
  intent: The finished application passes every check of the supplied grader when the grader is run from the application root.
  target interpreter: /home/barlo/projects/drydock/.venv/bin/python3
  provisioning: not requested
  return code: 0
  stdout:
    PASS A1: dupfind tree
    PASS A2: dupfind /tmp/tmp.HDv7BkN4oF/tree
    PASS B1: dupfind --summary tree
    PASS C1: dupfind --min-size 20 tree
    PASS C2: dupfind --summary --min-size 20 tree
    PASS C3: dupfind --min-size 200 tree
    PASS D1: dupfind tree/unique
    PASS D2: dupfind --summary tree/empty
    PASS E1: dupfind tree/no-such-directory
    PASS E2: dupfind tree/env.bak
    PASS U1: dupfind 
    PASS U2: dupfind tree tree/a
    PASS U3: dupfind --min-size abc tree
    PASS U4: dupfind --min-size 0 tree
    PASS U5: dupfind --frobnicate tree
    DupFind: 15 passed, 0 failed (of 15)
- PASS: b98237f9-cc1a-58c8-bc1e-c94561935a67 (VERIFICATION.md)
  intent: The application's own test script runs go vet and the automated test suite and both pass.
  target interpreter: /home/barlo/projects/drydock/.venv/bin/python3
  provisioning: not requested
  return code: 0
  stdout:
    timestamp: 2026-12-24 19:00:41
    arguments: 
    working directory: /home/barlo/projects/drydock/uat/DupFind/runs/20261224.234159/build/.drydock-candidates/6c0b5848-3103-4866-b896-a0c3bb8504a0/824ece37-bcf5-4d27-8774-cfb6498e9ed1/application
    + go vet ./...
    PASS: go vet ./...
    + go test ./...
    ?   	dupfind/cmd/dupfind	[no test files]
    ok  	dupfind/internal/cli	(cached)
    ?   	dupfind/internal/environment	[no test files]
    ok  	dupfind/internal/group	(cached)
    ok  	dupfind/internal/harness	(cached)
    ok  	dupfind/internal/minsize	(cached)
    ok  	dupfind/internal/order	(cached)
    ok  	dupfind/internal/pathrender	(cached)
    ok  	dupfind/internal/readable	(cached)
    ok  	dupfind/internal/render	(cached)
    ok  	dupfind/internal/scan	(cached)
    PASS: go test ./...
    completed: go vet and go test passed

## Build summary
(no summary returned)
