---
name: plan
description: The planning stage of kentra-rpir. Turns an idea, bug or chore into an agreed spec.md and, at the standard tier, an approved coarse plan.yaml, in one session — questions in batches, premises researched in the background, a fresh review of the spec before it is agreed, and of spec and plan together before the plan is approved. Use when starting a change, or to revise its spec or plan.
---

# plan — the planning stage of kentra-rpir

One session writes both documents of a change: `spec.md`, then `plan.yaml`.
The user decides intent; you draft, research what the change assumes, and
write it down. The principles below are defaults; the user's explicit
direction overrides them.

**Decide or ask.** Ask the user only about intent, scope, non-goals,
accepted risk, a trade-off they would notice in use, or a change to the
spec; never about facts you can look up. Decide everything else yourself
and report each call in one plain line, so the user can reverse it.

**Plain words.** Every message to the user explains each internal label (a
requirement number, a milestone or ticket code, a coined term, an
environment name) in plain words the first time it uses it.

**`spec.md` is the live state of the conversation.** In the turn the user
answers, decides or changes their mind, edit the affected section in place,
so the file always reads as what stands now. A reverted decision is
rewritten where it sits, never appended as history. After a compaction or a
resume, the file is what you know.

**Hands-off mode** starts when the user says the session goes hands-off,
and ends when they say so. In it, you make the calls you would otherwise
ask about: an open design choice, a decision finding from a review, a
default you would state as "unless you object", a change of scope. The
user's stated scope still binds; widening it is one of these calls. Write
each call into the spec where it belongs, the options not taken beside it
in Design, and mark it `(hands-off)`. Calls you make without asking in
normal mode stay unmarked. When the user is back, and in any case before
the spec is agreed (step 6) or the plan approved (step 10), list every
`(hands-off)` call with its options for the user to confirm or reverse. A
confirmed call loses its mark; a reversed one is rewritten in place and
goes through step 9. Hands-off never agrees the spec or approves the plan:
with the user away, carry on past step 6 with the spec still `draft`, write
the plan (step 7) and run the joint review (step 8), then give the list and
ask for agreement and approval once the user is back.

**Implementation mode.** The user can switch the change's implementation
mode at any point by saying so in prose: `standard` (at most 7 iterations
per milestone, then the user is asked) or `handsoff` (at most 20, then the
milestone is blocked without asking). Run
`rpir change mode <change> standard|handsoff` and confirm it in one line.
This session's hands-off mode is separate and does not set it.

**Where things are:**
- the config is `rpir/config.yaml` at the project root (defaults:
  `${CLAUDE_PLUGIN_ROOT}/templates/config.yaml`);
- change folders are `rpir/changes/<YYYY-MM-DD-slug>/`; `<slug>` is the
  folder name without its date, as `rpir` derives it for branch and worktree
  names (`2026-01-05-add-login` → `rpir/add-login`, `.worktrees/add-login`);
- the spec template is `${CLAUDE_PLUGIN_ROOT}/templates/spec.md`;
- the reviewer's prompt is `${CLAUDE_SKILL_DIR}/reviewer-prompt.md`;
- research runs through the `kentra-rpir:research` skill;
- the plan format is the `milestoned-plan-dag:plan-author` skill;
- the full process is `${CLAUDE_PLUGIN_ROOT}/docs/process.md`.

**Paths:** `<change>` is the change folder, `<name>` its folder name, and
`<reviewed>` is `<change>/.local/reviewed/` (gitignored),
which holds the last reviewed copy of each document.

**Tiers:**

| | `small` | `standard` |
|---|---|---|
| Fits | a bug fix, a chore, a change one milestone builds | anything bigger: several components, parallel work, a checkpoint the user wants |
| Writes | `spec.md` | `spec.md` and `plan.yaml` |
| Implemented as | one milestone built from the spec | the plan's milestones |

## Checklist

Make a task for each item and complete them in order. Research (step 4)
runs in the background from the first premise on.

1. Set up
2. Ask
3. Propose the tier
4. Research the premises
5. Write `spec.md`
6. Review and agree the spec
7. Write `plan.yaml`
8. Joint review (standard tier)
9. Edits and diff reviews
10. Approve and commit

