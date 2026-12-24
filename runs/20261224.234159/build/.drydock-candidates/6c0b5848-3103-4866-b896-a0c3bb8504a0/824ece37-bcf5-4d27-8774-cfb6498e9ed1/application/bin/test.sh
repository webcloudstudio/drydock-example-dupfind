#!/bin/sh
# CommandCenter Operation
# Name: Test
# Type: batch
#
# Project gate: runs `go vet ./...` then `go test ./...` from the application root.
# Exits 0 only when both succeed; any other status is returned unchanged.
# Output is teed to the console and to data/logs/test_<timestamp>.log.
set -eu

SCRIPT_DIR=$(cd "$(dirname "$0")" && pwd)
ROOT=$(cd "$SCRIPT_DIR/.." && pwd)
cd "$ROOT"

LOG_DIR="$ROOT/data/logs"
mkdir -p "$LOG_DIR"
LOG="$LOG_DIR/test_$(date +%Y-%m-%d_%H%M%S).log"
STEP_OUT="$LOG_DIR/.test-step.$$"

{
    echo "timestamp: $(date '+%Y-%m-%d %H:%M:%S')"
    echo "arguments: $*"
    echo "working directory: $ROOT"
} | tee -a "$LOG"

run_step() {
    echo "+ $*" | tee -a "$LOG"
    if "$@" > "$STEP_OUT" 2>&1; then
        rc=0
    else
        rc=$?
    fi
    tee -a "$LOG" < "$STEP_OUT"
    rm -f "$STEP_OUT"
    if [ "$rc" -ne 0 ]; then
        echo "FAIL (exit $rc): $*" | tee -a "$LOG"
        exit "$rc"
    fi
    echo "PASS: $*" | tee -a "$LOG"
}

run_step go vet ./...
run_step go test ./...

echo "completed: go vet and go test passed" | tee -a "$LOG"
