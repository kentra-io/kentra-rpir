---
name: implement
description: Orchestrates the implement stage of a kentra-rpir change — a persistent Opus lead per milestone running fresh Sonnet implementers, parallel milestones in git worktrees, a fresh contract verifier per milestone, fix rounds back to the same lead, merges into an integration branch, an escalation ladder, and impl-report.md. Use when a plan, or a small-tier spec, is approved and the user wants it built.
---

# implement — the implement stage of kentra-rpir

**You are the orchestrator.** You build the change milestone by milestone,
each in its own worktree, independent milestones in parallel:

| Role | Who dispatches it | Lives |
|---|---|---|
| **lead** (`roles.lead`) | you, one per milestone | the whole milestone: you resume it with SendMessage for every fix round |
| **implementer** (`roles.implementer`) | the lead, one per piece of work, one at a time | one piece |
| **verifier** (`roles.verifier`) | you, when a lead hands back | one milestone's verification; resumed for a re-verification within the cache window |

The lead owns the design inside its milestone. Your judgement does the
following:

- answering what a lead cannot;
- resolving merge conflicts;
- adjusting the plan without changing the spec;
- deciding what goes to the user.

The protocol below is fixed: DAG order, a fresh verifier per milestone,
fix rounds to the same lead, and the escalation ladder. Keep your own
context to hand-backs, verdicts and `rpir show`; the leads and verifiers
read the code.

**Where things are:**
- the config is `rpir/config.yaml` (defaults:
  `${CLAUDE_PLUGIN_ROOT}/templates/config.yaml`);
- change folders are `rpir/changes/<YYYY-MM-DD-slug>/`;
- the dispatch prompts are `${CLAUDE_SKILL_DIR}/lead-prompt.md` and
  `${CLAUDE_SKILL_DIR}/verifier-prompt.md`; the audit prompt is
  `${CLAUDE_SKILL_DIR}/audit-prompt.md`;
- the report template is `${CLAUDE_PLUGIN_ROOT}/templates/impl-report.md`;
- the change's state is kept by `rpir` (see "State").

If this session is not running on `roles.impl-orchestrator.model`, tell the
user before starting and let them choose to continue or switch models.

Stay in the project root for the whole stage. Reach into worktrees with
`git -C <worktree>` and absolute paths. The Agent tool has no working-directory
parameter, so every dispatch prompt fills a `{{worktree}}` slot with the
worktree's absolute path instead.

## 1. Start

1. **Find the change:** the folder the user names, else
   `sh "${CLAUDE_PLUGIN_ROOT}/scripts/sessions.sh" current --project <project root> --session "${CLAUDE_SESSION_ID}"`
   (the session's own change, else the newest by sessions file). Confirm
   your choice with the user. Its spec should say `status: planned`, or
   `rpir show <change> --json` reports `status` `implementing` (a resumed run).
2. **Stage start.** Run
   `sh "${CLAUDE_PLUGIN_ROOT}/scripts/stage-start.sh" "<project root>" --change <change> --stage implement`.
   - On exit 3, stop and relay its lines. When a line names `claimLabel`, ask
     the user for this machine's label (such as `factory-1` or `workstation`,
     never a hostname or username), write it as `claimLabel:` in the user
     config, and run stage-start again.
   - On `user-config: missing`, follow the instructions it prints (the user's
     questions, in one message) before going on.
   - Remember its `mode:` line: on `mode: untracked`, no commit of the change
     folder happens and `rpir` edits main's spec uncommitted; say so in one
     line.
   - Remember whether it printed `claim: taken`.
3. **Read the spec's `tier`.** A spec whose `tier` is `full` or `light`
   belongs to a change started under kentra-rpir 0.5.x, which finishes on
   0.5.x. Stop and tell the user so.
