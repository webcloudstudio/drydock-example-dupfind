# DUPFIND

- Short description: Drydock uat - DupFind is the simplest Go kit and exercises go build end to end. The source is an original brief for a command-line duplicate file finder that groups regular files by size and SHA-256 digest and reports each group or a summary of reclaimable bytes. The supplied grader, sources/run.sh, builds ./cmd/dupfind with go build, creates a fixed directory tree (hidden files, a symbolic link, empty files, a path with a comma), and runs 15 checks of exit code and output. Standard library only, no database. Run with drydock uat DupFind. Source Repo: none, the brief is original to this kit.
- Status: PROJECT COMPLETE

4 of 4 receipt claims proven. Open `index.html` for the linked proof kit; verify it with `sha256sum -c SHA256SUMS`.

## Receipt

| Claim | Verdict | Recorded outcome | Proof |
|---|---|---|---|
| Lifecycle completed | PASS | 22 lifecycle commands executed; the run ended at 22-score-release. | [result.json](result.json) |
| External conformance suite passed | PASS | sh sources/run.sh exited 0. | [evidence/commands/19-test.stdout.log](evidence/commands/19-test.stdout.log) |
| Release score passed | PASS | drydock score release exited 0. | [evidence/commands/22-score-release.stdout.log](evidence/commands/22-score-release.stdout.log) |
| Integrity verification passed | PASS | 790 files digested; verify with sha256sum -c SHA256SUMS. | [SHA256SUMS](SHA256SUMS) |

## Run facts

- Drydock: `1.0.0` (commit `858c7752f7a3195633c6c7390e112f15a2c7cb6c`)
- Provider and model: `claude` / `claude-haiku-5-5, claude-sonnet-5-6`
- Platform: `Linux-6.6.87.2-microsoft-standard-WSL2-x86_64-with-glibc2.35` on Python `3.12.13`
- Run: `20261224.234159`
- Elapsed: 1171.6s
- LLM calls: 19
- Tokens: cached 3,071,878; uncached 170; output 232,800
- LLM elapsed: 980.0s
- Build passes: 2; repairs: 6 attempts allowed
- Conformance: passed
- Advisory scores: acceptance=exit 0, build-report=exit 0, release=exit 0

## RUN SUMMARY

- Input specification: [`sources/INSTRUCTIONS.md`](sources/INSTRUCTIONS.md)
- Delivered Code: [`build/DupFind/`](build/DupFind)
- Test Results: [`evidence/commands/19-test.stdout.log`](evidence/commands/19-test.stdout.log)

## Commands

