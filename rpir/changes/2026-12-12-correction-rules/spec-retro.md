# Retro — Working principles from user corrections

- **Change:** rpir/changes/2026-12-12-correction-rules · **Tier:** standard · **Commits:** 267ada7^1..267ada7, fa65c74^1..fa65c74, e8d18ef^1..e8d18ef, 90907ea^1..90907ea, 17f0f05^1..17f0f05, cd04e93^1..cd04e93, 1d922f6^1..1d922f6, d59fb40^1..d59fb40
- **Models:** other: opus · implementer: opus · reviewer: opus · researcher: opus · lookup: haiku · retro prepass: haiku · retro reader: sonnet · retro retro: opus
- **Versions:** kentra-rpir 0.8.4 · Claude Code 2.1.346 (1047 lines), then 2.1.347 (149 lines) · skills —
- **Sessions read:** <session-id>: plan · <session-id>: implement

Refs: `<transcripts>/` stands for the Claude Code project transcript directory of the umbrella repository; `<impl>` is `<transcripts>/<session-id>`, and `<plan>` is `<session-id>`. Repository paths are relative to the kentra-rpir root.

## Outcome

All eight milestones merged. M2, M6 and M7 each failed one verifier round and closed with a single fix round. M1, M3, M4, M5 and M8 passed first time, and the final full check on the integration branch was 34 pass, 0 fail (`<impl>.jsonl:2696`). No conformance agent ran (conformance agents: 0, and no conformance transcripts exist). Self-review did not run either, because the user released the change first. The impl-report's S and R tables are empty, so no finding below traces to an S or R row.

## Planning cost

| Session | Part | Role | Agents | Fresh tokens | Time |
|---|---|---|---|---|---|
| d5163886 | before the plan skill | main session | — | 124822 | 77.1 min wall |
| d5163886 | before the plan skill | workflow | 2 | 2942629 (2425194) | 11.3 min |
| d5163886 | plan stage | main session | — | 1230086 | 2799.5 min wall |
| d5163886 | plan stage | reviewer · full | 2 | 381595 | 12.8 min |
| d5163886 | plan stage | reviewer · diff | 6 | 358483 | 7.5 min |
| d5163886 | plan stage | lookup · nested | 7 | 489280 | 11.8 min |
| d5163886 | plan stage | researcher | 1 | 132200 | 6.7 min |
| d5163886 | plan stage | workflow | 3 | 960888 (807696) | 15.8 min |

Plan skill loaded at `<transcripts>/<plan>.jsonl:401`; work before it is not planning cost. A workflow row's Fresh tokens are followed by the Workflow tool's own count in parentheses. Question rounds: 8 · Status resets: 0 · Reviews: full 2, diff 6 · Research jobs: fact 0, premise 0, survey 1

## Research

| Report | Kind | Verdict · confidence | Rests on | Held up | Evidence |
|---|---|---|---|---|---|
| research/post-delivery-refactoring-review.md | survey | verified · medium | official tool docs and repos, peer-reviewed papers and arXiv preprints 2014-2026, Google eng-practices, community sources (Fowler bliki, c2 wiki) | not tested | The spec uses it only as a link in a non-goal (spec.md:47). No milestone reader cites it, and its Conclusion defers the gate-set premise to a spike that was never run (report line 9). Most sources predate the user's later 6-month cutoff (`<plan>.jsonl:1857`). |

## Implementation cost

| Milestone | Implementers | Iterations | Fresh tokens | Wall |
|---|---|---|---|---|
| M1 cli-and-pane | 2 | 0 | 254455 | 33.6 min |
| M2 config-and-stage-start | 2 | 0 | 92393 | 26.4 min |
| M3 build-agents | 2 | 0 | 117866 | 16.3 min |
| M4 planning-stage | 2 | 0 | 182042 | 33.1 min |
| M5 retro-workflow | 2 | 0 | 230519 | 19.5 min |
| M6 implement-flow | 4 | 0 | 259058 | 38.0 min |
| M7 self-review-and-review | 3 | 0 | 177043 | 24.4 min |
| M8 docs-and-release | 3 | 0 | 302541 | 35.5 min |

