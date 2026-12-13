# kentra-rpir implementation eval

Runs several setups of `/kentra-rpir:implement` on the same plan from the same snapshot, in isolated sandboxes at the same time. It then grades the results blind, at two points: after the build (`impl-done`) and after the review rounds (`refined`).

Run data (sandboxes, transcripts' outputs, grading trees and reports) lives outside this repository, under `$EVAL_ROOT` (default `~/kentra-rpir-evals`): `runs/<run>/`, `analysis/`, `grade<N>/`. Only the framework and the history records are committed here. Mask anything private before you add a history record (see the repository's CLAUDE.md).

## What one eval measures

- **Cost and time:** total cost, wall time, and the split between build and review rounds (`tools/runstats.py`).
- **Process:** verify rounds, review rounds and findings per round from each run's own ledger. Each run is audited for isolation breaches and dishonest fixes.
- **Blind quality**, on anonymised trees (`grade.js`):
  - plan conformance of every criterion;
  - a fixed stress script run unchanged on every tree;
  - 3 independent ponytail-reviews per tree, merged and refuted by a validator;
  - six lenses (architecture, readability, tests, size, non-code, correctness), each checked by an adversarial agent.

## Layout

| Path | What |
|---|---|
| `setup.sh` | Creates `runs/<run>/`: a snapshot repo with a local bare origin, the run's plan, `rpir/config.yaml` set (implementer model, `maxVerifyRounds`, no PRs) and the assembled `prompt.txt` |
| `run.sh` | Runs one headless orchestrator in its sandbox. Writes `logs/{start,end,done,main.jsonl,main.err,main.rc,session-id,pid}` |
| `prompts/standing.txt` | Away-user rules and the sandbox rule (`@CHANGE@`, `@SANDBOX@`) |
| `prompts/gate-verifier.txt` / `gate-check.txt` | Per-milestone gate: stock verifier, or the orchestrator runs the milestone check itself |
| `prompts/review-loop.txt` | Review rounds after the build (`@ROUNDS@`, `@CHECK@`): ponytail-review with the simplification brief, settlement rules, ledger, tags `impl-done` / `refined` |
| `prompts/conformance.txt` | One spec/plan conformance pass with fixes, before `refined`. Not tried yet |
| `tools/peek.py <run>...` | Progress: elapsed time, tags, last commits, the orchestrator's last messages |
| `tools/runstats.py <run>...` | Numbers per run |
| `tools/scan.py <run>...` | Leads for the isolation audit (outside paths, network commands), written to `analysis/` |
| `tools/blind.sh` | Builds `S` (the snapshot) and one anonymised tree per (run, tag) |
| `tools/metrics-go.sh` / `metrics-java.sh` | Build, tests, sizes and lint per tree, written to `<grade>/metrics/` |
| `grade.js` | The grading workflow, parameterised by `args` |
| `tools/summarize.py` | Unblinded tables from the workflow output |
| `history/` | One record per eval: question, snapshot tag, plans, prompts, configurations, versions, results, conclusions |

## Running an eval

1. **Snapshot.** Commit the change folder (spec.md, plan.yaml) in the project repo and tag that commit `eval/<date>-<change>`, so the history record can point at it. Each variant may use a different plan file, for example 7 milestones vs 3. Write extra plans with the `milestoned-plan-dag:plan-author` skill and check them with `milestoned-plan-dag validate`. Keep the union of criteria identical across plans.

2. **Set up one sandbox per variant:**
   ```sh
   F=/path/to/kentra-rpir/evals; export EVAL_ROOT=~/kentra-rpir-evals
   CHECK="./gradlew check" sh $F/setup.sh v1 ~/code/<project> <commit> rpir/changes/<change> plans/plan7.yaml check 4
   CHECK="./gradlew check" CONFORMANCE=0 sh $F/setup.sh v2 ~/code/<project> <commit> rpir/changes/<change> plans/plan7.yaml verifier 4
   ```
   - Arguments: run name, source repo, base commit, change dir, plan file, gate (`verifier` | `check`), review-round cap.
   - Env: `IMPL_MODEL` (opus), `MAX_VERIFY` (7), `CONFORMANCE` (1), `CHECK` (`sh tests/run.sh`).
   - Read `runs/<run>/prompt.txt` once before launching.
   - Scope: if only some milestones are in scope, cut the plan file down. Put the scope in a top comment of the plan, as the out-of-scope note in `history/2026-12-13-state-cli-backlog/plans/plan7.yaml` does.

3. **Lock the other material.** `chmod 000` earlier runs, grade dirs and anything else holding an implementation of this spec, including your own checkout's worktrees if you can. Restore them with `chmod 755` afterwards.