### 1. Set up

- **Stage start.** A new change runs
  `sh "${CLAUDE_PLUGIN_ROOT}/scripts/stage-start.sh" "<project root>"`. For an
  existing change, find it first (the next but one bullet), then add
  `--change <change> --stage plan`; when `rpir show <change> --json` reports
  `status` `implementing` (the amend case below), use `--stage amend`.
  - On exit 3, stop, relay its lines and follow any instructions it prints.
  - On `user-config: missing`, follow the instructions it prints (the user's
    questions, in one message) before going on.
  - Remember its `mode:` line: on `mode: untracked`, skip every commit of the
    change folder and say so in one line.
  - Remember whether it printed `claim: taken`. At the end of the stage, run
    `rpir claim release <change>` only then; a `held` claim (an amend under a
    claim this machine holds) releases nothing. A stage the user stops
    releases its claim the same way.
- **First use in this project** (stage-start printed `config: new`): ask these
  three questions in one message, then write `rpir/config.yaml` from the
  template with the answers, keeping the `project:` line stage-start wrote.
  - Which issue tracker: none, GitHub, Jira or Backlog.md (`backlog`)?
  - Should the plan stage and its reviewer read
    `constitution/constitution.md`? Recommend yes when that file exists.
  - Should `rpir/` be committed to git (`track`, default yes)?
- **Every run:** make sure `.gitignore` holds `rpir/**/.local/` and the
  `worktreesDir` (default `.worktrees/`), plus `/rpir/` when `track` is
  `false`, adding whichever is missing.