Conformance: 0 agents · — fresh tokens · — min wall. Orchestrator: 861568 fresh tokens · 22294.3 min wall. Fresh tokens = input + cache writes + output, each message counted once, in both cost tables. Time in the Planning cost table sums each agent's own span, so agents that overlap count twice. — means not measured.

## Self-report reconciliation

| Claim in impl-report.md | Verdict | Evidence |
|---|---|---|
| Milestones table Iterations column: M1 0, M2 1, M3 0, M4 0, M5 0, M6 1, M7 1, M8 0 | contradicted | The pre-pass gives iterations 0 for all eight milestones, and rpir state read while the report was written agrees (`<impl>.jsonl`, tool result toolu_01PxU4Wj3dauWvAsCrne2Rto, `"it":0` for every milestone). The report redefines Iterations as "verifier FAIL rounds" (impl-report.md:32); under that definition its 1s match the verifier FAILs (`<impl>/subagents/<session-id>.jsonl:86`, `<session-id>.jsonl:127`, `<session-id>.jsonl:126`). Each fix went to a fresh implementer, not a SendMessage resume, so counted as resumes the column is wrong for M2, M6 and M7. |
| Header: Claude Code 2.1.358 | contradicted | Every record of the build session carries `"version":"2.1.346"` or `"2.1.347"`. 2.1.358 is the output of `claude --version` run on 2026-12-29 while writing the report (tool result toolu_01PxU4Wj3dauWvAsCrne2Rto ends "2.1.358 (Claude Code)"), the binary installed 15 days later. |

22 other claims confirmed.

## Timeline

### Planning

| Step | Ref | Event |
|---|---|---|
| 1 | `<plan>.jsonl:12` | User asks for a workflow that mines past RPIR sessions for corrections; first Workflow run launched (pre-plan, rpir-feedback-rules wf_a169d6c2) |
| 2 | `<plan>.jsonl:154` | Mid-turn user message: "use haiku for the lookups obviously, Opus should only get the fragments..."; first run killed after ~408k tokens, relaunched as a Haiku-collect/Opus-synthesise run (2.0M tokens) **(decisive)** |
| 3 | `<plan>.jsonl:391` | User approves the strong rule candidates and tells the session to fold them into /kentra-rpir:plan |
| 4 | `<plan>.jsonl:401` | Plan skill loaded; spec drafted, improve-plugin picks added; user verdicts on registry findings at 495 |
| 5 | `<plan>.jsonl:606` | Side analyses (agent usage, advisor use) run inline in the plan session on user questions; spike tuned and advisor renamed spike-reasoner (806) |
| 6 | `<plan>.jsonl:1079` | User asks to update the spec to recent rpir changes ("the spec was started before that"); workflow spec-vs-rpir-main (329k tokens) finds spec written against 0.7.2 while main is 0.8.4 and that dropping the verifier reaches the rpir CLI (P2) **(decisive)** |
| 7 | `<plan>.jsonl:1318` | First full review (spec only): flags two critical unchecked claims (single Opus implementer matches lead; conformance replaces verifier) plus 11 other checks |
| 8 | `<plan>.jsonl:1366` | User asks for a wide research survey; researcher with 7 nested lookups dispatched; report post-delivery-refactoring-review.md and index row written |
| 9 | `<plan>.jsonl:1857` | User: sources older than 6 months are irrelevant; session notes the report mostly rests on older papers; survey result only links into a non-goal |
| 10 | `<plan>.jsonl:2020` | User accepts P3 and P4 (critical, unverified) as risks; premises recorded unverified with the user's acceptance |
| 11 | `<plan>.jsonl:2265` | User asks whether "inserted after every other milestone" means after the last implemented one; session finds the standard-mode blocked case would never reach conformance and widens requirement 23 **(decisive)** |
| 12 | `<plan>.jsonl:2615` | Joint full review of spec and plan: 11 spec checks and plan defects (greps that cannot fail, greps that reject required text, one-slug-per-repo conformance fix, old-role compat question) |
| 13 | `<plan>.jsonl:2740` | Session applies joint-review fixes and, on its own call, keeps old lead/verifier roles accepted for 0.8.x changes; no diff review of those fixes is dispatched before approval |
| 14 | `<plan>.jsonl:2759` | User: "we can do breaking changes, no need to preserve compatibility"; Workflow drop-compat edits spec/plan with its own diff review **(decisive)** |
| 15 | `<plan>.jsonl:2961` | Plan approved and committed as 5cc4700; session reports it kept the Backlog.md board migration as "one call I made" |
| 16 | `<plan>.jsonl:2964` | User: "nothing uses backlog yet, drop this"; edit made and a diff review dispatched (2989), which the user interrupted so the final edit has no completed review **(decisive)** |

