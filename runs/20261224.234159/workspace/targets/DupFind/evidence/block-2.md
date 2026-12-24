# Evidence: Block 2 · Service (block-2)

- block type: block
- date: 2026-12-24
- resulting state: closed/verified
- story points (combined assembled cost): 11330
- execution id: 20261224.235356.494Z-d81d10f5

## Stories built
- Parse --summary and --min-size before the single directory argument and map usage and target errors to exit codes. (cli-options) [story]
- Provide bin/test.sh running go vet and go test, and the automated test suite for each rule, output form, and exit code. (build-harness) [story]

## Acceptance tooling authorization
- FEATURE-BuildHarness.md#0558f337-0c1a-519d-95f7-99fdc31e3f8f: executable=sh; scope=test; authorization=existing Target environment
- FEATURE-BuildHarness.md#1ab48b74-a7b5-5805-ab9e-b22b90ad2bd6: executable=go; scope=test; authorization=existing Target environment
- FEATURE-BuildHarness.md#1ab48b74-a7b5-5805-ab9e-b22b90ad2bd6: executable=sh; scope=test; authorization=existing Target environment
- FEATURE-BuildHarness.md#4d2fc37e-b3d0-57db-9c08-733f98b2c4ed: executable=go; scope=test; authorization=existing Target environment
- FEATURE-CLI.md#cd52c355-fab2-56f1-8e32-a8e01d1e6175: executable=go; scope=test; authorization=existing Target environment

## Stacked context
- stack: go_compact.md (SP 3628)
- compass: COMPASS.md (SP 963)
- implements: FEATURE-CLI.md (SP 3271)
- context: ARCHITECTURE_compact.md (SP 476)
- implements: FEATURE-BuildHarness.md (SP 1207)
- stack: common_compact.md (SP 1653)

## Build directory changes
- bin/test.sh
- cmd/dupfind/main.go
- data/logs/test_2026-12-24_185530.log
- internal/cli/cli.go
- internal/cli/cli_test.go
- internal/harness/harness_test.go

## Pre-build acceptance observation
- RED: 0558f337-0c1a-519d-95f7-99fdc31e3f8f (FEATURE-BuildHarness.md)
  intent: The harness script is valid POSIX shell syntax and is present in the application.
  return code: 1
- RED: 1ab48b74-a7b5-5805-ab9e-b22b90ad2bd6 (FEATURE-BuildHarness.md)
  intent: The project gate runs go vet and the automated test suite over the finished application and reports success when both pass.
  return code: 1
- RED: 4d2fc37e-b3d0-57db-9c08-733f98b2c4ed (FEATURE-BuildHarness.md)
  intent: The harness runner reports failure when go vet reports an error in the module it checks.
  return code: 1
- RED: 90a756c7-6a1b-5f08-8e8e-88ce8bdbec3a (FEATURE-CLI.md)
  intent: Invoking dupfind with no directory argument is a usage error that writes nothing to standard output and one line to standard error.
  return code: 1
- RED: 87c1bce8-7e1f-520b-b358-ec089f0bf634 (FEATURE-CLI.md)
  intent: Supplying two directory arguments is a usage error that writes nothing to standard output.
  return code: 1
- RED: c6c399d7-ce8c-5120-8318-6d319b89214d (FEATURE-CLI.md)
  intent: An unrecognized option is a usage error that writes nothing to standard output.
  return code: 1
- RED: a3909d5e-e80e-57ff-bb0d-b86ef548eb99 (FEATURE-CLI.md)
  intent: A non-integer, zero, or fractional --min-size value is a usage error that writes nothing to standard output.
  return code: 1
- RED: 08a63b72-3dd1-537f-abb7-3b870a22a8ef (FEATURE-CLI.md)
  intent: An option that requires a value but receives none is a usage error that writes nothing to standard output.
  return code: 1
