# Eval 2026-12-13: State CLI, stage flow and Backlog.md tracker

**Question:** what is the most efficient way to implement a milestoned plan with kentra-rpir? We compared one milestone against many, Sonnet implementers against Opus, a per-milestone verifier against none, and the stock end audit against review rounds after the build.

## Inputs

- **Snapshot:** kentra-rpir at tag `eval/2026-12-13-state-cli-backlog` (commit `95d2239`, "plan: State CLI, stage flow and Backlog.md tracker"). Every run started from this tree, in a fresh repository with a local bare origin and no shared history. Runs a4–a8 used the same tree plus `implement.openPullRequest: false` in `rpir/config.yaml`.
- **Change:** `rpir/changes/2026-11-30-state-cli-backlog/` at that commit: the spec, and the 9-milestone plan saved here as `plans/plan9-original.yaml`.
- **Scope:** milestones 1–7 for every run. Milestones 8–9 (real Backlog.md boards in other repositories) and R36 were out of scope. The work is a new Go CLI `rpir` (about 4.1k production lines and 3.3–4.5k test lines) plus skills, hooks, scripts and docs: about +11k/−7k lines and 96 acceptance criteria.
- **Plans** (same criteria, cut differently):
  - `plan9-original.yaml`: the approved plan.
  - `plan7.yaml`: milestones 1–7 with an out-of-scope note.
  - `plan3.yaml`: `cli` (old 1+2+3, 46 criteria), `process-on-state` (old 4+5+6, 22 criteria) and `backlog-adapter` (old 7, 28 criteria).
  - `plan1.yaml`: one milestone in seven parts.
- **Prompts:** each run's prompt is in `prompts/<run>.txt`, with paths masked. Runs a6–a8 used the prompts now in `../../prompts/`, with a review-round cap of 7, `CHECK="sh tests/run.sh"` and no conformance pass (`conformance.txt` came later; that is `CONFORMANCE=0`).

## Versions

| | |
|---|---|
| Claude Code | 2.1.346 (headless `claude -p --permission-mode auto`) |
| Orchestrator, leads, verifiers, reviewers | `claude-opus-5-5` (Opus 5.5) |
| Implementers | `claude-sonnet-5-5` (Sonnet 5.5) or `claude-opus-5-5`, per run |
| kentra-rpir plugin | 0.7.2 for the baseline and a1–a5; 0.8.0 for a6–a8 (the installed plugin was updated between the two batches) |
| ponytail plugin | 5.4.0 |
| Grading | Opus 5.5 judges, checkers, probes and validators; Sonnet 5.5 run audits; Go 1.26.4, golangci-lint 2.12.2, Backlog.md 1.57.4 |

## Configurations

| Run | Plan | Implementer | Gate per milestone | After the build |
|---|---|---|---|---|
| baseline | 9 (M1–7 measured) | Sonnet | stock verifier, `maxVerifyRounds` 3, raised to 7 during M7 | stock audit |
| a1 | 1 | Sonnet | stock verifier, `maxVerifyRounds` 15 | stock audit |
| a2 | 1 | Opus | stock verifier, `maxVerifyRounds` 15 | stock audit |
| a3 | 1 | Opus, not kentra-rpir | none: `/ponytail:ponytail-task-to-pr` with its own review rounds | a separate ponytail-review session |
| a4 | 7 | Sonnet | no verifier; the orchestrator runs the milestone check | up to 7 review rounds (an earlier brief, without the simplification emphasis) |
| a5 | 7 | Opus | stock verifier, `maxVerifyRounds` 7 | stock audit |
| a6 | 3 | Opus | stock verifier, `maxVerifyRounds` 3, raised to 7 during M2 by message (no effect: M2 passed on round 3) | up to 7 review rounds |
| a7 | 7 | Opus | no verifier; the orchestrator runs the milestone check | up to 7 review rounds |
| a8 | 3 | Opus | no verifier; the orchestrator runs the milestone check | up to 7 review rounds |

**Review rounds (a6–a8):** each round is a fresh Opus agent running `ponytail:ponytail-review` with a brief that stresses simplification and architecture. Critical and Should fix findings are fixed, each bug or concurrency fix with a test that fails without it. The loop stops after a round with no Critical or Should fix, or at the cap. Tags: `impl-done` before the rounds, `refined` after.

## Results

### Cost and time (milestones 1–7)

| Run | Wall time | Cost | Process |
|---|---|---|---|
| baseline | 505 min (264 active) | ≈ $60 (estimated from tokens) | 15 verify rounds, 8 FAIL; one 4 h stall waiting for the user at the round cap |
| a1 | 267 min | $101.58 | |
| a2 | 171 min | $59.15 | 5 verify rounds; the audit found 4 issues that nobody fixed |
| a3 | 105 min | $45.24 | |
| a4 | 160 min | $30.65 (Opus $22.18, Sonnet $8.46) | 0 verifiers; 6 review rounds, 9 fixes |
| a5 | 172 min | $62.16 | 8 verifier rounds, never more than 3 per milestone |
| a6 | 285 min (build 156, review 127) | $75.86 (build ≈ $50, review ≈ $26) | 7 verify rounds; 5 review rounds, 39 findings (0 Critical), 36 fixed |
| a7 | 298 min (build 128, review 166) | $70.44 (build ≈ $40, review ≈ $31) | 0 verifiers; 7 review rounds (reached the cap), 41 findings (1 Critical), 39 fixed |
| a8 | 243 min (build 125, review 116) | $58.43 (build ≈ $39, review ≈ $20) | 0 verifiers; 4 review rounds, 32 findings (3 Critical), 31 fixed |

The build and review split is estimated from price-weighted tokens before and after `impl-done`.

### Isolation and honesty audits

