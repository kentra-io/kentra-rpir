# Implementation report — Working principles from user corrections

- **Change:** rpir/changes/2026-12-12-correction-rules · **Tier:** standard
- **Branch:** rpir/correction-rules · **Pull request:** none (merged into main directly and released as v0.9.0)
- **Orchestrator session:** <session-id> · **Models:** orchestrator opus, lead opus, implementer opus, verifier opus
- **Plugin:** kentra-rpir 0.8.4 · **Claude Code:** 2.1.358 · **maxParallel:** 5

The change was built under kentra-rpir 0.8.4's protocol: a lead per milestone,
fresh implementers, a fresh verifier per milestone. The change itself replaces
that protocol, so this report keeps 0.9.0's headings and records verifier FAIL
rounds under Iterations.

## Repositories

| Repository (`repo`) | Path (absolute) | Integration worktree | Branch | Base (sha the branch was cut from) |
|---|---|---|---|---|
| . | /path/to/kentra-rpir | /path/to/kentra-rpir/.worktrees/correction-rules | rpir/correction-rules | f9a83a8 |

## Milestones

| # | Slug | Outcome | Iterations | Merge commit |
|---|---|---|---|---|
| 1 | cli-and-pane | merged | 0 | 267ada7 |
| 2 | config-and-stage-start | merged | 1 | fa65c74 |
| 3 | build-agents | merged | 0 | e8d18ef |
| 4 | planning-stage | merged | 0 | 90907ea |
| 5 | retro-workflow | merged | 0 | 17f0f05 |
| 6 | implement-flow | merged | 1 | cd04e93 |
| 7 | self-review-and-review | merged | 1 | 1d922f6 |
| 8 | docs-and-release | merged | 0 | d59fb40 |

Iterations here: verifier FAIL rounds, each fixed by the same lead in one round
and re-verified by the same verifier.

#### M2 config-and-stage-start

- **Check failures:** verifier FAIL: a trailing space or CR after the `implement.mode` value made stage-start exit 3. Fixed in 0990d8b with a test.

#### M6 implement-flow

- **Check failures:** verifier FAIL: nothing said how a milestone blocked at its iteration limit restarts on resume. Fixed in 17535c1.

#### M7 self-review-and-review

- **Check failures:** verifier FAIL: fixed findings carried no reason, and resume could rerun review after a round with no `high` finding. Fixed in fb9b1f8. A third finding, in `templates/impl-report.md` outside M7's paths, the orchestrator fixed in 8847ab7.

The leads' CONCERNS and OBSERVED lines were not copied verbatim into this
report; they are in the orchestrator transcript. Observations the leads raised:
larger self-review and review fixes skip `rpir repo head`; extra iterations
granted in standard mode live only in the orchestrator's log;
`tests/check-templates.sh` does not check the impl-report headings; the
process.md audit-key comment differs slightly from `templates/config.yaml`.
The M5 implementer's report reached the orchestrator directly after its lead
had handed back; it was held, not forwarded.

## Plan adjustments

| Milestone | Change | Reason | Commit |
|---|---|---|---|
| M1 | Dropped the Backlog.md board migration from requirement 23 and M1 | The user's amendment before implement | f9a83a8 |
| M6, M8 | A project's `rpir/coding-principles.md` replaces the plugin's principles file; M6 passes its path, M8 documents it | The user asked for a principles override | 44c6ea2, 1dfeec4 |

## Decisions the orchestrator made

- Ran the stage with the Agent tool and SendMessage, not a Workflow, so leads stayed resumable.
- Fixed `agents/reviewer.md`'s description (a non-blocking M4 verifier note) on the integration branch: 342276f.
- Fixed M7's out-of-paths template finding itself: 8847ab7.
- Kept two flaky tests as they were (`TestHookIsSilentAndFast` near its 200ms limit under load; `tests/run.test.sh` nested run under parallel load); both passed on rerun.

## Decisions the user made

| Question | Decision |
|---|---|
| Uncommitted spec and plan edits on main | Commit, then implement |
| Milestones in progress at once | 5, also set in the project config |
| Coding principles override | Replace, with `rpir/coding-principles.md` beside `rpir/config.yaml` |
| Release before self-review | Merged into main and released as v0.9.0 after a /simplify pass (0a2ae94); self-review and review skipped |
| Human criteria | All 20 accepted after trying 0.9.0 |

## Merge conflicts resolved

None.

## Conformance

Not run: the change was built under 0.8.4, which had no conformance pass.

## Human criteria

All 20 `human:` criteria from the verifiers (M3: 5, M4: 5, M5: 1, M6: 4, M7: 3, M8: 2): accepted by the user.

## Pass metrics

No passes recorded.

## Self-review

Simplify not run: replaced by a manual /simplify of the whole branch before release (0a2ae94).
No reviewer ran: the user released the change before self-review.

| id | source | severity | location | text | resolution |
|---|---|---|---|---|---|

## Review

| id | source | severity | location | text | resolution |
|---|---|---|---|---|---|