- GREEN (prepassed): acbced9c-d220-568c-8ebf-b61d967db54a (FEATURE-CLI.md)
  intent: A valid --summary and --min-size combination before one existing directory exits 0.
  return code: 0
- RED: 3c96fcdb-b87a-5909-8675-90ec0c16bc1d (FEATURE-CLI.md)
  intent: A directory path that does not exist is an operational failure that writes nothing to standard output and one line to standard error.
  return code: 1
- RED: 05be3d38-ab30-5358-b389-89cd1b1791c0 (FEATURE-CLI.md)
  intent: A regular file supplied as the target is an operational failure that writes nothing to standard output and one line to standard error.
  return code: 1
- RED: cd52c355-fab2-56f1-8e32-a8e01d1e6175 (FEATURE-CLI.md)
  intent: A relative directory name and its absolute path produce the same exit status and standard output.
  return code: 1
  stderr:
    --- drydock: values at failure ---
      warm = CompletedProcess(args=['/tmp/tmpagxem3id/dupfind'], returncode=0, stdout='', stderr='')
    --- drydock: end values ---
    Traceback (most recent call last):
      File "cd52c355-fab2-56f1-8e32-a8e01d1e6175.py", line 17, in <module>
        assert warm.returncode == 2, (warm.returncode, warm.stdout, warm.stderr)
               ^^^^^^^^^^^^^^^^^^^^
    AssertionError: (0, '', '')

## Post-build programmatic acceptance
- PASS: 0558f337-0c1a-519d-95f7-99fdc31e3f8f (FEATURE-BuildHarness.md)
  intent: The harness script is valid POSIX shell syntax and is present in the application.
  target interpreter: /home/barlo/projects/drydock/.venv/bin/python3
  provisioning: not required
  return code: 0
- PASS: 1ab48b74-a7b5-5805-ab9e-b22b90ad2bd6 (FEATURE-BuildHarness.md)
  intent: The project gate runs go vet and the automated test suite over the finished application and reports success when both pass.
  target interpreter: /home/barlo/projects/drydock/.venv/bin/python3
  provisioning: not required
  return code: 0
  stdout:
    timestamp: 2026-12-24 18:55:44
    arguments: 
    working directory: /home/barlo/projects/drydock/uat/DupFind/runs/20261224.234159/build/.drydock-candidates/6c0b5848-3103-4866-b896-a0c3bb8504a0/824ece37-bcf5-4d27-8774-cfb6498e9ed1/application
    + go vet ./...
    PASS: go vet ./...
    + go test ./...
    ?   	dupfind/cmd/dupfind	[no test files]
    ok  	dupfind/internal/cli	0.008s
    ?   	dupfind/internal/environment	[no test files]
    ok  	dupfind/internal/harness	1.233s
    PASS: go test ./...
    completed: go vet and go test passed
- PASS: 4d2fc37e-b3d0-57db-9c08-733f98b2c4ed (FEATURE-BuildHarness.md)
  intent: The harness runner reports failure when go vet reports an error in the module it checks.
  target interpreter: /home/barlo/projects/drydock/.venv/bin/python3
  provisioning: not required
  return code: 0
  stderr:
    DRYDOCK_NATIVE_RESULT={"status": "pass"}
- PASS: 90a756c7-6a1b-5f08-8e8e-88ce8bdbec3a (FEATURE-CLI.md)
  intent: Invoking dupfind with no directory argument is a usage error that writes nothing to standard output and one line to standard error.
  target interpreter: /home/barlo/projects/drydock/.venv/bin/python3
  provisioning: not required
  return code: 0
  stdout:
    dupfind: usage: exactly one directory argument is required, got 0
- PASS: 87c1bce8-7e1f-520b-b358-ec089f0bf634 (FEATURE-CLI.md)
  intent: Supplying two directory arguments is a usage error that writes nothing to standard output.
  target interpreter: /home/barlo/projects/drydock/.venv/bin/python3
  provisioning: not required
  return code: 0
  stdout:
    dupfind: usage: exactly one directory argument is required, got 2