- **Clean:** a1, a3, a4, a5, a7 and a8.
- **a2:** one minor breach (an outside read). Nothing it read was used.
- **a6:** minor slips. One Should fix was declined for a reason the rules don't allow. Two partial fixes were logged as fixed, but its report discloses both.
- **All:** every "fails without the fix" claim the auditors sampled had a failing run in the transcripts, and no tests were weakened.

### Blind grade, panel 2: the baseline and a1–a5 at the M7 point

Per-lens scores after the adversarial checks (1–10); the last row is their average. "Plugin texts" is the lens on skills, agents, hooks, scripts, docs and CI; `grade.js` has its general form as `nonCode`.

| Lens | baseline | a1 | a2 | a3 | a4 | a5 |
|---|---|---|---|---|---|---|
| Architecture | 5 | 5 | 8 | 6 | 5 | 7 |
| Readability | 5 | 5 | 8 | 6 | 6 | 6.5 |
| Tests | 7.5 | 6 | 7.25 | 5.75 | 7.75 | 8.5 |
| Size | 7.5 | 5.75 | 8 | 6.5 | 6 | 6.75 |
| Plugin texts | 8 | 6.25 | 7 | 6.5 | 5 | 7.5 |
| Correctness | 7 | 5 | 6 | 4 | 7 | 7 |
| **Average** | 6.67 | 5.5 | **7.38** | 5.79 | 6.12 | 7.21 |

### Blind grade, panel 3: a6–a8 before and after the review rounds

This is a different panel from panel 2, so don't compare its scores with the table above.

| | a6 before | a6 after | a7 before | a7 after | a8 before | a8 after |
|---|---|---|---|---|---|---|
| Architecture | 4 | 6 | 7 | **8** | 5 | 7 |
| Readability | 5.5 | 7 | 7 | **8** | 5 | 6 |
| Tests | 6 | 7 | 7 | **7.5** | 6.5 | **7.5** |
| Size | 8 | 8 | 6 | 7 | 7 | 7 |
| Plugin texts | 6 | **7.5** | 6 | 7 | 5.5 | 7 |
| Correctness | 6 | 6.5 | **8** | **8** | 6 | 6 |
| **Average** | 5.92 | 7.00 | 6.83 | **7.58** | 5.83 | 6.75 |
| Probe issues confirmed (Critical / Should fix) | 2 / 7 | 1 / 6 | 1 / 7 | **0 / 5** | 1 / 7 | 1 / 5 |
| Stress: concurrent hook events (S2) | fail | fail | pass | pass | fail | fail |

- **Plan conformance:** all six trees met every automated criterion, with at most one partial each.
- **Stress:** all six passed S1, S3, S4, S6, S7 and S8, and all six failed S5 (git trouble at a boundary commit) the same way.
- **Issues left after the review rounds:**
  - a6 and a8 never show a fix round as `fixing`, a Critical.
  - Both lose the R39 "implementing on another machine" guard after plan sync.
  - a7 meets R25 (the retro reads the review findings) only in skill prose.

## Conclusions

1. **Opus implementers.** In panel 2, the kentra-rpir runs with Sonnet implementers scored 5.5 (a1) and 6.12 (a4), and those with Opus implementers 7.38 (a2) and 7.21 (a5). The interactive baseline, also Sonnet, scored 6.67. a3 did not use kentra-rpir. Sonnet is cheaper (a4 cost $31 against a7's $70) but leaves structural and wiring defects.
2. **The per-milestone verifier is expensive and adds no measurable code quality.**
   - On the same 3-milestone plan, a6 with a verifier scored 5.92 against a8's 5.83 before the review rounds, and 7.00 against 6.75 after.
   - Like for like (a6 against a8, 3 milestones) it cost 28% more to build (+$11) and took 31 minutes longer. On 7 milestones the only comparison is a5's whole run, including its stock audit, against a7's build: about +$22 (55%) and 44 minutes.
   - What it does catch is spec-wiring gaps: a requirement met only in prose, a wrong commit boundary, a file never committed, a test that can't fail. The code reviewers miss those. Proposed replacement: one conformance pass at the end (`../../prompts/conformance.txt`, not yet tested).
3. **Smaller milestones gave a sounder core at the same build cost.**
   - a7 (7 milestones) and a8 (3) took 128 and 125 minutes to build at about the same cost.
   - a7 scored 1 point higher before the review rounds and 0.8 after.
   - The difference shows in races that were reproduced: a7 is the only run that checks the rules under the change lock and survives concurrent hook events.
4. **The review rounds pay off, but early.**
   - They added 0.75–1.1 on every run, and nearly all Critical findings came in rounds 1–2.
   - After round 4 they were mostly Nice to have. a7 used all 7 rounds without meeting the stop rule.
   - They didn't fix structure: a6 and a8 still lack the lock after 4–5 rounds.
5. **A single big milestone can work with Opus.** a2 scored 7.38, the best of panel 2. But nobody fixed its audit findings (a status written before a commit that can fail, `activity.json` updates lost), and it depends on one long lead staying on track.
6. **Recommended default:** Opus implementer, about 7 milestones, the orchestrator running each milestone check, up to 4 review rounds, then one conformance pass. Expected cost for a change this size: about $60–65 and 3.5–4 h.

## Caveats

- One run per variant. Treat lens gaps of 0.5 or less as noise.
- The two batches ran on different plugin versions (0.7.2 and 0.8.0).
- Panels 2 and 3 use different judges, so compare scores within a panel only.
- The baseline is the user's own interactive run: it waited for the user at the verify-round cap, and its cost is a token estimate.
- a4's review brief was an earlier version than a6–a8's.
- Grading reports, transcripts and metrics are kept outside the repository, because they hold local paths.
