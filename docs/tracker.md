# The Backlog.md tracker

With `tracker: backlog` in `rpir/config.yaml`, every change has a task on a
[Backlog.md](https://github.com/MrLesk/Backlog.md) board, and `rpir` keeps the
task in step with the change's state. The task file is the tracker's record; the
change folder stays the source of truth.

## Turning it on

1. Install Backlog.md 2.1.1 or a later 2.x: `npm install -g backlog.md@2.1.1`.
   On a board made with 1.x, commit it and run `backlog task list` once: the
   first 2.x command converts the board's files.
2. Set `tracker: backlog` in `rpir/config.yaml`.
3. Run `rpir tracker init` in each repository that holds a board. It runs
   `backlog init` when `backlog/config.yml` is missing, then sets rpir's columns
   (Backlog, Drafting, Agreed, Planned, Implementing, Blocked, In review, Done),
   `default_status: Backlog`, `check_active_branches: false` and
   `remote_operations: false`. It commits nothing.

## Where a task lives

- A change's task lives on the board of its epic's repository, in that
  repository's main checkout, never on an integration branch. A change with no
  epic, or whose epic folder is missing, uses its own repository's board.
- `rpir` runs `backlog` with `BACKLOG_CWD` set to that board.
- The change's spec names the task in `issue: <repo>#<task id>`, `<repo>` being
  the path from the project root to the board's repository (`.` for this one).
  `rpir change create` makes the task (Drafting, label `tier:<tier>`, `--ref`
  pointing at the spec) and writes `issue:`, unless the spec already has one.
- An epic is a Backlog.md milestone `m-N`, named in the epic spec's
  `issue: .#m-N`. A change under an epic joins that milestone. When the epic
  spec has no `issue:`, `rpir` creates the milestone and writes it.

## What the task shows

`rpir` edits the task after every write to the change's state.

| Task field | From |
|---|---|
| Column | status: `draft` Drafting, `agreed` Agreed, `planned` Planned, `implementing` Implementing, `blocked` Blocked, `in-review` In review, `done` and `cancelled` Done |
| Checklist | one item per milestone, `<slug>: <status>`, checked when the milestone is `done` |
| Labels | `tier:<tier>`; `waiting:owner` while the status is `in-review` or `blocked`, or a milestone is `waiting-on-user`; `cancelled` |
| Assignee | the claim's machine label (`claimLabel`), cleared when released |

A change imported at a final status, with no run of its own, has all of its
task's existing checklist items checked when `done`.

## What is committed when

Task edits are live and stay uncommitted on the machine that runs the change.
They are committed only at stage boundaries, on the board's main checkout:

- plan approval: `scripts/commit-change.sh` adds the task file to the plan commit
  when the task is on this repository's board; for another repository it then
  runs `rpir tracker commit`.
- `rpir change status` to `implementing`, `in-review` or `done`, and
  `rpir change cancel`: `rpir tracker commit`, after the change's own commit.
  For a cancel on main with the task on the same board, one commit holds both.
- `rpir change status` to `blocked` commits the change on its integration
  branch and pushes nothing; it commits no task file, so the task edit stays
  live.

Releasing the claim (`rpir claim release`) puts the committed task file back, so
progress that was never committed does not linger in the board's checkout.

The commit holds the task file, plus the epic's spec and milestone file when the
epic is on the same board and they are new or modified. When the repository has
a remote, `rpir` pulls with rebase and pushes, retrying once; a failed push
warns and the commit stays local. Only the claim's holder commits.

## Commands

- `rpir tracker link <change> <repo>#<task id>`: points the change at an
  existing task by writing `issue:` in its spec. It checks the task file exists
  and commits nothing.
- `rpir tracker commit <change> <message>`: commits the change's task file as
  above; it does nothing when the file is unchanged. The boundary commands and
  `commit-change.sh` call it; skills do not.
- `rpir tracker sync`: creates the tasks and epic milestones that changes and
  epics lack, in the column of their status, and commits them in one commit per
  repository. It skips `done` and `cancelled` changes, never edits an existing
  task, and stops with a warning when a repository is behind its upstream:
  pull, then run it again.

## Warnings

A tracker failure never stops `rpir`; it prints `rpir: warning: ...` once per
message and the change goes on.

- `Backlog.md task not updated: ...`: a `backlog` command failed. `rpir state rebuild
  <change>` projects the state again.
- `backlog <version> is older than 2.1.1`, or `is newer than the 2.x this rpir
  supports`: install a supported version; no task is touched.
- `<file> runs a command on every status change`: the board or the task sets
  Backlog.md's `onStatusChange`, a shell command. `rpir` leaves the task alone
  until the exact command is listed under `allowOnStatusChange` in the user
  config, `~/.config/kentra-rpir/config.yaml`.
- `<repo> has no Backlog.md board (run rpir tracker init there)`: nothing is
  written to that repository.
