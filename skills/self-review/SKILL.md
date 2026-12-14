---
name: self-review
description: Self-review stage of a kentra-rpir change — per repository, one /simplify pass then review rounds of the configured reviewers, each finding fixed or declined with a reason in impl-report.md, pass metrics recorded, then the change set in-review, pushed, pull requests opened and the claim released. Invoked by implement after impl-report.md; or by the user to resume a change still implementing whose rpir show step is report or self-review.
---

# self-review — the self-review stage of kentra-rpir

**You are the orchestrator.** On every repository the change touches you run
one `/simplify` pass, then review rounds until the reviewers' top group comes
back empty, so the user's review starts from a branch that already took
several rounds of critique. Self-review is a stage within implementing: the
change stays `implementing` until every pass is recorded.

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

**The repositories** are the `repos` entries of `rpir show <change> --json`
whose `base` differs from its `head`. For each, `<I>` is its integration
worktree, its head is `git -C <I> rev-parse HEAD` as it stands, and `<repo>`
is its name in metrics, rows and prompts: the project id (`project:` in
`rpir/config.yaml`) for `.` or for a change with a single repository;
otherwise the cleaned `repo` path (`./a` and `a/` are `a`) with leading `../`
segments dropped and `/` replaced by `-`; a name taken twice gets `-2`, `-3`
in the order the repositories first appear in plan.yaml.

**Metrics:** every pass is recorded with `rpir pass record`. `--lines` is
the added plus deleted lines of the pass's own fix commits
(`git -C <I> diff --shortstat <head before the pass>..HEAD`).

## 1. Start

