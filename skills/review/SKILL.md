---
name: review
description: The user's interactive code review of a change in review — presents the implementation and the self-review findings, fixes each correction the user asks for, and records it as an R row in impl-report.md. Use after self-review, before complete.
---

# review — the review stage of kentra-rpir

The user reviews the code; you present the change, fix what they ask for and
record each correction. The change stays `in-review`: `/kentra-rpir:complete`
closes it.

**Plain words:** in every message to the user, explain each internal label
in plain words the first time it appears: requirement numbers, milestone
codes, finding ids, coined terms and environment names, as in "M3 (the
milestone that built the agents)".

**Where things are:**
- the config is `rpir/config.yaml` (defaults:
  `${CLAUDE_PLUGIN_ROOT}/templates/config.yaml`);
- change folders are `rpir/changes/<YYYY-MM-DD-slug>/`; `<slug>` is the
  folder name without its date, as `rpir` derives it for branch and worktree
  names (`2026-01-05-add-login` → `rpir/add-login`, `.worktrees/add-login`);
- `impl-report.md` is in the change folder in the integration worktree; its
  `## Self-review` and `## Review` tables are
  `| id | source | severity | location | text | resolution |`.

## 1. Start

If this session is not running on `roles.review-orchestrator.model` (from the
config, default opus), tell the user before starting and let them choose to
continue or switch models.

1. Find the change: the folder the user names, else
   `sh "${CLAUDE_PLUGIN_ROOT}/scripts/sessions.sh" current --project <project root> --session "${CLAUDE_SESSION_ID}"`
   (the session's own change, else the newest by sessions file). Confirm
   your choice with the user. `rpir show <change> --json` should
   report `status` `in-review` (main's spec still says `planned` until the
   squash merge). A spec whose `tier` is `full` or `light` belongs to
   a change started under kentra-rpir 0.5.x, which finishes on 0.5.x: stop
   and tell the user so.
2. **Stage start.** Run
   `sh "${CLAUDE_PLUGIN_ROOT}/scripts/stage-start.sh" "<project root>" --change <change> --stage review`.
   - On exit 3, stop, relay its lines and follow any instructions it prints.
   - On `user-config: missing`, follow the instructions it prints (the user's
     questions, in one message) before going on.
   - Remember its `mode:` line: on `mode: untracked`, skip every commit of
     the change folder and say so in one line.
   - Remember whether it printed `claim: taken`.
3. Record `<main root>` = `git rev-parse --show-toplevel`, run now, before
   moving into the worktree: the worktree has no `<change>/.local/`
   (gitignored). When the project root is not a git work tree (a workspace
   folder), `<main root>` is the project root.
   Read each repository's path, integration worktree, branch and base from the
   Repositories table of `impl-report.md`. A plan whose milestones set `repo`
   spans several repositories: the change folder is in the project root, and
   the report's `### <repo>` headings name the repositories.
4. Work in the change folder inside the integration worktree
   (`<worktreesDir>/<slug>/`) when it exists, or in the main checkout once the
   branch is merged. In untracked mode, and when the project root is not a git
   work tree, no worktree holds `rpir/`: work in the change folder in
   `<main root>`.
5. Register this session to the main checkout's change folder, which the retro
   in complete reads:
   `mkdir -p "<main root>/<change>/.local" && echo "${CLAUDE_SESSION_ID} review" >> "<main root>/<change>/.local/sessions"`.

## 2. Code review

Present the change:

- the pull request link, or the branch and `git diff --stat <base>...<branch>`;
  with several repositories, one such diff per row of the Repositories table,
  headed by the repository, run as
  `git -C <integration worktree> diff --stat <base>...<branch>`;
- one line per milestone: its outcome, and what it added;
- the `## Self-review` findings and their resolutions;
- the `## Conformance` findings and their resolutions, and the implementers'
  concerns from the per-milestone notes;
- plan adjustments and blocked milestones;
- anything in the report that needs the user's decision;
- each `human:` criterion of the `## Human criteria` table: ask the user to
  check it, and write their answer in its "the user's answer" column. A
  criterion the user rejects is a correction: fix it and record it as below.

Fix what the user asks for on the integration branch of the repository the
code belongs to (its Repositories row):

- **A small fix:** make it yourself.
- **Anything bigger:** build it as a larger fix in section `4. Fixes` of
  `${CLAUDE_PLUGIN_ROOT}/skills/self-review/SKILL.md`, with the user's request
  as `guidance`: a fresh `kentra-rpir:implementer`, its check run by you as
  the gate, and the merge on a pass. Keep agent ids and hand-back times in
  your own log.

Run the check after each fix: the plan's, or at the `small` tier the repo's
standard check.

## 3. Record each correction

When a fix is committed, add one row under `## Review` in `impl-report.md` in
the integration worktree, continuing after the existing `R` ids:

- id `R1`, `R2`, …; source `user`;
- severity as you judge it: high, medium or low;
- location `<repo>:<path>[:<line>]`;
- text: the correction in one sentence;
- resolution: `fixed <sha>` (the short sha of the commit that fixed it), or
  `declined: <reason>` when the user withdraws the correction.

Done when every correction the user asked for has a row with a resolution.

## 4. Finish

When the user says the review is done, every correction has its row and
every `human:` criterion has the user's answer:

1. For each repository in the Repositories table, push its integration branch
   when fixes added commits and `implement.push` is true; its pull request,
   if any, takes the new commits.
2. Leave the `## Review` rows and the user's answers in `## Human criteria`
   uncommitted in the integration worktree:
   complete commits them with the status.
3. **Release the claim, the last step.** When stage-start printed
   `claim: taken`, run `rpir claim release <change>`. A stage the user stops
   releases its claim the same way.

Then end with one line:

`Reviewed: <n> corrections recorded in <change folder>/impl-report.md. Next: /kentra-rpir:complete in this checkout.`

## Red flags

| Thought | Reality |
|---|---|
| "I'll run the retro or the audit here" | Complete runs the retro; self-review ran the audit. |
| "I'll mark the change done" | Review makes no status change; complete does. |
| "I'll commit the review rows" | Leave them uncommitted; complete's status commit takes them. |
| "The `human:` criteria passed conformance; I'll skip them" | Each one goes to the user, who checks it and answers. |
| "A declined correction needs no row" | Every correction gets a row with a resolution. |
| "I'll remove the worktree" | Complete cleans up, after the merge. |
