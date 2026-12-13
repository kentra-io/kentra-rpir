# Implementation report — State CLI, stage flow and Backlog.md tracker

- **Change:** rpir/changes/2026-11-30-state-cli-backlog · **Tier:** standard
- **Branch:** `.`: rpir/2026-11-30-state-cli-backlog · `..`: rpir/2026-11-30-state-cli-backlog · **Pull request:** see the pull requests opened at Finish
- **Orchestrator session:** `<session-id>` · **Models:** orchestrator opus, lead opus, implementer sonnet, verifier opus
- **Plugin:** kentra-rpir 0.7.2 ran the stage; this change ships 0.8.0 · **Claude Code:** 2.1.346 · **maxParallel:** 3

## Repositories

| Repository (`repo`) | Path (absolute) | Integration worktree | Branch | Base (sha the branch was cut from) |
|---|---|---|---|---|
| `.` (kentra-rpir) | /path/to/project/kentra-rpir | /path/to/project/kentra-rpir/.worktrees/2026-11-30-state-cli-backlog | rpir/2026-11-30-state-cli-backlog | 95d22398487c387c47c9badb8c64daba2b8ec14d |
| `..` (kentra-factory) | /path/to/project | /path/to/project/.worktrees/2026-11-30-state-cli-backlog | rpir/2026-11-30-state-cli-backlog | 107dc448b3403f20cf9d97bb3ca78f11a1c4165d |

## Merge order

1. kentra-rpir (`.`): M1–M7 and M9. M8 depends on M7's adapter, and M9's `issue: ..#task-1` names a task M8 creates.
2. kentra-factory (`..`): M8's board and the epic's `changes:` line. After that, bump kentra-factory's `kentra-rpir` submodule pointer in a separate commit.