1. **Find the change:** the one implement passed, else the folder the user
   names, else
   `sh "${CLAUDE_PLUGIN_ROOT}/scripts/sessions.sh" current --project <project root> --session "${CLAUDE_SESSION_ID}"`
   (the session's own change, else the newest by sessions file). Confirm
   your choice with the user. `rpir show <change> --json` should report
   `status` `implementing` and `step` `report` or `self-review`.
2. **Stage start, only when run on its own.** Invoked from implement, you run
   under implement's claim and stage-start output: use its `mode:` and
   `claim:` lines. Otherwise:
   - Run stage-start as step 1.2 of
     `${CLAUDE_PLUGIN_ROOT}/skills/implement/SKILL.md` says.
   - Record `<main root>` = `git rev-parse --show-toplevel`, before moving into
     a worktree, and register this session:
     `mkdir -p "<main root>/<change>/.local" && echo "${CLAUDE_SESSION_ID} implement" >> "<main root>/<change>/.local/sessions"`.
     Invoked from implement, its registration covers it.
3. Run `rpir change step <change> self-review`. Done when `rpir show` reports
   that step.
4. **On resume,** go on from the first pass missing from
   `rpir show --json`'s `passes`; a rerun pass is recorded again. The
   decisions list is the `declined:` rows of the Self-review table; new rows
   take the next free `S<n>`.

## 2. Simplify

Per repository:

1. Invoke the skill `simplify` with the Skill tool, on the diff
   `<base>..<head>` in `<I>`, and let it apply its fixes there.
2. Commit the files it changed, by path and leaving out the change folder,
   as one commit `self-review: simplify <repo>`.
3. Run
   `rpir pass record <change> simplify --repo <repo> --found applied=<n> --fixed <n> --declined 0 --open 0 --lines <n>`,
   with `<n>` the changes it applied (`0` everywhere when it applied none).

When `simplify` cannot run (not available, the Skill tool refuses or
errors), write `Simplify not run: <reason>.` under `## Self-review` in
`impl-report.md`, record nothing for it, and go on. Done when every
repository has a simplify record or that line.

## 3. Review rounds

The reviewer list is `selfReview.reviewers` in `rpir/config.yaml`, else the
default in `${CLAUDE_PLUGIN_ROOT}/templates/config.yaml`; the project's list
wins. The default entry is the audit: its `{{audit.skill}}` and
`{{audit.args}}` come from `audit` in `rpir/config.yaml`, else in the user
config `${XDG_CONFIG_HOME:-~/.config}/kentra-rpir/config.yaml`; the project
key wins. An entry whose skill is empty is skipped. With no entry left, write
`No reviewer ran: <reason>.` under `## Self-review` and go to step 5.

Run round 1, 2, … up to `selfReview.rounds` (default 5). Each round, per
repository still in review:

1. **Dispatch** a fresh reviewer per entry over the change as it stands.
   Fill the entry's `args`' `{{worktree}}`, `{{base}}` and `{{head}}` with
   `<I>`, the repository's base and its current head, then fill
   `reviewer-prompt.md`'s slots; `{{source}}` is the entry's skill or agent
   name; `{{decided}}` is the repository's decisions list, one line per
   declined finding (`<location>: <text> (declined: <reason>)`), or `none`.
   Dispatch every reviewer of the round in one message, in the foreground:
   Agent tool, `subagent_type: general-purpose` for a skill entry (the
   entry's agent type for an agent entry), `model: opus`,
   `description: self-review <source> <repo> round <n>`, prompt = the
   filled template. Done when every reviewer has handed back. A `not run:
   <reason>` hand-back is a reviewer that ran no review; when no reviewer
   ran, write `No reviewer ran: <reason>.` and end the rounds.
2. **Settle** every row, numbering them `S<n>` in hand-back order:
   - **`high`** (the reviewer's top group): fix it.
   - **Any other row:** decline it outright when it contradicts the context
     (the spec, the plan, the conversation, the repository's docs).
     Otherwise judge it, without proving it: is it valid, would fixing it
     make this diff better or the solution simpler, is it worth its
     complexity, would it add to the value of this change? Fix it when the
     answers say so, else decline it.
   - **Open:** a finding whose settling is the user's call (a change to the
     spec, a trade-off it did not settle; implement's "Decide or ask") stays
     `open` for the user's review.

   A user instruction about a finding (fix, decline, resize) overrides your
   judgement. As each finding is settled, append its row under
   `## Self-review` in `impl-report.md`, in the template's table, with
   resolution `fixed <sha>: <reason>`, `declined: <reason>` or `open`; every
   reason is one line. A declined finding joins the decisions list.
3. **Record the round:**
   `rpir pass record <change> review --repo <repo> --round <n> --found high=<n>,medium=<n>,low=<n> --fixed <n> --declined <n> --open <n> --lines <n>`.

A repository leaves review once its latest recorded review round has `high=0`
in `found`, or `selfReview.rounds` rounds are recorded. Done when no
repository is left in review or the last round is recorded.

## 4. Fixes

Fix in the repository named in the finding's location, one fix at a time on
its integration branch. Judge its size:

- **Small:** make it yourself, commit it, and run the check of the
  milestone whose code it changes in `<I>`; fix what it breaks.
- **Larger:** build it as implement builds a milestone, following sections
  `2. Schedule and dispatch`, `3. Hand-backs`, `4. Gate` and `5. Integrate`
  of `${CLAUDE_PLUGIN_ROOT}/skills/implement/SKILL.md` and leaving out their
  `rpir` calls (the fix milestone is not in the plan): a fresh
  `kentra-rpir:implementer` in a new milestone worktree from the
  repository's integration head, numbered and named after the milestone
  whose code it changes, with the finding as `guidance`.

The resolution is `fixed <sha>: <reason>`, with the short sha of the fix
commit (the merge for a larger fix).

## 5. Final check

Per repository, after the last round, run the repository's full check in
`<I>` (the one conformance ran, from `CLAUDE.md`, the README or the CI
config): `cd <I> && <check> > <log file> 2>&1`, then read `$?`, then the
log. A failure is fixed as step 4 says, never declined. Done when it passes
in every repository. Then rewrite `impl-report.md`'s `## Pass metrics` table
from the `passes` of `rpir show <change> --json`, one row per event: implement
wrote it before these passes ran.

## 6. Finish

Only now, in this order:

1. Run `rpir change status <change> in-review`, which commits the change
   folder with `impl-report.md` on the integration branch and pushes when
   there is a remote.
2. For each other repository, when `implement.push` is true, push:
   `git -C <I> push -u origin <branchPrefix><slug>`. Otherwise tell the user
   the branches are ready to push, and push only when they ask.
3. For each repository whose branch is pushed, when `implement.openPullRequest`
   is true, its remote is GitHub, and `gh auth status` succeeds: open a pull
   request. Its description says what the change does for the user and the
   system, and links the spec, the plan and `impl-report.md`; decisions,
   pass metrics and findings stay in `impl-report.md`. With several
   repositories, it also links the other pull requests and states the
   report's merge order.
4. **Release the claim, the last step.** When stage-start printed
   `claim: taken`, run `rpir claim release <change>`. A stage the user stops
   releases its claim the same way.

The stage is done when `rpir show` reports `in-review`. Leave the integration
worktree in place. Then end with one line:

`Ready for your review: <branch> in <worktreesDir>/<slug>: <change folder>/impl-report.md[, <PR url>] · self-review: <r> rounds, <n> findings, fixed <f>, declined <d>, open <o>. Next: /kentra-rpir:review.`
(with several repositories, name each repository's branch and worktree.)

## Red flags

| Thought | Reality |
|---|---|
| "This finding is minor; I'll leave it out" | Every finding gets a row, a resolution and a one-line reason. |
| "A `high` finding looks debatable; I'll decline it" | The top group is fixed; only the user's instruction or their call leaves it otherwise. |
| "The reviewer raised the same point again" | It is on the decisions list; decline it again unless it brings a new concrete case. |
| "The reviewers can run in the background" | Dispatch them in the foreground and wait for every hand-back. |
| "I'll ask the user which findings to fix" | Decide each one yourself; the user's call is only a change to the spec or a trade-off it did not settle. |
| "I'll edit the spec's status" | `rpir` is the only writer of the log, `state.json` and the spec's `status:` line. |
| "I'll release the claim early" | Release it last, only when stage-start printed `claim: taken`. |
