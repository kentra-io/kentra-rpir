# Retro — State CLI, stage flow and Backlog.md tracker

- **Change:** /path/to/project/rpir/changes/2026-11-30-state-cli-backlog · **Tier:** standard · **Commits:** kentra-rpir: 46804c1^1..46804c1, 4301c9b^1..4301c9b, 6b2fbd0^1..6b2fbd0, f7c4894^1..f7c4894, f72f335^1..f72f335, cb4854a^1..cb4854a, e6c54ac^1..e6c54ac, 402bd90^1..402bd90; kentra-factory: a051848^1..a051848
- **Models:** lead: opus, verifier: opus, implementer: sonnet, spike: sonnet, spike: opus, researcher: opus, lookup: haiku, advisor: opus, reviewer: opus, other: haiku, other: sonnet, other: opus, retro prepass: haiku, retro reader: sonnet, retro retro: opus
- **Versions:** kentra-rpir 0.7.2 · Claude Code 2.1.346 · skills —
- **Sessions read:** <session-id>: plan, <session-id>: implement

## Outcome

All nine milestones ended with a verifier PASS, but only four passed on the first verification: M3, M6, M8 and M9. M1, M2 and M5 each failed once. M4 failed twice. M7 failed three times and needed a fifth fix round, which the user approved. Every failure was fixed by a narrow round, and no verified behaviour regressed. Several milestones still have human criteria pending: the M3 tag release and tap push, the M5 skill flows, the M6 timers and click, and the M8 and M9 boards. Their PASS covers the machine checks only.

## Planning cost

| Session | Part | Role | Agents | Fresh tokens | Time |
|---|---|---|---|---|---|
| <session-id> | before the plan skill | main session | — | 0 | 19.9 min wall |
| <session-id> | plan stage | main session | — | 5,022,467 | 22,640.1 min wall |
| <session-id> | plan stage | reviewer · full | 2 | 390,128 | 14.3 min |
| <session-id> | plan stage | reviewer · diff | 3 | 361,001 | 10.1 min |
| <session-id> | plan stage | lookup · nested | 54 | 3,519,516 | 68.7 min |
| <session-id> | plan stage | spike | 15 | 1,129,966 | 64.7 min |
| <session-id> | plan stage | researcher | 10 | 861,020 | 59.7 min |
| <session-id> | plan stage | advisor | 7 | 283,299 | 6.0 min |
| <session-id> | plan stage | workflow | 24 | 23,096,501 (11,006,899) | 290.0 min |
| <session-id> | plan stage | other | 13 | 1,239,341 | 32.2 min |

Plan skill loaded at <transcripts>/<session-id>.jsonl:51; work before it is not planning cost. A workflow row's Fresh tokens are followed by the Workflow tool's own count in parentheses. Question rounds: 23 · Status resets: 0 · Reviews: full 2, diff 3 · Research jobs: fact 0, premise 15, survey 10

These figures cover the whole session, which carried four changes; see F35. The C1 plan skill loads at <session-id>.jsonl:11856.

## Research

| Report | Kind | Verdict · confidence | Rests on | Held up | Evidence |
|---|---|---|---|---|---|
| research/merge-with-dirty-main.md | premise | verified (P1, critical) · medium | experiment in a throwaway repo, git 2.50.1 only; no advisor | not tested | No milestone reader cites P1 or reports a merge-with-dirty-main failure. The stage-boundary merges ran without incident, but no criterion exercised the premise directly. |
| research/subagent-hook-agent-id.md | premise | verified (P6, critical, headless part) · high | official hooks docs plus an experiment on Claude Code 2.1.346, headless; advisor ran | held | The ordering the report describes (hooks may fire before or after `agent add`) is what M2's real hook link writes (agent-<agent-id>.jsonl:172). M6's hooks and pane passed verification (agent-<agent-id>.jsonl:88). The live human criterion is pending. |
| research/subagent-hook-interactive.md | premise | verified (P6, interactive part) · medium | one interactive tmux run with haiku (n=1); advisor ran | not tested | M6's human criterion, which would exercise interactive hooks, is still pending (agent-<agent-id>.jsonl:88 '1 pending (human)'). |
| research/backlog-no-branch-scan.md | premise | verified (P7, normal) · high | Backlog.md v1.57.4 source (3f6349b); no experiments | held | In M7, the final verifier re-ran the 26 named tests with RPIR_REQUIRE_TOOLS=1 and Backlog.md 1.57.4, and they passed (agent-<agent-id>.jsonl:124). The M7 reader says P2, P7 and P9 held. |
| research/backlog-released-1-57-4.md | premise | verified (P2, critical; also cited for P3) · high | experiments on the released npm 1.57.4, re-run by the advisor | held | The M7 adapter projects through `task list --json` and passed (agent-<agent-id>.jsonl:124). M8's `backlog task list --json` showed 9 tasks (agent-<agent-id>.jsonl:106). The P3 row's citation of 92be610 is not supported by this report (F33). |
| research/goreleaser-subdir-module.md | premise | verified (PL1, normal) · medium | official GoReleaser docs and v2.17.1 source; no experiment | held | The core conclusion held: the snapshot builds 4 archives with `workdir: cli` (agent-<agent-id>.jsonl:92). The report's flagged inference that `files:` entries do not resolve from cli/ was borne out. The plan's `../LICENSE` guess failed (agent-<agent-id>.jsonl:42 'globbing failed for pattern ../LICENSE'), and that is the plan's error, not the report's (F10). |
| research/backlog-milestones-as-epics.md | premise | verified (P9, critical) · high | v1.57.4 source plus npm-release experiments; advisor ran | held | M7 keeps the milestone id as m-N and passed, and M8's board shows TASK-1 under m-0 (agent-<agent-id>.jsonl:35 'TASK-1 Implementing m-0'). The web board grouping is still unseen. |
| research/claim-ref-on-github.md | premise | verified (P10, critical) · high | main-session experiments on github.com, 5 race rounds, git 2.50.1; no research job or advisor | not tested | The M2 claim tests used a local bare repository, not GitHub. The verifier ran the race by hand and found the code correct (agent-<agent-id>.jsonl:137), but the claim path on GitHub was not exercised during implementation. |
| research/plan-review-yield.md | survey | verified (P8, normal): keep the plan review · high, by a proxy ('valuable' was judged from the review text) | 44 reviewer reports from 9 sessions, one user, classified by Haiku and re-checked by Opus | held | This change's joint review found S1-S10, including P2's wrong build (2037bb73…jsonl:12833). That fits the survey's conclusion, though the reviews missed the term clashes (F31) and the M5 and M7 plan defects (F17, F27). |