- **An existing change** (the user names one to revise): find it — the
  folder the user names, else
  `sh "${CLAUDE_PLUGIN_ROOT}/scripts/sessions.sh" current --project <project root> --session "${CLAUDE_SESSION_ID}"`
  (the session's own change, else the newest by sessions file) — and
  confirm it with the user.
  - A spec whose `tier` is `full` or `light` belongs to a change started
    under kentra-rpir 0.5.x, which finishes on 0.5.x. Stop and tell the
    user so.
  - A `plan.yaml` older than schema 0.5.0: at `0.4.0`, set
    `schemaVersion: 0.5.0` in it and in `<reviewed>`'s copy, the same shape;
    older, bring it to 0.5.0 as `validate` says (step 7's rules) and send it
    through the review (step 8) again.
  - Otherwise resume at the step for the `status` that
    `rpir show <change> --json` reports:
    - `draft`: step 2;
    - `agreed`: step 7 at the standard tier with no `plan.yaml` yet; step 9
      when `<reviewed>` already holds a copy of every document; otherwise
      step 8 (at the small tier, step 6's review);
    - `planned`: step 9;
    - `implementing`: Amend during implement.
- **A new change:** `rpir/changes/<today>-<slug>/`, the slug 2–4 kebab-case
  words. Copy the spec template into it as `spec.md` (its front matter says
  `status: draft`), then run `rpir change create <change>`. From here `rpir`
  is the only writer of the change's log, `state.json` and the spec's status
  line; this skill changes the status through `rpir change status`.
- **Epic:** when the user names the change's epic, run
  `rpir change epic <change> <repo>#<epic folder>`, `<repo>` being the path
  from the project root to the epic's repository (`.` for this one). Run it
  as soon as the epic is known, before approval.
- **Register this session:**
  `mkdir -p <change>/.local && echo "${CLAUDE_SESSION_ID} plan" >> <change>/.local/sessions`
- **Tracker:** `github`: link the issue the user names, or create one with
  `gh issue create`; `jira`: link the key the user gives. Put the link in the
  frontmatter `issue:`; `backlog`: when the board's repository (the epic's,
  else this one) has no `backlog/config.yml`, run `rpir tracker init` there.
  When the user, or the factory's project lead, names an existing task, run
  `rpir tracker link <change> <repo>#<task id>` before `rpir change create`;
  otherwise `rpir change create` makes the task. See
  [docs/tracker.md](../../docs/tracker.md).
- **Explore:** read what the change touches — the README, the constitution
  when enabled, the code in the area, `git log --oneline -20` — enough to
  ask good questions.

### 2. Ask

- Ask up to `spec.questionBatch` questions in one message when they do not
  depend on each other's answers. Ask one at a time when an answer changes
  what you ask next.
- Fit the format to the questions:
  - complex questions, or many at once, in prose grouped by topic, each
    with the context it needs;
  - short, self-contained ones in Claude Code's question dialog, single or
    multi-select, your recommendation first;
  - when resuming, or referring back to earlier questions, restate the open
    ones in full;
  - where one recommendation covers several questions, offer it as one
    proposal naming the choices it makes, rather than a long multi-part
    batch.
- Cover the problem, the goals, what is out of scope, and how the user will
  know it works. Then cover what the plan builds on:
  - **Layout:** the directory layout of every new module or component.
  - **Abstractions:** the main types and interfaces, their
    responsibilities, and what identifies each entity: what happens when one
    is deleted, recreated under the same key, renamed, or given a new
    version.
  - **Version pins:** for each pinned dependency, what the pin means: exact,
    minimum, or newest compatible.
- For each design choice the conversation leaves open, give 2–3 options with
  their trade-offs and your recommendation. Record the choice and the
  options not taken in the Design section once a user message names it. A
  default you announced, or a recommendation the user did not answer, stays
  in Open questions: a reply such as "all answered" names none of them.
- **Premises.** A premise is anything the change assumes is true: how an API
  behaves, what a library version supports, what users do. Record one only
  when the spec or plan would change if it were wrong. A claim that the
  change keeps or matches existing behaviour is a premise whose subject
  names its baseline: the released version or commit production runs. So is
  a claim about existing code that a user's choice rests on (this test
  duplicates that one, this path is unused). Add it to the spec's
  Premises table the moment it surfaces, `unverified` with Evidence `—`, and
  an importance: `critical` when, if it is wrong, the shape changes (a
  requirement, a design decision or the milestones); `normal` when it would
  be fixed inside one milestone. Then hand it to step 4.

### 3. Propose the tier

Once you know the change's size, propose `small` or `standard` with a
one-line reason from the tier table. The user confirms; when the answer is
obvious, state it and go on. Write the tier into the spec's frontmatter.

### 4. Research the premises

Settle a premise yourself by citation when a source states it directly:
official docs, or source code at the version in question. Its Evidence
names the source, its version and the exact place, so the reviewer can open
it and read the line (S3): `docs: <URL>@<version>`, `file:line@<commit>`
read at the remote's default branch after a fetch (for a baseline, at
the commit or release production runs), or the command run and its date.
A local checkout as it stands is never the source.

> A premise about something this session does not own — a remote, a
> registry, CI, another repository, a deployed service, another team's
> documents — is settled by reading it at its source. A local copy, a
> cache, a checkout on another branch or an earlier conversation is a
> snapshot of it, not the thing. The Evidence names what was read and when.

Load the `kentra-rpir:research` skill once, and queue every premise no
source states directly as a `premise` job, its question starting
`critical:` or `normal:`. A critical one gets a spike, with experiments and
its spike-reasoner; a normal one gets a docs check.

Keep the conversation going while jobs run. On each job's Conclusion,
update the premise's row:

- **Status** from the Verdict.
- **Evidence:** a link to the report, `[research/<slug>.md](research/<slug>.md)`,
  then the source kinds from its "Rests on" line. A row reused from the
  research index links the report the index row names. A row states only
  what was tested, and adds `untested: <part>` for each part its report
  names as untested or inferred.
- A **refuted** premise that changes the design goes to the user at once,
  with the change it forces. One that changes nothing the user decided: fix
  the spec yourself and report it in one plain line.
- A **critical** premise left `unverified` goes to the user as an
  accepted-risk decision: proceed on it, change the design, or drop the
  requirement.
- A **normal** premise left `unverified` is your call: proceed on it, or
  re-queue it as `critical:` for a spike when it matters. Report the call
  in one plain line.