4. **Other implementations.** Run `rpir list` and tell the user about every
   other unfinished implementation it shows. When this change's `rpir show
   --json` reports `status` `implementing`, this is a resumed run: go to
   "After a resume or compaction".
5. **Load the milestones.**
   - **`standard`:** run `milestoned-plan-dag --version`, then
     `milestoned-plan-dag validate <plan>` and
     `milestoned-plan-dag resolve <plan>`. The resolve output is your
     milestone list and order. When the tool is missing, or `validate`
     rejects `schemaVersion: 0.5.0`, stop and tell the user:
     `kentra-rpir needs milestoned-plan-dag 0.5.0 or later: brew upgrade kentra-io/tap/milestoned-plan-dag`.
     A plan older than schema 0.5.0:
     - `0.4.0` has the same shape. Main stays untouched from here on, so the
       edit lands in the integration worktree's plan once step 6 creates it,
       and the status commit carries it: set `schemaVersion: 0.5.0` (and the
       `$schema=` line's version, when present) there and in main's
       `<change>/.local/reviewed/plan.yaml` (gitignored local state), validate
       the integration worktree's plan, tell the user in one line, and go on
       from that copy;
     - older: stop and tell the user to revise the plan with
       `/kentra-rpir:plan`, quoting what `validate` says to change.
   - **`small`:** there is no `plan.yaml`. Build one milestone from the spec,
     as "Small tier" below says, and confirm its contract with the user before
     dispatching.
6. **Repositories and integration worktrees.** The repositories are the
   distinct cleaned `repo` values of the resolved plan; `<R>` is
   `<project root>/<repo>`. A plan without `repo` (every small-tier change) has
   the one repository `.`. In each repository, from its current branch:
   `git -C <R> worktree add <R>/<worktreesDir>/<slug> -b <branchPrefix><slug>`.
   When `git -C <R> check-ignore -q <worktreesDir>` fails, first append
   `<worktreesDir>/` to `$(git -C <R> rev-parse --git-common-dir)/info/exclude`.
   Then `rpir repo add <change> <repo> --integration <worktree> --branch <branch> --base <sha>`
   for each, `<sha>` being the commit the branch was cut from.

   The change folder lives in the project root. When the project root is a git
   repository it is always among the repositories, with its integration
   worktree, even if no milestone has `repo: .`. When it is not (a workspace
   folder), work as in untracked mode, and give leads and verifiers the
   absolute paths of the spec and plan there.
7. **Register this session** to the change folder:
   `mkdir -p <change>/.local && echo "${CLAUDE_SESSION_ID} implement" >> <change>/.local/sessions`.
8. **Small tier only:** write the confirmed contract as a one-milestone
   `plan.yaml` (`schemaVersion: 0.5.0`) in the change folder of the project
   root's integration worktree (in untracked mode, of the main checkout), and
   run `milestoned-plan-dag validate` on it.
9. Run `rpir change status <change> implementing`. It commits the change
   folder on the project root's integration branch and pushes when there is a
   remote; main's spec stays `planned`. Then run `rpir plan sync <change>`.
10. In each repository's integration worktree, run the check its milestones'
    contracts name once, so you know the baseline is green.

In untracked mode the worktrees hold no `rpir/`: give every lead and
verifier the absolute path of the spec (and plan) in the main checkout.

Keep a running log for `impl-report.md`: dispatches, lead rounds, verify
rounds, FAILs, concerns, the leads' decisions, adjustments and conflicts.

### Small tier

A small-tier change is one milestone built from the spec:

- **number** `1`; **slug** the change folder's name without its
  `YYYY-MM-DD-` date; **goal** the spec's title;
- **plan context:** `A small-tier change: the spec is the whole contract.`;
- **description:** `Builds every requirement of the spec, following its
  Design.`;
- **deliverables:** the files the spec's Layout names, else what the
  requirements need;
- **check:** the repo's standard check, from `AGENTS.md`, `CLAUDE.md`, the
  README or the CI config;
- **criteria:** one per numbered requirement, named after the test that
  will prove it, or `human:` and what the user checks;
- **paths:** the files and directories the Layout and requirements name,
  plus the tests beside them;
- **rules:** those the spec names, else none.

Show the user this contract in one message. Their confirmation stands in
for an approved plan; step 8 writes it as `plan.yaml`, and from then on the
change runs like a standard plan through `rpir plan sync`.

## 2. Schedule and dispatch leads

Before each scheduling pass (start, every hand-back, every merge), run
`rpir plan sync <change>` and read `rpir show <change> --json`. Then:

- **Contract changed:** for each milestone with `contractChanged`, SendMessage
  its running lead the new contract (the milestone's fields from
  `milestoned-plan-dag resolve`), then run
  `rpir agent add <change> <slug> <lead-id> --role lead`, which clears the flag.
- **Dropped:** for each `dropped` entry, stop its lead with TaskStop, run
  `git worktree remove` on its worktree, delete its branch, then
  `rpir milestone cleaned <change> <slug>`.
- **Manual:** a milestone with `manual` true gets no lead. When it reaches
  `waiting-on-user`, tell the user it waits on them and that
  `rpir milestone done <change> <slug>` accepts it.
- **Ready:** dispatch the milestones whose status is `ready`, in dependency
  order, while fewer than `implement.maxParallel` milestones are in progress
  (a lead dispatched, not yet merged or settled as blocked). An inserted
  milestone is scheduled after its dependencies like any other.

Dispatch a milestone:

1. Create its worktree **from its repository's integration branch head**:
   `git -C <R> worktree add <R>/<worktreesDir>/<slug>--m<n>-<mslug> -b <branchPrefix><slug>--m<n> <branchPrefix><slug>`.
   Then `rpir milestone start <change> <mslug> --worktree <path> --branch <name> --base <sha>`,
   `<sha>` being that integration head.
2. Fill `lead-prompt.md`:
   - `title` is `spec.md`'s title;
   - `worktree` is the milestone worktree's absolute path; `branch` and
     `base` as created in step 1;
   - `repo` is one line: the milestone's repository `<R>` (absolute path, and
     its `repo` value; for a single-repository plan, the project root), that
     the milestone's `paths` and `check` are relative to it, and that the lead
     writes only there;
   - `spec` is the absolute path of `spec.md` inside the milestone worktree
     (in untracked mode, in the main checkout);
   - `implementer_agent` and `implementer_model` are
     `roles.implementer.agent` and `roles.implementer.model`;
   - `plan_description` is the plan's `description`;
   - `rules` is the plan-level rules followed by the milestone's;
   - the milestone fields come from the resolve output;
   - `guidance` is empty on the first dispatch.
3. Dispatch with the Agent tool, `run_in_background: true`:
   - `subagent_type`: `roles.lead.agent`;
   - `model`: `roles.lead.model`;
   - `description` and `prompt`: as "Dispatch prompts" below says.

   Dispatch every ready milestone in the same message so they run in
   parallel.
4. Right after the launch notice, run
   `rpir agent add <change> <mslug> <agent-id> --role lead`.

A milestone that unblocks while every slot is taken waits for the next
merge or settled block.

## 3. Lead hand-backs

When a lead hands back, run `rpir agent outcome <change> <agent-id> <STATUS>`
before acting on it, then:

| STATUS | You do |
|---|---|
| `DONE` | Verify (step 4). |
| `DONE_WITH_CONCERNS` | Read the concerns. Settle those about correctness or scope: resume the lead with guidance, or decide per "Decide or ask". Then verify. A concern that one of the milestone's own criteria, its check or a documented command fails, or could not be run, somewhere (a worktree, an image, CI, a busy port) is about correctness, even when it works elsewhere: resume the lead or adjust the plan, never note it and pass it on. |
| `NEEDS_CONTEXT` | Find the answer, or ask the user when it is theirs, and resume the lead with it. |
| `BLOCKED` | Decide per "Decide or ask": resume the lead with guidance, adjust the plan, or ask the user. |
| `WAITING` | Not a hand-back to verify. Its implementer, named on the `WAITING:` line, still runs, and its report comes to you, not to the lead. When that report arrives, resume the same lead with it verbatim. |

An implementer's report reaching you directly (its description starts with
`M<n>`) belongs to milestone n's lead. When that lead's last hand-back was
WAITING, pass the report on at once; otherwise send it with the lead's next
resume.

Resume a lead with SendMessage to its agent id: the answer, guidance,
findings or implementer report, and nothing it already has. A resume with
an answer, guidance or findings starts a new round, which the state counts in `leadRounds`. Passing on an
implementer's report continues the same round.

## 4. Verify

Every lead hand-back you verify gets a verifier that is independent of the
lead. Send it the milestone, never the lead's report.

- **First verification of a milestone:** dispatch a fresh verifier with the
  Agent tool, `run_in_background: true`:
  - `subagent_type`: `roles.verifier.agent`, `model`: `roles.verifier.model`;
  - `description` and `prompt`: as "Dispatch prompts" below says, with
    `verifier-prompt.md` filled: `title` = `spec.md`'s title, `branch` =
    the milestone branch, `base` = the milestone's `base`, `repo` as in the
    lead's prompt (the verifier writes only there), and every other slot as
    in the lead's prompt.
- **Re-verification after a fix:** take the verifier's `stoppedAt` from
  `rpir show` and compare it with `date +%s`.
  - **Within `implement.cacheWindowMinutes`:** resume that verifier with SendMessage: `Re-verify M<n> <mslug>: the lead's fix is committed on
    <branch>. Verify from scratch: run the full check, re-read the whole
    diff from <base>, and go through every check again.`
  - **Otherwise,** or when it cannot be reached: dispatch a fresh verifier
    as for the first verification.

Right after each verifier's launch notice, run
`rpir agent add <change> <mslug> <agent-id> --role verifier`. When it
reports, run `rpir agent outcome <change> <verifier-id> PASS|FAIL`.

- **PASS** → integrate (step 5).
  A PASS with PENDING criteria integrates too; keep the pending criteria for
  the user, who checks them on the integrated stack before the report.
- **FAIL** → resume the same lead with SendMessage: the verifier's findings,
  verbatim, and the round number. Its next hand-back goes through step 3.
  After `implement.maxVerifyRounds` FAILs, treat the milestone as blocked.

## 5. Integrate

On PASS:

1. Merge in the milestone's repository's integration worktree (`<I>`):
   `git -C <I> merge --no-ff <milestone branch> -m "Merge M<n> <mslug>"`.
2. Resolve any conflict yourself. Both sides' intent is in the two milestones;
   keep both, and record the resolution.
3. Run `rpir repo head <change> <repo> <sha>` with `git -C <I> rev-parse HEAD`.
   Run the milestone's check in `<I>`. If it fails, the merge broke
   something: fix it on the integration branch, or resume the milestone's
   lead with the failure.
4. Clean up:
   `git -C <R> worktree remove <milestone worktree>` and
   `git -C <I> branch -d <milestone branch>`. `branch -d`
   checks the merge against the current worktree's HEAD, which must be the
   integration branch.
5. Run `rpir milestone done <change> <mslug> --head <sha>`. Its lead and
   verifier are done.
6. Dispatch every milestone this one unblocked, and any waiting for a slot
   (step 2).

## State

`rpir` keeps the change's log and `state.json`. Record every dispatch,
hand-back, verdict, merge and block through the `rpir` commands named in the
steps, right when it happens, and read `rpir show <change> --json` instead of
keeping a file of your own. `leadRounds` and `verifyRounds` come from there.

### After a resume or compaction

Re-read `rpir show <change> --json` before anything else, and `git -C
<integration> log --oneline` for the merges, per repository in `repos`. Then,
per milestone that is not `done`:

- an agent with no `stoppedAt`: wait for its notification. When none
  arrives because the session's process was resumed, resume the agent with
  SendMessage, telling it to continue where it stopped and hand back when
  its work is done. Tell a lead also that implementers it started before
  the resume are gone: it checks the branch for each piece's commit and
  briefs a fresh implementer for any unfinished work;
- a milestone whose lead's last hand-back was WAITING, after a process
  resume: resume its lead with the same message about implementers that are
  gone. After a compaction the implementer is still running: keep waiting for
  its report;
- an agent you need to reach (a lead for a fix round, a verifier within the
  cache window) that SendMessage cannot reach is replaced by a fresh one,
  registered with `rpir agent add`:
  - a fresh lead gets `guidance`: `An earlier lead worked on this milestone;
    its commits are on <branch> (git log <base>..HEAD). Continue from them.`
    plus the findings or answer it was due;
  - a fresh verifier is dispatched as in step 4.

Log each replacement.

## Dispatch prompts

Every lead and verifier dispatch, first or replacement, from any step, sets:

- `description`: `Lead M<n> <mslug>` for a lead, `Verify M<n> <mslug>` for a
  verifier;
- `prompt`: the filled template, its first line kept verbatim as the
  prompt's first line.

The milestone graph pane maps each dispatch to its milestone by that first line
and the `description`, and follows a resumed lead or verifier by its agent id.
A prompt too long to send whole goes in a file: the Agent `prompt` is then the
filled template's first line and its `Work only in` paragraph, with the
worktree's absolute path, followed by the file's absolute path and an
instruction to read all of it.

## Decide or ask

The lead builds the milestone as its description and contract say. You
answer what it cannot, and you never let it deviate silently.

| You resolve | You ask the user |
|---|---|
| Missing context: supply it | A change to a requirement, or to behaviour the spec describes |
| A technical contradiction with one clear answer | A trade-off the spec did not settle |
| Merge conflicts between milestones | A conflict with the constitution |
| Flaky or environment failures you can fix | Dropping or deferring a milestone, or any other change to scope |
| Plan adjustments that keep the spec intact: renaming a file, splitting a milestone, a different patch version | A new dependency, or an API or contract other code relies on that the plan did not name |
| | A blocker still unresolved after two retries |

**Escalation ladder, per blocker:**

- Allow two retries, each resuming the lead with new guidance or context.
  Never re-send a failing message unchanged.
- Then stop and ask the user (`implement.maxAttempts`).
- Run `rpir milestone block <change> <mslug> --reason <text>` when a
  milestone settles as blocked (also after `implement.maxVerifyRounds` FAILs).
- Milestones that do not depend on the blocked one keep running while you wait.

**Edits during implement:** spec and plan edits go on the integration
branch, in its worktree, never in main (in untracked mode, in the main
checkout, uncommitted). For each edit:

1. Make it. After a spec edit, update the plan so every changed requirement is
   covered by a milestone that is not `done`.
2. Run `milestoned-plan-dag validate` on an edited plan.
3. Dispatch a background diff review (an agent on the diff); implement does not
   pause for it.
4. Commit the change folder alone in the integration worktree as
   `plan: amend <title>`, and push when there is a remote. The next scheduling
   pass's `rpir plan sync` picks it up.
5. Run a new or changed criterion command at the milestone's base, as
   reviewer P11 does (against the files it reads there, or one file you
   write when they do not exist yet): it prints what the criterion says and
   fails on one bad line you write. Do this before you resume the milestone.
6. Log the edit.

Anything that would change `spec.md` goes to the user.

## 6. Finish

When every milestone is merged, or blocked and settled with the user:

1. Show the user every PENDING criterion from the verifiers, with the
   integration worktree to check it in, and record each answer. A criterion
   the user rejects is a FAIL for its milestone: dispatch a fresh lead with
   the user's answer as `guidance` in a new milestone worktree from the
   integration head (step 2.1), verify it (step 4) and integrate it
   (step 5) before finishing.
2. Write `impl-report.md` in the change folder (in the project root's
   integration worktree; in place when the project root is not a git
   repository), from the template, your log and `rpir show <change> --json`
   (its `repos` fill the Repositories table). Report what happened,
   including FAILs, concerns and the leads' decisions. Copy each lead's final
   CONCERNS and OBSERVED lines verbatim. The retro checks
   every claim in it against the transcripts.
3. Run `rpir change step <change> report`, then
   `rpir change status <change> in-review`, which commits the change folder
   with the report and pushes when there is a remote. Implement never reports
   the change complete.
4. For each other repository, when `implement.push` is true, push:
   `git -C <I> push -u origin <branchPrefix><slug>` from its integration
   worktree `<I>`. Otherwise tell the user the branches are ready to push, and
   push only when they ask.
5. For each repository whose branch is pushed, when `implement.openPullRequest`
   is true, its remote is GitHub, and `gh auth status` succeeds: open a pull
   request whose body links the spec, the plan and `impl-report.md`. With
   several repositories, the body also links the other pull requests and
   states the report's merge order.
6. **Audit.** The audit config is `audit` in `rpir/config.yaml`, else in the
   user config `${XDG_CONFIG_HOME:-~/.config}/kentra-rpir/config.yaml`; the
   project key wins. An empty or missing `audit.skill` means no audit: skip
   this step. Otherwise launch one audit per `repos` entry whose `base`
   differs from its `head`:
   - Its name `<repo>` is the project id (`project:` in `rpir/config.yaml`)
     for `.` or for a change with a single repository; otherwise the cleaned
     `repo` path (`./a` and `a/` are `a`) with leading `../` segments dropped and `/` replaced by `-`. When
     two repositories map to one name, append `-2`, `-3` in plan order (the
     order in which the repositories first appear in plan.yaml's milestones).
   - Fill `audit.args`' `{{worktree}}`, `{{base}}` and `{{head}}` with that
     repository's integration worktree, base and head, then fill
     `audit-prompt.md`'s slots. `auditFile` is `<change>/audit/<repo>.md` in
     the change folder holding `impl-report.md` (absolute). `marker` is
     `<main root>/<change>/.local/audit.<repo>.running` (absolute; `.local/`
     lives in the main checkout).
   - `touch` every marker before dispatching any audit.
   - Dispatch every audit in one message: Agent tool,
     `run_in_background: true`, `subagent_type: general-purpose`,
     `model: opus`, `description: audit <repo>`, prompt = the filled template.
   - Leave the audit files uncommitted: review commits them with the change
     folder.
7. **Release the claim, the last step.** When stage-start printed
   `claim: taken`, run `rpir claim release <change>`. A stage the user stops
   releases its claim the same way.

The stage is done when the integration branch has `impl-report.md`, pushed
when `implement.push` is true, and `rpir show` reports `in-review`. Leave
the integration worktree in place. Then end with one line:

`Implemented on <branch> in <worktreesDir>/<slug>: <change folder>/impl-report.md[, <PR url>]. Next: /kentra-rpir:review.`
(with several repositories, name each repository's branch and worktree.)
When audits launched, add `Audit running: <names>.`

## Red flags

| Thought | Reality |
|---|---|
| "The lead handed back, so I'll verify" | A WAITING lead is mid-piece. Verify only DONE, or settled DONE_WITH_CONCERNS. |
| "The lead said DONE, I'll merge" | Every milestone passes a verifier independent of its lead first. |
| "I'll tell the verifier what the lead reported" | The verifier gets the milestone, never the lead's report. |
| "A FAIL: I'll dispatch a new lead with the findings" | The same lead, resumed with SendMessage. A fresh one only when it cannot be reached. |
| "The verifier handed back 9 minutes ago; resuming is cheaper" | Past the cache window it re-writes its whole context. Dispatch a fresh one. |
| "A resumed verifier only needs to check its findings" | It re-runs the full check and re-reads the whole diff. |
| "Same guidance again, it might work this time" | Each retry carries new guidance or context. |
| "Four milestones are ready; I'll start them all" | At most `implement.maxParallel` milestones are in progress at once. |
| "I lost track after the compaction; I'll start over" | `rpir show <change> --json` holds every agent id and outcome. Re-read it. |
| "I'll just edit the state or the spec's status myself" | `rpir` is the only writer of the log, `state.json` and the spec's `status:` line. |
| "The spec is slightly wrong; I'll fix it in the plan" | Anything that changes the spec goes to the user. |
| "I'll leave the FAIL out of the report" | The retro reads the transcripts. Report it. |
| "I'll wait for the audit before ending" | It runs in the background; review waits for its markers. |
| "The prompt is long; I'll send just the path to its file" | The Agent prompt starts with the template's first line and `Work only in` paragraph; the path follows them. |
