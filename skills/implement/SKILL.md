---
name: implement
description: Orchestrates the implement stage of a kentra-rpir change — one fresh implementer per milestone in its own git worktree, parallel milestones, the orchestrator's own check gating each merge into an integration branch, iteration limits set by the standard or handsoff mode, a conformance pass per repository at the end with its fix milestone, runs that end blocked, and impl-report.md. Use when a plan, or a small-tier spec, is approved and the user wants it built.
---

# implement — the implement stage of kentra-rpir

**You are the orchestrator.** You build the change milestone by milestone,
each in its own worktree, independent milestones in parallel. Each milestone
gets one fresh implementer (`roles.implementer`), which owns it end to end:
it reads the repo, makes the design calls inside the contract, builds,
commits, runs the check and hands back. You resume that same implementer for
every further iteration.

Your judgement does the following:

- answering what an implementer cannot;
- gating every milestone on its check, run by you;
- resolving merge conflicts;
- adjusting the plan without changing the spec;
- deciding what goes to the user.

The protocol below is fixed: DAG order, your check before every merge, the
iteration limit of the mode, and one conformance pass per repository at the
end. Keep your own context to hand-backs, check results and `rpir show`; the
implementers read the code.

**Where things are:**
- the config is `rpir/config.yaml` (defaults:
  `${CLAUDE_PLUGIN_ROOT}/templates/config.yaml`);
- change folders are `rpir/changes/<YYYY-MM-DD-slug>/`; `<slug>` is the
  folder name without its date, as `rpir` derives it for branch and worktree
  names (`2026-01-05-add-login` → `rpir/add-login`, `.worktrees/add-login`);
- the dispatch prompts are `${CLAUDE_SKILL_DIR}/implementer-prompt.md` and
  `${CLAUDE_SKILL_DIR}/conformance-prompt.md`;
- the report template is `${CLAUDE_PLUGIN_ROOT}/templates/impl-report.md`;
- the change's state is kept by `rpir` (see "State");
- the coding principles path, which both prompts carry as an absolute path:
  the project root's `rpir/coding-principles.md` when that file exists, else `${CLAUDE_PLUGIN_ROOT}/docs/coding-principles.md`.

If this session is not running on `roles.impl-orchestrator.model`, tell the
user before starting and let them choose to continue or switch models.

Stay in the project root for the whole stage. Reach into worktrees with
`git -C <worktree>` and absolute paths. The Agent tool has no working-directory
parameter, so every dispatch prompt fills a `{{worktree}}` slot with the
worktree's absolute path instead.

**Messages to the user** explain every internal label (a status such as
`blocked`, an id such as C3 or M2, a milestone slug, a requirement number)
in plain words the first time a message uses it.

## 1. Start