- In hands-off mode, each of these is a `(hands-off)` call: choose among the
  options yourself, queueing the spike when a normal premise matters.

A premise with Evidence is never researched again unless an edit changes
what it rests on.

### 5. Write `spec.md`

Complete the sections step 2 has not filled yet. The sections scale with the change: a bug's spec can be
a few lines. Requirements are plain, numbered, testable statements. Layout
and Abstractions record what step 2 settled. Show the user the spec section
by section, and adjust as they react.

**No speculative safety nets.** The spec and the plan add no guards, extra
classes, startup checks, CI checks or gates the need does not require; they
reuse what exists. Ask the user before adding a safety net.

### 6. Review and agree the spec

Before asking the user to agree the spec, have a fresh reviewer read the
draft. Wait until every critical premise's job has reported, then:

1. Write the planning log, so the reviewer reads the conversation as it is:
   ```
   mkdir -p "<reviewed>"
   sh "${CLAUDE_PLUGIN_ROOT}/scripts/planning-log.sh" --project "$(git rev-parse --show-toplevel)" --change "<change folder>" --out "<reviewed>/planning-log.jsonl"
   ```
2. Dispatch one fresh reviewer with the Agent tool, in the foreground:
   `subagent_type` `roles.reviewer.agent`, `model` `roles.reviewer.model`,
   `description` `Review <name>`, and the prompt `reviewer-prompt.md` with
   its slots filled:
   - `mode`: `full`;
   - `title`: the spec's title; `tier`: the spec's tier;
   - `project_root`, `spec`, `research_dir` (`<change>/research`): absolute
     paths;
   - `plan`: `none` here; in step 8, the absolute path of `plan.yaml` in
     backticks;
   - `planning_log`: `<reviewed>/planning-log.jsonl`;
   - `constitution`: the absolute path of `constitution/constitution.md`
     when enabled, else `none`;
   - `diff_commands`, `decision`: `—`.
3. Copy `spec.md`, and `plan.yaml` when there is one, into `<reviewed>`:
   the base for later diff reviews.
4. Act on the hand-back:
   - **technical:** apply each fix and each sensible default yourself.
     Report each in one plain line, and record it: a line in the spec's
     `<!-- writer-gaps -->` comment, or in a `# writerGaps:` comment block
     at the end of `plan.yaml`.
   - **decision:** ask the user only these intent questions, in plain
     words with their options, explaining every finding, premise or spike
     id you mention. Then edit the documents in place to match the answers.
     In hands-off mode, take the option you recommend as a `(hands-off)`
     call.
   - **unchecked claims:** queue each new or reopened one as a premise, as in
     step 4, and read its Conclusion against the documents when it arrives.
     A claim with a premise id and no reopen is already settled.

Edits made here are reviewed in step 9. Then ask the user to agree the
spec. When the user says it is right, make sure Open questions is empty and
no call is still marked `(hands-off)`, and run `rpir change status <change> agreed`. Research may still be running; its outcomes reach the
spec through step 4 and the reviews.

**Small tier:** this review is the spec's full review. Skip steps 7 and 8
and go on to step 9.

### 7. Write `plan.yaml`

Build the plan from `spec.md` as read from disk, not from the conversation.
What the plan needs and the spec lacks goes into the spec first, as an edit
for step 9.

1. Run `milestoned-plan-dag --version`. When it is missing, stop and tell
   the user: `kentra-rpir needs milestoned-plan-dag 0.5.0 or later: brew upgrade kentra-io/tap/milestoned-plan-dag`.
   When `validate` later rejects `schemaVersion: 0.5.0`, stop with the same
   message.
2. Load `milestoned-plan-dag:plan-author` for the format. Plans here use
   schema 0.5.0, which has no `steps`. When the loaded skill documents a
   schema older than 0.5.0 or asks for steps, tell the user once to run
   `claude plugin update milestoned-plan-dag@kentra-agentic-plugins`, and
   follow `validate`. Pin the `# yaml-language-server: $schema=` line to
   `v0.5.0`.
