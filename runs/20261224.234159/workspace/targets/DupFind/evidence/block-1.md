# Evidence: Block 1 · Foundational (block-1)

- block type: block
- date: 2026-12-24
- resulting state: closed/verified
- story points (combined assembled cost): 13441
- execution id: 20261224.234819.072Z-e2ce955a

## Stories built
- Establish the Go module and the cmd/dupfind main package skeleton. (foundation) [story]

## Acceptance tooling authorization
- ARCHITECTURE.md#9194bc5e-0fba-5509-96f7-64d7f0cd4043: executable=go; scope=test; authorization=existing Target environment

## Reusable compacts
- ARCHITECTURE_compact.md

## Stacked context
- implements: go.md (SP 7894)
- compass: COMPASS.md (SP 963)
- implements: ARCHITECTURE.md (SP 1760)
- stack: common.md (SP 2776)

## Build directory changes
- cmd/dupfind/main.go
- go.mod
- internal/environment/check_environment.go

## Pre-build acceptance observation
- RED: 9194bc5e-0fba-5509-96f7-64d7f0cd4043 (ARCHITECTURE.md)
  intent: The application root is a Go module whose main package at ./cmd/dupfind builds into an executable using only the standard library.
  return code: 1
  stderr:
    Traceback (most recent call last):
      File "9194bc5e-0fba-5509-96f7-64d7f0cd4043.py", line 5, in <module>
        assert os.path.isfile("go.mod")
               ^^^^^^^^^^^^^^^^^^^^^^^^
    AssertionError

## Post-build programmatic acceptance
- PASS: 9194bc5e-0fba-5509-96f7-64d7f0cd4043 (ARCHITECTURE.md)
  intent: The application root is a Go module whose main package at ./cmd/dupfind builds into an executable using only the standard library.
  target interpreter: /home/barlo/projects/drydock/.venv/bin/python3
  provisioning: not required
  return code: 0

## Build summary
The Rigging helper is present, so I'll copy it into `internal/environment` as the foundation contract specifies, then add `go.mod` and the `cmd/dupfind` entry point.Created the Go module and the `cmd/dupfind` skeleton. The build passes, and `gofmt` and `go vet` are clean.

Files added:
- `go.mod`: module `dupfind`, `go 1.22`, no requires.
- `cmd/dupfind/main.go`: placeholder `main` that calls `environment.Report` and exits 1 on failure, otherwise 0.
- `internal/environment/check_environment.go`: copied unchanged from `Rigging/languages/go/check_environment.go`, as the foundation contract requires.

I did not touch `sources/run.sh` or any protected path.

Checks run:
- `gofmt -l .`: no output.
- `go vet ./...`: passed.
- `go build -o <tmp> ./cmd/dupfind`: passed, and the binary ran with exit 0.

I did not run `sources/run.sh`. It will fail until the listing, summary, and CLI behavior exist in later blocks. I also wrote no tests: this block has no behavior to test beyond the build, which is the declared assertion.

<reusable-compact filename="ARCHITECTURE.md">
Module: `dupfind`, go 1.22, no requires (stdlib only). Executable: `go build -o <path> ./cmd/dupfind`.
Packages: cmd/dupfind (main; environment.Report -> cli.Run -> os.Exit; only main exits); internal/environment (Report(w, programs, files) bool); internal/cli (Run(args []string, stdout, stderr io.Writer) int); internal/scan (type Entry{Path string /*slash-relative, no "./"*/; Size int64}; RegularFiles(root string, warn io.Writer) ([]Entry, error) — error only if root unwalkable; per-entry problems to warn and skipped); internal/minsize (Filter(entries []scan.Entry, min int64) []scan.Entry; drops below min and zero-byte); internal/group (size candidates, unreadable exclusion, SHA-256 grouping; reads only size-shared files); internal/order (group/path ordering); internal/render (listing and summary CSV via encoding/csv).
Flow: cli parses options, exactly one directory -> scan -> minsize -> group -> order -> render to stdout.
Guardrails: never modify files under examined dir; never read sources/run.sh; no third-party modules; stdout is CSV only; diagnostics to stderr only.
</reusable-compact>

<blueprint-decisions>
[{"spec":"ARCHITECTURE.md","severity":"Low","subject":"Placeholder main behavior before cli.Run exists","decision":"The block defines only the skeleton, and internal/cli does not exist yet, so cmd/dupfind/main.go calls environment.Report with no requirements and exits 0 on success instead of calling cli.Run. The cli.Run wiring should replace the exit-0 placeholder when the CLI block is built."}]
</blue-print-decisions>

RESULT: SUCCESS

FILES CHANGED:
- go.mod
- cmd/dupfind/main.go
- internal/environment/check_environment.go

SUMMARY:
Established the root Go module `dupfind` (go 1.22, no requirements) and the `cmd/dupfind` main package, which builds with `go build`. Copied the Rigging environment-check helper into `internal/environment` as the foundation contract requires. Verified with gofmt (clean), go vet (clean), and a successful `go build -o <tmp> ./cmd/dupfind`. `sources/run.sh` was not run and is expected to fail until later blocks implement the CLI behavior.

BLOCKERS:
- None.
