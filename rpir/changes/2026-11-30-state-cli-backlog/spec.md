---
title: State CLI, stage flow and Backlog.md tracker
type: feature            # feature | bug | chore | epic
status: in-review             # draft | agreed | planned | implementing | in-review | done | cancelled
tier: standard           # small | standard — proposed by the planning session, confirmed by the user
epic: ..#2026-11-28-factory-design   # the Factory v1 epic in kentra-factory
issue: ..#task-1         # tracker link, when a tracker is configured
planningLog: planning-log.jsonl   # the trimmed planning session, written when the plan is approved
---

## Problem

Nothing outside a Claude Code session can read where a change stands. Its
state is spread over hand-edited files and session transcripts:

- Stages set the spec's `status:` by editing it, in two checkouts: plan in
  the main checkout, implement and review on the integration branch.
- The implement orchestrator rewrites `.local/implement-state.json` by hand.
- The graph pane rebuilds milestone progress by parsing transcripts.

So the factory's control plane and board (the Factory v1 epic, change C1,
requirements 43-45) have no source of task state, and a standalone user has
no board.

The plan is also closed once implement starts. Inserting a milestone, for a
blocker or a manual check, or adding one during review, is done by hand.

The stages after implement leave work to the user's memory. Implement can
report a change complete before `impl-report.md` exists, and review is a
separate command the user must remember (a plugin-registry finding,
2026-12-02). There is no self-review stage to build on, and no command closes
a change: marking it done, running the retro and cleaning up are manual.

## Goals

1. One state CLI, `rpir`, is the only writer of a change's state: its status,
   its milestones and the agents working on them. Stages, the implement
   orchestrator and the plugin's hooks call it instead of editing files.
2. Every view (the graph pane, a Backlog.md task, the factory's control
   plane, a person running `rpir`) is derived from that durable state, and
   survives the end of the session that wrote it. Transcripts are not a
   source of state.
3. The spec and the plan stay editable until the change is done, except for
   milestones already done.
4. After the last milestone, the change runs on by itself through the
   report and a self-review stage, and reaches the user's review only when
   both are finished. One command, `complete`, closes the change.
5. With `tracker: backlog`, each change has a Backlog.md task that follows
   its state. The tracker is optional: with `tracker: none`, everything else
   works the same.
6. kentra-factory tracks its own changes on a Backlog.md board.
7. A change is worked on by one machine at a time, and every machine can see
   which one, so the factory never picks a change up twice.

## Non-goals

- The control plane, the console and the Board project's general tasks
  (later Factory v1 changes).
- Merging an integration branch into main. As in kentra-rpir 0.7.2
  (c793264), the user, or the factory's project lead, merges.
- What self-review checks beyond today's audits. This change builds the
  stage and its findings structure; reviewers are added later (the epic's
  C6 and the user's own extensions).
- A GitHub or Jira projection of state. `tracker: github` and `jira` keep
  kentra-rpir 0.7.2's (c793264) meaning: an issue link in the spec.
- A Self-review column or change status; self-review runs within
  Implementing.
- Changes to milestoned-plan-dag; `rpir` runs its released binary.
- A fork of Backlog.md.
- Sharing state between checkouts through a mounted workspace. With claims
  there is one writer per change, and each machine keeps its own clone. A
  mount would also break the log's atomic appends (`O_APPEND` over NFS) and
  git's locks.
- Live progress through git. Other machines watch a run by viewing the
  machine running it: its board through an SSH tunnel or `tailscale serve`
  (Backlog.md's web server has no authentication, so it is never bound to a
  network interface), or `ssh <host> rpir show <change>`. The factory
  console does this properly later.
- Moving a fallback Backlog.md task (requirement 31) to an epic created
  later.
- The factory's list of the repositories it manages (a control-plane
  change). This change only honours the `factory: true` flag.
- Migrating a change that is part-way through implement under 0.7.x. It
  finishes on 0.7.x.

## Premises