3. Before writing any milestone's `paths`, grep the milestone's base for every
   reader of each symbol, flag, file, option or rule the milestone changes:
   tests, fixtures, docs, generators. Each reader is in `paths`, or named in
   a risk that says why it stays green.
   A change spanning several repositories sets `repo` on every milestone (its
   path from the project root, e.g. `.` or `../other`), writes that
   milestone's `paths` and `check` relative to its repository, and greps at
   that repository's base.
4. Write `<change>/plan.yaml` yourself.

**Milestones.** A milestone is a deliverable a reviewer could merge on its
own: one component, or one capability that can be checked on its own. Split
only when parallel work or a checkpoint needs it. Most changes need 3–8
milestones.

**The plan's `description`** settles what milestones share, because each
milestone's implementer otherwise infers its own: file header layout, naming
rules, which tests need Docker or a real tool, the repository's full check
(implement runs it at the end), and a requirement map naming the milestone
whose criterion covers each spec requirement.

**Each milestone holds:**
- `number`, `slug`, `goal`;
- `description`:
  - **scope:** the files and directories, from the spec's Layout;
  - **interfaces:** what it provides and uses, by name and responsibility,
    from the spec's Abstractions;
  - **decisions:** the spec's decisions it must follow;
  - **risks:** each with the premise ids it rests on;
- `deliverables`: every file, and each type it introduces;
- `contract`: a `check` sized to the milestone, covering what it does and
  changes (unit tests only, integration tests within one service without
  e2e, a link check, whatever fits); one criterion per behaviour, named
  after the test that proves it, at the level of the spec's requirement;
  and `paths`. Anything the agent can run (an e2e run, a cross-check, a
  config change) is a test or command criterion. A criterion is `human:`
  only for a judgement call or a step needing the user's secrets or
  authority, and says what the user checks and why the agent cannot. When a research report gives a machine-readable
  worklist (an inventory, a mapping), one criterion runs a script in the
  change folder that checks every entry under the milestone's `paths`: each
  is present at the head, or dropped by a spec line the script quotes. It
  exits 1 listing each miss;
- `depends-on`: every milestone whose output this one uses. A milestone
  without it is a root and starts at once;
- `rules`: the repository rules that apply to the milestone's files:
  `.claude/rules` including path-scoped ones (they load only once the agent
  reads a matching file), skills, and docs that set conventions. References
  only (a skill name or a repo path), never copied text; `CLAUDE.md` and
  `AGENTS.md` stay out. The `kentra-rpir:implementer` loads them and the
  `kentra-rpir:conformance` reviewer grades against them.

No steps, no code and no safety net the need does not require (step 5): the
implementer reads the repo and decides how.

**Parallel work:** order in the file creates no edge. Milestones with no
dependency path between them get non-overlapping `paths`. Shared types,
shared files and version pins go in the earliest milestone that needs them.

**Plan premises.** A claim the plan rests on that the spec's ledger does not
hold goes to research as in step 4, and into a `# premises:` comment block
at the end of `plan.yaml`, with ids `PL1`, `PL2`, … so they never collide
with the spec's `P<n>`:

```yaml
# premises:
#   PL1 | critical | verified | research/bats-run-flag.md: official docs (1.11) | bats 1.11 `run --separate-stderr` exists
```

Run `milestoned-plan-dag validate <change>/plan.yaml` and fix every error.
An overlap warning between independent milestones means adding an edge or
narrowing `paths`. Then show the user one line per milestone (number, goal,
the tests it adds) and the DAG as `milestoned-plan-dag resolve` orders it,
marking which milestones run in parallel.

### 8. Joint review (standard tier)

Before the user approves the plan, review spec and plan together: run step
6's review again, its wait included, with `plan` set to the absolute path
of `plan.yaml`. Edits made here are reviewed in step 9.

### 9. Edits and diff reviews

Size the review for each edit to a reviewed document:

| The edit | Review |
|---|---|
| Changes a requirement, goal, non-goal, premise, design decision, layout, abstraction, milestone contract, `paths` or `deliverables`, including an answer to a decision finding | Diff review |
| Wording, typos, formatting; a technical fix applied as the reviewer wrote it | None. Show the user the diff. |

