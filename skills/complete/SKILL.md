---
name: complete
description: Closes a change in review — marks it done, runs the retro on the session transcripts, and cleans up its worktrees and branches. Run again after merging to remove the integration branch.
---

# complete — the closing stage of kentra-rpir

`done` stands whatever the retro's outcome. The retro reads the process and
records its findings; the user decides improvements later, through
`/kentra-rpir:improve`.

**Where things are:**
- the config is `rpir/config.yaml` (defaults:
  `${CLAUDE_PLUGIN_ROOT}/templates/config.yaml`);
- change folders are `rpir/changes/<YYYY-MM-DD-slug>/`; `<slug>` is the
  folder name without its date, as `rpir` derives it for branch and worktree
  names (`2026-01-05-add-login` → `rpir/add-login`, `.worktrees/add-login`);
- the retro template is `${CLAUDE_PLUGIN_ROOT}/templates/spec-retro.md`;
- the plugin version is `version` in `${CLAUDE_PLUGIN_ROOT}/.claude-plugin/plugin.json`;
- worktree and branch layout: `${CLAUDE_PLUGIN_ROOT}/docs/process.md`,
  "Worktrees and branches" (`<slug>--m3-<milestone-slug>/` on branch
  `rpir/<slug>--m3`).

## 1. Start