| # | Premise | Importance | Status | Evidence |
|---|---|---|---|---|
| P1 | `git merge --no-ff <integration branch>` into main succeeds while main's worktree has uncommitted edits to `spec.md` and Backlog.md task files under `backlog/` that the branch never touches. | critical | verified | [research/merge-with-dirty-main.md](research/merge-with-dirty-main.md): experiment (git 2.50.1); a branch that edits a dirty file makes the merge refuse with the edit intact; untested: git 2.39–2.4x |
| P2 | Backlog.md 1.57.4's CLI does what the projection needs: create a Backlog.md task with a status and labels, set its status, replace all checklist items keeping checks on unchanged text, check an item, `task list --json` with checklist counts, `BACKLOG_CWD`, `init --integration-mode none` writing only `backlog/config.yml`. | critical | verified | [research/backlog-released-1-57-4.md](research/backlog-released-1-57-4.md): experiments on the released npm package 1.57.4, re-run by the advisor; concurrent edits of one Backlog.md task fail with "being modified by another process" and must be retried |
| P3 | `backlog browser` shows a Backlog.md task's checklist as done of total on the board. | normal | verified | same spike, Q8: source `AcceptanceCriteriaProgress.tsx` @ 92be610; untested: a screenshot |
| P4 | `milestoned-plan-dag resolve` prints every milestone's slug, number and dependency edges in a machine-readable form, so `rpir` needs no plan parser of its own. | normal | verified | `milestoned-plan-dag resolve tests/fixtures/coarse-plan.yaml` with 0.5.0 (f5c5f44), run 2026-12-12: YAML with `order` and, per milestone, `number`, `slug`, `depends_on` |
| P5 | The graph pane, a Claude Code plugin module, can read a JSON file under the project's `rpir/changes/<change>/.local/` on every refresh. | normal | verified | `hooks/plan.ts:175-200` @ 7f378dc reads `.local/sessions` and `.local/implement-state.json` the same way |
| P6 | Claude Code's `SubagentStart` and `SubagentStop` hooks, declared by a plugin, receive an `agent_id` equal to the id the dispatching session gets back from the Agent tool, for foreground and background agents and for agents resumed with SendMessage. | critical | verified | [research/subagent-hook-agent-id.md](research/subagent-hook-agent-id.md) (headless) and [research/subagent-hook-interactive.md](research/subagent-hook-interactive.md) (interactive, n=1): same id in both; SendMessage to a running agent is queued and fires no hook; to a stopped agent fires a new Start and Stop; an agent can stop and resume on its own; a stray Stop with no Start occurs; untested: a message queued behind a long foreground tool, repeat runs |
| P7 | With `check_active_branches: false`, Backlog.md's board and `task list --json` read only the main checkout's task files, so a branch can never override a Backlog.md task. | normal | verified | [research/backlog-no-branch-scan.md](research/backlog-no-branch-scan.md): source @ v1.57.4 (3f6349b); untested: the web server path past `queryTasks` was not traced |
| P8 | The plan part of the plan-stage review finds valuable plan issues in more than 1 of 3 plans. The user's rule: keep reviewing the plan if so, drop it otherwise. | normal | verified | [research/plan-review-yield.md](research/plan-review-yield.md): 44 reviewer reports from 9 planning sessions, Haiku classifiers and an Opus re-check; 9 of 9 plans had valuable findings in their first full review; untested: whether implement would have caught them, the review's cost |
| P9 | Backlog.md 1.57.4 can group Backlog.md tasks under a Backlog.md milestone that the CLI creates and assigns, and `task list --json` shows a Backlog.md task's Backlog.md milestone. | critical | verified | [research/backlog-milestones-as-epics.md](research/backlog-milestones-as-epics.md): source @ v1.57.4 (3f6349b) and experiments on the npm release; a milestone is identified by its id `m-N`, which survives a rename; untested: the web board's grouping in a browser |
| P10 | A create-only push to `refs/rpir/claims/<name>` (`git push --force-with-lease=<ref>: origin <sha>:<ref>`) is refused when the ref exists, of two simultaneous ones exactly one succeeds, a delete leased on a sha succeeds only while the ref points at it, and `git ls-remote origin 'refs/rpir/claims/*'` lists the refs. | critical | verified | [research/claim-ref-on-github.md](research/claim-ref-on-github.md): experiments on github.com; untested: other git hosts, repositories whose rules restrict ref creation |

## Requirements

### State

1. The source of truth for a change's state is an append-only event log,
   `<change>/.local/events.jsonl`, in the main checkout of the machine
   running the change (requirement 39). Every line has a
   time, an event name, the log format version `v: 1`, and its fields.
   `rpir` exits 1 on a log line whose `v` is greater than it knows, naming the
   version and saying a newer `rpir` is needed; the pane shows nothing for a
   `state.json` whose `schema` it does not know.
2. `rpir` derives `<change>/.local/state.json` from the log after every
   append, and `rpir state rebuild` derives it again from the log alone. A
   deleted or corrupt `state.json` loses nothing.
3. `rpir` is the only writer of the log, `state.json` and the spec's
   `status:` line. No skill, agent or prompt edits them by hand.
4. A change's status is one of `draft`, `agreed`, `planned`, `implementing`,
   `in-review`, `done`, `cancelled`. `rpir` refuses a transition the
   lifecycle does not allow, and says which ones it allows.