When unsure, run a diff review. Dispatch a fresh reviewer as in step 6 with
`mode` `diff`, the `decision` in plain words, and `diff_commands`: one
`git diff --no-index "<reviewed>/<file>" "<change>/<file>"` per changed
document (once committed: `git diff <last commit of the file> -- <file>`).
When it hands back, copy the edited documents into `<reviewed>` again, show
the user the diff, and act on the hand-back as in step 6: technical fixes,
decisions and unchecked claims. An edit made while a diff review runs gets
its own diff review once that one hands back.

Once the spec is `agreed`, its status stays `agreed` through every edit.

### 10. Approve and commit

The user approves the plan; at the small tier, the reviewed spec. Then:

1. Make sure Open questions is empty, no call is still marked
   `(hands-off)`, and every premise has a status. Wait
   for running research jobs and diff reviews of this change, or tell the
   user which you drop. When the user approves with an edit still
   unreviewed, add `unreviewed: <edit>, approved by the user <date>` to the
   spec's `<!-- writer-gaps -->` block. This step runs whether or not the
   change folder is tracked.
2. Run `rpir change status <change> planned`; it writes main's spec and the
   log, and step 4's commit carries them.
3. Write the planning log:
   `sh "${CLAUDE_PLUGIN_ROOT}/scripts/planning-log.sh" --project "$(git rev-parse --show-toplevel)" --change "<change folder>" --out "<change folder>/planning-log.jsonl"`.
   On exit 3, tell the user which sessions' transcripts are missing, and
   commit anyway.
4. Commit the change folder (spec, plan, planning log and research reports)
   with
   `sh "${CLAUDE_PLUGIN_ROOT}/scripts/commit-change.sh" <change folder> "plan: <title>" [rpir/research/index.jsonl rpir/config.yaml .gitignore]`,
   passing as extra paths `rpir/research/index.jsonl` when this session's
   research jobs appended to it, and `rpir/config.yaml` and `.gitignore`
   when this session created or changed them. In untracked mode the script
   prints that it skipped the commit.

A later revision of an approved change goes through step 9 and, before
implement starts, commits in main the same way, with the message
`plan: amend <title>`.

The stage is done when the change folder is committed, `rpir show <change>`
reports `planned`, and the claim is released (only when this stage took it).
End with one line:

`Planned: <change folder> (<short sha>). Next: /kentra-rpir:implement.`

### Amend during implement

Once the change is `implementing`, spec and plan edits happen on the
integration branch in its worktree (`<worktreesDir>/<slug>/<change>`), never
in main. Implement keeps running while you amend.

1. Edit the spec or plan there. A plan edit gets
   `milestoned-plan-dag validate`. After a spec edit, update the plan so
   every changed requirement is covered by a milestone that is not done.
2. Dispatch the diff review of step 9 in the background for any edit.
3. Commit the change folder alone in the integration worktree as
   `plan: amend <title>`, and push when there is a remote. The running
   orchestrator picks the amendment up at its next `rpir plan sync`.

The amend is done when the change folder is committed on the integration
branch (and pushed when there is a remote) and the claim is released (only
when this stage took it; a `held` claim releases nothing). End with one line:

`Amended: <change folder> (<short sha>) on rpir/<slug>; the orchestrator picks it up at its next plan sync.`

## Red flags

| Thought | Reality |
|---|---|
| "This premise is obviously true" | Then a direct read or its job settles it quickly. Check it; never assume it. |
| "A normal premise deserves a spike" | A docs check. The user can ask for more. |
| "I'll read the whole report to be sure" | The Conclusion carries the verdict and what it rests on. |
| "The user seems happy, so the spec is agreed" | Only the user's explicit agreement leads to `rpir change status <change> agreed`. |
| "I'll show the implementer how, with a code sketch" | The milestone says what and why. The implementer reads the repo and decides how. |
| "Ten milestones keep each one small" | A milestone is a deliverable a reviewer could merge on its own. Most changes need 3–8. |
| "Milestone 2 comes after 1 in the file, so it waits for 1" | Order creates no edge. A milestone waits only for what its `depends-on` lists. |