1. Find the change: the folder the user names, else
   `sh "${CLAUDE_PLUGIN_ROOT}/scripts/sessions.sh" current --project <project root> --session "${CLAUDE_SESSION_ID}"`
   (the session's own change, else the newest by sessions file). Confirm
   your choice with the user.
2. **Stage start.** Run
   `sh "${CLAUDE_PLUGIN_ROOT}/scripts/stage-start.sh" "<project root>" --change <change> --stage complete`.
   - On exit 3, stop, relay its lines and follow any instructions it prints.
   - On `user-config: missing`, follow the instructions it prints (the user's
     questions, in one message) before going on.
   - Remember its `mode:` line: on `mode: untracked`, skip every commit of
     the change folder and say so in one line.
   - Remember whether it printed `claim: taken`.
3. Record `<main root>` = `git rev-parse --show-toplevel`, run now, before
   moving into a worktree (the worktree has no `<change>/.local/`). When the
   project root is not a git work tree, `<main root>` is the project root.
   Register this session:
   `mkdir -p "<main root>/<change>/.local" && echo "${CLAUDE_SESSION_ID} complete" >> "<main root>/<change>/.local/sessions"`.
   Read each repository's path, integration worktree, branch and base from the
   Repositories table of `impl-report.md`.
4. Read `rpir show <change> --json`:
   - `in-review`: steps 2 to 5.
   - `done`: step 4 only; no commit, no retro; then step 5.
   - any other status: release the claim when taken, and stop, telling the
     user the status and that complete takes `in-review` or `done`.

## 2. Done

**Merged** means the integration branch is listed by `git -C <R> branch --merged`
(run in the main checkout's current branch), or
`gh pr view <branchPrefix><slug> --json state -q .state` prints `MERGED` (only
when `gh` is on PATH and the remote is GitHub; this covers squash merges).
Test it now; step 4 uses the same definition.

Run `rpir change status <change> done --message 'complete: <title>'` (the
title from `rpir show`). It commits the status and the change folder,
including review's uncommitted `## Review` rows, on the integration branch
(re-creating its worktree if needed) and pushes when there is a remote. In
untracked mode rpir writes the status in place and nothing is committed.
With `tracker: backlog`, `rpir change status` and `rpir change cancel` also
commit the Backlog.md task file, on its board's main checkout, never on an
integration branch; the skill runs no `rpir tracker` command for it.

- Not merged: main's spec stays `planned` until the user merges.
- Merged: tell the user in one line that the integration branch is already
  merged, so `done` goes on the main checkout's branch. Carry the commit over
  with `git -C <main root> cherry-pick <sha>` (`<sha>` is the integration
  branch's head right after the command), then push the main checkout's
  branch when there is a remote and `implement.push` is true. A cherry-pick
  conflict goes to the user. Untracked mode needs no cherry-pick.

Done when `rpir show` reports `done`, and, for a merged branch, main's spec
says `done`.

## 3. Retro

Run the retro in the background right after step 2, then do step 4 while it
runs. Its change folder is the integration worktree's while the integration
branch is not merged, else the main checkout's.

Gather the args:

- **`sessions`:** each line of
  `sh "${CLAUDE_PLUGIN_ROOT}/scripts/sessions.sh" list --project "<main root>" --change <change folder>`
  (`<id> <stage> <path or ->`) gives `{ id, stage, path }`, or
  `{ id, stage, path: null, missing: true }` when the path is `-`. Skip this
  complete session's own id. Use `<main root>` from step 1.3, not this
  checkout's own root.
- **`planningLog`:** `<abs>/planning-log.jsonl`.
- **`research`:** `{ "dir": "<abs>/research", "index": "<abs>/rpir/research/index.jsonl" }`;
  leave out `dir` when the change folder has no `research/`.
- **`milestones`:** `{ number, slug, paths }` per milestone, plus a
  `diffRange` of `<merge>^1..<merge>`, where `<merge>` is the merge commit
  listed in `impl-report.md`'s Milestones table. With `repo` set,
  read the table under the milestone's repository heading, and add
  `repo`: the absolute path of that repository's checkout. Reading the report's table
  for commits is fine; the readers never see the report. Skip a milestone
  the report marks blocked or dropped: it has no merge commit, so no
  `diffRange`.
  - **`standard` tier:** every milestone in `plan.yaml`.
  - **`small` tier:** implement wrote a one-milestone `plan.yaml` on the
    integration branch; read it like the standard tier. Only a change implemented
    before kentra-rpir 0.8.0 has none: then there is one milestone, number `1`.
    Its slug is the change folder's name without its `YYYY-MM-DD-` date.
    Its `paths` are the files `git diff --name-only <merge>^1..<merge>`
    lists. Its check is the repo's standard check, from `AGENTS.md`,
    `CLAUDE.md`, the README or the CI config.
- **`findings`:** the `## Self-review` and `## Review` tables of `impl-report.md`, copied verbatim (S and R rows). The readers never open the report; this is how they get the rows.
- **`improvements`:** `${CLAUDE_PLUGIN_ROOT}/scripts/improvements.mjs`.
- **`projectId`:** `project:` in `rpir/config.yaml`.
- **`changeDate`:** `date -r <path> +%F` of the newest transcript among the
  gathered sessions (excluding this complete session).
- **`pluginRecord`:** `plugin.record` in the user config
  `${XDG_CONFIG_HOME:-~/.config}/kentra-rpir/config.yaml`; `true` unless it says
  `false`.
- **`versions.plugin`:** the version on `impl-report.md`'s
  `**Plugin:** kentra-rpir <version>` line, or `version` in
  `${CLAUDE_PLUGIN_ROOT}/.claude-plugin/plugin.json` when the line is missing.
  It must be x.y.z: `improvements.mjs record` rejects anything else.

Run the `kentra-rpir:spec-retro` workflow in the background with:

```json
{ "today": "<YYYY-MM-DD>", "changeDir": "<abs>", "projectRoot": "<abs checkout holding the change>",
  "spec": "<abs>/spec.md", "plan": "<abs>/plan.yaml", "implReport": "<abs>/impl-report.md",
  "out": "<abs>/spec-retro.md", "template": "${CLAUDE_PLUGIN_ROOT}/templates/spec-retro.md",
  "sessions": [...], "planningLog": "<abs>/planning-log.jsonl", "research": {...},
  "milestones": [...],
  "findings": "<the ## Self-review and ## Review tables of impl-report.md, verbatim>",
  "roles": { "prepass": <roles.prepass>, "reader": <roles.reader>, "retro": <roles.retro> },
  "versions": { "plugin": "<x.y.z>" },
  "improvements": "<abs improvements.mjs>", "projectId": "<project id>",
  "changeDate": "<YYYY-MM-DD>", "pluginRecord": <true|false> }
```

At the `small` tier, leave out `plan`.

Wait for the workflow: it finishes before the session ends. Then:

- **Retro finished.** Show exactly one line from its `registry` result:
  - normal: `Retro: <out path> · recorded <n> project, <n> plugin findings · regressed: <ids or none>`.
    Write `plugin recording off` in place of the plugin count when
    `pluginRecord` is false.
  - `registry.nodeMissing`: `Retro: <out path> · findings not recorded: scripts/improvements.mjs needs node 18 or later`.
  - `registry` null: `Retro: <out path> · findings not recorded: the registry step returned no result`.

  Then commit `spec-retro.md` and `rpir/improvements/`: with cwd at the
  checkout holding the change folder, run
  `sh "${CLAUDE_PLUGIN_ROOT}/scripts/commit-change.sh" <change folder> 'retro: <title>' rpir/improvements`.
  That checkout is the integration worktree, then, when there is a remote and
  `implement.push` is true, `git push origin <branchPrefix><slug>`; or the main
  checkout when the branch had already merged, then push main's branch under
  the same conditions. Point the user at `/kentra-rpir:improve` for deciding
  changes and `/kentra-rpir:improve-plugin` for plugin findings.
- **Retro failed.** Show one line `Retro failed: <reason>; the change stays done.`
  and commit nothing.

Done when the workflow has finished and its commit is made or its failure shown.

## 4. Clean up

For each repository in `impl-report.md`'s Repositories table (`<R>` its path):

1. **Milestone worktrees and branches, all at once.** Run
   `git -C <R> worktree remove <path>` for every worktree in
   `git -C <R> worktree list --porcelain` whose branch is
   `refs/heads/<branchPrefix><slug>--*` (the milestones' and any review or
   self-review fix milestones'). Add `--force` only for a worktree whose
   milestone `rpir show --json` reports `dropped`. Then delete each local
   branch `<branchPrefix><slug>--*` with `git -C <R> branch -D` once
   `git -C <R> merge-base --is-ancestor <branch> <branchPrefix><slug>`
   confirms it is merged into the integration branch; keep one that is not,
   and name it to the user. When the integration branch is deleted in this
   run, apply the guard below to each milestone branch too.
2. **Integration worktree and branch.** Test Merged (step 2's definition).
   - **Guard**, before any `branch -D` or `push origin --delete` of a branch:
     list its commits missing from the main checkout's branch, the `+` lines of
     `git -C <R> cherry <main branch> <branch>` (a `-` line is a patch already
     in main, such as the cherry-picked `done` commit). When the PR test said
     `MERGED`, drop the commits reachable from the PR's merged head
     (`gh pr view <branch> --json headRefOid -q .headRefOid`;
     `git merge-base --is-ancestor <sha> <headRefOid>`). Any left: keep the
     branch and its remote branch, and name the branch and those commits
     (short sha and subject) to the user.
   - Merged: `git -C <R> worktree remove <R>/<worktreesDir>/<slug>`,
     `git -C <R> branch -D <branchPrefix><slug>`, and
     `git -C <R> push origin --delete <branchPrefix><slug>` when `origin`
     exists and has that branch
     (`git ls-remote --exit-code --heads origin <branchPrefix><slug>`). Wait
     for the retro's commit before removing a worktree the retro writes into.
   - Not merged: keep both, and tell the user to merge the integration branch
     (or its pull request) and run `/kentra-rpir:complete` again.

Done when every milestone worktree and branch is gone and the integration
ones are gone or named to the user.

## 5. Release the claim

The last step. When stage-start printed `claim: taken`, run
`rpir claim release <change>`: after the retro's commit or its failure; on a
`done` change, after cleanup. A stage the user stops releases its claim the
same way.

Then end with one line:

- first run, not merged: `Change done: <change folder>/spec-retro.md (<short sha>)[ · retro failed: <reason>]. Next: merge <PR url or branch>, then /kentra-rpir:complete.`
- a `done` change still not merged: `Cleaned up milestone worktrees; <branch> is not merged yet. Next: merge <PR url or branch>, then /kentra-rpir:complete.`
- merged: `Change done and cleaned up.`

## Red flags

| Thought | Reality |
|---|---|
| "The retro failed, so the change is not done" | `done` stands; show the failure line and go on. |
| "I'll delete the integration branch now" | Only once it is merged or its pull request is. |
| "The PR is merged, so I'll delete the branch" | Only after the guard shows no commit outside main or the PR's merged head. |
| "I'll commit done on main" | Only for a merged branch, by cherry-pick; otherwise main's spec stays `planned` until the merge. |
| "I'll edit the status" | `rpir` writes it. |
| "I'll release the claim while the retro runs" | Release after its commit or failure. |
| "I'll force-remove this worktree" | `--force` only for a milestone the user dropped. |