## Implementation cost

| Milestone | Lead rounds | Implementers | Verify rounds (fresh / resumed) | Waits | Fresh tokens: lead / implementers / verifiers | Wall |
|---|---|---|---|---|---|---|
| M1 cli-core | 0 | 0 | — (— / —) | — | — / — / — | — |
| M2 cli-run | 0 | 0 | — (— / —) | — | — / — / — | — |
| M3 cli-release | 0 | 0 | — (— / —) | — | — / — / — | — |
| M4 stages-on-state | 0 | 0 | — (— / —) | — | — / — / — | — |
| M5 stage-flow | 0 | 0 | — (— / —) | — | — / — / — | — |
| M6 pane-and-hooks | 0 | 0 | — (— / —) | — | — / — / — | — |
| M7 backlog-adapter | 0 | 0 | — (— / —) | — | — / — / — | — |
| M8 factory-tracker | 0 | 0 | — (— / —) | — | — / — / — | — |
| M9 rpir-board | 0 | 0 | — (— / —) | — | — / — / — | — |

Orchestrator: 930,904 fresh tokens · 1,149.6 min wall. Fresh tokens = input + cache writes + output, each message counted once, in both cost tables. Time in the Planning cost table sums each agent's own span, so agents that overlap count twice. — means not measured.

The lead-round and implementer counts of 0 are the pre-pass values; the reconciliation below shows they are not the real counts.

## Self-report reconciliation