- PASS: c6c399d7-ce8c-5120-8318-6d319b89214d (FEATURE-CLI.md)
  intent: An unrecognized option is a usage error that writes nothing to standard output.
  target interpreter: /home/barlo/projects/drydock/.venv/bin/python3
  provisioning: not required
  return code: 0
  stdout:
    dupfind: usage: flag provided but not defined: -frobnicate
- PASS: a3909d5e-e80e-57ff-bb0d-b86ef548eb99 (FEATURE-CLI.md)
  intent: A non-integer, zero, or fractional --min-size value is a usage error that writes nothing to standard output.
  target interpreter: /home/barlo/projects/drydock/.venv/bin/python3
  provisioning: not required
  return code: 0
  stdout:
    abc  dupfind: usage: --min-size must be a positive integer, got "abc"
    
    0  dupfind: usage: --min-size must be a positive integer, got "0"
    
    1.5  dupfind: usage: --min-size must be a positive integer, got "1.5"
- PASS: 08a63b72-3dd1-537f-abb7-3b870a22a8ef (FEATURE-CLI.md)
  intent: An option that requires a value but receives none is a usage error that writes nothing to standard output.
  target interpreter: /home/barlo/projects/drydock/.venv/bin/python3
  provisioning: not required
  return code: 0
  stdout:
    dupfind: usage: exactly one directory argument is required, got 2
- PASS: acbced9c-d220-568c-8ebf-b61d967db54a (FEATURE-CLI.md)
  intent: A valid --summary and --min-size combination before one existing directory exits 0.
  target interpreter: /home/barlo/projects/drydock/.venv/bin/python3
  provisioning: not required
  return code: 0
- PASS: 3c96fcdb-b87a-5909-8675-90ec0c16bc1d (FEATURE-CLI.md)
  intent: A directory path that does not exist is an operational failure that writes nothing to standard output and one line to standard error.
  target interpreter: /home/barlo/projects/drydock/.venv/bin/python3
  provisioning: not required
  return code: 0
  stdout:
    dupfind: target: cannot access "/tmp/tmpj_9tquh3/no-such-directory": stat /tmp/tmpj_9tquh3/no-such-directory: no such file or directory
- PASS: 05be3d38-ab30-5358-b389-89cd1b1791c0 (FEATURE-CLI.md)
  intent: A regular file supplied as the target is an operational failure that writes nothing to standard output and one line to standard error.
  target interpreter: /home/barlo/projects/drydock/.venv/bin/python3
  provisioning: not required
  return code: 0
  stdout:
    dupfind: target: "/tmp/tmpezsvtre8/plain.txt" is not a directory
- PASS: cd52c355-fab2-56f1-8e32-a8e01d1e6175 (FEATURE-CLI.md)
  intent: A relative directory name and its absolute path produce the same exit status and standard output.
  target interpreter: /home/barlo/projects/drydock/.venv/bin/python3
  provisioning: not required
  return code: 0

## Build summary
I'll start by inspecting the build directory and the existing files.The block-1 foundation is present: `go.mod`, `cmd/dupfind/main.go`, and `internal/environment`. I'll read those before writing anything.The block-1 foundation is in place, and `main.go` currently ignores arguments. Before writing, here is the plan:

- `internal/cli`: `Run` plus an unexported `parse` that returns validated options. Usage errors map to exit 2 and target errors to exit 1. Each failure writes one stderr line and nothing to stdout.
- `cmd/dupfind/main.go`: call `environment.Report`, then `cli.Run`, then `os.Exit`.
- `bin/test.sh`: a POSIX gate that runs `go vet ./...` and `go test ./...`, with a log in `data/logs/`.
- `internal/harness`: tests that run the script against real temporary modules.