### M1 cli-and-pane

| Step | Ref | Event |
|---|---|---|
| 1 | `<impl>.jsonl:328` | 11:35:53Z orchestrator dispatches Lead M1 (0.8.4 flow, lead plus verifier, run on the milestone that removes them) |
| 2 | `<impl>/subagents/<session-id>.jsonl:74` | 11:37:55Z lead splits the milestone into two pieces and dispatches implementer 1 (Go CLI) with exact command, event and state.json interface and the 11 contract tests listed by name |
| 3 | `<impl>/subagents/<session-id>.jsonl:127` | 11:42:49Z go vet error in the new pass_test.go (struct with a map compared with !=); implementer rewrites it with reflect.DeepEqual |
| 4 | `<impl>/subagents/<session-id>.jsonl:131` | Full go test run exceeds the 120s foreground timeout (cmd/rpir ~95s) and moves to the background; implementer waits with Monitor |
| 5 | `<impl>/subagents/<session-id>.jsonl:175` | TestHookIsSilentAndFast fails once at 201ms against a 200ms limit under parallel load; rerun passes; implementer leaves it alone and reports it |
| 6 | `<impl>/subagents/<session-id>.jsonl:207` | 11:50:21Z implementer 1 hands back DONE_WITH_CONCERNS (open design calls listed, none a spec conflict) |
| 7 | `<impl>/subagents/<session-id>.jsonl:136` | 11:50:48Z lead reviews the piece-1 diff, then dispatches implementer 2 (graph pane) as a fresh agent with the Go state.json shape fixed |
| 8 | `<impl>/subagents/<session-id>.jsonl:70` | Pane implementer's first check run fails two existing hooks tests (header truncation text, times row for waiting milestones); it judges both expected and updates the tests |
| 9 | `<impl>/subagents/<session-id>.jsonl:88` | 11:57:04Z pane implementer hands back DONE |
| 10 | `<impl>/subagents/<session-id>.jsonl:154` | Lead runs the milestone check and a paths check itself, then hands back STATUS: DONE (line 182) at 12:00:05Z; zero resumes of any implementer |
| 11 | `<impl>/subagents/<session-id>.jsonl:36` | 12:00:16Z verifier runs the check, each of the 11 named Go tests with -v, reads the diff and runs tests/run.sh (full exit 0) |
| 12 | `<impl>/subagents/<session-id>.jsonl:162` | 12:09:36Z verifier hand-back VERDICT: PASS, 14 criteria hold, no findings |
| 13 | `<impl>.jsonl:1565` | 12:09:42Z orchestrator records PASS, merges --no-ff, and runs a post-merge check whose go test result is piped through grep and "; true" |
| 14 | `<impl>.jsonl:1608` | 12:11:06Z milestone marked done, worktree and branch removed |

### M2 config-and-stage-start

| Step | Ref | Event |
|---|---|---|
| 1 | `<impl>/subagents/<session-id>.jsonl:49` | Lead dispatches implementer a9349184 with a fully specified prompt (decisions 1-5, check, paths) |
| 2 | `<impl>/subagents/<session-id>.jsonl:60` | Implementer commits f42b715, STATUS: DONE, check exit 0 (one self-caught bug: check_removed_keys overwrote global rc, renamed) |
| 3 | `<impl>/subagents/<session-id>.jsonl:86` | Verifier round 1 FAIL: awk keeps trailing spaces/CR in implement.mode, valid config exits 3 **(decisive)** |
| 4 | `<impl>/subagents/<session-id>.jsonl:95` | Lead dispatches fresh fix implementer a1ca8c1a with the finding and exact regex |
| 5 | `<impl>/subagents/<session-id>.jsonl:48` | Fix commit 0990d8b, adds trailing-whitespace test; gawk not available so tested macOS awk only |
| 6 | `<impl>/subagents/<session-id>.jsonl:113` | Verifier round 2 PASS; merged fa65c74 |