| Claim in impl-report.md | Verdict | Evidence |
|---|---|---|
| Note on the pre-pass counts: they give leadRounds 0 and implementers 0 for every milestone, and null verify counts. They cannot be the real counts, so every table count below was checked against the subagent .meta.json files (agentType/description) and the readers' timelines. | unsupported | Pre-pass JSON: {"number":1,"slug":"cli-core","leadRounds":0,"implementers":0,"verifyRounds":null...} for all 9 milestones, yet subagents/ holds 54 implementer/verifier transcripts for these milestones (e.g. agent-<agent-id>.meta.json ["kentra-rpir:implementer","M1 Go module and core packages"]). |
| M1 cli-core: 5 implementers | contradicted | Six M1 implementer transcripts: a8e8fa42be6da0960 'M1 Go module and core packages', ae874d3f7de75915f 'M1 rpir commands and lifecycle', aff0901baa31607a1 'M1 epics in rpir', a227483f873c808f4 'M1 drop committed rpir binary', a8c7a41ed70adefc9 'M1 tighten commit-count asserts', a0a4761ce102ee269 'M1 fix round 2 findings'. |
| M2 cli-run: 4 implementers | contradicted | Five M2 implementers: ad7dd363cc6843a8f 'state derivation and run', a570f59a3bc9234fd 'plan sync and run commands', aa923d7ed98f400dd 'hooks and pending events', ac523347b520aad58 'claims on the remote', ad449dd3082b5dead 'M2 fix round test gaps'. |
| M4 stages-on-state: 4 implementers | contradicted | Seven M4 implementers: ace8a64b0ed4e8fbd, afe9deef3a5f0a10d, a3bdfe8f34ece0171, ac935f2616ad78dca (pieces 1-4), aa4325292c9288ae8 'M4 fix round 2', aecba200847d66b94 'M4 plan done conditions', a3d89627b2096634d 'M4 fix round 3'. |
| M4: two other round-1 findings were settled without a code change (process.md describing M6's hooks, the plan.ts stopgap moot after M6) | unsupported | The orchestrator transcript mentions 'moot' 20 times, but the readers do not cover these two findings and this check did not trace them. |
| M5 stage-flow: 3 implementers | contradicted | Five M5 implementers: a0157490e8565aea5, aa42aa91b3102c542, a3524db60e77b73fa, aeb217154d62edb6f 'M5 retro reads findings', a3656ece7d9fa49cb 'M5 complete merged-branch fixes'. |
| M6 observed: the timer jump is cosmetic | unsupported | The verifier says 'I did not reproduce this' (a1b3de006115bdd2a:88). The readers' M6 finding notes that no test covers it and the human timer criterion is untested. |

43 other claims confirmed.

## Timeline

### Planning

| Step | Ref | Event |
|---|---|---|
| 1 | <session-id>.jsonl:11856 | C1 plan skill loads at the start of this change (2026-11-30). The cost table's planStartRef :51 is the homelab plan in the same session. Nothing before it belongs to C1 except the layout migration. |
| 2 | planning-log.jsonl:8 | Stage start refuses the old layout. User approves migrating kentra-rpir to the 0.7.2 layout, which is committed as 7f378dc. |
| 3 | <session-id>.jsonl:11992 | Workflow c1-state-surface (4 agents, 229,830 tokens) maps where kentra-rpir reads and writes change state, run before the first questions. |
| 4 | planning-log.jsonl:30 | Five long questions go out. The user answers ten days later, on 2026-12-12. |
| 5 | <session-id>.jsonl:12156 | User returns after the gap and asks which message a quoted line came from and where he left off. |
| 6 | <session-id>.jsonl:12421 | Workflow plan-review-yield (10 agents, 537,073 tokens) answers the user's rule on whether to keep the plan review. Result: keep it, 9 of 9 plans had valuable findings. |
| 7 | planning-log.jsonl:52 | Two critical premises queued as spikes: merge-with-dirty-main (P1) and subagent-hook-agent-id (P6). |
| 8 | planning-log.jsonl:94 | User agrees the spec. Plan is written with milestoned-plan-dag plan-author and validated (lines 100-104). |
| 9 | planning-log.jsonl:109 | Joint full review dispatched, together with the PL1 goreleaser spike. |
| 10 | <session-id>.jsonl:12833 | Full review returns with S1-S10. It finds that P2 cites a local build, 92be610, not the 1.57.4 tag, and raises four decisions for the user. |
| 11 | planning-log.jsonl:121 | Re-check spikes started for P2 (released Backlog.md 1.57.4) and P6 (interactive hooks). The P2 spike's leftover work re-sends its report and is stopped at line 130. |
| 12 | planning-log.jsonl:133 | User: "what answers? give me the questions in full". |
| 13 | planning-log.jsonl:139 | User answers the four decisions and points out that Backlog.md's milestone clashes with rpir's epic. This adds epics, cross-repo tasks and spike 7. |
| 14 | planning-log.jsonl:164 | Diff review 1 runs over the review fixes, the research results and the four answers. |
| 15 | planning-log.jsonl:170 | User: "is card a factory concept or backlog concept?" The spec used "card" about 60 times. After the rename (line 173) a background agent rewrites the spec. |
| 16 | planning-log.jsonl:197 | Diff review 2 over the rename, the rewrite and the user's answers. |
| 17 | <session-id>.jsonl:13528 | The agent's question 3 recommends option a: "Every change of a change's status is a commit point. That's about six commits over a change's life". The user picks a) at planning-log.jsonl:183. **(decisive)** |
| 18 | planning-log.jsonl:207 | User rejects the commit design: "that's not what I want I think? ... way too granular". Line 209 asks for commits only at stage boundaries, on the integration branch. |
| 19 | planning-log.jsonl:211 | User adds the requirement that a claim shows whether someone has picked up a change. The agent proposes a git-ref claim, and the user asks to test it on GitHub (line 213). |
| 20 | planning-log.jsonl:217 | Main session races two simultaneous claim pushes five times on github.com, deletes the test refs, and writes the P10 report and index row itself. No research job and no advisor. |
| 21 | planning-log.jsonl:233 | Full review of the reworked spec and plan, then 16 fixes by an implementer (line 236) and a confirming diff review (line 244). A further implementer applies the confirming review's fixes (line 247). |
| 22 | <session-id>.jsonl:14354 | The agent presents the result and says it ran no review after the last round of fixes. The user approves at line 14416 and the status is set to planned. |

### M1 cli-core

| Step | Ref | Event |
|---|---|---|
| 1 | agent-<agent-id>.jsonl:80 | Lead briefs piece 1 (Go module, events, state, spec, project, CI and run.sh wiring); implementer a8e8fa42be6da0960 commits 73c4101. |
| 2 | agent-<agent-id>.jsonl:119 | Lead briefs piece 2 (rpir commands and lifecycle). The brief's `change create` and `change cancel` rules are looser than the plan's decisions; implementer commits 6854603. |
| 3 | agent-<agent-id>.jsonl:150 | Lead reviews piece 2: "boundary logic matches the decisions". The cancel-from-remote-only-branch gap is not caught. **(decisive)** |
| 4 | agent-<agent-id>.jsonl:151 | Lead briefs piece 3 (epics, spec template epic: line); implementer commits 315e08f. |
| 5 | agent-<agent-id>.jsonl:176 | Lead finds a 4 MB build binary cli/cmd/rpir/rpir committed in piece 3; dispatches a fix implementer that amends the commit (2661019) and adds a .gitignore. |
| 6 | agent-<agent-id>.jsonl:221 | Lead maps criteria to assertions, finds two commit-count asserts weaker than 'one commit', dispatches a test fix (dcaea4a). |
| 7 | agent-<agent-id>.jsonl:250 | Lead hands back STATUS: DONE at dcaea4a with the check at exit 0. |
| 8 | agent-<agent-id>.jsonl:95 | Verifier returns VERDICT: FAIL. The check passes and 18 criteria hold, but four findings remain: cancel with a remote-only branch, create on an existing spec, no lock around record, a stale CLAUDE.md bullet. |
| 9 | agent-<agent-id>.jsonl:252 | The orchestrator relays the findings as round 2 and settles two of them: create imports an existing spec, and the lock is added in this milestone. |
| 10 | agent-<agent-id>.jsonl:260 | Lead briefs the round-2 implementer a0a4761ce102ee269 and prescribes `syscall.Flock`; the commit is 915df05. |
| 11 | agent-<agent-id>.jsonl:283 | Lead hands back DONE at 915df05. |
| 12 | agent-<agent-id>.jsonl:120 | Verifier re-verifies from scratch: PASS, 18 criteria, no findings. It notes that syscall.Flock breaks `GOOS=windows go build` and routes that to milestone 3. |

### M2 cli-run

| Step | Ref | Event |
|---|---|---|
| 1 | agent-<agent-id>.jsonl:91 | Lead M2 briefs piece 2 (plan sync). The brief describes TestSyncInsertsEditsDrops as a 'second plan' that inserts, edits and removes, which the implementer reads as two syncs. |
| 2 | agent-<agent-id>.jsonl:90 | Lead reviews piece 1 and approves it: 'Piece 1 is good.' Pieces 2 to 4 are reviewed from the diff, mostly the production code. No transcript shows the tests being read against the plan criteria. |
| 3 | agent-<agent-id>.jsonl:142 | Lead briefs piece 4 (claims). It loosens two criteria: the race test's release becomes 'the winner runs `rpir claim release <change>` (or the loser `--force`)', and the lease check becomes 'the log's claim-taken sequence is old then new', with the concurrent check 'optional'. **(decisive)** |
| 4 | agent-<agent-id>.jsonl:188 | Lead hands back STATUS: DONE. The run passes with 86 pass and 0 fail, and all 25 named criterion tests are listed as passing. Test names and pass status were checked, not the criteria text. |
| 5 | agent-<agent-id>.jsonl:137 | Verifier returns VERDICT: FAIL with 21 criteria holding and 4 failing: TestClaimRace, TestHolderRetakes, TestSyncInsertsEditsDrops, and one it is unsure about (TestRebuildEqualsIncrementalRun). It also flags a dead branch in plan.go. It confirms by hand that the code behaves correctly. |
| 6 | agent-<agent-id>.jsonl:172 | Orchestrator relays the findings verbatim as 'Round 2'. The lead briefs a fix implementer to tighten the four tests and delete the dead loop, with no behaviour change. |
| 7 | agent-<agent-id>.jsonl:209 | Lead hands back DONE at 6fbca21 with the fix round committed. |
| 8 | agent-<agent-id>.jsonl:139 | Verifier is resumed ('Re-verify M2'). It re-runs the check and re-reads the diff, and returns VERDICT: PASS with 25 of 25 criteria holding. The branch is then merged as 4301c9b. |

### M3 cli-release

| Step | Ref | Event |
|---|---|---|
| 1 | agent-<agent-id>.jsonl:43 | Lead briefs one implementer for the whole milestone (3 files). The brief copies the plan's PL1 guess: archive files `../LICENSE` and `../README.md`, with a src/dst fallback if rejected. |
| 2 | agent-<agent-id>.jsonl:59 | Implementer 1 hands back DONE_WITH_CONCERNS (5ab9bcc). Both `../` forms failed, so it ran GoReleaser from the repo root with `--config cli/.goreleaser.yaml` and `dir: cli`, and release.yml lost `workdir`. This broke the contract's 'in cli/' and the plan decision 'working in cli/'. **(decisive)** |
| 3 | agent-<agent-id>.jsonl:73 | Lead re-runs the contract check in cli/ itself: `goreleaser check` passes, the snapshot fails with `cd: cli: No such file or directory`. |
| 4 | agent-<agent-id>.jsonl:79 | Lead tries the src/dst form with an absolute path in a scratch clone and gets the same `invalid argument` glob failure, so the PL1 assumption is confirmed false. |
| 5 | agent-<agent-id>.jsonl:85 | Lead dispatches a fix implementer. It restores cli/ as the working directory (plain `go mod download`, `workdir: cli`) and makes the archive binary-only (`files: [none*]`). |
| 6 | agent-<agent-id>.jsonl:92 | Fix implementer returns DONE (650ac7d). check exits 0, the snapshot builds 4 archives, and `rpir --version` prints the snapshot version. |
| 7 | agent-<agent-id>.jsonl:113 | Lead hands back DONE. It re-ran the checks, reports the PL1 deviation, marks the human secret criterion pending, and says the real tag run is untested. |
| 8 | agent-<agent-id>.jsonl:56 | Fresh verifier returns PASS: 2 criteria hold and 1 is pending. It ran the snapshot, tried `../LICENSE` itself, compared the config with the milestoned-plan-dag template, and raised two non-blocking findings (no LICENSE in the archive, no gitignore for cli/dist). |

### M4 stages-on-state

| Step | Ref | Event |
|---|---|---|
| 1 | agent-<agent-id>.jsonl:52 | Lead (Opus) reads the brief and spec, builds the CLI from cli/ and probes `rpir show` and `rpir list` on the demo project to learn the real outputs before briefing. |
| 2 | agent-<agent-id>.jsonl:75 | Piece 1 brief: stage-start.sh version gate, tracking check, claim take, demo epic fixture, demo log test, claimLabel, 0.8.0. Implementer ace8a64b0ed4e8fbd finishes in about 3 minutes (16:38-16:40); the lead accepts it at line 131. |
| 3 | agent-<agent-id>.jsonl:102 | Lead greps the spec for the small tier, finds nothing, reads cli/cmd/rpir/plan.go, and decides in the piece 2 brief that implement writes a one-milestone plan.yaml for the small tier. **(decisive)** |
| 4 | agent-<agent-id>.jsonl:132 | Piece 2 brief (implement skill on rpir, 'piece 2 of 3'). Implementer afe9deef3a5f0a10d returns DONE_WITH_CONCERNS (0.4.0 plan migration edits main; claim release comes before the other repos' push). Lead says at line 186 'Piece 2 is acceptable' and folds the two fixes into the next brief. |
| 5 | agent-<agent-id>.jsonl:187 | Piece 3 brief, now 'piece 3 of 4' (plan and review skills, claims, epic link, amend during implement, two implement fixes). Implementer a3bdfe8f34ece0171 returns DONE; lead says at line 208 'Piece 3 is good'. |
| 6 | agent-<agent-id>.jsonl:209 | Piece 4 brief (docs/process.md, README, check-forbidden scoped patterns). Implementer ac935f2616ad78dca returns DONE_WITH_CONCERNS (pane text); lead accepts it at line 229. |
| 7 | agent-<agent-id>.jsonl:243 | Lead's first hand-back: STATUS: DONE, sh tests/run.sh exit 0 with 526 ok lines. Four commits, head 806b5a6. |
| 8 | agent-<agent-id>.jsonl:104 | Verify round 1 (fresh verifier a0048c44ae14264b0): VERDICT: FAIL. The six test criteria hold. Findings: review step 1 still expects `status: in-review` in main, plan resume skips an implementing change, process.md has the rpir calls in the wrong order, 5 new shellcheck findings, and claimLabel text is duplicated in three skills. |
| 9 | agent-<agent-id>.jsonl:245 | Orchestrator relays the FAIL to the lead with guidance and adds a stale pane-wording item from M6's verifier. Lead dispatches fix round 2 (aa4325292c9288ae8, line 255), then a follow-up (aecba200847d66b94, line 278) because the round 2 edit left plan step 10 without its done condition. |
| 10 | agent-<agent-id>.jsonl:124 | Verify round 2 (a second, fresh verifier abf7a207a7227761b): VERDICT: FAIL. process.md and the plan/implement skills disagree on the small tier, and the plan skill has two lead-ins for one list. The verifier also did not check `rpir change step report` while implementing. |
| 11 | agent-<agent-id>.jsonl:301 | Lead dispatches fix round 3 (a3d89627b2096634d, line 317) with its own sweep of review, README and process.md. It runs implementing, `change step report` and `change status in-review` against a built CLI (line 305); all exit 0. |
| 12 | agent-<agent-id>.jsonl:136 | Re-verify (SendMessage resume of abf7a207a7227761b) at 74d6514: VERDICT: PASS, no findings, five human criteria pending. |

### M5 stage-flow

| Step | Ref | Event |
|---|---|---|
| 1 | agent-<agent-id>.jsonl:1 | Lead M5 starts (17:18Z); brief lead-m5.md carries the plan's paths, which list no workflows/, agents/ or tests/workflow-fixtures.mjs, though R25 (retro reads findings) is mapped to M5 |
| 2 | agent-<agent-id>.jsonl:78 | Lead cuts the work into 3 pieces and dispatches implementer 1 (self-review skill, implement hand-off, config, template, check-templates); commit d2f4340 |
| 3 | agent-<agent-id>.jsonl:1 | Implementer 2 (review rewrite and complete skill), commit f422305; implementer 3 (docs/process.md, README), commit ebf4586 |
| 4 | agent-<agent-id>.jsonl:183 | Lead's first hand-back: STATUS DONE, CONCERNS none, with the R25 gap only under OBSERVED **(decisive)** |
| 5 | agent-<agent-id>.jsonl:101 | Verifier 1 (17:32Z): VERDICT FAIL with 5 findings (R25 retro input missing, agents/retro.md stale, spec-retro whenToUse stale, squash-merge loss in complete, self-review session not registered) |
| 6 | agent-<agent-id>.jsonl:185 | Orchestrator adjusts plan paths (commit b8763e1, adds workflows/spec-retro.js, tests/workflow-fixtures.mjs, agents/retro.md and a spec-retro criterion) and resumes the lead with the findings; two fix-round implementers commit d62d57b and 5f17d5a |
| 7 | agent-<agent-id>.jsonl:14 | Verifier 2 (fresh, 17:44Z): VERDICT PASS, no findings; 5 human criteria still pending |

### M6 pane-and-hooks

| Step | Ref | Event |
|---|---|---|
| 1 | agent-<agent-id>.jsonl:20 | Lead M6 (opus) reads its brief: three hooks in hooks.json, pane reads state.json and activity.json only, transcript parsing deleted; one human criterion pending. |
| 2 | agent-<agent-id>.jsonl:68 | Lead runs the baseline `sh tests/run.sh` at 4301c9b (exit 0), then reads state.go, hook.go, register.tsx, layout.ts and check-templates.sh to cut two pieces. |
| 3 | agent-<agent-id>.jsonl:80 | Piece 1 brief to a sonnet implementer: hooks.json entries plus check-templates.sh swapping the first-line pin for a `check_hooks` grep check with self-tests. |
| 4 | agent-<agent-id>.jsonl:35 | Piece 1 hands back STATUS: DONE (commit 6a90d0f, 86 mod tests pass); lead waits by polling git HEAD with Monitor. |
| 5 | agent-<agent-id>.jsonl:116 | Piece 2 brief: pane rewrite with specified types, new hooks/state.ts, layout and nav changes, deletions, exact test names, and live open-phase timer `now - agent.startedAt`. **(decisive)** |
| 6 | agent-<agent-id>.jsonl:122 | Piece 2 implementer hit `ui.click is not a function` in its header-click test, swapped it for `ui.press`, and re-ran `sh tests/run.sh` to exit 0. |
| 7 | agent-<agent-id>.jsonl:143 | Piece 2 hands back DONE_WITH_CONCERNS (3087786): tick reloads state, runClock drops its views arg, fixtures.ts added, click tested via press. |
| 8 | agent-<agent-id>.jsonl:151 | Lead reads state.ts and state.test.ts, greps for transcript and store use, and runs `sh tests/run.sh` (exit 0; 31 mod tests pass, three named tests pass, hooks.json lines ok). |
| 9 | agent-<agent-id>.jsonl:156 | Lead hands back STATUS: DONE with the human criterion marked pending. |
| 10 | agent-<agent-id>.jsonl:88 | Fresh verifier re-runs the check, reads the diff and state.go, and returns VERDICT: PASS with 4 criteria holding and 1 pending (human). |

### M7 backlog-adapter

| Step | Ref | Event |
|---|---|---|
| 1 | agent-<agent-id>.jsonl:1 | Lead M7 dispatched at 17:49Z with brief lead-m7.md (Opus lead, Sonnet implementers) |
| 2 | agent-<agent-id>.jsonl:88 | Piece 1 brief (tracker core and projection) sent. It tells the implementer the integration worktree is at .worktrees/<slug>/<change>/spec.md. run_in_background is the string "false", and the call returns 'Async agent launched'. |
| 3 | agent-<agent-id>.jsonl:139 | Piece 2 brief (link, commit, restore wiring), 17:59Z. Piece 1 had DONE_WITH_CONCERNS. |
| 4 | agent-<agent-id>.jsonl:171 | Piece 3 brief (tracker sync): epics handled only 'on the project's own board'; also repeats the .worktrees/<slug> path assumption. **(decisive)** |
| 5 | agent-<agent-id>.jsonl:205 | Piece 4 brief (scripts, docs, skills, CI): lets the sibling-board test use issue ../sib#TASK-1 with no epic. |
| 6 | agent-<agent-id>.jsonl:259 | First hand-back STATUS: DONE_WITH_CONCERNS, 18:28Z, four commits, run.sh exit 0 |
| 7 | agent-<agent-id>.jsonl:261 | Coordinator Round 2 (before verification): cover the done path, find the worktree by branch not .worktrees/<slug>, skip changes whose claims are unreadable, push to an empty origin |
| 8 | agent-<agent-id>.jsonl:300 | Extra implementer 'create checks worktree issue', because change create ignored an issue held in the integration worktree's spec |
| 9 | agent-<agent-id>.jsonl:388 | Round 2 hand-back STATUS: DONE (0293a01), 18:46Z. Implementers keep re-sending the same reports, and the lead logs 'sent the same report again' many times. |
| 10 | agent-<agent-id>.jsonl:125 | Verifier 1: VERDICT FAIL. The sibling-board test only checks commits == before+1. It also notes two risks without flagging them: cancel is not pushed, and the log runs ahead of a failed commit. |
| 11 | agent-<agent-id>.jsonl:435 | Lead hands back STATUS: WAITING while the round-3 implementer still runs, 18:56Z |
| 12 | agent-<agent-id>.jsonl:458 | Round 3 hand-back DONE (f79acae), 19:01Z |
| 13 | agent-<agent-id>.jsonl:196 | Verifier 2 (fresh): FAIL on one code-reading finding. tracker sync leaves an epic milestone file and the epic spec uncommitted when the epic is in another repository (sync.go:139-161). It was not reproduced. |
| 14 | agent-<agent-id>.jsonl:460 | Coordinator Round 4 delivers that finding. Fix commits f635f82 and c8d61c2 follow, and the round 4 hand-back is DONE at 19:24Z. |
| 15 | agent-<agent-id>.jsonl:122 | Verifier 3 (fresh): FAIL. The sibfix fixture has no epic, so it is weaker than the criterion's given. The behaviour was confirmed by hand. |
| 16 | agent-<agent-id>.jsonl:524 | Coordinator Round 5, 23:31Z: 'the user approved one more fix round and a 4th verification'. A fixture-only fix (4b08b51) follows. |
| 17 | agent-<agent-id>.jsonl:124 | Verifier 4 (fresh): VERDICT PASS, 28 hold, 1 human criterion pending, findings none |

### M8 factory-tracker

| Step | Ref | Event |
|---|---|---|
| 1 | agent-<agent-id>.jsonl:19 | Lead M8 reads its prompt lead-m8.md (check `none`, one criterion on `backlog task list --json`, one human criterion). |
| 2 | agent-<agent-id>.jsonl:51 | Lead reads rpir's project.Root and tracker sync source and finds rpir takes the first `git worktree list` entry as project root and sync fetches and pushes when origin exists. |
| 3 | agent-<agent-id>.jsonl:58 | Lead briefs one Sonnet implementer to run rpir in a scratch clone with no remote and forbids commits or pushes from the main checkout. **(decisive)** |
| 4 | agent-<agent-id>.jsonl:86 | Lead waits with Monitor loops; one notice fired early and the lead notes the match was spurious (one commit so far). |
| 5 | agent-<agent-id>.jsonl:37 | Implementer creates the nine tasks C1-C9 with `backlog task create` from the epic's Changes table. |
| 6 | agent-<agent-id>.jsonl:40 | Implementer fast-forwards the worktree from the scratch clone, greps for private identifiers (none), and lists the tasks. |
| 7 | agent-<agent-id>.jsonl:106 | Lead re-runs `backlog task list --json` itself: 9 tasks, C1 Implementing, the rest Backlog. |
| 8 | agent-<agent-id>.jsonl:114 | Lead hands back STATUS: DONE with four commits. |
| 9 | agent-<agent-id>.jsonl:49 | Verifier builds rpir and runs `rpir tracker sync` on a copy of the milestone head; it exits 0 and changes nothing. |
| 10 | agent-<agent-id>.jsonl:53 | Verifier returns VERDICT: PASS first round, with the human board criterion pending. |

### M9 rpir-board

| Step | Ref | Event |
|---|---|---|
| 1 | agent-<agent-id>.jsonl:32 | Lead reads the worktree at 8d030b6: rpir/config.yaml says tracker none, no backlog/ directory. |
| 2 | agent-<agent-id>.jsonl:55 | Lead inspects M8's factory commits (13a1d6e backlog/config.yml, 149e04f config) as the reference for what init produces. |
| 3 | agent-<agent-id>.jsonl:59 | Lead briefs one Sonnet implementer for the whole milestone. The brief says to work in scratch clones under /tmp/m9, never run rpir in a real checkout, and never commit in the real kentra-factory. **(decisive)** |
| 4 | agent-<agent-id>.jsonl:84 | Lead sees the two milestone-branch commits, a55e09a (config files) and a35ef29 (spec issue line), before the implementer's report arrives. |
| 5 | agent-<agent-id>.jsonl:94 | The implementer's STATUS: DONE report reaches the lead. The same report is redelivered at lines 115, 124 and 143, each time with a completion notice saying the agent is waiting on its own background work. |
| 6 | agent-<agent-id>.jsonl:139 | Lead tries TaskStop on the implementer; refused ('agent a6d95c47dca3b85a3 cannot stop it'). |
| 7 | agent-<agent-id>.jsonl:105 | Lead runs sh tests/run.sh itself (exit 0, about 4 minutes). |
| 8 | agent-<agent-id>.jsonl:159 | Lead hands back STATUS: DONE with CONCERNS none. The epic's changes: commit b141d87 stays only in the scratch clone, for the orchestrator to place on kentra-factory main. |
| 9 | agent-<agent-id>.jsonl:31 | Verifier reads the diff and starts its own full sh tests/run.sh, which runs in the background. |
| 10 | agent-<agent-id>.jsonl:48 | Verifier checks the task view on a copy of the board and diffs backlog/config.yml against factory's. Only project_name differs. |
| 11 | agent-<agent-id>.jsonl:91 | VERDICT: PASS. One criterion holds, two human criteria are left pending, and there are no findings. |

## Findings

| Id | Class | Decisive step | How it made sense at the time | Severity |
|---|---|---|---|---|
| F1 | MODEL | agent-<agent-id>.jsonl:142 "then the winner runs `rpir claim release <change>` (or the loser `--force`)"; agent-<agent-id>.jsonl:205 "`../sib#TASK-1` with its task file on the epic's board" | Tests were weaker than their criteria in M1, M2 and M7, each costing a fix round and a re-verification; the code was correct each time. When the lead turned a criterion into a concrete test recipe, it reworded the criterion into something that looked equivalent (a plain release, the log order as the lease check, a direct sibling ref). At hand-back it checked test names and pass status. A green named test looked like proof that the criterion held. | high |
| F2 | MODEL | agent-<agent-id>.jsonl:119 "if an integration worktree exists, or a local branch `rpir/<slug>` ... Else on main" | M1 `change cancel` from a remote-only integration branch committed on main, narrower than R11. The lead wrote the cancel rule as 'like a status commit' and listed the local cases it had in mind. Its review at :150 checked the code against those same decisions, which matched. | medium |
| F3 | SPEC | agent-<agent-id>.jsonl:119 "Otherwise set its status line to draft." | The spec did not define `change create` on a folder with a spec; the brief's reset-to-draft conflicted with R13. With no rule for an existing folder, reset-to-draft read as the natural meaning of 'create'. The lead did not cross-check it against R13, which deals with changes that have no log. | low |
| F4 | PLAN | agent-<agent-id>.jsonl:119 "(Every command that appends an event re-derives and writes state.json afterwards: R2.)" | No lock around append plus state.json rebuild, so concurrent writers could break R2. The plan's concurrency rule was about the log lines, and the brief repeated it. Rebuilding after each append looked complete in a single process, and no test ran two writers. | medium |
| F5 | PROCESS | agent-<agent-id>.jsonl:260 "Hold an exclusive `syscall.Flock(fd, LOCK_EX)` on `<change>/.local/lock`" | The M1 fix prescribed `syscall.Flock`, so `GOOS=windows go build` fails; the re-verifier routed it to M3 as a note. The orchestrator offered flock as the first option. Its alternative, an O_EXCL lockfile, was portable, but the lead picked the concrete Unix call on a macOS host. The release targets were not in M1's context. | low |
| F6 | MODEL | agent-<agent-id>.jsonl:132 "Small tier: there is no plan.yaml. After the user confirms ... write it as a one-milestone `plan.yaml`"; agent-<agent-id>.jsonl:80 "`CLAUDE.md` (line 4 holds \"There is no build.\")" | A doc change in one place left other statements of the same fact stale (M1 CLAUDE.md run.sh bullet; M4 small-tier plan.yaml in five places). Each brief named the one line or skill under edit. The spec and plan were silent on the small tier, so the lead treated its decision as local to the file it was briefing, with no sweep for restatements. | medium |
| F7 | PLAN | agent-<agent-id>.jsonl:176 "A built binary `cli/cmd/rpir/rpir` is committed." | Build output was not ignored: a 4 MB binary committed in M1, an untracked `cli/dist/` in M3. The new Go module came with no ignore rules, and the briefs said nothing about build artefacts. The implementer's commit swept up everything in the package directory. | low |
| F8 | MODEL | agent-<agent-id>.jsonl:172 "the real code (hook.Link via agent add) writes the pending `agent-started` after `agent-added`, with an earlier timestamp" | The M2 TestRebuildEqualsIncrementalRun fixture put `agent-started` before `agent-added`, which Derive ignores. The implementer read 'a hook before its link' as an order in the log, not in time. | low |
| F9 | SPEC | agent-<agent-id>.jsonl:91 "any dependency whose state milestone is missing or not done → offending" | R15's separate 'done milestone depends on one not done' rule is covered by the content hash, so the branch in plan.go was dead. The implementer followed the spec and the brief literally. Nobody checked whether the two rules overlap under the hash. | low |
| F10 | PLAN | plan.yaml:577 "root-level `files:` entries (LICENSE, README) are written as `../LICENSE` and `../README.md`" | GoReleaser 2.17.1 rejects `../`, src/dst and absolute paths; one extra round, and the archives ship without LICENSE. PL1 was a normal premise with a docs-only check at medium confidence. The `../` form looked like the plain reading of relative paths, so the plan and the brief used it, with a src/dst fallback that also failed. | medium |
| F11 | SKILL | agent-<agent-id>.jsonl:59 "I changed the brief's design. GoReleaser 2.17.1 cannot archive `../LICENSE` or `../README.md` when it runs in `cli/`." | When the design and its fallback both failed, the M3 implementer moved GoReleaser to the repo root, breaking the 'in cli/' criteria. The brief said to report what worked and gave no instruction to stop when both paths failed. Moving to the root made the archive work, which looked like the goal. | low |
| F12 | PROCESS | agent-<agent-id>.jsonl:14 "Not checked by me: the human criteria (nothing was run against the demo project)" | PASS verdicts in M3, M5 and M9 rest on checks that do not exercise the main behaviour (M8 was the sound exception). The plan set `sh tests/run.sh` or `none` as the check for these milestones and left the real flows to human criteria. A green check plus pending human criteria met the contract as written. | medium |
| F13 | MODEL | agent-<agent-id>.jsonl:187 "Review skill (status lines only; stage-flow rework is milestone 5)" | The M4 piece-3 brief covered only status writes, not R5's consequence that main's spec stays `planned`, so review step 1 and plan's resume list read status wrong. The milestone split put the stage-flow rework in M5. The lead scoped piece 3 to status writes and did not treat status reads in main as part of the same boundary change. | medium |
| F14 | MODEL | agent-<agent-id>.jsonl:209 "`rpir milestone start`, `rpir agent add`, `rpir agent outcome`, `rpir repo head`, `rpir milestone done`" | The M4 piece-4 brief gave the rpir calls as an unordered list, and process.md got them in the wrong order. The list named the commands to document. The lead expected the docs implementer to follow the skill's order without being pointed to it. | low |
| F15 | PROCESS | agent-<agent-id>.jsonl:104 "CI runs `shellcheck -s sh scripts/*.sh tests/*.sh`. This diff adds 5 new shellcheck findings." | CI runs shellcheck but run.sh does not, and M4 added 5 findings. run.sh is the project's documented check, and it passed. The lead took that pass to cover what CI checks. | low |
| F16 | MODEL | agent-<agent-id>.jsonl:278 "step 10, the normal path, lost its done condition, and the amend now ends with the wrong line" | M4 fix round 2 rewrote a shared closing paragraph and dropped step 10's done condition. The brief asked for the amend to get its own done condition. It did not say step 10 must keep its own, and the paragraph served both paths. | low |
| F17 | PLAN | plan.yaml:769 "Scope: new `skills/self-review/SKILL.md` and `skills/complete/SKILL.md`;" | Milestone write-sets left out files their requirements touch (M5 R25 retro workflow; M6 stale pane docs). The planning session treated skills, templates and docs as the stage flow's whole surface, and gave each doc to one milestone by topic. The retro workflow and older pane statements were not traced to the requirements that change them. | medium |
| F18 | SKILL | agent-<agent-id>.jsonl:183 "`workflows/spec-retro.js` is outside M5's paths ... CONCERNS: none" | The M5 lead saw R25 unmet and recorded it only under OBSERVED. The lead prompt bounds work to the milestone's paths. The lead read an out-of-paths gap as something to observe, not as a concern that blocks the requirement. | medium |
| F19 | SPEC | agent-<agent-id>.jsonl:1 | Complete's cleanup assumed the integration branch is unmerged on the first run; a squash-merge first would lose commits. The spec described complete as commit-then-check-merged, with a merge only after the first run. The implementer wrote that order. | low |
| F20 | MODEL | agent-<agent-id>.jsonl:116 "`now − Date.parse(agent.startedAt)` added to that status's bucket" | The M6 live timer uses the agent's start, not the phase start, so it can jump. The plan said only 'ticker stays for timers of running agents'. The lead had read state.go for the types but took the agent's start as the start of the phase. | low |
| F21 | ENV | agent-<agent-id>.jsonl:122 "sed -i.bak \"s/ui\\.click(/ui.press(/\" hooks/test/wiring.test.tsx" | The test kit has no `ui.click`, so header-click-to-open is tested with `ui.press`. The test failed with 'ui.click is not a function'. A key press reached the same handler and made the run green. | low |
| F22 | SPEC | agent-<agent-id>.jsonl:171 "create the Backlog.md milestone ... and write `issue: .#m-N` to the epic spec in the main checkout" | M7 `tracker sync` left milestone files on a sibling board and the epic spec uncommitted, against R32. The spec said 'each epic in the project', and the brief scoped sync to that. The sibling-board case was Create's concern in piece 2. | medium |
| F23 | MODEL | agent-<agent-id>.jsonl:88 ".worktrees/<slug>/<change>/spec.md` exists, else the main checkout's spec" | M7 briefs assumed the integration worktree sits at `.worktrees/<slug>`, though M1 finds it by branch. `.worktrees/<slug>` is the conventional path the implement skill creates. The lead did not read the existing integrationWorktree helper before briefing. | medium |
| F24 | MODEL | agent-<agent-id>.jsonl:259 | M7 cancel on main was never pushed, and the log was written before the commit. run.sh passed, and it covers neither case. One main commit looked like the whole cancel. | medium |
| F25 | ENV | agent-<agent-id>.jsonl:89 "Async agent launched successfully." | Implementer dispatches ran asynchronously and reports came back several times (M7, M8, M9, planning). The lead passed "false" expecting a synchronous call. When reports came back again, it could not tell a finished agent from one still running background work, so it kept waiting. | medium |
| F26 | PROCESS | agent-<agent-id>.jsonl:196 "**Weaker but acceptable fixtures:**" | Re-verifications in M4, M5 and M7 used fresh verifiers, and M7's verdicts disagreed across rounds. The orchestrator dispatched a fresh verifier for each hand-back, as for a first verification. Each fresh verifier judged the diff in front of it, with no memory of earlier rounds. | medium |
| F27 | PLAN | plan.yaml:1030 | The plan's M7 Decisions contradict each other on whether sync re-projects. After the design changes, one Decisions bullet kept the older wording, and neither the planning reviews nor the plan validator compared it with R32. | low |
| F28 | PLAN | plan.yaml:1204 "`rpir tracker init` and `rpir tracker sync` (which" | The plan assumed rpir could run against a milestone worktree; it writes to main and pushes, so M8 and M9 used scratch clones and M9's criterion could not hold at hand-back. The plan wrote the factory milestones' interfaces as if the tool were run in the milestone worktree. The project-root rule lived in M1's code, not in the plan. | medium |
| F29 | ENV | agent-<agent-id>.jsonl:159 "the criterion's `backlog task view` in the real kentra-factory may dirty that file too" | `backlog task view` rewrites the task file. A view command is expected to be read-only. The rewrite showed up only on the scratch board. | low |
| F30 | MODEL | <session-id>.jsonl:13528 "Every change of a change's status is a commit point. That's about six commits over a change's life" | Two planning decisions (per-status commits, no kentra-rpir board) were made without the user's constraints, and the user reversed both. Hand-off between checkouts needed visible status. Per-status commits were the direct way to get that, and the option read as a reasonable default within a long question batch. | high |
| F31 | SPEC | planning-log.jsonl:172 "uses \"card\" about 60 times across the spec and plan, which makes it look like a fourth concept" | The spec's terms ('card', Backlog.md 'milestone') clashed with the user's vocabulary, and no review flagged it. 'Card' was used as plain shorthand for a board item, and Backlog.md's own word was kept for its own concept. Neither looked like a defined term to the writer or the reviewers. | medium |
| F32 | PROCESS | research/merge-with-dirty-main.md:11 "The spike ran no advisor, because the evidence is a direct experiment." | Critical premises P1 and P10 were verified without the advisor re-run. A reproducible direct experiment looked like enough on its own. P10 was a test the user asked for in the conversation, so the agent ran it inline. | low |
| F33 | SPEC | spec.md:93 "same spike, Q8: source `AcceptanceCriteriaProgress.tsx` @ 92be610" | The P3 Premises row still cites the 92be610 build that its linked report does not use. The review finding (S3c) named P2, and the fix re-ran P2. Rows citing the same earlier spike were not swept. | low |
| F34 | PROCESS | <session-id>.jsonl:14354 "I didn't run another review after that last round of fixes, because they were small and mechanical." | Planning ended on unreviewed edits, disclosed to the user. The fixes came from a reviewer's own list and looked mechanical, so another review looked redundant. | low |
| F35 | PROCESS | <session-id>.jsonl:51 "Mac mini home lab for autonomous agentic development" | The planning cost figures cover four changes in one session, not this one. The cost script took the first plan-skill call in the transcript as the start of this change's plan. | low |
| F36 | SKILL | planning-log.jsonl:133 "what answers? give me the questions in full" | The user had to ask for context several times. The plan skill asks questions in batches. Long multi-part recommendations read clearly in a live exchange, and the agent referred back to them as if they were still in view. | medium |

## What went well

- Leads probed the real code before briefing. M4 built the CLI and ran `rpir show` and `rpir list`, M6 read state.go and hook.go, and M8 read project.Root and found the hazard of writing to main and pushing. Those briefs held with no rework.
- Leads acted as a real first check. M1 caught a committed binary and weak asserts. M3 re-ran the contract in cli/ and reproduced the GoReleaser failure in a scratch clone. M4's final sweep found more than its verifier did.
- Verifiers went beyond the green check. M1 proved the criteria were not vacuous by making a test fail in a copy. M2 read the tests against each criterion and ran the race by hand. M5 traced R25 into the retro workflow. M8 ran sync on a copy to show the board is stable.
- Fix rounds were narrow and tied to verbatim findings, each with a new test: the M1 20-process lock test, and the M7 failing pre-commit hook and empty bare origin.
- The joint planning review caught P2 citing a local build. The spike was re-run on the npm release with an advisor, and normal premises got docs checks only.
- The agent told the user about its unreviewed final edit and its unrequested choices, and it scanned the planning log for private details before the public commit.

## Open questions

- The real implementation counts (lead rounds, implementers, verify rounds, waits, tokens and wall per milestone) were not measured; the pre-pass values are unsupported.
- Whether the two M4 round-1 findings (process.md describing M6's hooks, the plan.ts stopgap) were settled without a code change was not traced.
- Whether the M6 timer jump is cosmetic: the verifier did not reproduce it and no test covers it.
- Whether a squash-merge before complete's first run happens in practice, and whether the added cherry-pick and guard work (F19); no run has exercised them.
- P1 (merge with dirty main), P6 interactive and P10 (claim refs on GitHub) were not tested by the implementation.
- The pending human criteria: the M3 tag release and tap push, the M5 skill flows, the M6 timers and click, and the M8 and M9 boards.
