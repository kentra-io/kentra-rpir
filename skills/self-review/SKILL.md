---
name: self-review
description: Self-review stage of a kentra-rpir change — runs the configured reviewers on every repository, settles each finding (fixed or declined with a reason), records them in impl-report.md, then sets the change in-review, pushes, opens pull requests and releases the claim. Invoked by implement after impl-report.md; or by the user to resume a change still implementing whose rpir show step is report or self-review.
---

# self-review — the self-review stage of kentra-rpir

**You are the orchestrator.** Reviewers read each repository's integration
branch; you settle what they find, so the user's review starts from a
branch that already took one round of critique. Self-review is a stage within
implementing: the change stays `implementing` until every finding is settled.

**Where things are:**
- the config is `rpir/config.yaml` (defaults:
  `${CLAUDE_PLUGIN_ROOT}/templates/config.yaml`);
- change folders are `rpir/changes/<YYYY-MM-DD-slug>/`; `<slug>` is the
  folder name without its date, as `rpir` derives it for branch and worktree
  names (`2026-01-05-add-login` → `rpir/add-login`, `.worktrees/add-login`);
- the reviewer prompt is `${CLAUDE_SKILL_DIR}/reviewer-prompt.md`;
- `impl-report.md` is in the change folder in the integration worktree
  (`<worktreesDir>/<slug>/`); its template is
  `${CLAUDE_PLUGIN_ROOT}/templates/impl-report.md`.

## 1. Start