### M3 build-agents

| Step | Ref | Event |
|---|---|---|
| 1 | `<impl>/subagents/<session-id>.jsonl:63` | Lead dispatches implementer a1f46451 for coding principles and conformance agent |
| 2 | `<impl>/subagents/<session-id>.jsonl:67` | DONE_WITH_CONCERNS: full check command not in conformance inputs; did not run tests/run.sh as briefed |
| 3 | `<impl>/subagents/<session-id>.jsonl:56` | Second implementer rewrites implementer.md; STATUS: DONE, checks forbidden/validate exit 0 |
| 4 | `<impl>/subagents/<session-id>.jsonl:92` | Verifier ran full tests/run.sh (32 pass, 0 fail) plus grep checks; VERDICT: PASS with 5 human criteria pending and two low notes |

### M4 planning-stage

| Step | Ref | Event |
|---|---|---|
| 1 | `<impl>/subagents/<session-id>.jsonl:56` | Lead splits M4 into pieces and dispatches implementer a97531f1 for spike, researcher, spike-reasoner rename and improve skills; the prompt calls this "piece 1 of 3" and tells it to also run `sh tests/run.sh` |
| 2 | `<impl>/subagents/<session-id>.jsonl:71` | Piece 1 full `sh tests/run.sh` exits 1 ("FAIL - run.sh passes on the real tree (got [1], want [0])"); it reruns and gets exit 0, calls it transient (:108), and commits 330b68d |
| 3 | `<impl>/subagents/<session-id>.jsonl:110` | Lead spends about 25 minutes in `until` polling loops waiting for the commit; a `sleep 240` is blocked by the harness; several loops are moved to the background |
| 4 | `<impl>/subagents/<session-id>.jsonl:112` | Piece 1 hands back STATUS: DONE |
| 5 | `<impl>/subagents/<session-id>.jsonl:177` | Lead dispatches implementer a3bda012 for plan SKILL.md and reviewer.md; the prompt is "piece 2 of 2" with eleven numbered content items, and says tests/run.sh is not required because of the roughly 20 minute concurrent runs |
| 6 | `<impl>/subagents/<session-id>.jsonl:74` | Piece 2 hands back DONE_WITH_CONCERNS; it moved the whole review procedure from step 8 to step 6 and left reviewer-prompt.md unchanged |
| 7 | `<impl>/subagents/<session-id>.jsonl:199` | Lead hands back STATUS: DONE with "CONCERNS: none", folding piece 2's concerns into DECISIONS as "design notes, not failures" |
| 8 | `<impl>/subagents/<session-id>.jsonl:123` | Verifier hands back VERDICT: PASS; it reran the check and the full `sh tests/run.sh` (exit 0) and raised one advisory on reviewer.md's stale description |
| 9 | `<impl>.jsonl:1608` | Orchestrator merges M4 with --no-ff; no iterations were needed |

### M5 retro-workflow

| Step | Ref | Event |
|---|---|---|
| 1 | `<impl>.jsonl:402` | Lead M5 dispatched |
| 2 | `<impl>/subagents/<session-id>.jsonl:110` | Lead dispatches a second implementer "M5 retro agent and template prose" while the first (ad61a6b5) is still running |
| 3 | `<impl>/subagents/<session-id>.jsonl:129` | Lead hands back STATUS: DONE at 11:43:48, before ad61a6b5 reported |
| 4 | `<impl>/subagents/<session-id>.jsonl:112` | ad61a6b5 hand-back DONE at 11:52, 8 minutes after the lead's DONE |
| 5 | `<impl>/subagents/<session-id>.jsonl:128` | Verifier PASS |
| 6 | `<impl>.jsonl:1163` | Orchestrator merges 17f0f05 and runs check-workflows plus improvements test; output "all workflow checks passed", "pass 14", "fail 0" |

