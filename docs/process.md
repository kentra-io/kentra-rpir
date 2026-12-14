# kentra-rpir: process design

kentra-rpir is a Claude Code plugin for running one change (a feature, a bug, a
chore) from idea to merged code, for a solo founder. It is RPI
(Research → Plan → Implement) with an explicit Review stage. "RPIR" is our name for
that composition, not an industry standard: "RPI" was coined by HumanLayer, and
Microsoft's HVE Core adds Review under the same acronym.

A change runs through four stages, each a skill run in the main session:

| Stage | Skill | Writes |
|---|---|---|
| [plan](#stage-1-plan) | `kentra-rpir:plan` | `spec.md`, and at the standard tier `plan.yaml` |
| [implement](#stage-2-implement) | `kentra-rpir:implement`, which ends in [self-review](#self-review) (`kentra-rpir:self-review`) | the code, on an integration branch, `impl-report.md` and its self-review findings |
| [review](#stage-3-review) | `kentra-rpir:review` | the user's corrections, as `R<n>` rows in `impl-report.md` |
| [complete](#stage-4-complete) | `kentra-rpir:complete` | `status: done`, `spec-retro.md`, and findings in the [registries](#improvements) |

Research runs beside them as a [session pool](#research-pool), through the
`kentra-rpir:research` skill. Two more skills, `kentra-rpir:improve` and
`kentra-rpir:improve-plugin`, work through the [improvements](#improvements) that
retros recorded.

**Requirements.**
- `milestoned-plan-dag` 0.5.0 or later. Plans use its schema 0.5.0, which has no
  `steps` and adds the milestone field `repo` for [multi-repository
  plans](#multi-repository-plans). The plan and implement stages stop with
  `brew upgrade kentra-io/tap/milestoned-plan-dag` when the CLI is missing or
  rejects `schemaVersion: 0.5.0`. The 0.5.0 binary reads no older plan.
- `jq` 1.6 or later, for the planning log.
- `node` 18 or later, for `scripts/improvements.mjs`, which the registries, the
  nudge and the `improve` skills use. Without it the nudge prints nothing, and the
  retro's registry step and the `improve` skills stop with one line naming the
  requirement.
- `constitution`, only when a project opts into a constitution.

**Old-format changes.** A change started under kentra-rpir 0.5.x has `tier: full`
or `tier: light` in its spec, and separate spec and plan stages. It finishes on
0.5.x. The plan, implement and review stages stop on such a spec and say so; this
version does not migrate it.

**Old layout.** A project without
`rpir/config.yaml` is on the layout of 0.6.x and earlier. Every stage stops on it
and names `scripts/migrate-layout.sh`; see [The change folder](#the-change-folder).

## Principles

1. **Files are the handoff.** Each stage writes a file in the change folder, and
   the next stage reads that file rather than the previous conversation.
2. **Any stage can start any time.** No skill disables model invocation, and nothing
   blocks a stage from running. The user's agreement in the conversation is the only
   "gate".
3. **One independent check per judgement.** Each judgement gets exactly one check
   by an agent that did not make it, placed where checks have caught defects.
   Mechanical checks are scripts. Steps that only redo the previous step are left
   out.

   | Judgement | Made by | Checked by |
   |---|---|---|
   | Spec and plan | the user decides; the main session drafts | a fresh reviewer of the spec before it is agreed, and of spec and plan together before the plan is approved, then a diff review per edit of substance |
   | A critical premise | the session, by a citation; else the spike that settles it | the reviewer, who opens the cited place; for a spike, the spike-reasoner, which re-runs only the decisive experiment |
   | A milestone | its implementer | the orchestrator, which runs the milestone's check before the merge; then one conformance agent per repository over the whole change |
   | The change | the user's code review | the retro over the session transcripts |
4. **The process records itself.** The planning sessions are kept as a trimmed log
   in the change folder; research leaves reports and an index; the retro reads the
   implementation transcripts where Claude Code keeps them.
5. **Configuration over editing skills.** Models, agent definitions and limits
   live in `rpir/config.yaml`, so they can be tuned from any session.

## Roles

Every role is an agent definition in `agents/`. Each sets the system prompt and a
default model; none restricts tools.

| Agent | Model | Dispatched by | Does |
|---|---|---|---|
| `reviewer` | opus | the plan skill | the joint review of spec and plan, and diff reviews |
| `lookup` | haiku | the research pool, a spike or a researcher | finds the sources for one fact and returns labelled verbatim excerpts, no judgement |
| `spike` | sonnet | the research pool | settles one premise end to end, writes its report and index row |
| `researcher` | opus | the research pool | answers one survey question from parallel lookups, writes its report and index row |
| `spike-reasoner` | opus | a spike | second read of a critical premise's evidence and conclusion |
| `implementer` | opus | the implement orchestrator, one per milestone | builds one milestone end to end; resumed for each iteration |
| `conformance` | opus | the implement orchestrator, one per repository after the last merge | grades the whole change against its spec, plan, rules and coding principles |
| `retro` | opus, sonnet, haiku | the `spec-retro` workflow | reads the transcripts: pre-pass, blind readers, synthesis, reconciliation, registry recording |

The reviewer, implementer and retro roles are configurable under `roles` in
`rpir/config.yaml`. The research agents, the conformance agent and their models
are fixed by the skills that dispatch them.

Only the main session receives a background subagent's result and can resume it
with SendMessage. A subagent's own background children report to the main session,
never to the subagent. Two consequences shape the process:

- The research pool runs in the main session, and spikes and researchers run their
  lookups and spike-reasoner in the foreground.
- The persistent agent of a milestone is its implementer, resumed by the
  orchestrator for every iteration.

## The change folder

Every kentra-rpir file of a project lives under `rpir/` at the project root:

```
rpir/
  config.yaml                        # project config
  research/                          # research outside any change
    index.jsonl                      # every finding, project-wide
    <slug>.md                        # one report per job
    .local/                          # queue and spikes of standalone research (gitignored)
  improvements/                      # project registry: <class id>.json, state.json
  changes/
    2026-11-14-<slug>/
      spec.md
      plan.yaml                      # standard tier only
      planning-log.jsonl             # trimmed planning sessions
      impl-report.md
      spec-retro.md
      research/
        <slug>.md                    # one report per research job
      .local/                        # machine-local state (gitignored)
        sessions                     # "<session id> <stage>" per line
        reviewed/                    # last reviewed copies of spec and plan, and the review's planning log
        research-queue.tsv           # the research queue of jobs started for the change
        events.jsonl                 # the append-only event log, written by rpir
        state.json                   # derived from the log by rpir; read by the pane
        activity.json                # each agent's last tool and time, written by rpir
        spikes/<slug>/               # a spike's experiment files
.worktrees/                          # implement worktrees (gitignored)
```

- One folder per change. There is no `type` in the path; the spec's frontmatter
  says whether it is a feature, bug or chore.
- The folder name is `<date the spec started>-<slug>`, and it never moves. A
  finished change stays where it is with `status: done`.
- `planning-log.jsonl` and the research reports are committed: they are the
  durable record of how the change was defined. Everything under `.local/` stays
  on the machine: the plan skill makes sure `.gitignore` holds `rpir/**/.local/`
  and the `worktreesDir`, and `commit-change.sh` refuses to commit when a
  non-empty `.local/` is not gitignored or the change folder holds a nested git
  repository.
- Per-change `.local/` is what lets several implementations run in one project:
  each has its own log (see [The state log](#the-state-log)). At start,
  implement lists every other unfinished one with `rpir list`. A stage finds
  "the newest change" from the newest `.local/sessions` file.

### Commit points

A change is committed only at stage boundaries. Live progress is never
committed, and neither are milestone statuses or the statuses `draft` and
`agreed` on their own.

| Boundary | Where | What |
|---|---|---|
| Plan approved | main, through `scripts/commit-change.sh` | spec, plan, research; the Backlog.md task file when its board is this repository, else committed on its own board |
| Implement starts | integration branch | spec `status: implementing`; task file on its board's main |
| In review (end of implement and self-review) | integration branch | status, `impl-report.md`, self-review findings; task file on its board's main |
| Blocked (a run that ends blocked) | integration branch, never pushed | `status: blocked`, `impl-report.md` |
| Plan amended | integration branch | spec and plan |
| `complete` | integration branch | `status: done`, review findings; task file on its board's main |
| Retro finished | integration branch, or main once merged | retro report |
| `cancel` | the integration branch if it exists, else main | `status: cancelled`; task file on its board's main |

Main's spec stays `planned` until the user merges the integration branch
squashed. In untracked mode nothing is committed.

With `tracker: backlog`, the task file reaches its commit through
`rpir change status`, `rpir change cancel` and `scripts/commit-change.sh`; no
skill calls `rpir tracker commit`. The task file is committed only on its
board's main checkout, never on an integration branch, and live state stays
uncommitted on the running machine ([docs/tracker.md](tracker.md)).

`rpir` is the only writer of the log, `state.json` and the spec's `status:`
line, and it commits only at these boundaries.
- The spec's `status` moves `draft` → `agreed` → `planned` → `implementing` →
  `in-review` → `done`; `cancelled` ends a change that stops. A run that leaves
  a milestone blocked at its iteration limit moves `implementing` → `blocked`;
  from `blocked` the change goes back to `implementing` when the user resumes
  it, or to `cancelled`. `rpir change status` makes each move.

### Every stage starts the same way

Each stage runs `scripts/stage-start.sh <project root>` first. It prints:

- `config: new | existing`: `rpir/config.yaml` now holds the project id;
- `mode: tracked | untracked`;
- `user-config: <path>`, or `user-config: missing` with the questions to ask (see
  [The user config](#the-user-config)).

It exits 3, writing nothing, when the project is on the old layout or `rpir` is
missing or older than 0.8.0 (`brew install kentra-io/tap/rpir`).

#### Claims

A stage that works on an existing change starts with `--change <change> --stage
<stage>`, which takes the change's claim with `rpir claim take`, so one machine
at a time runs a stage on a change. The line `claim: taken` means this stage
holds it, and only then does the stage run `rpir claim release <change>` at its
end (or when the user stops it); `claim: held` (an amend under a claim this
machine holds) releases nothing, and `claim: skipping claims: no remote origin`
means a project with no remote has none. A project with `factory: true` in
`rpir/config.yaml` needs `track: true`, `tracker: backlog` and an `origin`
remote, and refuses to start a stage without the claim: stage-start exits 3 with
`rpir`'s message. The machine's label is `claimLabel` in
[the user config](#the-user-config).

### Untracked mode

`track: false` in `rpir/config.yaml` makes the plan stage add `/rpir/` to
`.gitignore`. A project is in **untracked mode** when `rpir/` is gitignored, or
the project root is not a git repository (a workspace folder of several
repositories). In untracked mode:

- stages skip their commits of the change folder and say so in one line;
- implementers and conformance agents get the spec's path in the main checkout, because the
  worktrees hold no `rpir/`;
- plan adjustments during implement go in `impl-report.md` as a diff against
  `<change>/.local/reviewed/plan.yaml`;
- the plan skill's step 10 still checks that every diff review has finished.

### Migrating an old layout

`sh scripts/migrate-layout.sh [<project root>]` moves the config, the change
folders, research, the index and the machine-local state into the layout above,
and prints one line per action. It never commits: review `git status`, then
commit. It sets `track: false` when the old change folder or config was
gitignored, removes old-path symlinks that point into `rpir/` (and their
`.gitignore` lines) instead of copying through them, writes `project:` (the
directory name) when it is absent, stops before moving anything when a
destination holds different content, and changes nothing on a second run.

- A folder whose destination is absent moves whole, keeping its modes.
- Old path prefixes are rewritten in the index, the research queues, the
  implement state and the change documents. Each queue row goes to the change
  its report path names.
- A finished run's implement state (spec `in-review` or `done`, or
  `impl-report.md` with every milestone merged) is kept as
  `.local/implement-state.finished.json`, which no stage reads. A 0.7.x
  `implement-state.json` with an unmerged milestone makes `rpir` stop with a message to finish it on
  0.7.x.
- It ends by listing index rows whose report is missing and unfinished changes
  whose plan is older than schema 0.5.0. Implement and plan upgrade a 0.4.0
  plan by its version line; an older one needs a plan revision.
- Files it does not know stay in `.kentra-rpir/`, which stays gitignored.

### `rpir/config.yaml`

The first stage run in a project creates it with the `project:` id. The first
`/kentra-rpir:plan` then asks the questions marked †, from
`templates/config.yaml`. Missing keys take the template's defaults, which are
these:

```yaml
project: <directory name>           # stable project id; written by stage-start, never changed by a rename
track: true                         # † false: gitignores all of rpir/
tracker: none                       # † none | github | jira | backlog
constitution: false                 # † true: the plan stage and its reviewer read constitution/constitution.md
spec:
  questionBatch: 5                  # max questions asked in one message
roles:                              # agent: a subagent type; model: overrides the agent's own
  reviewer:    { agent: "kentra-rpir:reviewer",    model: opus }    # joint review of spec and plan, and diff reviews
  implementer: { agent: "kentra-rpir:implementer", model: opus }    # one per milestone, dispatched by the orchestrator; resumed each iteration
  impl-orchestrator: { model: opus }                              # the main session running implement
  review-orchestrator: { model: opus }                            # the main session running review
  retro:       { agent: "kentra-rpir:retro",       model: opus }    # synthesis and reconciliation
  prepass:     { agent: "kentra-rpir:retro",       model: haiku }   # transcript signals and skeleton timeline
  reader:      { agent: "kentra-rpir:retro",       model: sonnet }  # per-milestone blind readers
research:
  standalone: true                  # false: the research skill runs only inside an rpir stage
  maxParallel: 4                    # research jobs running at once in one session
  maxLookups: 4                     # lookups one job runs at once
  staleMinutes: 60                  # a running job older than this loses its slot
implement:
  mode: standard                    # standard | handsoff; standard asks the user after 7 iterations of a milestone, handsoff blocks it after 20 and goes on
  maxParallel: 3                    # milestones in progress at once, from dispatch to merge
  worktreesDir: .worktrees          # relative to the project root; gitignored
  branchPrefix: rpir/
  openPullRequest: true             # only when the remote is GitHub and gh is authenticated
  push: true                        # false: the stages commit locally and push only when the user asks
selfReview:
  rounds: 5                         # review rounds of the configured reviewers
  reviewers:                        # each { skill: <name> } or { agent: <subagent type> }, plus args; run on every repository after implement; the project's list wins over this default
    - { skill: "{{audit.skill}}", args: "{{audit.args}}" }   # the audit below (or the user config's); skipped while audit.skill is empty
audit:                              # see "The audit"; the default self-review reviewer; wins over the user config's audit
  skill: ""                         # e.g. ponytail:ponytail-audit; empty for none
  args: ""                          # may use {{worktree}}, {{base}} and {{head}}, filled per repository
```

- A project points a role at its own `.claude/agents/<name>.md` to tune the system
  prompt. The skills read the file on every run, so a change takes effect on the
  next one.
- `roles.impl-orchestrator` and `roles.review-orchestrator` have no agent: each is
  the model the implement or review session should run on. The skill says so before
  starting when the session runs on another model.
- `roles.retro`, `prepass` and `reader` are the `spec-retro` workflow's agents.
- `implement.mode` sets each milestone's iteration limit (see
  [Modes and iterations](#modes-and-iterations)). stage-start exits 3 on any
  other value than `standard` or `handsoff`. One change's mode can be switched
  at any time and is kept in its `rpir` state.
- **Coding principles.** The implementer builds by, and the conformance agent
  grades against, the plugin's `docs/coding-principles.md`. A project replaces
  it with its own `rpir/coding-principles.md` beside `rpir/config.yaml`, for
  every repository of the change: when that file exists, the implement skill
  passes its path instead and the plugin's file is not loaded.
- `selfReview.rounds` caps the [self-review](#self-review) review rounds per
  repository.
- `selfReview.reviewers` lists the reviewers [self-review](#self-review) runs on
  every repository. A reviewer is an entry, `{ skill | agent, args }`: a skill
  run by a general-purpose subagent, or an agent type. The default entry runs
  [the audit](#the-audit), so a project with no `audit.skill` has no reviewer;
  a project that lists its own reviewers replaces the default list.
- The Backlog.md tracker is described in [docs/tracker.md](tracker.md).
- The research folder is always `rpir/research/` and its index
  `rpir/research/index.jsonl`; they are not configurable.
- The defaults `research.maxParallel` and `maxLookups` keep the pool within Claude
  Code's 20 concurrent subagents.

### The user config

`${XDG_CONFIG_HOME:-~/.config}/kentra-rpir/config.yaml` holds what belongs to the
user, not the project. The first stage run on a machine without it asks five
questions in one message and writes it from `templates/user-config.yaml`:

1. Record plugin findings from retros? Default yes, recorded silently. The
   findings are kept for local tuning if you later fork the plugin.
2. Nudge about plugin findings at session start? Default no.
3. The plugin source path, asked only when the answer to 2 is yes.
4. A default audit skill? Default none.
5. The label for this machine, used for change claims, such as `factory-1` or
   `workstation`; never a hostname or a username.

```yaml
plugin:
  record: true        # record retro findings into the plugin registry
  nudge: false        # also nudge about plugin findings at session start
  source: ""          # plugin source path; used by improve-plugin
nudge:
  days: 3             # minimum days between nudges per registry
  minFindings: 5      # findings recorded since the last improve run before a nudge
audit:
  skill: ""           # default audit skill; empty for none
  args: ""            # may use {{worktree}}, {{base}} and {{head}}
claimLabel: ""        # machine label for change claims; never a hostname or username
```

## Tiers

The plan stage proposes a tier once it knows the change's size, and the user
confirms it. The spec's frontmatter records it.

| | `small` | `standard` |
|---|---|---|
| Fits | a bug fix, a chore, a change one milestone builds | several components, parallel work, a checkpoint the user wants |
| Planning writes | `spec.md` | `spec.md` and `plan.yaml` |
| Reviews | the spec, before it is agreed | the spec before it is agreed, then spec and plan together |
| Implemented as | one milestone built from the spec by one implementer | the plan's milestones |

Both tiers research their premises the same way.

## Premises ledger

The spec's Premises table and the plan's `# premises:` comment block, together,
are the **ledger**. A premise is anything the change assumes is true: how an API
behaves, what a library version supports, what users do. It is recorded only when
the spec or plan would change if it were wrong; what an implementer settles while
writing code is not a premise.

Every premise carries:
- an **importance**: `critical` when, if it is wrong, the shape changes (a
  requirement, a design decision or the milestones); `normal` when it would be
  fixed inside one milestone;
- a **status**: `verified`, `refuted` or `unverified`;
- its **evidence**: a link to the research report that settles it, with the
  source kinds it rests on, or a citation naming its source, version and exact
  place (`docs: <URL>@<version>`, `file:line@<commit>`, or the command run and
  its date), or `—` while it is open.

Spec premises are numbered `P1`, `P2`, …; plan premises `PL1`, `PL2`, …, so they
never collide. A premise with evidence is never researched again unless an edit
changes what it rests on: a version, an API, a platform, or the behaviour relied
on.

## Stage 1: plan

**Skill:** `kentra-rpir:plan` · interactive · main session

One session writes both documents of a change: `spec.md`, which the user agrees,
then at the standard tier a coarse `plan.yaml`, which the user approves. The user
decides intent; the session drafts, researches what the change assumes, and
writes it down. It asks the user only about intent, never about facts it can look
up. `spec.md` is the live state of the conversation: each answer, decision or
reversal is written into its section in place, in the turn it happens, and the
plan is built from `spec.md` as read from disk.

**Hands-off mode** starts when the user says the session goes hands-off. The
session then makes the calls it would otherwise ask about (open design choices,
review decision findings, announced defaults, scope changes) within the user's
stated scope, and marks each `(hands-off)` in the spec. Before the spec is agreed
or the plan approved, it lists every marked call for the user to confirm or
reverse.

1. **Set up.** Run `scripts/stage-start.sh`. On first use in a project, ask the
   tracker, constitution and `track` questions and write `rpir/config.yaml`. Make
   sure `.gitignore` holds `rpir/**/.local/`, the worktrees dir, and `/rpir/` when
   `track` is false. Create the change folder in `rpir/changes/` (or find an
   existing one to revise), register the session in `<change>/.local/sessions`, link or create the tracker issue, and read what the
   change touches: the README, the constitution when enabled, the code in the area,
   recent commits.
2. **Ask.** Up to `spec.questionBatch` questions per message when they do not
   depend on each other's answers, one at a time when an answer changes what comes
   next. Multiple choice, with a recommendation first. The questions cover the
   problem, goals, non-goals and how the user will know it works, then what the
   plan builds on:
   - **Layout:** the directory layout of every new module or component.
   - **Abstractions:** the main types and interfaces, their responsibilities, and
     what identifies each entity: what happens when one is deleted, recreated
     under the same key, renamed, or given a new version.
   - **Version pins:** what each pin means: exact, minimum, or newest compatible.

   Each open design choice gets two or three options with trade-offs and a
   recommendation, and is recorded once a user message names the choice; an
   announced default stays an open question until then. Each premise goes into
   the ledger the moment it surfaces. A claim that behaviour stays as it is names
   its baseline: the released version or commit production runs.
3. **Propose the tier**, with a one-line reason. The user confirms.
4. **Research the premises** in the background, through the
   [research pool](#research-pool), while the conversation goes on. The session
   settles a premise itself by citation when official docs or source code at the
   version in question state it directly; the Evidence names the source, version
   and exact place, which the reviewer opens. Every other premise is queued: a
   critical one as a spike, a normal one as a docs check. On each job's Conclusion it updates the premise's row:
   status from the verdict, evidence as a link to the report. A refuted premise
   goes to the user, and so does a critical one left unverified, as a decision.
   A normal premise left unverified goes to the user too, who may ask for a
   spike. In hands-off mode the session makes these calls itself and marks them
   `(hands-off)`.
5. **Write `spec.md`:** complete the sections step 2 has not filled, and show it
   section by section.
6. **Review and agree the spec.** A fresh reviewer reads the draft once every
   critical premise's job has reported (see [Reviews](#reviews)). Only the
   user's explicit agreement then runs `rpir change status <change> agreed`,
   with Open questions empty and no call still marked `(hands-off)`. At the
   small tier this review is the spec's full review, and the session goes on
   to step 9.
7. **Write `plan.yaml`** (standard tier), as described under
   [Coarse plans](#coarse-plans). Validate it with `milestoned-plan-dag validate`,
   then show one line per milestone and the DAG from `milestoned-plan-dag resolve`,
   marking what runs in parallel.
8. **Joint review** of spec and plan together, before the user approves the
   plan. See [Reviews](#reviews).
9. **Edits and diff reviews** until the user is satisfied.
10. **Approve and commit.** The user approves the plan, or at the small tier the
    reviewed spec. The session waits for this change's running research jobs (or
    tells the user which it drops), runs `rpir change status <change> planned`,
    writes the planning log, and commits the change folder with `scripts/commit-change.sh`, together
    with the research index, `rpir/config.yaml` and `.gitignore` when this
    session changed them. In untracked mode nothing is committed.

A later revision goes through steps 9 and 10, committed as `plan: amend <title>`.

**Amend during implement.** Once the change is `implementing`, spec and plan edits
happen on the integration branch in its worktree, never in main. Implement keeps
running: the plan is validated, a diff review runs in the background without
pausing it, the change folder is committed alone as `plan: amend <title>`, and
the commit is pushed when there is a remote. The orchestrator picks the
amendment up at its next `rpir plan sync`. The plan skill holds the steps.

### `spec.md`

Markdown with YAML frontmatter. The sections scale with the change, so a bug's spec
can be a few lines.

```markdown
---
title: <short name>
type: feature            # feature | bug | chore
status: draft            # draft | agreed | planned | implementing | blocked | in-review | done | cancelled
tier: standard           # small | standard
issue:                   # tracker link, when a tracker is configured
planningLog: planning-log.jsonl
---

## Problem
## Goals
## Non-goals            # including what the session ruled out
## Premises             # the ledger: importance, status, evidence
## Requirements         # plain, numbered, testable statements
## Layout               # directory layout of every new module or component
## Abstractions         # main types and interfaces, their responsibilities and identity
## Design               # decisions, options not taken, what each version pin means
## Open questions       # must be empty at status: agreed

<!-- writer-gaps: technical gaps the review found and fixed, one per line -->
```

### Coarse plans

The planning session writes `plan.yaml` itself, in milestoned-plan-dag schema
0.5.0. A plan says what to build and why, and how it is checked; the
implementer reads the repo and decides how. There are no steps and no code.

- **A milestone** is a deliverable a reviewer could merge on its own: one
  component, or one capability that can be checked on its own. Split only when
  parallel work or a checkpoint needs it. Most changes need 3 to 8 milestones.
- **The plan's `description`** settles what milestones share: file header layout,
  naming rules, which tests need Docker or a real tool, the repository's full
  check (implement runs it at the end), and a map from each spec requirement to
  the milestone whose criterion covers it.
- **Each milestone** holds:
  - `goal`;
  - `description`: scope (files and directories, from the spec's Layout), the
    interfaces it provides and uses (from its Abstractions), the decisions it
    follows, and its risks with the premise ids they rest on;
  - `deliverables`: every file, and each type it introduces;
  - `contract`: a `check` sized to what the milestone does and changes (unit
    tests only, one service's integration tests, a link check); one criterion
    per behaviour, named after the test that proves it, or `human:` and what
    the user checks, only for a judgement call or a step that needs the user's
    secrets or authority; and `paths`, the milestone's write-set. When research gives a machine-readable
    worklist, one criterion is a script that checks every entry under `paths`;
  - `depends-on`: every milestone whose output it uses. Order in the file creates
    no edge;
  - `rules`.
- **`repo`.** For a change that spans several repositories, see
  [Multi-repository plans](#multi-repository-plans).
- **Parallel work.** Milestones with no dependency path between them get
  non-overlapping `paths`. Shared types, shared files and version pins go in the
  earliest milestone that needs them.
- **Plan premises** go to research like spec premises, and into the `# premises:`
  block at the end of the file.

### Multi-repository plans

A plan can span several repositories, one repository per milestone, in a workspace
whose root need not be a git repository. Every milestone sets `repo`, or none does
(`validate` rejects a mix): a relative path from the project root to a git
repository, compared after cleaning (`a`, `./a` and `a/` are one repository). It
may start with `../`; an absolute path is rejected. In such a plan a milestone's
`paths` are relative to its repository, overlap warnings compare only milestones of
the same repository, and `resolve` and `render` show each milestone's repository.
The reviewer runs its base checks in each milestone's repository. A milestone
never spans two repositories, and the plan's `description` covers artifacts that
flow between repositories (such as publishing to a local package cache).

Implement cuts an integration worktree and branch per repository (see
[Worktrees and branches](#worktrees-and-branches)), runs the check per repository,
opens a pull request per repository, and writes a Repositories table and a merge
order into `impl-report.md`. A single-repository plan sets no `repo` and is
unchanged.

### Rules

`rules` hold **references, never copies**: a skill name or a file path.

- **Plan-level `rules`** apply to every milestone, for example the constitution and
  the project's architecture skill.
- **Milestone-level `rules`** are the repository rules that apply to what that
  milestone changes: `.claude/rules` including path-scoped ones (they load only
  once the agent reads a matching file), skills, and docs that set conventions.
  `CLAUDE.md` and `AGENTS.md` stay out; Claude Code loads them by itself.

The orchestrator passes the plan-level and milestone rules to the implementer,
which loads them before writing code and still applies a rule it finds that the
plan missed. The conformance agent grades the code against the same list.

### Reviews

A fresh `reviewer` (Opus) reads every document before the user agrees or
approves it: the spec draft before the user agrees it (step 6), and, at the
standard tier, spec and plan together before the user approves the plan
(step 8). Each later edit of substance gets a diff review by another fresh
reviewer. The plan skill dispatches each with the Agent tool from
`skills/plan/reviewer-prompt.md`. The reviewer changes nothing; it reports.

| The edit | Review |
|---|---|
| The spec draft, before it is agreed | Full review of the spec |
| The finished plan, before it is approved (standard tier) | Joint review of spec and plan |
| A change to a requirement, goal, non-goal, premise, design decision, layout, abstraction, milestone contract, `paths` or `deliverables`, including an answer to a decision finding | Diff review |
| Wording, typos, formatting; a technical fix applied as the reviewer wrote it | None. The user sees the diff. |

When unsure, run a diff review. The reviewer reads the sources itself: the
planning log (written to `<change>/.local/reviewed/` before each review), the
ledger and the research reports it links, the constitution when enabled, and the
project rules that govern the files the change touches (`CLAUDE.md` and
`AGENTS.md` on their paths, path-scoped `.claude/rules`, and the skills those or
the plan's `rules` call for).

**A full review** (of the spec, or the joint review) answers a fixed checklist
yes or no, with evidence for every "no"; the Plan items only when there is a
plan:

- **Spec:** every decision the session reached is in the spec, and nothing it did
  not reach; every premise has an importance, a status and evidence, every
  critical premise's citation says what its row claims, and every baseline names
  the version production runs; nothing relies on a
  refuted premise; requirements are testable; non-goals are complete; Layout and
  Abstractions are given; every pin says what it means; Open questions is empty.
  Two checks catch what only the user caught before:
  - **keys, identity and lifecycle:** for every entity the change stores, names,
    publishes or versions, what identifies it, and what happens on delete,
    recreate, rename and a new version;
  - **adversarial change:** no change that should fail (a deleted-and-recreated
    entity, a renamed key, an edited fixture, a weakened check, a boundary value)
    passes the requirements and criteria as written.
- **Plan:** coverage (every requirement has a milestone criterion); each
  milestone's criteria can be met inside its `paths` from what its dependencies
  produce; cross-milestone interfaces are named on both sides; new dependencies
  are pinned in the earliest milestone; independent milestones do not overlap;
  milestones are coarse, with no steps and no code, 3 to 8 of them or a stated
  reason; criteria name their test; `rules` are references and relevant; nothing
  beyond the spec; `milestoned-plan-dag validate` passes; every check the spec or
  plan gives runs, prints what it claims at the base and fails on a bad line.
- **Rules:** nothing conflicts with the constitution or a project rule.

**A diff review** checks that the diff does what the user decided and nothing
else, contradicts nothing else in the documents, keeps the identity and
adversarial checks true, and leaves the plan valid.

**Each "no" carries one label and its fix.** No separate triage step runs.
- **technical:** one clear answer, such as a missing interface name, an unpinned
  version or overlapping paths. The session applies the fix, tells the user in
  one line, and records it in the spec's `writer-gaps` comment or the plan's
  `# writerGaps:` block. The retro reads these.
- **decision:** ambiguous intent, a trade-off, or a conflict with the session or
  the constitution. The session stops and asks the user, with the reviewer's
  options.

The reviewer also lists the claims it could not check. The session queues the new
or reopened ones as premises and reads each Conclusion against the documents.

## Research pool

**Skill:** `kentra-rpir:research` · main session · background jobs

Research runs as a pool of background Agent-tool jobs, one per question, run by the
main session. It is not a workflow: a running workflow cannot take new questions,
and workflow agents cannot dispatch subagents, which spikes and researchers need.
Questions raised at any time join the queue, and the conversation goes on while
jobs run.

### Sizing

The main session sizes each question at intake:

| Size | When | Agent |
|---|---|---|
| `fact` | one fact with a definite answer: a default, a signature, a release date | `lookup` (haiku) |
| `premise` | a claim the change depends on, `critical` or `normal` | `spike` (sonnet) |
| `survey` | an open question with several candidate answers | `researcher` (opus) |

A fact the session can read itself in one or two reads (a file in the repo, a
`--help`) is answered without a job. A job that finds its question bigger or smaller
than its size says so in its report's Size line instead of growing, and the main
session re-queues it at the right size.

**Premises.** A spike on a `critical` premise reads official docs and source
first, runs experiments when they leave it open, and has the `spike-reasoner` read its
evidence and draft conclusion. The spike-reasoner re-runs only the decisive experiment
and any anomaly. A `normal` premise gets a docs check only: no experiments, no
spike-reasoner. Official docs or source code at the version in question settle a premise
on their own.

**Source labels.** Every lookup labels each source with its kind (official docs;
source code, changelog or release notes; standard; independent paper or
benchmark; vendor benchmark or marketing; community post; secondary summary), its
publisher, its date and the version it describes, and quotes it verbatim. The
spike, researcher and spike-reasoner weigh each claim by that label, the date and the
version match. A vendor benchmark, a community post or a secondary summary never
settles a premise on its own. Each report says which kinds of source its
conclusion rests on.

### The queue

`scripts/research-queue.sh add | next | done | list` keeps one queue per change, in
`<change>/.local/research-queue.tsv`, or one for research outside a change, in
`rpir/research/.local/research-queue.tsv`.

- **`add`** queues a job and prints its id, unique within the queue,
  and its report path. A slug already taken in the queue, or on disk,
  gets a numeric suffix (`-2`, `-3`), so a report is never overwritten.
- **`next`** starts queued jobs in arrival order while fewer than
  `research.maxParallel` run. A job running longer than `research.staleMinutes`
  without reporting back is marked stale and loses its slot; the main session
  re-queues it or drops it, and tells the user.
- **`done`** marks a job finished. On each completion the main session runs `next`
  again, so the next queued job takes the free slot.

Each job runs at most `research.maxLookups` lookups at once.

### Reports and the index

- **One report per job.** `## Conclusion` first (answer, verdict, confidence,
  the source kinds it rests on, and a Size line when sized wrong), then
  `## References`. A spike's or researcher's final message is its Conclusion; the
  main session reads only that, and opens the report only when it cannot act on
  the Conclusion. A fact job's lookup returns sources only, and the main session
  writes its report.
- **Where reports go.** Inside an rpir change, to `<change>/research/<slug>.md`,
  with a spike's experiment files in the gitignored `<change>/.local/spikes/`.
  Outside one, to `rpir/research/` and `rpir/research/.local/spikes/`.
- **The index** (`rpir/research/index.jsonl`) is a project-wide JSONL file. Each job appends
  one row: claim, `subject` as `<name>@<version>`, verdict, confidence,
  conclusion, date and report path. The main session checks it before queueing:
  - the current row for the same claim at the same version, `verified` or
    `refuted`, answers the question, and nothing is queued;
  - a row for another version, or left `unverified`, only points the new job at
    its report;
  - a newer row for the same claim and subject supersedes the older one, which
    stays as history;
  - a row whose report file is missing still counts: its conclusion is in the row.

  Findings therefore carry across changes.

**Spikes are readable.** Each experiment is a file written with the Write tool in
the spike folder, run with one plain command such as `sh <file>`. A changed
experiment is a new file, so every recorded output matches its file. Spikes run no
`git init`.

### Follow-ups

A follow-up on a topic a job already covered is queued as a new job naming the
earlier one. It goes to the same agent with SendMessage when that agent is idle and
finished less than 5 minutes ago, while its prompt cache is warm; otherwise to a
fresh agent, pointed at the earlier report.

### The standalone switch

The pool also runs outside any rpir change, when the user asks for research.
`research.standalone: false` turns that off, for users who keep their own research
workflow: outside an rpir stage, the research skill then stops and runs nothing.

## Stage 2: implement

**Skill:** `kentra-rpir:implement` · main session as the **orchestrator**
(`roles.impl-orchestrator`, Opus)

The session that invokes the skill is the orchestrator. It builds the change
milestone by milestone, each in its own git worktree, independent milestones in
parallel:

| Role | Dispatched by | Lives |
|---|---|---|
| **implementer** (`roles.implementer`, Opus) | the orchestrator, one per milestone | the whole milestone; resumed with SendMessage for every iteration |
| **conformance** (`kentra-rpir:conformance`, Opus) | the orchestrator, one per repository, once every milestone is merged | one pass over the whole change |

The implementer owns its milestone end to end: it reads the repo, makes the
design calls inside the contract, builds, commits, runs the check, maps every
criterion to its evidence and hands back `DONE`, `DONE_WITH_CONCERNS`,
`NEEDS_CONTEXT` or `BLOCKED` (`agents/implementer.md`). What stays fixed is the
protocol: DAG order, the orchestrator's own check before every merge, the
iteration limit of the mode, and one conformance pass per repository at the
end. The orchestrator's judgement answers what an implementer cannot, resolves
merge conflicts, adjusts the plan without changing the spec, and decides what
goes to the user. It keeps its own context to hand-backs, check results and
`rpir show --json`; the implementers read the code.

**Why the Agent tool and not a workflow.** The orchestrator resumes each
implementer with SendMessage, and implementers may dispatch subagents of their
own; only Agent-tool subagents allow both. The Agent tool takes no working
directory, so every dispatch prompt names the worktree's absolute path, and
every agent starts each shell command with `cd <worktree> &&`.

### Worktrees and branches

```
<repository>/
  .worktrees/                      # implement.worktreesDir; gitignored
    <slug>/                        # integration worktree, branch rpir/<slug>
    <slug>--m3-<milestone-slug>/   # one per milestone in progress, branch rpir/<slug>--m3
```

A single-repository change has one repository, the project root. A plan whose
milestones set `repo` gets this layout in every repository it touches, each
integration branch cut from that repository's current branch. When the repository
does not ignore the worktrees dir, implement adds it to the clone's
`.git/info/exclude`. A milestone's worktree and branch are cut from, and merged
back into, its own repository's integration branch. The change folder stays in the
project root, which is among the repositories when it is a git repository.

- A milestone's worktree branches from the integration branch **after** every
  milestone it depends on has been merged into it. That head is the milestone's
  `base`.
- Milestone worktrees are removed after their branch is merged, or at once by
  `complete`'s first run. The integration worktree stays until `complete`
  removes it after the merge.

### The orchestrator loop

1. **Start.** Run `scripts/stage-start.sh` with `--change <change> --stage
   implement`. Find the change. Stop on a `full` or `light` spec. At the standard
   tier, validate and resolve `plan.yaml`. At the small tier, build the one
   milestone (below), confirm its contract with the user and write it as a
   one-milestone `plan.yaml` in the integration worktree. List the other
   unfinished implementations with `rpir list`. Create an integration worktree in
   each repository and record it with `rpir repo add`, run
   `rpir change status <change> implementing` (main's spec stays `planned`; at the
   small tier it commits the `plan.yaml` with the status), and run each repository's check once for a green baseline.
2. **Sync, then dispatch.** Run `rpir plan sync` before every scheduling
   pass. A milestone whose contract changed is sent the new contract with
   SendMessage and its implementer re-linked with `rpir agent add ... --role
   implementer`; a dropped milestone's implementer is stopped with TaskStop, its
   worktree and branch are removed and `rpir milestone cleaned` is run; a manual
   milestone gets no implementer, waits as `waiting-on-user`, and `rpir milestone
   done` records it. For every `ready` milestone, while fewer than
   `implement.maxParallel` milestones are in progress (an implementer
   dispatched, not yet merged or blocked), create its worktree, run `rpir
   milestone start` and dispatch an implementer in the background with
   `implementer-prompt.md`: the spec's path, the coding principles path, the
   plan's `description`, the plan-level and milestone `rules`, and the
   milestone's goal, description, deliverables and contract. Run `rpir agent
   add` right after each dispatch. Ready milestones are dispatched in one
   message so they run in parallel.
3. **Hand-backs.** Record each with `rpir agent outcome`: `DONE` and
   `DONE_WITH_CONCERNS` mark the milestone `implemented`, `NEEDS_CONTEXT` and
   `BLOCKED` mark it `blocked`. `DONE` goes to the gate. `DONE_WITH_CONCERNS` is
   settled first: a concern that a criterion, the check or a documented command
   fails, or cannot run, somewhere is a correctness concern, never noted and
   passed on. `NEEDS_CONTEXT` and `BLOCKED` get an answer, guidance, a plan
   adjustment or the user. A milestone blocked on a question waits for its
   answer and never ends the run on its own.
4. **Gate.** The orchestrator runs the milestone's check itself, in its
   worktree, reading the exit status from the command. A pass integrates. A
   failure runs `rpir milestone fail` (the milestone is `failed`) and resumes
   the same implementer with the failing output (`fixing`).
5. **Integrate.** Merge the milestone branch into the integration branch with
   `--no-ff`, resolve any conflict keeping both sides' intent, run the check
   there, record the head with `rpir repo head`, remove the milestone worktree,
   record the merge with `rpir milestone done`, and dispatch whatever is now
   unblocked. A milestone that merges nothing (one that opens merge requests,
   for example) is done once its check passes and its hand-back names the
   external result.
6. **End verification.** Once every milestone is merged, see
   [Conformance](#conformance).
7. **Finish.** Write `impl-report.md`, run `rpir change step <change> report`
   and invoke [self-review](#self-review), which ends the stage: it sets
   `in-review`, pushes, opens the pull requests and releases the claim.

The skill holds the detail of each call. Every resume (step 3 or 4) runs
`rpir agent resume --for guidance|check` and counts as one iteration.

### Checks

A milestone's check is the one its contract names, sized to what the milestone
changes. The small-tier milestone, every conformance-fixes milestone, the
conformance agent and self-review's final check run the repository's full
check.

### Modes and iterations

An **iteration** is one resume of a milestone's implementer, for a failed check
or for guidance; `rpir` keeps the count as the milestone's `iterations`. The
change's **mode** sets the limit:

| Mode | Limit | At the limit |
|---|---|---|
| `standard` | 7 | the orchestrator asks the user: 7 more iterations (then asks again), guidance from them, or block the milestone |
| `handsoff` | 20 | the orchestrator blocks the milestone with `rpir milestone block`; its dependents wait, the rest of the plan goes on, and the report lists the block |

The mode is the change's own, from `rpir show --json`, else `implement.mode`,
else `standard`. The user switches one change's mode at any point, in planning
or implementation, by saying so in prose; the session runs
`rpir change mode <change> standard|handsoff`, and the mode holds for that
change, resumes included. A switch applies the new limit at once: a milestone
already at or past it is handled as at the limit. The plan stage's hands-off
mode is separate and does not set it.

### Conformance

Once every milestone is merged, the orchestrator dispatches one
`kentra-rpir:conformance` agent per repository, always, in one message, from
`skills/implement/conformance-prompt.md`. It runs the repository's full check and
grades the whole change against the spec, the plan, each milestone's `paths`
and `rules`, and the coding principles (`agents/conformance.md`); it returns
grouped findings and the `human:` criteria for the user. Each pass is recorded
with `rpir pass record ... conformance`.

A repository with findings gets one more milestone, inserted into `plan.yaml`:
`conformance-fixes` (or `conformance-fixes-<repo>` in a multi-repository plan),
depending on every other milestone, one criterion per finding, gated on the
repository's full check. It is built like any milestone: a fresh implementer,
the gate, the iteration limit. Before merging it, the orchestrator checks each
finding against its diff and records it as fixed with its commit, or open. A
failing full check or a criterion without evidence is fixed, never declined; a
fix that would change the spec goes to the user. On resume, a repository whose
pass is recorded is not checked again, and its fix milestone is resumed, never
recreated.

### A run that ends blocked

A milestone blocked at its iteration limit (by the user's choice in `standard`,
by the limit in `handsoff`) ends the run once nothing else can run. Implement
then writes `impl-report.md` with its Blocked section (each blocked milestone,
its iteration count and its last failure), skips conformance and self-review,
pushes nothing, and runs `rpir change status <change> blocked`, which commits
the change folder on the integration branch. Resuming the change runs
`rpir change status <change> implementing`, and each blocked milestone starts a
fresh iteration count.

### The state log

`<change>/.local/events.jsonl` is the source of truth for a change's state: an
append-only log, one line per event, each with its time, name and `v: 1`.
`rpir` derives `<change>/.local/state.json` from it after every append;
`rpir state rebuild` derives it again, so a deleted or corrupt `state.json` loses
nothing. `<change>/.local/activity.json` holds each linked agent's last tool and
time, which the plugin's `PostToolUse` hook has `rpir` overwrite. `rpir` is the
only writer of the log, `state.json` and the spec's `status:` line.

The orchestrator records every dispatch, hand-back, check result, resume, merge
and block through `rpir` in the same turn the milestone changes phase, and reads
`rpir show --json`. `state.json` holds the change's status, step and mode; per
repository the path, integration worktree, branch, base and head; per milestone
its status, worktree, branch, base, iterations, blocked reason and the time spent
implementing and fixing; each agent's role, outcome and times; and the recorded
passes. The `SubagentStart` and `SubagentStop` hooks record `agent-started` and
`agent-stopped` through `rpir` as well.

**After a session resume or compaction,** the orchestrator re-reads `rpir show
--json` and the integration branch's merges. It waits for implementers shown as
running; after a process resume it resumes each with SendMessage. An implementer
SendMessage can no longer reach is replaced by a fresh one in the same worktree,
told that the earlier implementer's commits are on the branch; its iteration
count stays as it is.

### Small tier

Planning writes no `plan.yaml` for a small-tier change. The orchestrator builds
one milestone from the spec: number 1, the change's slug, the spec's title as goal, the files the
Layout names as deliverables and paths, the repository's full check, and one
criterion per numbered requirement. The user confirms that contract, which stands
in for an approved plan. The orchestrator writes it as a one-milestone `plan.yaml`
(`schemaVersion: 0.5.0`) in the integration worktree, and
`rpir change status <change> implementing` commits it on the integration branch
with the status. The change then runs like a standard plan through
`rpir plan sync`: one implementer, the gate, and conformance at the end.

### What the orchestrator decides, and what goes to the user

| The orchestrator resolves | The orchestrator asks the user |
|---|---|
| Missing context: it supplies what the implementer needs | A change to a requirement or to behaviour the spec describes |
| A technical contradiction with one clear answer | A trade-off the spec did not settle |
| Merge conflicts between milestones | A conflict with the constitution |
| Flaky or environment failures it can fix | Dropping or deferring a milestone, or another change to scope |
| Plan adjustments that keep the spec intact: renaming a file, splitting a milestone, a different patch version | A new dependency, or an API or contract other code relies on that the plan did not name |
| Blocking a milestone at the `handsoff` limit | A milestone at the `standard` limit: 7 more iterations, guidance, or block |
| | A conformance fix that would change the spec |

Each resume carries new guidance, context or failing output; a message that
already failed is never re-sent unchanged. The orchestrator's own calls go in
`impl-report.md`, one line each, in plain words, so the user can review and
reverse them.

**Plan adjustments** are edited into `plan.yaml` on the integration branch,
validated, committed with the reason, and listed in `impl-report.md`. In untracked
mode there is no commit: the report records each adjustment as a diff against
`<change>/.local/reviewed/plan.yaml`. Anything
that would change `spec.md` goes to the user.

### Self-review

**Skill:** `kentra-rpir:self-review` · invoked by implement after `impl-report.md`
is written, or by the user to resume it

Self-review is the last part of implementing: the user's review starts from a
branch that already took several rounds of critique. The change stays
`implementing` and has no column of its own; its `rpir change step` is
`self-review`. Per repository:

1. **Simplify.** One pass of Claude Code's `/simplify` over the change, its
   fixes committed as one commit of their own.
2. **Review rounds,** up to `selfReview.rounds` (default 5). Each round runs a
   fresh reviewer per entry of `selfReview.reviewers` over the change as it
   stands, in the foreground, from `skills/self-review/reviewer-prompt.md`,
   with the decisions list: every finding declined so far, with its reason, not
   to be reported again without a new concrete case. Each reviewer's top group
   maps to `high`, and every `high` row is fixed. The orchestrator judges every
   other row: declined outright when it contradicts the spec, the plan, the
   conversation or the repository's docs, else fixed or declined by whether the
   fix is worth it. A finding that is the user's call stays `open`. A round with
   no `high` row ends that repository's review.
3. **Final check.** The repository's full check runs; a failure is fixed, never
   declined.

Small fixes the orchestrator makes itself; larger ones are built like a
milestone, by a fresh implementer gated on its check. Each finding becomes an
`S<n>` row under `## Self-review` in `impl-report.md` as it is settled, with the
resolution `fixed <sha>: <reason>`, `declined: <reason>` or `open`. Each pass
(the simplify pass and every review round) is recorded with `rpir pass record`,
and self-review rewrites `## Pass metrics` from them. Only then does it run
`rpir change status <change> in-review`, push, open the pull requests and
release the claim. The skill holds the detail.

### `impl-report.md`

The template is `templates/impl-report.md`. A Repositories table at the top
gives each repository's path, integration worktree, branch and base; review
reads it there. Per milestone: the outcome, iterations and merge commit; check
failures; concerns and how each was settled; questions and blockers; the
implementer's decisions; replacements; external results; and what it observed
but did not fix, its final CONCERNS and OBSERVED lines copied verbatim. Then the
plan adjustments, the decisions the orchestrator and the user made, the merge
conflicts resolved, the Blocked section of a run that ends blocked, the
conformance findings, the `human:` criteria, and the pass metrics. For a plan
that spans several repositories the milestones form one table per repository,
and a merge order says which pull request merges first. The retro checks every
claim in it against the transcripts.

Two tables hold the findings, **Self-review** (written by self-review) and
**Review** (written by review). A row is a finding: id (`S<n>` or `R<n>`),
source (the reviewer, or `user`), severity, location (`<repo>:<path>[:<line>]`),
text, and resolution. **Pass metrics** holds one row per `pass-recorded` event:
pass (`conformance`, `simplify` or `review`), round, repository, findings by
group, fixed, declined, open, and the lines the fixes changed. The retro reads
them as its main input.

## Stage 3: review

**Skill:** `kentra-rpir:review` · main session (`roles.review-orchestrator`, Opus)

Review is the user's interactive code review. The skill presents the change:
the pull request or branch (one diff per repository), a line per milestone, the
self-review findings and their resolutions, the conformance findings and the
implementers' concerns, plan adjustments, blocked milestones, and anything in
`impl-report.md` that needs a decision. It asks the user to check each `human:`
criterion; one the user rejects becomes a correction. A small correction the
session makes itself; anything bigger is built like a milestone, by a fresh
implementer gated on its check, and merged.

Each correction becomes an `R<n>` row under `## Review` in `impl-report.md`,
with its resolution. The rows stay uncommitted for `complete`. Review changes
no status and runs no retro and no audit; the change stays `in-review`.

The review session runs on `roles.review-orchestrator.model` (default Opus) and
tells the user before starting when it does not.

## Stage 4: complete

**Skill:** `kentra-rpir:complete` · main session, plus the `spec-retro` workflow

Complete closes a change in review: `done`, the retro, and the cleanup.

1. **Done.** `rpir change status <change> done` commits the change folder,
   including review's rows, as `complete: <title>` on the integration branch
   and pushes it. Main's spec stays `planned` until the user merges; a branch already merged gets `done` on main too. `done`
   stands whatever the retro's outcome.
2. **Retro.** The skill launches the `kentra-rpir:spec-retro` workflow in the
   background, with the change's sessions from `sessions.sh list`, the planning
   log, the research folder and index, each merged milestone's diff range in
   its own repository, and what the registry step needs (the project id, the
   plugin version, `plugin.record`). When it finishes, the skill shows one
   line: findings recorded per scope, and any class that recurred after its
   fix shipped. It does not walk through actions or file issues; the user
   decides what to change later, with `improve` and `improve-plugin`. The
   report and `rpir/improvements/` are committed as `retro: <title>` on the
   integration branch, or on main once the branch is merged. A failed retro
   leaves the change `done` and commits nothing.
3. **Cleanup.** The first run removes every milestone worktree and branch. The
   integration worktree, its branch and `origin/rpir/<slug>` go once the
   branch is merged (`git branch --merged`, or `gh pr view --json state`
   reporting `MERGED` for a squash merge); until then the skill tells the user
   to merge and run complete again.

Complete on a `done` change only cleans up; any other status is refused. It
takes the change's claim at start and releases it after the retro's commit or
failure. In untracked mode nothing is committed.

### The `spec-retro` workflow

Grounded in the research on agent-session retros (sources at the end).

1. **Pre-pass** (`roles.prepass`).
   - Per implement session: every implementer of each milestone and every
     conformance agent, found flat in the session's `subagents/` folder, with
     counts of implementers, iterations, errors, test runs and writes outside
     `paths`, whether the milestone ended blocked, and a skeleton timeline.
   - Per planning session: the fresh tokens and time of the main session and of
     every agent (reviewers, research jobs, nested lookups and spike-reasoners,
     Workflow-tool runs), question rounds, and backward `status:` edits. The
     planning stage starts where the plan skill first loads; everything before it
     is counted on its own line, as work before the plan skill.
2. **Blind readers** (`roles.reader`), one per milestone and one for the planning
   sessions. None of them reads `impl-report.md`. A milestone reader gets the
   spec, the plan, the milestone's diff, its signals and skeleton, and its
   agents' transcripts, starting from the implementer's dispatch prompt and each
   resume message, where a wrong belief often starts. It writes a timeline and the **decisive points**: the earliest
   step where an agent acted on a wrong belief, working back from the first visible
   symptom. A milestone with troubled signals is read in full; a clean one is
   skimmed, checking that the orchestrator's check ran what the criteria say, because a
   passing run can still be a lucky pass. The planning reader reads the planning
   log, the spec and plan with their ledgers and writer gaps, and the research
   reports and index, looking for research sized wrong or repeated, premise rows
   that disagree with their reports, gaps the joint review missed, and edits
   without a diff review.
3. **Synthesis** (`roles.retro`). Merge the readers' findings and give each one a
   fault class:

   | Class | Meaning |
   |---|---|
   | `SPEC` | The spec was ambiguous or wrong |
   | `PLAN` | The plan was ambiguous, wrong, or could not be built as written (a missing file, directory, type, interface or pin) |
   | `SKILL` | A skill, agent definition or prompt was missing, wrong or harmful |
   | `PROCESS` | The process itself: a handoff, a verification step, the order of steps |
   | `ENV` | Tools, dependencies, sandbox, flaky infrastructure |
   | `MODEL` | The model failed with adequate context in front of it |

   For each one, describe how the action made sense to the agent at the time, given
   what was in its context. Ask how, not why: an LLM asked why will invent a tidy
   chain of causes. A finding that traces to a premise cites the report the
   premise's row links, and says whether the implementation bore its Conclusion
   out.
4. **Reconciliation** (`roles.retro`, a separate agent). Check every claim in
   `impl-report.md` against the blind findings: **confirmed**, **contradicted** or
   **unsupported**. A contradicted claim is itself a finding.
5. **Registry.** After `spec-retro.md` is written, label each finding `plugin` (a
   skill, agent, workflow, template or script of kentra-rpir) or `project`. Match it
   to an existing finding class in that scope's [registry](#improvements), or create
   a class, and record an occurrence. Plugin findings are recorded only when the
   user config's `plugin.record` is true. The workflow's result tells review how
   many findings went to each scope and which classes regressed.

Every workflow prompt opens by stating that the task below is the agent's only
job. Workflow agents receive the user's latest message relayed with their task,
and a small model may answer it instead of doing the task.

### `spec-retro.md`

1. **Header:** the change, tier, commits, the model per role, the plugin and skill
   versions, the sessions read.
2. **Outcome:** two or three sentences, taken from the orchestrator's check
   results and the conformance findings rather than the report.
3. **Planning cost:** one row per session, part and role, with agent count, fresh
   tokens and time. Work before the plan skill gets its own lines, apart from the
   plan stage, and is not planning cost. A Workflow-tool run shows the tool's own
   token count beside fresh tokens. Then question rounds, status resets, full and
   diff review counts, and research jobs by size.
4. **Research:** one row per report: kind, verdict and confidence, the source kinds
   it rests on, and whether the implementation bore it out.
5. **Implementation cost:** per milestone, implementers, iterations, fresh
   tokens and wall time; then the conformance agents' and the orchestrator's own
   fresh tokens and wall time.
6. **Self-report reconciliation:** a row per contradicted or unsupported claim,
   with its verdict and evidence, plus a count of the claims confirmed.
7. **Timeline:** planning, then per milestone, with decisive points marked.
8. **Findings:** id, fault class, decisive step with its reference, how it made
   sense at the time, severity.
9. **What went well:** what to keep, so that a fix does not undo it.
10. **Open questions:** what the evidence could not settle.

## Improvements

Retros make findings; two registries remember them across changes, and two skills
turn them into changes. The registries replace the per-change action list: a retro
no longer proposes actions, and nothing is lost when the user rejects an idea.

### The registries

| Registry | Holds | Lives in |
|---|---|---|
| Plugin | findings about kentra-rpir itself | `${XDG_DATA_HOME:-~/.local/share}/kentra-rpir/improvements/` |
| Project | findings about how this project works with the process | `rpir/improvements/` (tracked unless `track: false` or gitignored) |

Each holds one JSON file per **finding class**, plus a `state.json` with the times
of the last `improve` run and the last nudge. A class is one problem and its
proposed fix: `id` (a kebab-case slug, fixed at creation), `title`, `problem`,
`fix`, `complexity` (S, M or L), `scope`, `status` (`open`, `accepted`, `shipped`
or `regressed`), `shipped[]` (a version and date per release that carried the fix),
`occurrences[]` and `decisions[]`. An **occurrence** is one sighting of the class in
one change: the project id, change, finding id, the change's own date and plugin
version, a count, wall minutes, tokens, user interventions and severity. A re-run
retro replaces its change's earlier occurrences.

`scripts/improvements.mjs` (node) is the only writer. Its subcommands:
`record` (the retro's step; stdin is a JSON array), `list` (classes ranked, each
with its eligibility and the reason), `decide`, `ship`, `nudge`, and `import`.
`import --file <spec-retro.md or retro-backlog.md> --project-id <id>` seeds a
registry from an older retro report.

**Ranking.** Each occurrence weighs
`count × (1 + wallMinutes/30 + 2·userInterventions + severityWeight)`, with
severity 0, 2 or 6 for low, medium and high, and the weight halves every 60 days.
A class's **impact** is the sum; its **priority** is impact divided by its
complexity weight (S 1, M 3, L 8), and doubled when it is `regressed`. A class is
`regressed` when an occurrence comes from a plugin version later than the newest in
its `shipped[]`. The script computes this, so a ranking is reproducible.

**Eligibility.** A rejected class is not proposed again until the impact of the
occurrences since the last rejection reaches half its impact at that rejection, or
one of them is high severity. A rejection never closes a class; when it returns,
the proposal shows every earlier reason.

### `improve` and `improve-plugin`

`improve` works the project registry; `improve-plugin` works the plugin registry,
against the plugin source path (`plugin.source`) in the user config. Each:

1. stops with one line when node is missing (and `improve-plugin`, when
   `plugin.source` is not a git checkout);
2. lists the eligible classes and takes the top five, or says none is eligible;
3. shows each with its counts, accumulated wall minutes, tokens and interventions,
   impact, priority and complexity, `regressed` when set, every earlier rejection
   with its reason, and the occurrences since the last one;
4. records the user's decision per class: accept, reject with a reason, or defer
   (a proposal left undecided is deferred);
5. carries out the accepted ones. `improve` edits the project's own files
   (AGENTS.md, conventions, CI, `rpir/config.yaml`), runs the project's standard
   check and commits; its accepted classes stay `accepted`, since a project has no
   version. `improve-plugin` branches when the checkout is on its default branch,
   edits the skills, agents, workflows, scripts or templates, bumps the plugin's
   `version`, runs `sh tests/run.sh`, commits, and marks each class `shipped` with
   the new version. Pushing and releasing stay the user's call.

### The nudge

A SessionStart hook (`hooks/nudge.sh`, matcher `startup|resume`) runs
`improvements.mjs nudge` and prints at most one line per scope, asking the model to
relay it to the user. A scope nudges only when its last nudge was at least
`nudge.days` days ago (default 3) and it has at least `nudge.minFindings`
occurrences (default 5) recorded since its last `improve` run. The project nudge is
always on; the plugin nudge is on only when `plugin.nudge` is true in the user
config. Without node the hook prints nothing and never fails the session.

## The audit

An optional skill, named in config, and the default [self-review](#self-review)
reviewer. `audit: { skill: <skill name>, args: <text> }` goes in
`rpir/config.yaml`, which wins, or in the user config; unset means no audit.
`args` may use `{{worktree}}`, `{{base}}` and `{{head}}`, filled per repository.

Self-review launches it, one subagent per repository, from
`skills/self-review/reviewer-prompt.md`, and the subagent hands its findings
back as rows. Self-review settles them. `<repo>` in a reviewer's description is
the project id for a single-repository change; otherwise the cleaned `repo`
path with leading `../` dropped and `/` replaced by `-`; when two repositories
map to one name, `-2`, `-3` are appended in plan order. A subagent that cannot
invoke the skill (for example, because the skill disables model invocation)
hands back `not run: <reason>`.

## Session records

The planning stage keeps one trimmed, redacted log of its sessions in the change
folder; the implement, review and complete stages keep nothing in git, because the
retro reads those transcripts where Claude Code already keeps them.

### Finding sessions

Each stage skill writes `<session id> <stage>` to
`<change folder>/.local/sessions` when it starts; stages are `plan`, `implement`,
`review` and `complete`. `scripts/sessions.sh` is the one place that parses the sessions files and finds
transcripts: `sessions.sh list` lists every session registered to a change, with
its stage(s) and transcript path; `sessions.sh transcript` resolves a session id to
its transcript under Claude Code's project directory, falling back to a search when
the project slug does not match. A transcript that cannot be found is reported,
never fatal by itself. Subagent transcripts, nested ones included, sit flat in the
session's `subagents/` folder.

### The planning log

`<change folder>/planning-log.jsonl` is a trimmed, redacted copy of the planning
sessions, written for agents rather than humans by `scripts/planning-log.sh`. It
keeps user messages, assistant text, questions and answers, tool calls (one line
each) and compaction markers. It drops tool results, thinking, and every subagent
and workflow-agent transcript, whose results already live in the research reports
and the review hand-backs. Before each review the plan skill writes it to
`<change>/.local/reviewed/planning-log.jsonl` for the reviewer; on approval it
writes it into the change folder and commits it with the spec and plan.

**Trade-off, accepted:** full transcripts are not in git. Claude Code's transcript
cleanup (`cleanupPeriodDays`, 30 days by default) does not matter, because the retro
runs right after implement.

## The milestone graph pane

While `/kentra-rpir:implement` runs, a side pane draws the plan as a graph, one box
per milestone with its status, and a band above the prompt summarises the run. It
reads the change's `state.json` and `activity.json`, written by `rpir`, not
transcripts, so any session shows the same graph, also after the orchestrator
ended. A milestone's status is one of `waiting`, `ready`, `implementing`,
`implemented`, `failed`, `fixing`, `done`, `blocked` and `waiting-on-user`; a
started milestone's box shows its implementing and fixing times and its
iterations. The header and the band end with `· blocked` while the change is
blocked. The [README](../README.md#watching-an-implement-run) describes it.

## Plugin layout

```
.claude-plugin/plugin.json      # name, description, version
skills/
  plan/       SKILL.md  reviewer-prompt.md
  research/   SKILL.md
  implement/  SKILL.md  implementer-prompt.md  conformance-prompt.md
  self-review/  SKILL.md  reviewer-prompt.md
  review/     SKILL.md
  complete/   SKILL.md
  improve/    SKILL.md
  improve-plugin/  SKILL.md
agents/
  reviewer.md  lookup.md  spike.md  researcher.md  spike-reasoner.md
  implementer.md  conformance.md  retro.md
workflows/
  spec-retro.js
scripts/
  sessions.sh  redact.sh  planning-log.sh  commit-change.sh  research-queue.sh
  stage-start.sh  migrate-layout.sh  improvements.mjs
cli/                            # the rpir CLI, a Go module
  cmd/rpir/   change.go  milestone.go  agent.go  pass.go  …   # one file per command
  internal/                     # events, state, plan, tracker, hook, …
templates/
  spec.md  impl-report.md  spec-retro.md  config.yaml  user-config.yaml
hooks/
  hooks.json  nudge.sh          # the SessionStart nudge
  layout.ts  nav.ts  register.tsx  state.ts   # the milestone graph pane
docs/
  process.md                    # this document
  coding-principles.md          # what the implementer builds by and conformance grades
  tracker.md                    # the Backlog.md tracker
README.md
```

## Sources

Full research reports: [`references/agent-session-retro-research-2026-10.md`](https://github.com/kentra-io/harness/blob/main/references/agent-session-retro-research-2026-10.md) and [`references/rpi-rpir-research-2026-10.md`](https://github.com/kentra-io/harness/blob/main/references/rpi-rpir-research-2026-10.md). The retro method draws on:

- arXiv 2607.09510: failed CLI coding-agent trajectories, decisive-error timing.
- arXiv 2607.28802: attributing failures to the component to
  fix.
- arXiv 2605.29442: misalignment patterns in 20,574 coding-agent sessions,
  including inaccurate self-reporting.
- arXiv 2608.11888: skill-induced failures.
- AgentLens: lucky passes among passing trajectories.
- MAST: "Why Do Multi-Agent LLM Systems Fail?"
- Anthropic, "Demystifying evals for AI agents" (2026-01-09).
- Allspaw on "how" over "why"; Code for America on separating learning from
  remediation; Google SRE on blameless postmortems.
- HumanLayer ACE-FCA and QRSPI; Microsoft HVE Core `/rpi-review`; the agent-retro and
  mattpocock `retro` skills.

The process redesign behind the plan, implement and research design is
[`docs/changes/2026-11-05-process-redesign/spec.md`](changes/2026-11-05-process-redesign/spec.md),
with its research in that folder.