1. **Find the change:** the one implement passed, else the folder the user
   names, else
   `sh "${CLAUDE_PLUGIN_ROOT}/scripts/sessions.sh" current --project <project root> --session "${CLAUDE_SESSION_ID}"`
   (the session's own change, else the newest by sessions file). Confirm
   your choice with the user. `rpir show <change> --json` should report
   `status` `implementing` and `step` `report` or `self-review`.
2. **Stage start, only when run on its own.** Invoked from implement, you run
   under implement's claim and stage-start output: use its `mode:` and
   `claim:` lines. Otherwise run
   `sh "${CLAUDE_PLUGIN_ROOT}/scripts/stage-start.sh" "<project root>" --change <change> --stage implement`.
   - On exit 3, stop, relay its lines and follow any instructions it prints.
   - On `user-config: missing`, follow the instructions it prints (the user's
     questions, in one message) before going on.
   - Remember its `mode:` line: on `mode: untracked`, no commit of the change
     folder happens and `rpir` edits main's spec uncommitted; say so in one
     line.
   - Remember whether it printed `claim: taken`.
   - Record `<main root>` = `git rev-parse --show-toplevel`, before moving into
     a worktree, and register this session:
     `mkdir -p "<main root>/<change>/.local" && echo "${CLAUDE_SESSION_ID} implement" >> "<main root>/<change>/.local/sessions"`.
     Invoked from implement, its registration covers it.
3. Run `rpir change step <change> self-review`. Done when `rpir show` reports
   that step.

## 2. Run the reviewers

The reviewer list is `selfReview.reviewers` in `rpir/config.yaml`, else the
default in `${CLAUDE_PLUGIN_ROOT}/templates/config.yaml`; the project's list
wins. The default entry is the audit: its `{{audit.skill}}` and
`{{audit.args}}` come from `audit` in `rpir/config.yaml`, else in the user
config `${XDG_CONFIG_HOME:-~/.config}/kentra-rpir/config.yaml`; the project
key wins. An entry whose skill is empty is skipped. With no entry left, write
`No reviewer ran: <reason>.` under `## Self-review` in step 4 and go to step 5.

Dispatch one reviewer per entry and per `repos` entry of
`rpir show <change> --json` whose `base` differs from its `head`:

- `<repo>` is the project id (`project:` in `rpir/config.yaml`) for `.` or for
  a change with a single repository; otherwise the cleaned `repo` path (`./a`
  and `a/` are `a`) with leading `../` segments dropped and `/` replaced by
  `-`. When two repositories map to one name, append `-2`, `-3` in plan order
  (the order in which the repositories first appear in plan.yaml's
  milestones).
- Fill the entry's `args`' `{{worktree}}`, `{{base}}` and `{{head}}` with that
  repository's integration worktree, base and head, then fill
  `reviewer-prompt.md`'s slots; `{{source}}` is the entry's skill or agent
  name.
- Dispatch every reviewer in one message, in the foreground: Agent tool,
  `subagent_type: general-purpose` for a skill entry (the entry's agent type
  for an agent entry), `model: opus`, `description: self-review <source>
  <repo>`, prompt = the filled template.

Done when every reviewer has handed back. A `not run: <reason>` hand-back
counts as a reviewer that ran no review; its reason goes under `## Self-review`
in step 4 as `No reviewer ran: <reason>.` when no other reviewer ran.

## 3. Settle every finding

Number the rows of the hand-backs S1, S2, … in hand-back order. Judge each
against the spec and the code and decide without asking the user:

- **Fix it.** Fix in the repository named in its location, one fix at a time
  onto the same integration branch, and run the check after each fix (the
  plan's; at the `small` tier the repo's standard check). Judge its size:
  - small: make it yourself on the integration branch;
  - larger: build it as the implement stage builds a milestone. Dispatch a
    fresh lead in a new milestone worktree from that repository's integration
    head, with the finding as `guidance`, numbered and named after the
    milestone whose code it changes. Then the lead's hand-backs, a fresh
    verifier and the merge: steps 2 to 5 of
    `${CLAUDE_PLUGIN_ROOT}/skills/implement/SKILL.md`, leaving out their
    `rpir` calls (the fix milestone is not in the plan). At the `small`
    tier, build the milestone's fields as "Small tier" there says.
  - Resolution: `fixed <sha>`, the short sha of the commit that fixed it.
- **Decline it,** with resolution `declined: <reason>`.

A user instruction about a finding (fix, decline, resize) overrides your
judgement: settle it accordingly. Done when every finding has a resolution.

## 4. Record

Append the rows under `## Self-review` in `impl-report.md` (integration
worktree), in the template's table:
`| id | source | severity | location | text | resolution |`. Done when the
report holds one row per finding, each with its resolution, or the single
line `No reviewer ran: <reason>.` when no reviewer ran.

## 5. Finish

Only now, in this order:

1. Run `rpir change status <change> in-review`, which commits the change
   folder with `impl-report.md` on the integration branch and pushes when
   there is a remote.
2. For each other repository, when `implement.push` is true, push:
   `git -C <I> push -u origin <branchPrefix><slug>` from its integration
   worktree `<I>`. Otherwise tell the user the branches are ready to push, and
   push only when they ask.
3. For each repository whose branch is pushed, when `implement.openPullRequest`
   is true, its remote is GitHub, and `gh auth status` succeeds: open a pull
   request whose body links the spec, the plan and `impl-report.md`. With
   several repositories, the body also links the other pull requests and
   states the report's merge order.
4. **Release the claim, the last step.** When stage-start printed
   `claim: taken`, run `rpir claim release <change>`. A stage the user stops
   releases its claim the same way.

The stage is done when `rpir show` reports `in-review`. Leave the integration
worktree in place. Then end with one line:

`Ready for your review: <branch> in <worktreesDir>/<slug>: <change folder>/impl-report.md[, <PR url>] · self-review: <n> findings, fixed <f>, declined <d>. Next: /kentra-rpir:review.`
(with several repositories, name each repository's branch and worktree.)

## Red flags

| Thought | Reality |
|---|---|
| "This finding is minor; I'll leave it out" | Every finding gets a row and a resolution. |
| "I'll set in-review and settle the rest in review" | `in-review` comes after every finding is settled and recorded. |
| "I'll ask the user which findings to fix" | Decide each one yourself; the user's instruction overrides when they give one. |
| "The reviewers can run in the background" | Dispatch them in the foreground and wait for every hand-back. |
| "I'll edit the spec's status" | `rpir` is the only writer of the log, `state.json` and the spec's `status:` line. |
| "I'll release the claim early" | Release it last, only when stage-start printed `claim: taken`. |