| # | Command | Exit | Elapsed | Output |
|---|---|---|---|---|
| 01-init | `/home/barlo/projects/drydock/.venv/bin/python3 -m drydock init DupFind` | 0 | 0.1s | [stdout](evidence/commands/01-init.stdout.log) · [stderr](evidence/commands/01-init.stderr.log) |
| 02-import-sources | `/home/barlo/projects/drydock/.venv/bin/python3 -m drydock import DupFind sources --format markdown` | 0 | 0.1s | [stdout](evidence/commands/02-import-sources.stdout.log) · [stderr](evidence/commands/02-import-sources.stderr.log) |
| 03-analyze | `/home/barlo/projects/drydock/.venv/bin/python3 -m drydock analyze DupFind` | 0 | 20.2s | [stdout](evidence/commands/03-analyze.stdout.log) · [stderr](evidence/commands/03-analyze.stderr.log) · [llm](evidence/commands/03-analyze.llm.log) |
| 04-plan | `/home/barlo/projects/drydock/.venv/bin/python3 -m drydock plan DupFind --override` | 0 | 357.1s | [stdout](evidence/commands/04-plan.stdout.log) · [stderr](evidence/commands/04-plan.stderr.log) · [llm](evidence/commands/04-plan.llm.log) |
| 05-plan-verify | `/home/barlo/projects/drydock/.venv/bin/python3 -m drydock plan verify DupFind` | 0 | 0.4s | [stdout](evidence/commands/05-plan-verify.stdout.log) · [stderr](evidence/commands/05-plan-verify.stderr.log) |
| 06-after-plan-build-status — Status snapshot for the report | `/home/barlo/projects/drydock/.venv/bin/python3 -m drydock build status DupFind` | 0 | 0.1s | [stdout](evidence/commands/06-after-plan-build-status.stdout.log) · [stderr](evidence/commands/06-after-plan-build-status.stderr.log) |
| 07-after-plan-target-status — Status snapshot for the report | `/home/barlo/projects/drydock/.venv/bin/python3 -m drydock status DupFind` | 0 | 0.1s | [stdout](evidence/commands/07-after-plan-target-status.stdout.log) · [stderr](evidence/commands/07-after-plan-target-status.stderr.log) |
| 08-after-plan-workspace-status — Status snapshot for the report | `/home/barlo/projects/drydock/.venv/bin/python3 -m drydock status` | 0 | 0.1s | [stdout](evidence/commands/08-after-plan-workspace-status.stdout.log) · [stderr](evidence/commands/08-after-plan-workspace-status.stderr.log) |
| 09-initial-ready — Ask whether any story is ready to build (status --ready) | `/home/barlo/projects/drydock/.venv/bin/python3 -m drydock status DupFind --ready` | 0 | 0.1s | [stdout](evidence/commands/09-initial-ready.stdout.log) · [stderr](evidence/commands/09-initial-ready.stderr.log) |
| 10-initial-build-1 — Build every story that is ready, with repair calls on failed checks | `/home/barlo/projects/drydock/.venv/bin/python3 -m drydock build DupFind --override --repair-attempts 6` | 1 | 275.8s | [stdout](evidence/commands/10-initial-build-1.stdout.log) · [stderr](evidence/commands/10-initial-build-1.stderr.log) · [llm](evidence/commands/10-initial-build-1.llm.log) |
| 11-initial-diagnose-1 | `/home/barlo/projects/drydock/.venv/bin/python3 -m drydock diagnose DupFind --apply` | 0 | 60.8s | [stdout](evidence/commands/11-initial-diagnose-1.stdout.log) · [stderr](evidence/commands/11-initial-diagnose-1.stderr.log) |
| 12-initial-ready — Ask whether any story is ready to build (status --ready) | `/home/barlo/projects/drydock/.venv/bin/python3 -m drydock status DupFind --ready` | 0 | 0.1s | [stdout](evidence/commands/12-initial-ready.stdout.log) · [stderr](evidence/commands/12-initial-ready.stderr.log) |
| 13-initial-build-2 — Build every story that is ready, with repair calls on failed checks | `/home/barlo/projects/drydock/.venv/bin/python3 -m drydock build DupFind --override --repair-attempts 6` | 0 | 408.3s | [stdout](evidence/commands/13-initial-build-2.stdout.log) · [stderr](evidence/commands/13-initial-build-2.stderr.log) · [llm](evidence/commands/13-initial-build-2.llm.log) |
| 14-initial-ready — Ask whether any story is ready to build (status --ready) | `/home/barlo/projects/drydock/.venv/bin/python3 -m drydock status DupFind --ready` | 1 | 0.1s | [stdout](evidence/commands/14-initial-ready.stdout.log) · [stderr](evidence/commands/14-initial-ready.stderr.log) |
| 15-initial-complete — Confirm every story is implemented (status --check) | `/home/barlo/projects/drydock/.venv/bin/python3 -m drydock status DupFind --check` | 1 | 0.1s | [stdout](evidence/commands/15-initial-complete.stdout.log) · [stderr](evidence/commands/15-initial-complete.stderr.log) |
| 16-after-initial-build-build-status — Status snapshot for the report | `/home/barlo/projects/drydock/.venv/bin/python3 -m drydock build status DupFind` | 0 | 0.1s | [stdout](evidence/commands/16-after-initial-build-build-status.stdout.log) · [stderr](evidence/commands/16-after-initial-build-build-status.stderr.log) |
| 17-after-initial-build-target-status — Status snapshot for the report | `/home/barlo/projects/drydock/.venv/bin/python3 -m drydock status DupFind` | 0 | 0.1s | [stdout](evidence/commands/17-after-initial-build-target-status.stdout.log) · [stderr](evidence/commands/17-after-initial-build-target-status.stderr.log) |
| 18-after-initial-build-workspace-status — Status snapshot for the report | `/home/barlo/projects/drydock/.venv/bin/python3 -m drydock status` | 0 | 0.1s | [stdout](evidence/commands/18-after-initial-build-workspace-status.stdout.log) · [stderr](evidence/commands/18-after-initial-build-workspace-status.stderr.log) |
| 19-test | `sh sources/run.sh` | 0 | 0.3s | [stdout](evidence/commands/19-test.stdout.log) · [stderr](evidence/commands/19-test.stderr.log) |
| 20-score-acceptance | `/home/barlo/projects/drydock/.venv/bin/python3 -m drydock score ac DupFind` | 0 | 13.8s | [stdout](evidence/commands/20-score-acceptance.stdout.log) · [stderr](evidence/commands/20-score-acceptance.stderr.log) |
| 21-score-build-report | `/home/barlo/projects/drydock/.venv/bin/python3 -m drydock score build DupFind` | 0 | 0.1s | [stdout](evidence/commands/21-score-build-report.stdout.log) · [stderr](evidence/commands/21-score-build-report.stderr.log) |
| 22-score-release | `/home/barlo/projects/drydock/.venv/bin/python3 -m drydock score release DupFind` | 0 | 33.3s | [stdout](evidence/commands/22-score-release.stdout.log) · [stderr](evidence/commands/22-score-release.stderr.log) · [llm](evidence/commands/22-score-release.llm.log) |

## Evidence

- [`evidence/commands/`](evidence/commands) — stdout and stderr of every command
- [`evidence/prompts/`](evidence/prompts) — the assembled prompt for every LLM call
- [`evidence/provider_raw/`](evidence/provider_raw) — unmodified provider transcripts
- [`evidence/llm_logs/`](evidence/llm_logs) — call banners and token accounting
- [`result.json`](result.json) — the machine-readable record of this run