### M6 implement-flow

| Step | Ref | Event |
|---|---|---|
| 1 | `<impl>.jsonl:1643` | 12:11:43Z orchestrator dispatches Lead M6 implement-flow (old lead design, background); prompt file lead-m6.md carries the plan description plus "Guidance from the orchestrator" |
| 2 | `<impl>/subagents/<session-id>.jsonl:90` | 12:12:57Z lead splits the milestone into pieces and dispatches implementer a28e0d67 for templates/impl-report.md |
| 3 | `<impl>/subagents/<session-id>.jsonl:137` | 12:15:53Z lead is forced to hand back "STATUS: WAITING" while piece 1 still runs ("[handback-send-enforce] Your report has not been delivered"); the implementer's report arrives later as a message |
| 4 | `<impl>/subagents/<session-id>.jsonl:94` | 12:19:34Z a28e0d67 hands back STATUS: DONE (9a548b4) |
| 5 | `<impl>/subagents/<session-id>.jsonl:153` | 12:20:27Z lead dispatches a396e327 for SKILL.md, implementer-prompt.md and the four deletions, with a long Decisions list |
| 6 | `<impl>/subagents/<session-id>.jsonl:163` | 12:30:59Z a396e327 hands back DONE_WITH_CONCERNS (77ca13d), adding conformance-prompt.md and listing six concerns |
| 7 | `<impl>/subagents/<session-id>.jsonl:180` | 12:25:55Z lead reads the new conformance prompt and sees spec/plan paths would be wrong in a multi-repo plan; dispatches a38d4581 for a two-line fix (dd01d8b) |
| 8 | `<impl>/subagents/<session-id>.jsonl:215` | 12:3xZ lead settles the open concerns with one grep of scripts/stage-start.sh and "P6 covers the inserted milestone"; runs the check and tests/run.sh, exit 0 |
| 9 | `<impl>/subagents/<session-id>.jsonl:230` | 12:34:11Z lead hands back STATUS: DONE (dd01d8b) |
| 10 | `<impl>/subagents/<session-id>.jsonl:127` | 12:42:00Z verifier round 1: VERDICT: FAIL, one [intent] finding, a blocked milestone has no way to start again after resume **(decisive)** |
| 11 | `<impl>/subagents/<session-id>.jsonl:236` | 12:42:19Z lead dispatches fresh implementer a945fa38 with the finding verbatim; commit 17535c1 adds one bullet (12:42:39Z DONE) |
| 12 | `<impl>/subagents/<session-id>.jsonl:160` | 12:49:41Z verifier round 2: VERDICT: PASS, FINDINGS: none; orchestrator merges cd04e93 |

### M7 self-review-and-review

| Step | Ref | Event |
|---|---|---|
| 1 | `<impl>/subagents/<session-id>.jsonl:64` | Lead dispatches two implementers in sequence (self-review passes, then review stage and pass table); both hand back DONE or DONE_WITH_CONCERNS |
| 2 | `<impl>/subagents/<session-id>.jsonl:126` | Verifier round 1 FAIL with 3 findings: fixed rows have no reason, resume rule breaks the stop rule, templates/impl-report.md lacks `open` **(decisive)** |
| 3 | `<impl>/subagents/<session-id>.jsonl:62` | Fix implementer a2201649 hands back DONE in about 30s (commit fb9b1f8) |
| 4 | `<impl>/subagents/<session-id>.jsonl:139` | Verifier round 2 PASS, re-verified from scratch, findings none |
| 5 | `<impl>.jsonl:2423` | Orchestrator merges M7 --no-ff, reruns check-templates, check-forbidden and plugin validate, marks the milestone done, pushes |

### M8 docs-and-release

