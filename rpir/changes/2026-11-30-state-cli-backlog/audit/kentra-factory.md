# Audit: ponytail:ponytail-review on kentra-factory

Range: 107dc448b3403f20cf9d97bb3ca78f11a1c4165d..c9bf9f64149c7703a272826ccac21f19b3942ab7 in /path/to/project/.worktrees/2026-11-30-state-cli-backlog

What this change does: It turns on the Backlog.md tracker for kentra-factory (`tracker: backlog`) and adds the board: `backlog/config.yml` with the change-lifecycle columns, one Backlog.md milestone (`m-0`, Factory v1) and nine tasks C1 to C9 (C1 in Implementing, the rest in Backlog). It links the epic spec to that milestone (`issue: .#m-0`) and adds C1 to the epic's `changes:` list. There is no code; it is data and config only (milestone 8, factory-tracker).

Load assumed: one owner and a few machines working on kentra-factory, as the kentra-rpir spec describes.

**Should fix**

1. **The board and the epic edit ride on the integration branch, which the spec forbids** (`backlog/tasks/*`, `backlog/config.yml`, `rpir/config.yaml`, `rpir/changes/2026-11-28-factory-design/spec.md`; commits 13a1d6e, e865572, e93dcad, 149e04f, c9bf9f6)
   - **What this is:** The board (task files, Backlog.md config) and the `tracker: backlog` switch are committed on `rpir/2026-11-30-state-cli-backlog`, not on kentra-factory's main. kentra-factory's main checkout today has no `backlog/` folder and still says `tracker: none`.
   - **Problem:** kentra-rpir's requirement 33 says a Backlog.md task file is never on an integration branch, and requirement 39 says live board state is written only in the main checkout. Until this branch merges, the main checkout has no board, so C1's projections and its "in review" `tracker commit` find no board, warn and write nothing (requirement 28). And if anyone runs `rpir tracker init` or `sync` on kentra-factory main before the merge (say, planning C2), main gets its own `backlog/config.yml` and task files, and the squash merge hits add/add conflicts on every one of them.
   - **Fix:** Put these commits on kentra-factory main directly (cherry-pick the M8 commits and c9bf9f6 there, then drop them from the integration branch), as `tracker sync` would on a board that already exists. No file content changes.
   - **If we skip it:** C1's task stays frozen at "Implementing" with no milestone checklist until the merge, and a board created on main in the meantime makes the merge conflict.

**Nice to have**

2. **Task dependencies are only in prose** (`backlog/tasks/task-3 … task-9`, the `dependencies: []` line)
   - **What this is:** Each task's description says "Depends on: C1; …", but every task file has `dependencies: []`.
   - **Problem:** Backlog.md reads the `dependencies` field, not the prose. The board shows C3 (which needs C1 and C2's reports) and C8 (which needs C3, C6, C7) as free to start.
   - **Fix:** Fill `dependencies:` with the task ids from the epic's Changes table (for example C3: `[TASK-1, TASK-2]`), through `backlog task edit --dep`. Nine one-line edits.
   - **If we skip it:** Someone picking from the board, or the project lead later, can start a change whose inputs do not exist yet.

Verdict: fix 1 first.

Not checked: whether `rpir complete` re-projects C1's task after the squash merge (which would hide finding 1's frozen column), and `backlog browser` rendering (the milestone's human criterion).

## Decisions

- 1. The board and the epic edit ride on the integration branch, which the spec forbids — decision: skipped: temporary until the branch merged; PR #6 is merged, so the board and the epic edit are on main — size: small
- 2. Task dependencies are only in prose — decision: skipped: nice to have; the epic's plan already orders the changes, and the board stays readable without `dependencies:` links — size: small