The two pull requests reference each other (M9 links to M8's task, M8's epic lists M9's change), so merge them together, kentra-rpir first.

## Milestones

### `.` (kentra-rpir)

| # | Slug | Outcome | Lead rounds | Implementers | Verify rounds (fresh / resumed) | Merge commit |
|---|---|---|---|---|---|---|
| 1 | cli-core | merged | 2 | 5 | 2 (1 / 1) | 46804c1 |
| 2 | cli-run | merged | 2 | 4 | 2 (1 / 1) | 4301c9b |
| 3 | cli-release | merged | 1 | 2 | 1 (1 / 0) | 6b2fbd0 |
| 4 | stages-on-state | merged | 3 | 4 | 3 (2 / 1) | f7c4894 |
| 5 | stage-flow | merged | 2 | 3 | 2 (2 / 0) | f72f335 |
| 6 | pane-and-hooks | merged | 1 | 2 | 1 (1 / 0) | cb4854a |
| 7 | backlog-adapter | merged | 5 | 10 | 4 (4 / 0) | e6c54ac |
| 9 | rpir-board | merged | 1 | 1 | 1 (1 / 0) | 402bd90 |

#### M1 cli-core

- **Verifier FAILs:** round 1: `change cancel` ignored an integration branch that existed only on origin (R11/R5); `change create` on an existing spec reset its status to draft (R13); no lock around append and rebuild (R2 under concurrency); CLAUDE.md stated the run.sh fact twice.
- **Pending criteria (human-checked):** none
- **Concerns raised (DONE_WITH_CONCERNS):** none
- **Lead decisions:** `change create` writes a minimal spec, because go:embed cannot reach `templates/`; the event names are change-created, change-imported, status-changed, step-changed and issue-set; the project root is the first `git worktree list` entry; `show --json` adds a top-level `epic`; `list` exits 1 when one change fails to load. Round 2: `withLock` (flock on `.local/lock`) around record, rebuild and import; the integration worktree lookup always tries `origin/rpir/<slug>`; `create` imports an existing spec.
- **Agents replaced:** none
- **Observed, not fixed:** the flock is Unix-only (so M3 releases no Windows build); CI on GitHub was not run.

#### M2 cli-run

- **Verifier FAILs:** round 1: four test-fidelity gaps, with the code correct when checked by hand: TestClaimRace lacked a forced release; TestHolderRetakes did not prove the lease; TestSyncInsertsEditsDrops used two plans; TestRebuildEqualsIncrementalRun had the hook before the link. Also a dead loop in plan.go.
- **Pending criteria (human-checked):** none
- **Concerns raised (DONE_WITH_CONCERNS):** an implementer's concern, settled by the lead (it matched the design).
- **Lead decisions:** the event vocabulary for M4, M6 and M7 (repo-added, repo-head, milestone-added/updated/dropped/cleaned/started/done/blocked, agent-added/started/stopped/outcome, claim-taken/released); `state.Update(dir, fn)` is a locked read-derive-append-write on the same flock; derived fields are hidden with `json:"-"`; `rpir hook` dispatches before any config check and always exits 0.
- **Agents replaced:** none
- **Observed, not fixed:** none recorded beyond M1's.

#### M3 cli-release

- **Verifier FAILs:** none
- **Pending criteria (human-checked):** human: the release secret — deferred to review by the user. The `HOMEBREW_TAP_TOKEN` org secret must be visible to kentra-rpir's Actions; the orchestrator's `gh` lacks `admin:org`, and the same secret worked for the milestoned-plan-dag v0.5.0 release.
- **Concerns raised (DONE_WITH_CONCERNS):** an implementer ran GoReleaser from the repository root, against the contract; the next implementer moved it back to `cli/`.
- **Lead decisions:** darwin and linux, amd64 and arm64; the archive holds only the binary, because GoReleaser 2.17.1 rejects `../LICENSE` (the plan's premise PL1 was wrong); only `main.version` is set through ldflags; a `brew install` line in the README.
- **Agents replaced:** none
- **Observed, not fixed:** the release archive lacks LICENSE.

#### M4 stages-on-state

- **Verifier FAILs:**
  - round 1: review step 1 expected `in-review` in main; plan's resume routing missed `implementing`; process.md had the rpir call order wrong for worktrees; 5 new shellcheck findings; the claimLabel block was copied into 3 skills. Two other findings were settled without a code change: process.md describing M6's hooks was accepted as the end state, and the plan.ts stopgap was moot after M6.
  - round 2: process.md still said the small tier has no plan.yaml; plan SKILL.md had a duplicate lead-in.
- **Pending criteria (human-checked):** 5, all deferred to review by the user: a stage hands the claim on; plan links the epic; a contract change reaches the running lead; a removed milestone is dropped; an implement run on the demo project with a remote and `claimLabel`.
- **Concerns raised (DONE_WITH_CONCERNS):** two implementers' concerns, settled in later pieces by the lead.
- **Lead decisions:** stage-start accepts `rpir` `dev` or ≥0.8.0; a claim is released only by the stage that saw `claim: taken`; the small tier writes a one-milestone plan.yaml; plugin 0.8.0; stage-start prints the claimLabel instruction; plan routes by `rpir` status, with `implementing` → amend.
- **Agents replaced:** round 2's verifier was fresh, because the first was past the cache window.
- **Observed, not fixed:** none.

#### M5 stage-flow

- **Verifier FAILs:** round 1: the retro did not read the Self-review and Review findings (R25; `workflows/spec-retro.js` was outside M5's paths); `agents/retro.md` and spec-retro's `whenToUse` were stale; a PR squash-merged before the first `complete` lost the `complete:` commit; a standalone self-review did not register its session.
- **Pending criteria (human-checked):** 5, all deferred to review by the user: run to the user's review; review records a correction; complete with an unmerged branch; complete with a failing retro; complete, merge, then complete again.
- **Concerns raised (DONE_WITH_CONCERNS):** none
- **Lead decisions:** `selfReview.reviewers` defaults to wrapping the audit; the audit prompt moved to `skills/self-review/reviewer-prompt.md`; reviewers run in the foreground, and the audit files and markers are gone; a standalone self-review takes the implement claim; pushes and PRs move to self-review. Round 2: complete passes a `findings` argument to spec-retro, which makes them the synthesis's main input; for an already-merged branch, `done` is written on the integration branch and cherry-picked to main; cleanup keeps branches with unmerged commits; self-review registers as implement.
- **Agents replaced:** round 2's verifier was fresh, because the plan adjustment changed its prompt.
- **Observed, not fixed:** the Review rows are left uncommitted for complete, by design.

#### M6 pane-and-hooks

- **Verifier FAILs:** none
- **Pending criteria (human-checked):** human: pane after the orchestrator ends — deferred to review by the user.
- **Concerns raised (DONE_WITH_CONCERNS):** an implementer's concern, settled by the lead.
- **Lead decisions:** a pure model in `hooks/state.ts`; `tracker.ts`, `plan.ts`, the vendored js-yaml and the transcript handlers are deleted; the pane no longer reads plan.yaml; open phases add the running agent's time.
- **Agents replaced:** none
- **Observed, not fixed:** recording a phase's start time in state.json would make open-phase timers exact; the timer of an open phase can jump when the next phase change is recorded (cosmetic); TypeScript "possibly undefined" warnings in `hooks/layout.ts`.

#### M7 backlog-adapter

- **Verifier FAILs:**
  - round 1: the sibling case in commit-change.test.sh did not check the commit's contents. The verifier also named two risks, both fixed in round 3: the joint cancel commit in the change's own repository was not pushed (R33), and `status-changed` was recorded before a commit that could fail.
  - round 2: `tracker sync` left a sibling-repository epic's new Backlog.md milestone file and the epic spec uncommitted (R32).
  - round 3: the sibling fixture in commit-change.test.sh had no epic, although its criterion's given has one. This was a test gap; the verifier confirmed the behaviour by hand.
- **Pending criteria (human-checked):** human: complete commits the final Backlog.md task — deferred to review by the user.
- **Concerns raised (DONE_WITH_CONCERNS):** round 1, settled by the orchestrator before verification: test the done path; share M1's by-branch lookup of the integration worktree; skip branch changes when claims are unreadable; push `-u` to an empty origin. The final hand-back: "CONCERNS: none".
- **Lead decisions:** projection via `state.AfterWrite`, inside the lock; the spec's `issue:` is the source of the task ref; commit-change.sh adds the task file at plan approval; `tracker init` sets `remote_operations: false` and `default_status: Backlog`; `tracker.BoundaryFiles(root, change)` is the single source of what a boundary commit carries; `epicMilestone` recreates a milestone whose file is gone; `Create` returns the new milestone file and the epic spec, and sync commits them with the task.
- **Agents replaced:** none. One implementer was stopped: it kept re-sending its finished report while it still held background work. Its commit was already on the branch, and the branch was unchanged and clean.
- **Observed, not fixed:** "OBSERVED: none new. tests/run.sh takes about 5 minutes, because tests/run.test.sh runs it nested."

#### M9 rpir-board

- **Verifier FAILs:** none
- **Pending criteria (human-checked):** human: kentra-rpir has its own board; human: C1 is linked. Both deferred to review by the user.
- **Concerns raised (DONE_WITH_CONCERNS):** none
- **Lead decisions:** every `rpir` run happened in scratch clones without `origin`, and the milestone branch was then fast-forwarded from them; `change epic` left the C1 spec unchanged because `epic:` was already set, so the `plan: amend` commit holds only `issue:`; the lowercase `task-1` was accepted.
- **Agents replaced:** none
- **Observed, not fixed:** "Running `backlog task view` (or the link) on the scratch board rewrote task-1's file: it added `updated_date` and the label `tier:standard`." So viewing a task in the real kentra-factory may dirty its file.

### `..` (kentra-factory)

| # | Slug | Outcome | Lead rounds | Implementers | Verify rounds (fresh / resumed) | Merge commit |
|---|---|---|---|---|---|---|
| 8 | factory-tracker | merged | 1 | 1 | 1 (1 / 0) | a051848 |

#### M8 factory-tracker

- **Verifier FAILs:** none
- **Pending criteria (human-checked):** human: the board — deferred to review by the user.
- **Concerns raised (DONE_WITH_CONCERNS):** none
- **Lead decisions:** `rpir` cannot be pointed at a milestone worktree. `project.Root` takes the main checkout, and `tracker sync` fetches and pushes whenever `origin` exists. So the lead ran it in a scratch clone with no remote and fast-forwarded the worktree from it. The clone was named `kentra-factory`, because `tracker init` takes the project name from the folder. Task titles are `Cn: <change name>`, each with a one-line description taken only from the epic's public Changes table.
- **Agents replaced:** none
- **Observed, not fixed:** "rpir behaviour: a run from any linked worktree of a project acts on the main checkout. `tracker sync` also pushes the current branch of each board repo that has `origin`." The Backlog.md defaults `auto_open_browser: true` and `auto_commit: false` are kept.

## Plan adjustments

| Milestone | Change | Reason | Commit |
|---|---|---|---|
| M5 | paths += `workflows/spec-retro.js`, `tests/workflow-fixtures.mjs`, `agents/retro.md`; new criterion `tests/check-workflows.mjs::spec-retro reads the findings` | R25 was mapped to M5, but no milestone owned the retro workflow. The new criterion found 0 matches at M5's base. The spec is unchanged. | b8763e1 |

Commits the orchestrator made on the integration branches, outside every milestone:

- e2c0d11: ignore `cli/dist/`, GoReleaser's snapshot output.
- 33a392a: the stage-start.sh header comment names self-review and complete.
- a00a067 and 8d030b6: shellcheck. Main's CI was already red on its shellcheck step, so findings where the code is intended are disabled, each with its reason.
- c9bf9f6 in kentra-factory: M9's epic `changes:` commit, placed on the integration branch (see the decisions below).

## Decisions the user made

| Question | Decision |
|---|---|
| Which change to implement (the session's own change was the Factory v1 epic, which has no plan) | Implement C1, this change, in kentra-rpir |
| Backlog.md was not installed | The orchestrator installs missing tools itself: Backlog.md 1.57.4 through npm |
| M7 blocked after 3 failed verifications (a test-fixture gap) | Resume the lead to fix the fixture, then a 4th verification |
| Verification limit | `maxVerifyRounds` raised from 3 to 7 for the rest of this run only; the config is unchanged |
| Where the epic's `changes:` commit goes (R37 says kentra-factory's main, but M8's board and the epic's `issue:` are only on the integration branch, on the adjacent line) | On kentra-factory's integration branch, so it reaches main with the PR. This deviates from R37's timing. |
| 16 human criteria | Deferred to review |

## Merge conflicts resolved

| Milestones | Files | Resolution |
|---|---|---|
| none | | M4 and M6 ran in parallel and merged cleanly; every other merge was clean too. |

## Run notes

- The `implement` run used kentra-rpir 0.7.2. The 0.8.0 stage flow this change builds (self-review, complete, claims) was not used to build itself.
- `sh tests/run.sh` on the kentra-rpir integration head (402bd90) exits 0: every Go package ok, the script tests and workflow checks pass, and the pane tests report 31 pass, 0 fail. `shellcheck -s sh scripts/*.sh tests/*.sh` is clean. The GitHub CI workflow was not run.
- kentra-factory has no check (the contract says `none`).
- A plugin-registry finding was recorded: the implement stage neither checks for nor installs the tools a plan says it needs.