| Step | Ref | Event |
|---|---|---|
| 1 | `<impl>.jsonl:2443` | 13:15:10Z orchestrator dispatches a lead for M8, a lead that the plan itself removes from the flow elsewhere |
| 2 | `<impl>/subagents/<session-id>.jsonl:46` | 13:15:48Z lead dispatches implementer 1 to rewrite docs/process.md; the brief lists sections, requirements and a stale-word sweep (lead/verif/advisor/WAITING) but names no version-number sweep |
| 3 | `<impl>/subagents/<session-id>.jsonl:71` | 13:16:11Z probe Bash exit 1 (an ls/grep of cli and hooks run in the wrong directory); harmless exploration error |
| 4 | `<impl>/subagents/<session-id>.jsonl:248` | 13:24:50Z implementer 1 hands back STATUS: DONE (6e286dc), CONCERNS empty; process.md:189 still says 0.8.0 |
| 5 | `<impl>/subagents/<session-id>.jsonl:124` | 13:25:15Z lead dispatches implementer 2 for README, plugin.json 0.9.0 and the forbidden check; brief mentions min_rpir=0.9.0 for README Install only |
| 6 | `<impl>/subagents/<session-id>.jsonl:110` | 13:32:14Z implementer 2 hands back DONE_WITH_CONCERNS: process.md ~189 says older than 0.8.0 while stage-start.sh has min_rpir=0.9.0; left unchanged as the brief said |
| 7 | `<impl>/subagents/<session-id>.jsonl:153` | 13:32:25Z lead dispatches a third fresh implementer for a one-number fix in process.md:189 |
| 8 | `<impl>/subagents/<session-id>.jsonl:67` | 13:38:43Z implementer 3 hands back DONE (f8e4dd1), about 6 min for one number |
| 9 | `<impl>/subagents/<session-id>.jsonl:186` | 13:44:45Z lead runs the full suite itself and hands back STATUS: DONE, 34 pass 0 fail |
| 10 | `<impl>/subagents/<session-id>.jsonl:112` | 13:50:38Z verifier VERDICT: PASS, no findings; human criteria left pending |
| 11 | `<impl>.jsonl:2688` | 13:50:41Z orchestrator merges M8 (d59fb40) on the verifier's PASS; the merge command carries no check |
| 12 | `<impl>.jsonl:2696` | 13:55:41Z orchestrator runs the full check on the integration branch, 34 pass 0 fail |

## Findings