5. A change is committed only at stage boundaries. Live progress is never
   committed (requirement 39), and neither are milestone statuses or the
   statuses draft and agreed on their own.

   | Boundary | Where | What |
   |---|---|---|
   | Plan approved | main, through `scripts/commit-change.sh` | spec, plan, research; the Backlog.md task is created |
   | Implement starts | integration branch | spec `status: implementing` |
   | In review (end of implement and self-review) | integration branch | status, `impl-report.md`, self-review findings |
   | Plan amended | integration branch | spec and plan |
   | `complete` | integration branch | `status: done`, review findings |
   | Retro finished | integration branch, or main once merged | retro report |
   | `cancel` | the integration branch if it exists, else main | `status: cancelled` |

   The integration branch is the change folder's repository's
   `rpir/<slug>`, `<slug>` being the change folder's name without its date
   (docs/process.md, "Worktrees and branches"). Its commits are made in its
   worktree, which `rpir` creates at `.worktrees/<slug>` from the local or
   the remote branch when this checkout has none. `rpir` refuses (exit 1
   naming the branch) to add the worktree from an `origin/rpir/<slug>` that
   does not hold the change folder. A boundary commit holds
   only the change folder, and is pushed when the repository has a remote.
   `rpir change status` commits only for `implementing`, `in-review` and
   `done`, on the integration branch, keeping `--message`; `agreed` and
   `planned` are written in main by the plan stage and committed by its
   approval commit. The spec's `status:` line equals the change's status on
   the integration branch once it exists, and on main before. Main's spec
   stays at `planned` until the user merges the integration branch squashed:
   one merge request, one commit, so main gets two commits of the change folder per change (the plan and
   the squash), plus a `retro:` commit when the retro ends after the merge;
   with the tracker on, the board's main also gets one task-file commit per
   later boundary (requirement 33). In untracked mode (docs/process.md, "Untracked
   mode") nothing is committed.
6. A milestone's status is one of `waiting` (dependencies not done), `ready`,
   `implementing`, `implemented` (lead handed back, verifier not started),
   `verifying`, `failed` (FAIL, fix round not started), `fixing`, `passed`
   (PASS, not merged), `done` (merged into the integration branch),
   `blocked`, `waiting-on-user`. Each is derived from the log.
7. Every status change has a time in the log. `state.json` carries, per
   milestone, the time spent implementing, verifying and fixing, and the
   lead and verify round counts.
8. `rpir agent add <milestone> <agent id> --role lead|verifier`, run by the
   orchestrator right after a dispatch, links the agent to its milestone.
   `agent add` on an id already linked to another milestone or role exits 1.
   The plugin's `SubagentStart` and `SubagentStop` hooks record
   `agent-started` and `agent-stopped` through `rpir`, keyed only by the
   hook's agent id:
   - The hook and the dispatch return in no fixed order, so an event for an
     agent not yet linked is kept and attached when the link arrives.
   - A stop is never final: an agent may resume on its own or through
     SendMessage, firing a new start with the same id. Each start is one
     round; a stop marks the agent idle; a stop with no start before it is
     ignored.
   - Whether an agent's work is finished comes only from the orchestrator's
     `agent outcome`.
   - A hook in a repository with no `rpir/` folder writes nothing.
9. The plugin's `PostToolUse` hook records each linked agent's last tool and
   last activity time in `<change>/.local/activity.json`, which `rpir`
   overwrites and never appends to the log.
10. The orchestrator records each hand-back outcome (`DONE`,
    `DONE_WITH_CONCERNS`, `NEEDS_CONTEXT`, `BLOCKED`, `WAITING`), each verdict
    (`PASS`, `FAIL`), each merge and each block through `rpir`.
11. `rpir change cancel` sets `cancelled`, commits the spec on the
    integration branch if it exists, else on main (requirement 5), and
    leaves worktrees and branches for the user.
12. `rpir show [--json]` prints a change's state. `rpir list [--json]` prints
    every change in the project with its status and milestone counts.
13. A change whose `.local/` has no log (planned before this release, or run
    so far on another machine) gets one on first use, from the status in the
    integration branch's spec after `git fetch`
    (`git show origin/rpir/<slug>:<spec path>`), or from main's spec when no
    remote integration branch exists or it holds no spec at that path. A 0.7.x `implement-state.json` with a
    milestone not yet merged makes `rpir` stop with a message to finish that
    change on 0.7.x.

37. An **epic** is a change folder whose spec says `type: epic`: a list of
    changes, with no plan and no milestones. A change names its epic in its
    spec's front matter as `epic: <repo>#<epic folder name>`, where `<repo>`
    is the path from the change's project root to the epic's repository
    (`.` for the same one). The epic's spec lists its changes in its front
    matter as `changes: [<repo>#<folder name>, …]`, with `<repo>` the path
    from the epic's project root. `rpir change epic <change> <repo>#<epic>`
    writes the change's `epic:` line, adds the change to the epic's
    `changes:`, and commits the epic's spec in its repository, holding only
    that file. The plan stage runs it when a change names an epic. `rpir show` and `rpir list` print a change's epic. In the
    epic's project, `rpir list` also lists, under each epic, the changes its
    `changes:` names.
38. kentra-rpir uses "milestone" only for a plan's milestones. Backlog.md
    milestones are named only inside the Backlog.md adapter and its
    documentation, where an epic is projected as a Backlog.md milestone. A
    change's entry in Backlog.md is called a "Backlog.md task"; kentra-rpir
    has no "card".

### Plans during implement

14. A milestone is identified by its `slug`. Its `number` is reading order
    only.
15. `rpir plan sync` reads the plan through `milestoned-plan-dag resolve` and
    reconciles the state: new milestones are added, changed milestones that
    are not done are updated, and removed milestones that are not done are
    dropped. When a dropped milestone had started, the orchestrator stops its
    lead and removes its worktree and branch. A milestone's content is every
    field except `number`; a plan that changes any other field of a done
    milestone, or removes it, or makes a done milestone depend on one that is
    not done, is rejected with a list of every offending milestone, and the
    state is not changed.
16. An edit to the spec or the plan before `complete`, by the user, an agent
    acting for the user, or the orchestrator, is accepted by `rpir plan sync`
    unless it breaks requirement 15. Before implement starts the edit is made
    in the main checkout; from then on it is made on the integration branch,
    in its worktree, and `rpir plan sync` reads the plan there. After a
    spec edit, the editor updates the plan so that every changed requirement
    is covered by a milestone that is not done.
17. The orchestrator runs `rpir plan sync` before each scheduling pass, so a
    plan edited in another session is picked up at its next hand-back. When a
    running milestone's contract changes, it sends the new contract to the
    milestone's lead, which carries on.
18. A milestone whose criteria are all `human:` gets no lead. It goes to
    `waiting-on-user` when its dependencies are done, and to `done` when the
    user runs `rpir milestone done <slug>`.
19. During implement, an edit to the spec gets a diff review that runs
    without stopping implement. An edit to the plan alone gets
    `milestoned-plan-dag validate` and the same background diff review, since
    plan reviews find valuable issues in every plan (P8). Each edit is
    committed on the integration branch as `plan: amend <title>` and pushed
    when the repository has a remote (requirement 5).

### Stage flow

20. Implement runs every milestone to the end unless the user stops it. It
    then writes `impl-report.md` on the integration branch, where it stays
    and is committed (the main checkout never edits it), and starts the
    self-review stage itself. It never reports the change complete.
21. Self-review is a stage of its own, with its own skill. It runs every
    reviewer configured for it (by default, the audit that kentra-rpir 0.7.2
    (c793264) runs at the end of implement), records each finding, has each
    settled (fixed through a fix round, or declined with a reason), and
    appends the findings and their resolutions to `impl-report.md` under
    "Self-review". The change stays `implementing` throughout.
22. Adding a reviewer to self-review is a configuration entry: a skill or
    agent plus its arguments. The stage's code does not change. Each
    reviewer returns findings in one shape: id, source, severity, location,
    text.
23. Only when every self-review finding is settled does the change become
    `in-review`, and the session tells the user that the implementation is
    ready for their review.
24. Review is the user's interactive code review. Each correction the user
    asks for is recorded as a finding under "Review" in `impl-report.md`, in
    the same shape, with its resolution. Review no longer runs the retro.
25. `/kentra-rpir:complete` closes a change in `in-review`, in this order:
    - set `done`, commit it with the review findings on the integration
      branch and push it (requirement 5); with the tracker on, commit the
      Backlog.md task's final state on its board's main (requirement 33);
    - start the retro (the spec-retro workflow), which records project and
      plugin findings. The retro reads the Self-review and Review findings in
      `impl-report.md` as its main input. When it finishes it commits its
      report in the change folder on the integration branch and pushes, or
      on main as `retro: <title>` when the branch has already merged.
      `done` stands whatever the retro's outcome;
    - clean up. On the first run, remove every milestone worktree and branch
      at once (they are merged into the integration branch). Once the
      integration branch has merged into the main checkout's branch or its
      pull request is merged (which covers squash merges), remove the
      integration worktree and delete the integration branch, and
      `origin/rpir/<slug>` when the repository has a remote; until then keep
      those two and tell the user to merge and run `complete` again.
      `complete` on a change already `done` does only this cleanup.
    `complete` releases its claim after the retro's commit, or after the retro
    fails (requirement 43).
    Merging stays the user's (Non-goals).

### Graph pane

26. The pane reads `state.json` and `activity.json` only. It shows each
    milestone's status from requirement 6, its timers and rounds, and the
    running agent's last tool. Opening it in any session, including after
    the orchestrator ended, shows the same graph.
27. The pane no longer reads transcripts, `.local/sessions` or
    `implement-state.json`.

### Backlog.md adapter

28. `tracker: backlog` in the change's own project's `rpir/config.yaml`
    turns the adapter on for that project's changes, whether or not the
    factory is used. Without it, nothing calls `backlog`, and every other
    requirement holds. The board a Backlog.md task goes to (the epic's
    repository's) must have been set up with `rpir tracker init`; when it
    has not, `rpir` warns and writes nothing there.
29. `rpir tracker init` runs `backlog init --integration-mode none` and sets
    the columns Backlog, Drafting, Agreed, Planned, Implementing, In review,
    Done, with `check_active_branches: false`. It writes no agent
    instruction files and no hooks.
30. Every state change re-projects the change's Backlog.md task:
    - its column, from the change's status (`cancelled` is Done with the
      label `cancelled`);
    - one checklist item per milestone, `<slug>: <status>`, checked when the
      milestone is done;
    - the label `tier:<tier>`, and the label `waiting:owner` while a
      milestone is `waiting-on-user` or the change is `in-review`.
31. A change's Backlog.md task lives on its epic's board: the `backlog/` of
    the epic's repository, under the Backlog.md milestone that projects the
    epic, named by the id in the epic's `issue:`. When the change's `epic:`
    names a folder that does not exist, `rpir show` warns and the Backlog.md
    task goes on the change's own board. A change with no epic has its Backlog.md task on its own
    repository's board. The spec's `issue:` holds `<repo>#<task id>`, with
    `<repo>` as in requirement 37. A Backlog.md task created beforehand (by
    the factory's project lead) is linked with
    `rpir tracker link <change> <repo>#<task id>`, which the plan stage runs
    before `rpir change create`. `change create` makes a Backlog.md task only
    when `issue:` is empty.
32. A failed projection never fails the state change; `rpir` warns. `rpir
    tracker sync` only creates, never rewrites:
    - it creates a Backlog.md task for each change that has none and is not
      done or cancelled, and one under a new id, for a
      change whose task file is gone. The new id is written to `issue:`
      where `tracker link` writes it (requirement 16): in the integration
      worktree when the change has an integration branch, committed and
      pushed there; sync skips, with a warning, a change whose claim
      another machine holds;
    - it creates a Backlog.md milestone for each epic in the project whose
      `issue:` is empty or names a Backlog.md milestone that no longer
      exists, and writes its id to the epic's `issue:` as `.#m-N`. An epic
      gets no Backlog.md task;
    - it never re-projects an existing Backlog.md task: only the machine
      running a change updates that change's task, including its assignee;
    - it commits what it created, one commit per repository holding only
      those files;
    - it runs only when, after `git fetch`, the change's repository and the
      board's repository have nothing to pull; otherwise it warns and does
      nothing.
    Running `sync` twice changes nothing the second time.
33. A Backlog.md task file is never on an integration branch. It is
    committed only on its board repository's main, at each stage boundary
    of requirement 5 in a commit holding only that file: plan approval (its
    creation, in the plan commit when the board is in the change's own
    repository), implement starting, in review, `complete` and cancel. The
    one other commit is `tracker sync`'s creation commit (requirement 32),
    which holds only the files sync created.
    `rpir tracker commit` is used at those points only, so every machine's
    board shows the change's column after a pull. Milestone progress
    between boundaries stays uncommitted in the running machine's main
    checkout; since nothing on the branch touches the file, the squash
    merge never conflicts on it (P1). `tracker commit` (and `tracker sync`)
    pushes after `git pull --rebase --autostash` (P1, scenario H in
    research/merge-with-dirty-main.md), retrying once; a push that still
    fails warns and keeps the commit local. Releasing a claim (requirement 43)
    restores the task file to its committed version when it is still
    modified, so the next pull on that machine never refuses.
    A projection on a machine whose log for the change holds only an
    import keeps the committed checklist and changes only the column and
    labels; a `done` change has every milestone checked.
34. `rpir` checks that `backlog --version` is 1.57.4 or later when the
    adapter is on.
39. Live progress never goes through git. The event log, `state.json`,
    `activity.json` and the Backlog.md task's live state (column, checklist,
    labels) are written only in the main checkout of the machine running
    the change, and never committed during a run. Backlog.md reads working
    copy files, so that machine's board is live. Machines hand a change on
    only at the boundary commits (requirement 5), and only the holder of the
    change's claim (requirement 42) runs a stage on it. A machine with no log
    for a change imports its status (requirement 13). `rpir milestone start` and `rpir repo
    add` exit 1 on a change whose status is `implementing` and whose log holds
    only an import, saying to finish implement on the machine that started it.

### Packaging and kentra-factory

35. `rpir` is released to the kentra-io Homebrew tap, as milestoned-plan-dag
    is. Each stage checks `rpir --version` against the minimum the plugin
    needs, and stops with the install line when it is missing or older.
36. kentra-factory runs with `tracker: backlog`. Its board has the
    Backlog.md milestone for the Factory v1 epic, a Backlog.md task in the
    Backlog column for each Factory v1 change C2-C9, and this change's
    Backlog.md task (C1), linked from this spec's `issue:`. kentra-rpir also
    runs with `tracker: backlog` and has its own board, for its changes with
    no epic and its future epics; C1 stays on kentra-factory's board, where
    its epic lives.
40. CI runs the tests with the real tools: milestoned-plan-dag 0.5.0 and
    Backlog.md 1.57.4 are installed, and `RPIR_REQUIRE_TOOLS=1` turns a test
    that would skip for a missing tool into a failure. Locally, such a test
    skips with a line naming the tool.
41. A project whose `rpir/config.yaml` says `factory: true` is managed by
    the factory. In it, `rpir` and every stage refuse to run unless `track`
    is `true`, `tracker` is `backlog`, and the repository has a remote
    `origin` with a push URL, naming what to change. A stage there refuses to
    start without the change's claim (requirement 46). The factory keeps the
    list of repositories it manages and sets the flag in each; that list is
    not part of this change.

### Claims

42. A change being worked on somewhere holds a claim: the ref
    `refs/rpir/claims/<change folder name>` on the change's repository's
    remote `origin`. `rpir claim take <change> --stage <stage>` creates it
    with a create-only push,
    `git push --force-with-lease=refs/rpir/claims/<name>: origin <sha>:refs/rpir/claims/<name>`,
    which the remote refuses atomically when the ref exists (P10); `take`
    then exits 1 naming the holder. `<sha>` is a commit made with
    `git commit-tree` on the empty tree, with no parent and no branch,
    whose message is `<label> <ISO time> <stage>`. A change is identified by
    its folder name. Renaming a change folder is not supported: `rpir` treats
    the renamed folder as a new change (import, requirement 13), and the old
    name shows as `(missing)` in its epic.
43. A stage takes the claim when it starts on an existing change (plan,
    implement, review, `complete`) and releases it at its end, so the next
    stage can run elsewhere. Implement holds it through self-review until
    the change is `in-review`. A stage started on a change whose claim this
    machine already holds (the ref points at this log's last unreleased
    `claim-taken`) runs under that claim: a plan amend neither takes nor
    releases it, and a restarted stage re-takes it with a leased push naming
    the new stage. `complete` releases its claim after the retro's commit, or
    after the retro fails.
44. Only the holder releases a claim: `rpir claim release <change>` pushes a
    delete leased on the sha it took, and exits 1 naming the holder when the
    claim is another's. A dead holder's claim stays until
    `rpir claim release <change> --force`. `rpir claim list` lists every
    claim with one `git ls-remote origin 'refs/rpir/claims/*'`, and shows
    each holder, stage and age; `rpir list` and `rpir show` mark claimed
    changes the same way, so a stale claim is obvious. The factory checks
    the claims before it picks up work. Every boundary commit (`change
    status`, `change cancel`, `tracker commit`) in a project with a remote
    first checks with `ls-remote`: the check passes when the claim ref does
    not exist and this log has no unreleased `claim-taken`; otherwise it
    exits 1 naming the holder unless the ref points at this log's last
    unreleased `claim-taken` sha.
45. The label is `claimLabel` in the user config (docs/process.md, "The
    user config"), outside the repository, such as `factory-1` or
    `workstation`; never a hostname or a username. `claim take` with no
    label exits 1 naming `claimLabel`. With the tracker on, the holder's
    machine sets the change's Backlog.md task's assignee to the label, and
    the task commit at implement starting carries it to every board; other
    machines see current claims through `rpir list` and `rpir claim list`,
    which read them with `ls-remote`.
46. Claims apply when the change's repository has a remote. With none (a
    standalone project), `claim` commands print a skipping line and exit 0.
    In a factory-managed project (requirement 41) a stage that cannot take
    the claim refuses to start.
47. `rpir list` shows a change named in an epic's `changes:` whose folder no
    longer exists as `(missing)`.

## Layout

```
kentra-rpir/
├── cli/                  the rpir Go module: its own go.mod, tests, GoReleaser config
│   ├── cmd/rpir/         the entry point
│   ├── .goreleaser.yaml  the release to the Homebrew tap
│   └── internal/
│       ├── events/       the log: append, read, the event types
│       ├── state/        derivation: events → state.json, statuses, timers
│       ├── plan/         plan sync through milestoned-plan-dag resolve
│       ├── run/          the implement run's commands: repos, milestones, agents
│       ├── project/      the main checkout from any worktree; change lookup
│       ├── spec/         the spec's status line
│       ├── hook/         hook stdin → agent events, activity.json
│       ├── claim/        claims: take, release, list through the remote
│       ├── testtool/     test helper: skip, or fail when RPIR_REQUIRE_TOOLS=1 (R40)
│       └── tracker/      the Backlog.md adapter
├── skills/
│   ├── self-review/      new stage skill
│   └── complete/         new stage skill
├── hooks/                the pane and hooks.json (the new hook entries)
├── docs/tracker.md       the Backlog.md adapter
└── …                     the rest unchanged in shape
```

Per change, in the main checkout: `<change>/.local/events.jsonl`,
`state.json`, `activity.json`. `implement-state.json` is no longer written.
Per project: `rpir/.local/pending-agent-events.jsonl`, hook events for
agents not yet linked.

## Abstractions

- **Event:** one line of the log, `{at, event, …fields}`. Identified by its
  position in the log. Never edited or removed.
- **Change state** (`state.json`): the change's status, its milestones keyed
  by slug, the agents keyed by agent id, the repos and their integration
  worktrees. Derived; rebuilt from the log at will.
- **Epic:** a change folder with `type: epic`; its `changes:` lists its
  changes and its `issue:` names its Backlog.md milestone (`.#m-N`). No
  plan. Identified by `<repo>#<folder name>` from a change. Projected as a
  Backlog.md milestone.
- **Milestone:** a plan's milestone, keyed by `slug`. Once `done` it is
  frozen: a plan that changes it is rejected.
- **Agent link:** agent id → milestone slug and role. Created by the
  orchestrator; hook events find their milestone through it.
- **Finding:** id (`S<n>` in self-review, `R<n>` in review), source,
  severity, location, text, resolution (fixed, with its commit, or
  declined, with a reason). Kept in `impl-report.md`.
- **Self-review reviewer:** a configured skill or agent plus arguments that
  returns findings.
- **Backlog.md task:** a change's entry as Backlog.md stores it, on the
  board of the change's epic (else its own repository), keyed by
  `<repo>#<task id>`, linked from the spec's `issue:`. Derived from the
  change state by the machine running the change; `rpir tracker sync` only
  creates a missing one.
- **Claim:** the ref `refs/rpir/claims/<change folder name>` on the remote,
  pointing at a parentless commit whose message is
  `<label> <ISO time> <stage>`. One per change at most; taken at a stage's
  start and released at its end by its holder, or with `--force`.

## Design

### Decisions

- **Tier:** standard.
- **Core and adapter are separate.** The core (log, `rpir`, stages,
  orchestrator, hooks, pane) is complete on its own. The Backlog.md adapter
  is optional, recommended, and only reads the core's state.
- **Planning on main, implement on the branch, state local.** Plan runs in
  the main checkout and is committed there at approval, so main knows the
  change exists. From implement on, the spec and plan are edited and
  committed on the integration branch, a nested worktree under
  `.worktrees/`, and reach main in the user's squash merge; spec edits made
  during implement are therefore reviewed in the merge request, and no
  status commit can catch a half-edited spec on main. The state is in
  `<change>/.local/` of the running machine's main checkout only, so there
  is no copy to keep in step. Backlog.md task files are never on a branch,
  so merging does not conflict on them (P1). This revises the epic's
  requirement 45, which put the source of truth in the integration
  worktree. Not taken: the plan on the integration branch too (main would
  not know the change exists until the merge).
- **Commits only at stage boundaries.** Live progress stays local and other
  machines view the running machine; git carries only hand-offs: three or more
  commits on the branch, and on main the plan and the squash (plus the
  task-file commits of requirement 33). Not taken: a commit on
  main at every status (too many commits, and every machine would have to
  pull often to see them).
- **An event log with a derived state file.** It gives timers and a full
  history, and a lost `state.json` is rebuilt. Not taken: a state file
  rewritten in place (no history; today's `implement-state.json`).
- **Hooks record agent lifecycle, keyed by agent id.** The orchestrator links
  an agent to its milestone once; hooks then record start and stop
  themselves, exactly when they happen and even if the orchestrator is busy
  or gone. Not taken: the agent registering itself from its prompt (depends
  on the agent following instructions); an id chosen before dispatch and
  read back from a hook field (depends on a field the hook may not receive).
  Tool activity goes to an overwritten file, not the log, since a milestone
  makes hundreds of tool calls.
- **Milestone statuses** as in requirement 6. The pane's `verified` goes and
  `stuck` becomes `blocked`. `waiting-on-user` is for manual milestones.
- **Plans stay open.** The only rule is that done milestones are frozen.
  `rpir plan sync` reconciles; a running milestone whose contract changes
  gets the new contract. Not taken: stopping and restarting the lead.
- **`rpir` is a Go binary**, released like milestoned-plan-dag.
  milestoned-plan-dag stays a standalone tool; `rpir` runs its binary
  (`resolve`, `validate`), as the skills do today. Not taken: importing its
  packages as a library.
- **`rpir` lives in kentra-rpir under `cli/`**, so the plugin and the CLI
  that its skills call are changed and tested together. Not taken: a
  repository of its own (two releases for every state change). The repo's
  "there is no build" note changes to name `cli/`.
- **Self-review is a stage within Implementing.** It has its own skill and
  findings section, so reviewers can be added without changing the stage.
  It has no column and no change status: the change stays `implementing`
  until self-review settles. Not taken: a `self-review` column.
- **The plan stays reviewed** (P8): the plan-stage review and diff reviews
  keep covering `plan.yaml`. Not taken: dropping the plan review and letting
  the orchestrator fix plan issues it meets; half the valuable findings are
  checks that pass on wrong work, which an orchestrator never notices.
- **Review findings go into `impl-report.md`**, after self-review's, in the
  same shape, so the retro reads one file.
- **The closing command is `complete`.** It marks the change done first, so
  a failed retro never leaves the change open, then runs the retro and
  cleans up.
- **Epics in rpir.** An epic is a list of changes; each change has a graph
  of milestones. "Milestone" stays the plan's word in rpir; the adapter
  alone maps an epic onto a Backlog.md milestone, so the two meanings never
  meet outside it.
- **Backlog.md tasks link across repositories** and live on the epic's
  board, so one board shows an epic's changes wherever their folders are.
  Repository paths are relative to the project root, so a checkout with the
  same layout (the workstation, the factory host) resolves the same links.
  Not taken: each change's Backlog.md task on its own repository's board,
  with the epic's board unaware of it.
- **One writer per change, enforced by a claim.** The machine holding a
  change's claim writes its state and Backlog.md task; a stage elsewhere
  cannot start until the claim is released. A claim is a ref on the remote
  created by a create-only push, which the remote refuses atomically when
  it exists (P10), and `ls-remote` lists every claim in one call without a
  fetch. The claim points at a parentless commit on the empty tree whose
  message holds the label, time and stage, so the claim carries its own
  holder and needs no branch or working-tree change. The claim is per
  stage, so a change can move between machines at stage boundaries.
  `tracker sync` only creates Backlog.md tasks and Backlog.md milestones,
  and only when up to date, so it never fights the running machine. Not
  taken: a mounted workspace shared live (one writer per change makes it
  unnecessary, and it would break `O_APPEND` and git's locks); a claim as
  a branch-name prefix (kept as a fallback for a host that refuses custom
  ref namespaces, P10's untested case); a change pinned to one machine from
  implement to `complete`; accepting duplicate Backlog.md tasks as a risk.
- **The change's own project turns the tracker on.** A repository works
  with Backlog.md without the factory; the factory requires it in the
  repositories it manages (`factory: true`), together with tracked mode.
  Not taken: the epic's repository deciding for every change that names
  it.
- **An epic lists its changes**, so its repository can list them without
  scanning other repositories. Not taken: scanning sibling repositories;
  listing only same-repository changes.
- **An epic's Backlog.md milestone id lives in the epic's `issue:`**, the
  field a change uses for its Backlog.md task. Not taken: finding it by
  title (breaks on rename); a map in `backlog/config.yml`.
- **A removed milestone that started is dropped**, its lead stopped and its
  worktree removed, since only done milestones are frozen. Not taken:
  refusing it unless dropped explicitly.
- **CI runs the real tools**, so no test passes by skipping there. Not
  taken: skipping in CI with the verifier checking by hand.
- **The Backlog.md task is a projection.** `rpir` writes it from the state
  after every state change, so a lost edit is rewritten, not lost.
  `check_active_branches: false`, because Backlog.md task files never change
  on a branch.
- **`complete` marks done before the merge and cleans up after it.** The
  user merges, so `complete` commits `done` on the branch for the merge to
  carry, and a second run after the merge removes the worktrees and
  branches.
- **An epic's missing change is shown, not dropped.** `rpir list` marks it
  `(missing)`, so a stale `changes:` entry is visible. An epic board never
  set up gets a warning and no write (requirement 28).

### Version pins

- **milestoned-plan-dag:** 0.5.0 or later (unchanged from kentra-rpir 0.7.2, c793264).
- **Backlog.md:** 1.57.4 or later, the version spiked.
- **Go:** the version milestoned-plan-dag builds with (1.24), minimum.
- **kentra-rpir:** this change releases 0.8.0, a minor bump, since the
  state files, the stages and the pane change shape.

## Open questions

None.

<!-- writer-gaps: technical gaps the review found and fixed, one per line
review S1: R25 names impl-report.md's findings as the retro's main input
review S3: baselines name kentra-rpir 0.7.2 (c793264); P2's evidence names the spiked build, not the 1.57.4 tag
review S5: R16 made testable; R5 lists the plan: amend commit point
review S6: non-goals for a self-review column, milestoned-plan-dag changes, a Backlog.md fork
review S7: Layout lists project/, run/, .goreleaser.yaml, docs/tracker.md, the pending-events file
review S9 (technical parts): agent add on a linked id exits 1; events carry v: 1; hooks outside an rpir project write nothing; impl-report.md stays on the integration branch
review unchecked claim: complete deletes a branch merged into the main checkout's branch or whose pull request merged
review D2: P6 row repaired; R31 links an existing Backlog.md task before create, so no duplicate Backlog.md task
user design: boundary commits on the integration branch, live state local, task files only on the board's main, sync only creates, claims (R42-R46, P10), (missing) marker (R47), kentra-rpir board, mount reason
review 3: task committed at every stage boundary; release restores it; sync sets no assignee; import-only projection keeps the checklist; retro commit point
full review 3: S1 S3 S7 S9 S10 P1–P4 P6 P7
diff review 4: D2.1–8, D3.1–2, D5
unreviewed: R33's sync-commit wording and M5's remote-branch cleanup check, approved by the user 2026-12-12
-->