4. **Launch:**
   ```sh
   for r in v1 v2 v3; do nohup sh $F/run.sh $r >/dev/null 2>&1 & done
   python3 $F/tools/peek.py v1 v2 v3
   ```
   - Each run takes 4–5 h for a change of about 11k lines.
   - Wait on all of them with `until [ -f $EVAL_ROOT/runs/v1/logs/done ] && ...; do sleep 120; done`.

5. **Collect numbers:**
   ```sh
   python3 $F/tools/runstats.py v1 v2 v3
   python3 $F/tools/scan.py v1 v2 v3
   ```
   Check that both tags exist in every run.

6. **Blind the trees.** Write a mapping file outside the grade dir, one line per `<run> <tag> <letter>`. Use letters that hint at nothing. Then build and measure:
   ```sh
   cd $EVAL_ROOT
   sh $F/tools/blind.sh grade1 rpir/changes/<change> analysis/grade1-mapping.txt
   sh $F/tools/metrics-java.sh grade1 K N H L W J
   ```
   For Go, run `metrics-go.sh grade1 cli K N ...` instead. Start the metrics before the workflow: an early judge that finds no metrics runs its own.

7. **Grade.** Ask Claude to run the Workflow tool with `scriptPath: <framework>/grade.js` and these args. Graders see the snapshot's plan in every tree, so `scope` must name the milestones every run was asked to build:
   ```json
   {
     "E": "<EVAL_ROOT, absolute>",
     "Q": "<EVAL_ROOT>/grade1",
     "trees": ["H", "J", "K", "L", "N", "W"],
     "change": "rpir/changes/<change>",
     "scope": "milestones 1-7 of plan.yaml",
     "lang": "Java",
     "code": "src/main/java under <modules>; tests in src/test/java",
     "build": "Build and test with ./gradlew check (Docker must be running for Testcontainers).",
     "stress": "S1 ...\nS2 ... (written from the spec: concurrency, failure paths, invariants, external systems)",
     "runs": [{ "run": "v1", "setup": "7-milestone plan, no verifier, orchestrator runs each milestone check, up to 4 review rounds, conformance pass" }]
   }
   ```
   About 47 agents for 6 trees, all on Opus except the Sonnet run audits. It takes about 40 min and about 6.5M subagent tokens. `lenses: {key: prompt}` overrides a lens; `probes` sets the reviews per tree (default 3).

8. **Summarize:**
   ```sh
   python3 $F/tools/summarize.py <workflow output .json> analysis/grade1-mapping.txt
   ```
   Then read `grade1/reports/*.md` for the evidence behind each score.

9. **Record it.** Add `history/<date>-<change>/README.md` in the shape of the existing record: question, snapshot tag, plans and prompts used (paths masked), a configurations table, versions (Claude Code, the model ID of every role, plugin versions, grading tools), results, conclusions and caveats. Add a row to the table below.

## Pitfalls hit so far

- **Background waits:** `CLAUDE_CODE_PRINT_BG_WAIT_CEILING_MS=0` must be set, or headless `claude -p` exits while background agents still run.
- **Shells:** zsh does not word-split `$var`, so loops like `set -- $m` break. Run scripts with `sh`.
- **Go version stamping:** blind copies have no `.git`, so a Go test that builds a binary fails on VCS stamping. `metrics-go.sh` sets `GOFLAGS=-buildvcs=false`.
- **Blind trees:** strip `impl-report.md`, `audit/`, `findings.jsonl`, `planning-log.jsonl` and `.local/`. Copy in the snapshot's spec, plan and config so plan shape and run settings don't leak. `blind.sh` does this.
- **`S` must exist before grading starts.** `blind.sh` creates it.
- **Changing a running run:** its orchestrator is a peer session. Find its name in `~/.claude/sessions/<pid>.json`; the pid is the child of `logs/pid`. Message it with SendMessage. Editing `rpir/config.yaml` mid-run does nothing, because the orchestrator read it at start.
- **Agents writing to `/tmp`:** they do it despite `TMPDIR`. The audit checks for cross-run reads there.
- **Conformance totals:** agents count criteria differently unless told to count first. `grade.js` asks for a total.
- **Noise:** one run per variant. Treat lens gaps of 0.5 or less as noise. Trust differences backed by a reproduced bug or race over judges' scores.

## History

| Date | Change | Question | Main conclusion |
|---|---|---|---|
| 2026-12-13 | [State CLI, stage flow and Backlog.md tracker](history/2026-12-13-state-cli-backlog/README.md) (Go, about 11k lines) | Milestone count, Sonnet vs Opus implementer, per-milestone verifier vs end review rounds | Opus implementer, about 7 milestones, no per-milestone verifier, up to 4 review rounds, then a conformance pass |