| Id | Class | Decisive step | How it made sense at the time | Severity |
|---|---|---|---|---|
| F1 | PROCESS | `<impl>.jsonl:328` | The change was built with the 0.8.x lead-plus-verifier flow it removes: leads ran M1, M4, M5, M6 and M8, a verifier ran on every milestone, no conformance agent ran and self-review did not run, so the empty S and R tables are not evidence of a clean change. The orchestrator ran on the installed plugin, whose agent list still offered kentra-rpir:lead and verifier (<session-id>:110), so it built with the process in force, treating the 0.9.0 change as not yet in effect for its own run. | medium |
| F2 | PROCESS | `<impl>.jsonl:1565` | M1's post-merge check `(cd cli && go test -count=1 ./... 2>&1 \| grep -v '^ok' ; true)` could not fail on Go, and M8 merged with no check in the merge command, running it five minutes later. A verifier PASS was in hand, so the orchestrator treated its own run as a confirmation it could filter for readable output, not as a gate whose exit status counts. | medium |
| F3 | ENV | `<impl>/subagents/<session-id>.jsonl:207` | Tests flaked under concurrent load (TestHookIsSilentAndFast at 201ms vs 200ms in M1; a nested run.sh assertion in M4), with no owner. Each implementer reran, saw a pass, and reported it under OBSERVED ("it looks like a timing flake under load. I left it alone"); nothing in its brief asked it to track a flake. | low |
| F4 | PROCESS | `<impl>/subagents/<session-id>.jsonl:56` | The M4 lead told a prose-only piece to run the full `sh tests/run.sh` on top of the milestone check, about 20 minutes under concurrent load, and the verifier ran it again. The repo's CLAUDE.md says to run `sh tests/run.sh`, and the lead applied that rule to every piece without weighing the plan's narrower check or the load. | low |
| F5 | MODEL | `<impl>/subagents/<session-id>.jsonl:110` | The M4 lead polled HEAD in about eight `until` loops for ~25 minutes, labelled a brief "piece 1 of 3" with two pieces, and said "CONCERNS: none" after piece 2's DONE_WITH_CONCERNS. It treated a foreground wait on HEAD as the way to wait for a background implementer and counted the concerns as design notes. | low |
| F6 | MODEL | `<impl>/subagents/<session-id>.jsonl:1` | M2's stage-start awk rejected a valid implement.mode with trailing spaces or CR and no comment; the verifier failed round 1 and a fix added `sub(/[ \t\r]*(#.*)?$/, "")` plus a regression test. The brief said to "tolerate inline comments and optional quotes", and the implementer handled exactly those two cases. | low |
| F7 | ENV | `<impl>/subagents/<session-id>.jsonl:48` | M2's awk was verified only with macOS awk; the awk still matches any nested `mode:` under implement:. No GNU awk was on the host, and implementer and verifier both said so rather than claim coverage. | low |
| F8 | PLAN | `<impl>/subagents/<session-id>.jsonl:92` | M3 leftovers: implementer.md adds QUESTION:/BLOCKER: hand-back lines the shared interface does not list, and conformance.md step 7 restates the clean-code rule. The implementer needed a way to hand back a question or blocker and the interface listed neither; the verifier graded these as notes. | low |
| F9 | MODEL | `<impl>/subagents/<session-id>.jsonl:177` | The M4 brief for agents/reviewer.md omitted the frontmatter description; the orchestrator later fixed it directly on the integration branch (342276f), a writes-outside-paths signal. The lead read the change as edits to the reviewer's procedure, and the orchestrator judged a one-line fix too small for a milestone round. | low |
| F10 | MODEL | skills/plan/SKILL.md:302 | Shipped inconsistency in plan step 6: line 263 "Wait until every critical premise's job has reported" vs line 302 "Research may still be running". Piece 2 moved the wait into step 6 and kept the agreement paragraph, which was not in its list of edits. | low |
| F11 | SPEC | rpir/changes/2026-12-12-correction-rules/spec.md:277 | Blocked mode was under-specified twice: conformance unreachable when standard mode blocks (found by the user in planning), and no restart path for the blocked milestone (M6 verifier FAIL). The spec described blocking as a change-level status transition, and writers and reviewers read that as covering the milestone's restart. | medium |
| F12 | PROCESS | rpir/changes/2026-12-12-correction-rules/spec.md:73 | Critical premises P2 and P6 were settled by the session's own code reading, and in M6 the lead closed concerns with an empty grep and the old P6 citation; `pass record --found ""` and `rpir plan sync` on an inserted milestone were never run. A code citation is legitimate evidence and the row read "verified", so lead and verifier treated it as settled. | medium |
| F13 | SPEC | rpir/changes/2026-12-12-correction-rules/spec.md:254 | The standard-mode grant of "another 7" iterations has nowhere to live in rpir, so it is lost on compaction. The requirement reads as behaviour, so nobody asked where its state would be stored. | low |
| F14 | PLAN | `<impl>/subagents/<session-id>.jsonl:126` | M7's self-review writes `open`, but M6's templates/impl-report.md listed only `fixed <sha> · declined: <reason>`; fixed later outside the recorded milestones. The plan split the template from the skill without a shared interface for resolution values, and M7's path limit kept its fix out of the template. | low |
| F15 | MODEL | `<impl>/subagents/<session-id>.jsonl:46` | M8 needed a third fresh implementer (~6 min, 35k tokens) to change the 0.8.0 stage minimum in process.md:189 to 0.9.0. The lead took "stale" to mean the removed role names, then used fresh, path-limited implementers as its only means of editing. The user notes the project is already on 0.9.1; the plan fixed M8's target at 0.9.0, and stage-start.sh, the README and plugin.json all say 0.9.0. | low |
| F16 | PROCESS | `<impl>/subagents/<session-id>.jsonl:86` | M1's verifier found stale leadRounds/verifierFails fixture names and left them to M5, which rewrote them; the hand-off worked. The file was outside M1's paths and the plan gave it to M5. | low |
| F17 | MODEL | `<plan>.jsonl:154` | The first pre-plan Workflow run had Opus read the whole corpus; the user intervened and the run was killed after ~408k tokens. The session framed mining as one synthesis task; the global Haiku-collect/Opus-synthesise rule was in context but not applied to a workflow written before the plan skill loaded. | medium |
| F18 | PROCESS | `<plan>.jsonl:444` | The spec was drafted against the loaded 0.7.2 plugin while main was 0.8.4; a ~329k-token workflow reconciled it and found the new critical P2. The loaded skills looked like the current baseline, and the plan skill does not ask for the source repository's version. The user's correction that the project is already on 0.9.1 points to the same gap. | medium |
| F19 | SPEC | `<plan>.jsonl:1318` | The two central premises P3 and P4 were raised by the first full review, not the session, and accepted as risks (spec.md:70-71); implementation never tested them. The session treated dropping the lead and verifier as a design choice, seeing only the CLI dependency as a premise. | medium |
| F20 | MODEL | `<plan>.jsonl:2740` | The session added backward compatibility (old roles accepted, Backlog.md Blocked-column migration) that the user rejected, the second after approval, costing a drop-compat Workflow and another edit round. It assumed existing installs and boards had state worth preserving, and told the user these were "calls I made". | medium |
| F21 | PLAN | `<plan>.jsonl:2685` | The joint review caught plan-writer defects; the fixes after it went to approval with no diff review. The session judged them "small: tighter checks, risk notes, and the slug reserved". | medium |
| F22 | PROCESS | `<plan>.jsonl:2994` | The final edit (dropping the board migration) came after approval and commit 5cc4700, and its diff review was interrupted by the user. The session dispatched the review as required and expected it to finish. | low |
| F23 | PROCESS | `<plan>.jsonl:2401` | The planning log drops mid-turn queued user messages, so the joint reviewer flagged an answered decision ("a) yeah do that") as open. The reviewer took the log as the complete record. | low |
| F24 | PROCESS | rpir/changes/2026-12-12-correction-rules/spec.md:47 | The survey (~620k fresh tokens) feeds only a link in a non-goal, defers its premise to a spike never run, and predates the user's 6-month cutoff. The user asked for a wide survey and the session dispatched it as requested, before the cutoff was stated. | low |