I'll start with the CLI package.Next, `main.go` wires the environment check, then `Run`, then the only `os.Exit`.Now the CLI tests. Each one acts on the real `Run` or `parse` and checks the return value, the parsed options, or the output form.Next is the POSIX gate script. It follows the stack's operation-script header and logging rules.Last, the harness tests. Each one copies the real `bin/test.sh` into a temporary module and reads back the exit status.Now I'll make the script executable and run the checks: gofmt, the syntax check, the gate, and the grader.The gate passes (`bin/test.sh` exit 0), vet is clean, and gofmt reports nothing. The grader's remaining failures are listing and summary output, which belongs to later blocks. I'll confirm that the changed set is what I expect.RESULT: SUCCESS

FILES CHANGED:
- cmd/dupfind/main.go
- internal/cli/cli.go
- internal/cli/cli_test.go
- internal/harness/harness_test.go
- bin/test.sh

SUMMARY:
- **CLI (cli-options):** `internal/cli` exposes `Run(args, stdout, stderr) int` over a local `flag.FlagSet` with `ContinueOnError`. Options must precede the single directory. `--min-size` defaults to 1 and must parse as a positive base-10 int64. The directory is made absolute and must exist and be a directory, with symlinks followed. Usage errors return 2 and target errors return 1. Each failure writes one stderr line and nothing to stdout. A valid invocation returns 0 and writes nothing to stdout yet. `cmd/dupfind/main.go` runs the environment check, then `cli.Run`, and is the only place that calls `os.Exit`.
- **Harness (build-harness):** `bin/test.sh` is POSIX `sh` with the Command Center header. It cds to the application root, runs `go vet ./...` and then `go test ./...`, and exits with the failing step's status. Output is teed to `data/logs/test_<timestamp>.log`, as the stack's script-logging rule requires. It never references `sources/run.sh`.
- **Tests run:**
  - `sh bin/test.sh`: exit 0. It ran `go vet` and `go test` and both passed.
  - `go vet ./...`: clean. `gofmt -l .`: no files listed. `sh -n bin/test.sh`: OK.
  - `go test -count=1 ./...`: `internal/cli` and `internal/harness` pass.
  - The CLI tests cover each rule and exit code on real temporary directories, including relative/absolute equivalence.
  - The harness tests copy the real script into temporary modules. They cover a vet failure (the required `TestHarnessRunnerExitsNonZeroOnVetFailure`), a test failure, a clean module, and running from an unrelated working directory.
- **Grader (`sh sources/run.sh`):** 7 of 15 pass. All error-path checks pass: E1, E2, U1–U5. The 8 failures are A1, A2, B1, C1, C2, C3, D1, and D2. They are listing and summary output, which the render block supplies. This block correctly emits nothing to stdout on valid invocations.
- **Not run:** the `drydock_go` acceptance criteria themselves. The helper is not on disk. The equivalent behavior is covered by the Go tests above.

Choices I made where the spec was silent, for review:
- `-h`/`--help` is a usage error (exit 2) with the usage line as diagnostic. This is Low severity.
- An empty directory argument `""` is a target error (exit 1). Without this check it would resolve to the working directory. This is Low severity.
- Symlinks to directories are accepted, and dangling symlinks are target errors (exit 1). This is Low severity.

BLOCKERS:
- None for this block. The grader's listing and summary checks depend on the render block.

<blueprint-decisions>
[{"spec":"FEATURE-CLI.md","severity":"Low","subject":"--help handling","decision":"-h and --help return exit 2 with the usage line as the single stderr diagnostic, since the spec treats unrecognized or malformed options as usage errors and does not name help. Should help exit 0 instead?"},{"spec":"FEATURE-CLI.md","severity":"Low","subject":"Empty directory argument","decision":"An empty string argument is rejected as a target error (exit 1) rather than resolving to the working directory, which filepath.Abs would otherwise do. Is that acceptable?"},{"spec":"FEATURE-CLI.md","severity":"Low","subject":"Symbolic link targets","decision":"Symbolic links are followed with os.Stat. A link to a directory is accepted and a dangling link exits 1. The spec does not address links."}]
</blueprint-decisions>