1. **Find the change:** the folder the user names, else
   `sh "${CLAUDE_PLUGIN_ROOT}/scripts/sessions.sh" current --project <project root> --session "${CLAUDE_SESSION_ID}"`
   (the session's own change, else the newest by sessions file). Confirm
   your choice with the user. Its spec should say `status: planned`, or
   `rpir show <change> --json` reports `status` `implementing` or `blocked`
   (a resumed run).
2. **Stage start.** Run
   `sh "${CLAUDE_PLUGIN_ROOT}/scripts/stage-start.sh" "<project root>" --change <change> --stage implement`.
   - On exit 3, stop, relay its lines and follow any instructions it prints.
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
   --json` reports `status` `blocked`, the user is resuming it: run
   `rpir change status <change> implementing`, which gives each blocked
   milestone a fresh iteration count. On `implementing` or after that move,
   this is a resumed run: go to "After a resume or compaction".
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
   - **`small`:** there is no `plan.yaml` yet; step 8 writes it. Build one
     milestone from the spec, as "Small tier" below says, and confirm its
     contract with the user before dispatching.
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
   folder), work as in untracked mode, and give every agent the absolute
   paths of the spec and plan there.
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

In untracked mode the worktrees hold no `rpir/`: give every agent the
absolute path of the spec (and plan) in the main checkout.

Keep a running log for `impl-report.md`: dispatches, iterations, check
failures, concerns, questions and blockers, the implementers' decisions,
replacements, adjustments, conflicts, and your own calls.

### Small tier

A small-tier change is one milestone built from the spec:

- **number** `1`; **slug** the change folder's name without its
  `YYYY-MM-DD-` date; **goal** the spec's title;
- **plan context:** `A small-tier change: the spec is the whole contract.`;
- **description:** `Builds every requirement of the spec, following its
  Design.`;
- **deliverables:** the files the spec's Layout names, else what the
  requirements need;
- **check:** the repository's full check, from `CLAUDE.md`, the README or
  the CI config;
- **criteria:** one per numbered requirement, named after the test that
  will prove it, or `human:` and what the user checks;
- **paths:** the files and directories the Layout and requirements name,
  plus the tests beside them;
- **rules:** those the spec names, else none.

Show the user this contract in one message. Their confirmation stands in
for an approved plan. Step 8 writes these fields as a one-milestone
`plan.yaml`, and the change then runs through `rpir plan sync` like a standard
plan.

### Checks

A milestone's check is the one its contract names: the plan sizes it to what
the milestone changes (unit tests, one service's integration tests, a link
check). The small-tier milestone and every conformance-fixes milestone run
the repository's full check.

### Mode

The mode sets each milestone's iteration limit (see "Iterations"). It is
`rpir show <change> --json`'s `mode`; when that is `""`, the config's
`implement.mode`; else `standard`. Read it at the start and after every
switch.

## 2. Schedule and dispatch

Before each scheduling pass (start, every hand-back, every merge), run
`rpir plan sync <change>` and read `rpir show <change> --json`. Then:

- **Contract changed:** for each milestone with `contractChanged`, SendMessage
  its running implementer the new contract (the milestone's fields from
  `milestoned-plan-dag resolve`), then run
  `rpir agent add <change> <slug> <agent-id> --role implementer`, which
  clears the flag.
- **Dropped:** for each `dropped` entry, stop its implementer with TaskStop,
  run `git worktree remove` on its worktree, delete its branch, then
  `rpir milestone cleaned <change> <slug>`.
- **Manual:** a manual milestone gets no implementer. When it reaches
  `waiting-on-user`, tell the user it waits on them and that
  `rpir milestone done <change> <slug>` accepts it.
- **Ready:** dispatch the milestones whose status is `ready`, in dependency
  order, while fewer than `implement.maxParallel` milestones are in progress
  (an implementer dispatched, not yet merged or blocked). An inserted
  milestone is scheduled after its dependencies like any other. A blocked
  milestone's dependents wait; the rest of the plan goes on.

Dispatch a milestone:

1. Create its worktree **from its repository's integration branch head**:
   `git -C <R> worktree add <R>/<worktreesDir>/<slug>--m<n>-<mslug> -b <branchPrefix><slug>--m<n> <branchPrefix><slug>`.
   Then `rpir milestone start <change> <mslug> --worktree <path> --branch <name> --base <sha>`,
   `<sha>` being that integration head.
2. Fill `implementer-prompt.md`:
   - `title` is `spec.md`'s title;
   - `worktree` is the milestone worktree's absolute path; `branch` and
     `base` as created in step 1;
   - `repo` is one line: the milestone's repository `<R>` (absolute path, and
     its `repo` value; for a single-repository plan, the project root), that
     the milestone's `paths` and `check` are relative to it, and that the
     implementer writes only there;
   - `spec` is the absolute path of `spec.md` inside the milestone worktree
     (in untracked mode, in the main checkout);
   - `coding_principles` is the coding principles path (see "Where things
     are");
   - `plan_description` is the plan's `description`;
   - `rules` is the plan-level rules followed by the milestone's;
   - the milestone fields come from the resolve output;
   - `guidance` is empty on the first dispatch.
3. Dispatch with the Agent tool, `run_in_background: true`:
   - `subagent_type`: `roles.implementer.agent`;
   - `model`: `roles.implementer.model`;
   - `description`: `Implement M<n> <mslug>`;
   - `prompt`: the filled template, its first line kept verbatim:
     You are implementing milestone M<n> `<slug>` of the change "<title>".

   Dispatch every ready milestone in the same message so they run in
   parallel.
4. Right after the launch notice, run
   `rpir agent add <change> <mslug> <agent-id> --role implementer`.

A milestone that unblocks while every slot is taken waits for the next
merge or block.

A prompt too long to send whole goes in a file: the Agent `prompt` is then
the filled template's first line and its `Work only in` paragraph, with the
worktree's absolute path, followed by the file's absolute path and an
instruction to read all of it.

## 3. Hand-backs

When an implementer hands back, run
`rpir agent outcome <change> <agent-id> <STATUS>` before acting on it. DONE
and DONE_WITH_CONCERNS mark the milestone `implemented`; NEEDS_CONTEXT and
BLOCKED mark it `blocked`. Then:

| STATUS | You do |
|---|---|
| `DONE` | Run the gate (step 4). |
| `DONE_WITH_CONCERNS` | Read the CONCERNS line and settle each concern about correctness or scope: resume with guidance, or decide per "Decide or ask". Then run the gate. A concern that one of the milestone's criteria, its check or a documented command fails, or could not be run, somewhere (a worktree, an image, CI, a busy port) is about correctness, even when it works elsewhere: resume the implementer or adjust the plan, never note it and pass it on. |
| `NEEDS_CONTEXT` | Read the QUESTION line. Answer it from the spec, the plan or the repo, or ask the user when it is theirs. Resume with the answer. |
| `BLOCKED` | Read the BLOCKER line. Give guidance, adjust the plan, or ask the user, per "Decide or ask". Resume with the outcome. |

A milestone blocked on a question waits for its answer; it never ends the
run on its own.

**Resume** the implementer with SendMessage to its agent id: the answer,
guidance or failing output, and nothing it already has. Before each resume,
check the milestone's `iterations` against the limit ("Iterations"). Right
after the SendMessage, run
`rpir agent resume <change> <agent-id> --for guidance` (an answer or
guidance) or `--for check` (a failed check). Each resume is one iteration.

## 4. Gate

You run the milestone's check yourself, in its worktree, before anything
merges: `cd <milestone worktree> && <check> > <log file> 2>&1`, then read
`$?`, then read the log.

- **Pass:** integrate (step 5).
- **Fail:** run `rpir milestone fail <change> <mslug> --reason "<first failing line>"`.
  Then resume the same implementer with the failing output, and run
  `rpir agent resume <change> <agent-id> --for check`. Its next hand-back
  goes through step 3.

## 5. Integrate

On a passing gate:

1. Merge in the milestone's repository's integration worktree (`<I>`):
   `git -C <I> merge --no-ff <milestone branch> -m "Merge M<n> <mslug>"`.
2. Resolve any conflict yourself. Both sides' intent is in the two milestones;
   keep both, and record the resolution.
3. Run `rpir repo head <change> <repo> <sha>` with `git -C <I> rev-parse HEAD`.
   Run the milestone's check in `<I>`. If it fails, the merge broke
   something: fix it on the integration branch, or run the failure through
   the gate's fail path (step 4) and merge the fix again.
4. Clean up:
   `git -C <R> worktree remove <milestone worktree>` and
   `git -C <I> branch -d <milestone branch>`. `branch -d`
   checks the merge against the current worktree's HEAD, which must be the
   integration branch.
5. Run `rpir milestone done <change> <mslug> --head <sha>`.
6. Dispatch every milestone this one unblocked, and any waiting for a slot
   (step 2).

A milestone that merges nothing (one that opens merge requests, for
example) is done once its check passes and its hand-back's EXTERNAL line
names the result: run `rpir milestone done <change> <mslug>` without
`--head`, then clean up its worktree.

## 6. Iterations

Each milestone's `iterations` in `rpir show --json` counts the resumes of its
implementer. The limit is 7 in `standard` mode and 20 in `handsoff`. Before
each resume, when the count has reached the limit:

- **Standard, at 7:** ask the user to choose: 7 more iterations (then ask
  again), guidance from them, or block the milestone. Keep each grant in
  your log; when a compaction loses it, ask again.
- **Handsoff, at 20:** run `rpir milestone block <change> <mslug> --reason <text>`,
  the text naming the last failure. Its dependents wait; the rest of the
  plan goes on, and the report lists the block.

A block the user chooses in standard mode also runs `rpir milestone block`.

**Mode switch:** when the user says in prose to switch this change's mode,
run `rpir change mode <change> standard|handsoff` and apply the new limit at
once to every milestone's count: a milestone already at or past it is
handled now as at the limit.

## 7. End verification

Once every milestone is merged:

1. **Conformance.** Dispatch one `kentra-rpir:conformance` agent per
   repository, always, every one in the same message, with the Agent tool
   and `run_in_background: true`:
   - `subagent_type`: `kentra-rpir:conformance`, no `model` (its agent
     definition sets it);
   - `description`: `Conformance <repo>`;
   - `prompt`: `conformance-prompt.md` filled, its first line kept verbatim:
     You are checking the conformance of the change "<title>" in <repo>.
     Its slots: `worktree` and `branch` the repository's integration
     worktree and branch; `spec` and `plan` their absolute paths in the
     project root's integration worktree (in untracked mode, or when the
     project root is not a git repository, in the main checkout); `base` and `head` from `rpir show`'s `repos`; `merges` each milestone's
     `M<n> <mslug> <merge sha>`; `coding_principles` the coding principles
     path; `full_check` the repository's full check, named explicitly.
2. **Record the pass.** For each repository, run
   `rpir pass record <change> conformance --repo <repo> --found <group>=<n>,... --fixed 0 --declined 0 --open <n> --lines 0`,
   counting the FINDINGS lines by group (`--found ""` for none). Copy the
   findings to your log; the HUMAN lines go to impl-report.md's Human
   criteria table, and the review stage shows them to the user.
3. **Fix milestone.** For each repository with findings, insert one
   milestone into the integration worktree's `plan.yaml`:
   - `number`: the next free milestone number;
   - `repo`: that repository;
   - `slug`: `conformance-fixes` for a single-repository plan, else
     `conformance-fixes-<repo>`;
   - `depends-on`: every other milestone;
   - `goal`: the conformance findings of `<repo>` are fixed;
   - `description`: each finding line verbatim;
   - `check`: the repository's full check;
   - `criteria`: one per finding, its `then` saying what right looks like;
   - `paths`: the files the findings locate, plus the tests beside them.

   Validate the plan, commit it as an edit (see "Edits during implement"),
   run `rpir plan sync <change>`, then build it like any milestone: a fresh
   implementer, the gate, the iteration limit.
4. **Before merging it,** check each finding against the milestone's diff
   and record each for impl-report.md's Conformance table: fixed with its
   commit, or open. A failing
   full check or a criterion without evidence is fixed, never declined:
   resume the implementer until it is. A fix that would change the spec goes
   to the user. After the merge, run `pass record` again for that
   repository with the final `--fixed`, `--open` and `--lines` (the lines
   the fix commits changed); the later event replaces the earlier one.

On resume, a repository whose conformance pass is in `rpir show`'s `passes`
is not checked again; its fix milestone is resumed as any milestone,
never recreated.

## 8. Finish

1. Write `impl-report.md` in the change folder (in the project root's
   integration worktree; in place when the project root is not a git
   repository), from the template, your log and `rpir show <change> --json`
   (its `repos` fill the Repositories table, its `passes` the Pass metrics).
   Report what happened, including check failures, concerns, questions,
   blockers and replacements. Copy each implementer's final CONCERNS and
   OBSERVED lines verbatim. Your own calls go under "Decisions the
   orchestrator made", one line each, in plain words. The retro checks every
   claim in it against the transcripts.
2. Run `rpir change step <change> report`. Implement never reports the change
   complete.
3. Invoke the `kentra-rpir:self-review` skill with the Skill tool for this
   change, in this session. It settles the review findings, sets the change
   `in-review`, pushes, opens pull requests and releases implement's claim.

The stage is done when self-review ends and `rpir show` reports `in-review`.
Self-review prints the closing line. Leave the integration worktree in place.

### A run that ends blocked

Once nothing else can run and a milestone is blocked at its iteration limit
(by the user's choice in standard mode, by the limit in handsoff):

1. Write `impl-report.md` as Finish step 1 says, including its Blocked
   section: each blocked milestone, its iteration count and its last
   failure.
2. Skip conformance and self-review, and push nothing.
3. Run `rpir change status <change> blocked`. It commits the change folder
   on the integration branch.
4. Tell the user which milestones are blocked and why, and that resuming the
   change gives each a fresh iteration count.

## State

`rpir` keeps the change's log and `state.json`. Record every dispatch,
hand-back, check result, resume, merge and block through the `rpir` commands
named in the steps, in the same turn the milestone changes phase, and read
`rpir show <change> --json` instead of keeping a file of your own.
`iterations` and `mode` come from there.

### After a resume or compaction

Re-read `rpir show <change> --json` before anything else, and `git -C
<integration> log --oneline` for the merges, per repository in `repos`. Then,
per milestone that is not `done`:

- an implementer with no `stoppedAt`: wait for its notification. When none
  arrives because the session's process was resumed, resume it with
  SendMessage, telling it to continue where it stopped and hand back when
  its work is done;
- an implementer that handed back and was not yet acted on: act on its
  hand-back (step 3);
- a milestone `blocked` at its iteration limit: get the user's guidance,
  asking when the resume brought none, then resume its implementer with it
  through SendMessage and run `rpir agent resume <change> <agent-id> --for
  guidance`. Its iteration count starts fresh. An implementer SendMessage
  cannot reach is replaced as the next bullet says;
- an implementer SendMessage cannot reach is replaced by a fresh one,
  dispatched as in step 2 into the same worktree and registered with
  `rpir agent add`. Its `guidance`: `An earlier implementer worked on this
  milestone; its commits are on <branch> (git log <base>..HEAD). Continue
  from them.` plus the answer, guidance or failing output it was due. The
  iteration count stays as it is.

Log each replacement.

## Decide or ask

The implementer builds the milestone as its description and contract say.
You answer what it cannot, and you never let it deviate silently. What you
resolve goes in your log as one line, in plain words, so the user can review
and reverse it.

| You resolve | You ask the user |
|---|---|
| Missing context: supply it | A change to a requirement, or to behaviour the spec describes |
| A technical contradiction with one clear answer | A trade-off the spec did not settle |
| Merge conflicts between milestones | A conflict with the constitution |
| Flaky or environment failures you can fix | Dropping or deferring a milestone, or any other change to scope |
| Plan adjustments that keep the spec intact: renaming a file the plan names, splitting a milestone, a different patch version | A new dependency, or an API or contract other code relies on that the plan did not name |
| Blocking a milestone at the handsoff limit | A milestone at the standard limit: 7 more iterations, guidance, or block |
| | A conformance fix that would change the spec |

Each resume carries new guidance, context or failing output; a message that
already failed is never re-sent unchanged.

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

## Red flags

| Thought | Reality |
|---|---|
| "The implementer said DONE, I'll merge" | You run the milestone's check yourself first; only a pass merges. |
| "Its CHECK line says passed; that will do" | The gate is your own run, its exit status read from the command. |
| "A failed check: I'll dispatch a new implementer" | The same implementer, resumed with SendMessage and `rpir agent resume --for check`. A fresh one only when it cannot be reached. |
| "One more try won't hurt" | Check `iterations` against the mode's limit before every resume. |
| "Same guidance again, it might work this time" | Each resume carries new guidance, context or failing output. |
| "A milestone waits on a question, so the run is blocked" | It waits for its answer. Only a milestone blocked at its limit ends the run, once nothing else can run. |
| "The run is blocked; I'll run conformance anyway" | A blocked run skips conformance and self-review and pushes nothing. |
| "Conformance found nothing last time; I'll skip it" | It runs once per repository, always. |
| "This conformance finding is minor; I'll decline it" | A failing full check or a criterion without evidence is fixed, never declined. |
| "Four milestones are ready; I'll start them all" | At most `implement.maxParallel` milestones are in progress at once. |
| "I lost track after the compaction; I'll start over" | `rpir show <change> --json` holds every agent id, outcome and iteration count. Re-read it. |
| "I'll record the state once things settle" | Record it through `rpir` in the same turn the milestone changes phase. |
| "I'll just edit the state or the spec's status myself" | `rpir` is the only writer of the log, `state.json` and the spec's `status:` line. |
| "The spec is slightly wrong; I'll fix it in the plan" | Anything that changes the spec goes to the user. |
| "I'll leave the check failure out of the report" | The retro reads the transcripts. Report it. |
| "The report is written, so the stage is done" | The stage ends when self-review ends: invoke it, and leave `in-review`, pushes, pull requests and the claim to it. |
| "The prompt is long; I'll send just the path to its file" | The agent learns its worktree only from the prompt: it starts with the template's first line and `Work only in` paragraph; the path follows them. |