## What went well

- Dispatch prompts that gave exact commands, interfaces and named tests got first-pass hits in M1, M3 and M4 (<session-id>.jsonl:74).
- Verifiers ran the checks and the full tests/run.sh themselves. They caught three real defects before merge: M2's awk, M6's blocked-resume gap, and M7's resolution and stop-rule contradictions. Each closed in one fix round.
- The M6 lead read the new conformance prompt itself and caught a multi-repo spec/plan path bug before the verifier did (<session-id>.jsonl:180).
- Implementers reported out-of-scope problems under OBSERVED or CONCERNS instead of editing outside their paths, and every milestone diff stayed inside its paths.
- Planning reviews caught real defects. Critical unverified premises P3 and P4 went to the user and were recorded as accepted risks.
- The session reported its own judgement calls to the user, so the compatibility scope could be reversed cheaply.

## Open questions

- Whether skills/plan/SKILL.md step 6 is a real contradiction (line 263 vs line 302) or means only normal-premise jobs may still be running (F10); not confirmed as a defect.
- Whether the inserted conformance-fixes milestone and `pass record --found ""` work on a live change: no conformance pass ran, and neither was exercised (F1, F12).
- Whether P3 (one Opus implementer matches the lead's quality) and P4 (one conformance pass replaces the per-milestone verifier) hold: the change was built with leads and verifiers, so implementation never tested them (F19).
- Whether the flaky TestHookIsSilentAndFast and the M4 nested run.sh assertion will fail a later check; the run.sh failure's cause was never confirmed (F3).
- Whether M2's awk behaves the same under GNU awk (F7).
- Which kentra-rpir version is current: the user says the project is already on 0.9.1, while this change targeted and shipped 0.9.0 and ran on 0.8.4 (F15, F18).
