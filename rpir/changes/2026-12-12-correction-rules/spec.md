---
title: Working principles from user corrections
type: feature            # feature | bug | chore
status: implementing       # draft | agreed | planned | implementing | in-review | done
tier: standard           # small | standard — proposed by the planning session, confirmed by the user
issue:
planningLog: planning-log.jsonl   # the trimmed planning session, written when the plan is approved
---

## Problem

Users correct kentra-rpir output for the same reasons again and again,
because the plugin's skills and agents never state the rules behind those
corrections. A read of 20 sessions run on kentra-rpir 0.6–0.7.2
(2026-11-09 to 2026-12-11) found about 190 corrections. They cluster into
rules that no skill or agent states, or that only one skill states. The
evidence report is local and gitignored, because it quotes private sessions:
`rpir/.local/feedback-rules/report.md`. Rule ids below (R1…) refer to it.

Separately, the implementation evaluation of 2026-12-13
(`evals/history/2026-12-13-state-cli-backlog/README.md`) found the
per-milestone verifier costly (+28% cost, +31 minutes on a three-milestone
plan) with no measurable gain in code quality. What it does catch, spec-wiring
gaps, one conformance pass at the end can catch.

## Goals

1. The plugin states the approved rules below as general working principles,
   in the skill or agent whose output they govern, or in a shared
   reference those load (requirement 26).
2. Each principle yields to the user's explicit direction, in the spec or in
   conversation. They are defaults, not hard constraints.

## Non-goals

- Project-specific conventions (tracker formats, wording rules of one
  organisation's requirement pages): they belong in that project's
  `CLAUDE.md`.
- Whether the spike's second read is still worth having once spikes write
  stricter conclusions: evaluated later, after requirement 17 ships.
- `handsoff` changes only the iteration limit, and blocks a milestone at
  that limit without asking. Every other case in implement's Decide or ask
  table still waits for the user, while milestones that do not depend on
  it keep running.
- Repository-specific strategy: a repo map built on init, test strategy,
  application architecture, docs layout. A later change, starting from
  [research/post-delivery-refactoring-review.md](../../research/post-delivery-refactoring-review.md).
- A consolidation agent of our own: post-delivery refactoring starts with
  Claude Code's `/simplify` and the audit already configured
  (ponytail-review), requirement 24.
- A fresh review before the user sees documents other than the spec and
  plan (`impl-report.md`, `spec-retro.md`, research reports, improve
  proposals).
- R2 (put logic in the layer that owns it), as a plugin rule: it is a
  repository rule, left to the later change above.
- Weaker candidates not approved: R21, R25, R27, R29, R30, R32.
- Registry findings rejected or deferred on 2026-12-13: asking about later
  majors of a versioned contract, checking a draft's release and convention
  facts, and native tests in the repo that ships native config (all
  repository-specific); criteria passing on a stand-in (deferred).
- Backward compatibility: nothing is kept for 0.8.x changes, transcripts,
  event logs or config keys; the user is the only user (2026-12-14).

## Premises

| # | Premise | Importance | Status | Evidence |
|---|---|---|---|---|
| P1 | At 0.8.4 no skill or agent states R4, R22, R23, R26, R28 or R31, nor R1 beyond keeping a behaviour baseline. R5, R6, R15 and R16 are stated in part. | normal | verified | agents/reviewer.md:147, skills/plan/SKILL.md:149 and :444, skills/improve-plugin/SKILL.md:68, agents/verifier.md:24, docs/process.md:236 @cdc3e23; the rest by grep of skills/, agents/, templates/ at cdc3e23, 2026-12-13 |
| P2 | Dropping the verifier reaches the `rpir` CLI: `milestone done` is accepted only from status `passed`, which only a verifier PASS sets. | critical | verified | cli/internal/run/run.go:80-89, cli/internal/state/state.go:334-335 @cdc3e23 |
| P3 | One Opus implementer per milestone, with no lead, builds to the lead design's quality. | critical | unverified | risk accepted by the user, 2026-12-14: assumed true, tested later only if results disappoint |
| P4 | One conformance pass at the end catches the spec-wiring gaps the per-milestone verifier caught. | critical | unverified | risk accepted by the user, 2026-12-14: proceed; conformance findings are fixed by a milestone of their own (requirement 20), and review rounds follow (requirement 24) |
| P5 | An implementer, itself a subagent, can dispatch and wait on its own subagents. | normal | verified | leads, themselves subagents, dispatch implementers today (`agents/lead.md:31` @cdc3e23); validated earlier, per the user, 2026-12-14 |
| P6 | A milestone inserted into `plan.yaml` during implement reaches `rpir` state and is scheduled like any other. | critical | verified | skills/implement/SKILL.md:166-167, cli/internal/plan/plan.go:117-118 and :142 @cdc3e23 |
| P7 | A self-review session can run `/simplify` through the Skill tool, without the user typing it. | normal | verified | Claude Code 2.1.346's skill list in this planning session, 2026-12-14, offers `simplify` to the Skill tool; the user tested the pass, 2026-12-14 |

## Requirements

Inventory of the principles to add. One line each; the wording comes later.

1. **Migrations keep behaviour (R1).** A migration or port keeps existing
   behaviour, interfaces, names, typing, log levels and dependencies, and its
   diff stays within what the migration needs. Fixing a pre-existing bug or
   renaming an identifier is raised as a question, never done silently.
   (The implement skill's plan adjustments, such as renaming a file the plan
   names, stay the orchestrator's call.)
2. **No speculative safety nets (R4).** Don't add guards, extra classes or
   beans, startup checks, CI checks or gates that the need does not require.
   Throw at the existing point and reuse what exists. Ask before adding a
   safety net.
3. **Plain words for internal labels (R5).** Any message to the user explains
   each internal label (requirement number, milestone or ticket code, coined
   term, environment name) in plain words the first time it appears.
   Generalises the rule the improve skills already have to plan, implement
   and review.
4. **The agent does the work it can (R6).** The agent runs the verification
   and operational steps it can run itself: e2e runs, cross-checks, config
   changes, and pushes or releases once the user has asked for them. `human:`
   criteria and hand-offs to the user are kept for judgement calls and for
   steps that need the user's secrets or authority. When a step is handed
   over, the agent says why it cannot do it. `human:` criteria are collected
   by the end review (requirement 20). improve-plugin pushes and releases once
   the user has asked for it, and never unasked.
5. **State recorded as it changes (R15).** The implement state file is
   updated in the same turn a milestone changes phase, through `rpir`. A
   milestone that merges nothing, such as one that opens merge requests, has
   a defined "done": its check passes and its hand-back names the external
   result (merge request URLs, for example); the orchestrator then marks it
   done. `docs/process.md` names `implement-state.json` only as the 0.7.x
   file, in its migration section.
6. **Clean delivered code (R23).** Delivered code, generated code included,
   has no unused imports, dead fields or needless test setup, and uses
   imports instead of fully qualified names.
7. **Domain naming, applied everywhere (R28).** Classes, fields and config
   keys are named after their domain meaning and owner, not generic or
   framework terms. A naming correction applies to every similar case in the
   change.
8. **Question format by complexity (R16).** Complex questions, or many at
   once, are asked in prose, grouped by topic, with the context each needs.
   Short, self-contained questions use Claude Code's question dialog, single
   or multi-select. Replaces "Prefer multiple choice" in plan step 2. When
   resuming, or referring back to earlier questions, restate the open ones in
   full. Prefer one recommended proposal, naming the choices it makes, over a
   long multi-part batch. The improve skills' rule to ask in plain text, not
   a dialog, follows the same format rule. Source: registry finding
   `question-batches-assume-the-user-still-has-earlier-context-in-view`.
9. **No silent failure (R26).** Don't swallow an exception or fall back to a
   default silently: throw. Where a requirement forbids throwing, log the
   error and comment why. When porting code that falls back silently, ask
   before keeping it.
10. **MR descriptions describe the change (R31).** Merge request descriptions
    describe the change functionally. Process notes, such as decisions made
    without review, go in the implementation report.
11. **No local-only setup in the diff (R22).** Local-only build or
    verification setup (a local artifact repository, a publish-to-local
    step, writes to the user's home caches) stays out of committed files
    and merge request branches, unless the spec asks for it. The end review
    checks the diff for it.
12. **Checks sized to the milestone.** Each milestone's check covers what
    the milestone does and changes: unit tests only, integration tests
    within one service without e2e, a link check, or whatever fits. The
    repository's full check runs at the end (requirement 20). This
    replaces the plan skill's "Use the repo's standard check" and the
    implement skill's definition of a milestone check as the standard one.
13. **A fresh review before the user agrees a document (R12).** The plan
    stage has a fresh reviewer review the spec draft before asking the user
    to agree it (step 6), and again after later edits, as it does after
    agreement. The plan gets the same pass before the user approves it.
14. **Every milestone updates its docs.** The milestone's implementer
    updates the docs its change makes stale, following the repository's
    docs conventions. Its hand-back says which docs it updated, or that none describe
    the change, and the end review checks it.
15. **Implementers wait without sleeping.** The implementer waits on a long
    build, a background job or an agent it dispatched with the Monitor
    recipe, never a foreground `sleep`, and keeps its turn going until the
    result arrives.
16. **No background work outlives the hand-back.** An agent stops or lets
    finish every Monitor and background job before its final hand-back. A
    wake after the hand-back does not demand a new report, and research
    index rows are not duplicated.
17. **Spike conclusions claim only what was tested.** Each claim in a spike's
    Conclusion is no broader than the experiment or source behind it, and
    the report marks what is untested or inferred. Source: 20 of 35 advisor
    reads found the conclusion held only in part, mostly through overclaiming.
    The change is to `spike.md`; the second read stays as it is.
18. **`advisor` is renamed `spike-reasoner`.** It only ever serves spikes. Its
    readers follow: `spike.md`, `retro.md`, `workflows/spec-retro.js` and its
    test fixtures, `skills/plan/SKILL.md`, `templates/spec-retro.md`,
    `docs/process.md` and the README. Retros no longer recognise
    `kentra-rpir:advisor`.
19. **Decide or ask, in every stage.** The user is asked only about meaningful
    decisions: intent, scope, non-goals, accepted risk, a trade-off they
    would notice in use, or a change to the spec. Everything else the agent
    decides itself and reports in one line each, in plain words, so the user
    can review and reverse it. The implement skill's "Decide or ask" table
    is the model; the plan stage follows it too:
    - the reviewer labels a finding a decision only by that test; mechanics
      with a sensible default are technical, with the default as the fix
      (today `reviewer.md` says "When unsure, label it a decision");
    - plan step 8 applies technical defaults itself and asks only the
      intent questions, with no finding, premise or spike ids left
      unexplained; the Red flags row that sends every decision to the user
      goes;
    - premise outcomes reach the user only when they change intent or the
      design;
    - the implement stage's own calls are reported the same way.
    Source: registry finding
    `review-decision-findings-reach-the-user-at-too-fine-a-level-of-detail`
    (plugin 0.8.0): a joint review handed the user six decisions, several of
    them implementation detail.
20. **No per-milestone verifiers; one verification at the end.**
    - **Gate per milestone:** the orchestrator runs the milestone's check in
      its worktree. A pass merges it; a failure marks the milestone
      `failed`, and resumes its implementer with the failing output, which
      marks it `fixing` (requirement 22).
    - **End verification:** once every milestone of the plan is merged,
      implement runs a conformance reviewer over the whole change. It grades
what the verifier graded per milestone: the repository's full check,
      every criterion (tests exist, assert what the criterion says and can
      fail), each milestone's `paths`, builds outside the check that consume
      changed files, intent against the spec (every requirement present,
      nothing beyond scope), each milestone's `rules`, and requirements 6,
      11, 14 and 26. It always runs, whatever the project config says. Its
      findings become one more milestone, built by a fresh implementer and
      gated by the orchestrator running the repository's full check. It
      exists only when conformance has findings; it is inserted into
      `plan.yaml`, one per repository with findings, with that repository
      and the slug `conformance-fixes` (one repository) or
      `conformance-fixes-<repo>`, depending on every other milestone; `rpir
      plan sync` refuses those slugs in an authored milestone, and is tracked and limited like any milestone
      (requirement 22). On resume it is resumed, never recreated, and
      conformance does not run again. Before merging it, the orchestrator
      checks each finding against its diff and records each in
      `impl-report.md` as fixed with its commit, or open. A
      failing full check or a criterion without evidence is fixed, never
      declined; a fix that would change the spec goes to the user. It lists `human:` criteria in
      `impl-report.md`, and the review stage shows them to the user; one the
      user rejects becomes a review correction. The evaluation's
      `evals/prompts/conformance.txt` is its starting point.
    - **What goes:** the verifier agent and prompt; implement step 4 and
      every verify round, cache and re-verification rule; `roles.verifier`,
      `cacheWindowMinutes` and `maxVerifyRounds` in the config template; the
      `verifying` and `passed` milestone states in the `rpir` CLI, its state
      types and the graph pane; verifier mentions in the impl-report
      template, `docs/process.md` and the README. Every reader of the
      verifier, the lead or the old ladder follows, including: the larger-fix
      paths of self-review and review (which build through "a fresh lead … a
      fresh verifier"), implement's Finish step for rejected `human:`
      criteria, the plan skill's `rules` and milestone wording, `retro.md`,
      `spec-retro.js` (new implementers have no lead parent), the spec-retro
      and impl-report templates, `plugin.json`'s description, the config
      template's comments, `tests/check-templates.sh` and the demo fixture.
    Source: the 2026-12-13 implementation evaluation, and the user's
    decision on 2026-12-13.
21. **One implementer per milestone; no lead.** The orchestrator dispatches
    one fresh implementer per milestone, with the milestone, the spec
    sections and rules it needs, and the worktree. The implementer owns the
    milestone end to end: reads the repo, makes the design calls inside the
    contract, builds, commits, runs the check, maps every criterion to its
    evidence, and hands back. `implementer.md` takes over what `lead.md`
    carries that still applies: decide or hand back, criterion-to-evidence
    mapping, the waiting recipe, the report format, staging discipline. The
    lead agent, its prompt, `roles.lead`, the brief format, per-piece
    review, `WAITING` relays and the lead's replacement message go. What
    stays: resuming the implementer on a failed check, and replacing an
    unreachable one with a fresh implementer told which commits the branch
    already has. `rpir agent add` takes `--role implementer`, no longer
    `lead` or `verifier`; an implementer's DONE or DONE_WITH_CONCERNS marks
    the milestone `implemented`, and `rpir milestone done` is accepted from
    `implemented` once the orchestrator's check passes. The graph pane drops
    lead and verify rounds.
22. **Two implementation modes with iteration limits.** An iteration is
    every resume of the milestone's implementer, for a failed check or for
    guidance; `rpir` state keeps the count. In `standard` mode a milestone
    gets at most 7 iterations, then the orchestrator asks the user: more
    iterations (another 7, then the user is asked again), guidance, or
    block the milestone. In `handsoff` mode it gets at most
    20, then the milestone is blocked, its dependents wait, the rest of the
    plan goes on, and the block is reported at the end. The mode is
    `standard` unless the project config sets `implement.mode: handsoff`.
    The user can switch one change's mode at any point, in planning or
    implementation, by saying so in prose; the session records it in the
    change's `rpir` state, and it holds for that change, resumes included.
    A switch applies the new limit to each milestone's count so far; a
    milestone already at or past it is handled at once as at the limit.
    Replaces `implement.maxAttempts`, the two-retries ladder
    and the Decide or ask row "a blocker still unresolved after two
    retries". The removed config keys are no longer read. stage-start stops
    (exit 3) on any `implement.mode` other than `standard` or `handsoff`.
23. **A run that leaves a milestone blocked ends `blocked`.** A milestone
    blocked at its iteration limit, in either mode (in `standard`, by the
    user's choice), counts; one blocked on an implementer's question waits
    for the user's answer and does not end the run. Once nothing else can
    run, implement writes `impl-report.md` with each blocked milestone, its
    iteration count and its last failure, skips the conformance pass and
    self-review, pushes nothing, and sets the change `blocked`. `blocked` is
    a new change status: `rpir` moves `implementing` to `blocked`, and
    `blocked` to `implementing` when the user resumes the change (each
    blocked milestone then starts a fresh iteration count), or to
    `cancelled`. The Backlog.md tracker shows it in a Blocked column with
    the `waiting:owner` label; the spec template, `docs/process.md`,
    `docs/tracker.md` and the graph pane list it. The status change is
    committed on the integration branch and never pushed.
24. **Self-review passes.** After conformance (requirement 20), self-review
    runs, in order:
    - one pass of Claude Code's `/simplify`, which reviews the change for
      reuse, simplification and abstraction level and applies its fixes;
    - up to `selfReview.rounds` (default 5) rounds of the configured
      reviewers (`selfReview.reviewers`; here the ponytail-review audit),
      each a fresh reviewer over the change as it stands, until a round
      returns nothing in any configured reviewer's top group: Must fix for
      ponytail-review, Critical where a reviewer has it, any finding for a
      reviewer without severities. Those findings are fixed. The
      orchestrator judges every other finding. One that contradicts the
      context (the spec, the plan, the conversation, the repository's
      docs) is declined outright. The rest are judged, not proven: is the
      finding valid, would fixing it make this diff better or the solution
      simpler, is it worth its complexity, would it add to the value of
      this change? Fixed or declined, each gets a one-line reason, recorded in
      `impl-report.md` as it is settled; on resume, the decisions list is
      rebuilt from the findings declined there. Every
      declined finding, with its reason, goes into the next round's prompt
      as already decided, not to be reported again without a new concrete
      case.
    Findings still open after the last round are listed in `impl-report.md`
    for the user's review. After the last round, self-review runs the
    repository's full check; a failure is fixed, never declined, before the
    change goes to review. Source: the 2026-12-13 evaluation and the user's
    decision on 2026-12-14; the decisions list from ponytail 5.4.0's
    `ponytail-task-to-pr` skill (`SKILL.md` section 4).
    Source for `/simplify`: the user's test of it, 2026-12-14.
25. **Rules per milestone.** When writing the plan, the plan stage finds
    the repository rules that apply to what each milestone changes
    (`.claude/rules` including path-scoped ones, skills, docs
    that set conventions) and lists them in the milestone's `rules` as
    references, never as copied text. Path-scoped rules are listed too,
    because they load only once the agent reads a matching file: the plan
    skill's `rules` bullet and the reviewer's P8 stop excluding them;
    `CLAUDE.md` and `AGENTS.md` stay out. The orchestrator passes them to the implementer, which still
    applies a rule it finds that the plan missed; the conformance reviewer
    grades against them. Source: a registry finding where a release
    milestone was designed three times without the CI rules being read.
26. **Coding principles in one file.** A short file in the plugin,
    `docs/coding-principles.md`, states the coding principles the
    implementer builds by and the conformance reviewer grades against; both
    load it, from the path the implement skill resolves under the plugin
    root and passes in the dispatch prompt. A project replaces it with its
    own `rpir/coding-principles.md` in the project root, beside
    `rpir/config.yaml` (for every repository of the change): when that file exists, the implement
    skill passes its path instead, and the plugin's file is not loaded
    (the user, 2026-12-14). Each principle is one or two lines and yields to the
    repository's own conventions. Inventory, wording later:
    - follow the repository's existing conventions over these defaults;
    - a method reads at one level of abstraction, at most two; this is a
      local relaxation of Composed Method and the stepdown rule, which say
      one;
    - extract detail into well-named private methods when a method mixes
      levels, nests deeply or grows long;
    - test what the change adds, each behaviour with a test that can fail,
      at the lowest level that proves it; no tests of trivial code or of
      the framework;
    - a refactoring keeps behaviour: the same tests pass before and after;
    - the code rules of this spec: requirements 2 (R4), 6 (R23), 7 (R28)
      and 9 (R26).
    Source: the research report and running kentra-rpir on live projects.
27. **Agent instructions follow `writing-for-agents`.** Every skill, agent,
    prompt and shared reference this change writes or edits, the coding
    principles included, is written following the `writing-for-agents`
    skill, as the repository's `CLAUDE.md` asks.
28. **Metrics per end pass.** The conformance pass, the `/simplify` pass
    and each review round record what they caught and what came of it:
    findings by group, how many were fixed, declined and left open, and the
    lines the fixes changed. Each pass is one `pass-recorded` event in
    `rpir`, with `pass` (`conformance`, `simplify` or `review`), `round`
    (review rounds, from 1), `repo`, the per-group counts and
    `linesChanged`; change, `pass`, `round` and `repo` identify it, and a
    pass rerun on resume replaces its earlier event. `linesChanged` counts
    that pass's own fix commits, so `/simplify`'s fixes are committed as one
    commit of their own. `/simplify` reports no severity groups: its found
    and fixed counts are the changes it applied. `impl-report.md` shows one
    row per event, per repository, so retros and evaluations can compare
    the passes across changes. Source: the user's request, 2026-12-14;
    conformance is measured too, as the data that would test P4.

## Layout

- New: `docs/coding-principles.md` (requirement 26).
- New: `agents/conformance.md`, run by implement after the last milestone;
  `implement.mode` and `selfReview.rounds` in `templates/config.yaml`;
  the `pass-recorded` event and its `rpir` command; a pass-metrics table in
  `templates/impl-report.md`; the `blocked` change
  status.
- Renamed: `agents/advisor.md` → `agents/spike-reasoner.md`.
- Deleted: `agents/lead.md`, `agents/verifier.md`,
  `skills/implement/lead-prompt.md`, `skills/implement/verifier-prompt.md`.

Otherwise the change reaches the plugin's skills, agents, templates
and docs, the `rpir` CLI (`cli/internal/run`, `cli/internal/state`,
`cli/cmd/rpir`), the graph pane (`hooks/`, `types/`) and the retro workflow.
New `rpir` commands: `milestone fail` (the orchestrator's check failed),
`agent resume --for check|guidance` (counts an iteration), `change mode`
and `pass record`. The plugin goes to 0.9.0, and stage-start requires
`rpir` 0.9.0 or later.

## Abstractions

- **Milestone status:** loses `verifying` and `passed`. A milestone whose
  check passes in the orchestrator's run is merged and `done`.
- **Implementer:** one per milestone, fresh at dispatch, resumed for each
  further iteration; replaces the lead.
- **Implementation mode:** `standard` (7 iterations) or `handsoff` (20).
- **Conformance reviewer:** run once by implement after the last
  milestone, graded against the spec, the plan and the coding principles
  (the project's `rpir/coding-principles.md` when it exists, else the
  plugin's `docs/coding-principles.md`), not the audit's general code quality. Reads
  `spec.md`, `plan.yaml` and each repository's base..head with each
  milestone's merge commit; runs once per repository; its findings make
  the fix milestone's contract.

## Design

- **Overridable defaults.** Every principle yields to the user's explicit
  direction, in the spec or in conversation.
- **The milestones write the wording.** The plan names what each
  principle must say and where it lives; the implementer writes the text
  following `writing-for-agents` (requirement 27), and the user reads it in
  the review stage. Not taken: drafting every principle's wording in the
  spec first (the text would be written twice).
- Where each principle lives (which skill, agent or shared reference) is
  settled in the plan. Requirement 26 places the code rules
  (requirements 2, 6, 7 and 9) in `docs/coding-principles.md`; requirement
  2 is also stated in the plan stage, for specs and plans.
- **At the handsoff limit, block and go on** rather than stop the run: the
  point of the mode is that the user is away. Not taken: stopping the whole
  run at the first exhausted milestone.
- **The planning log is masked before it is committed**: this repository
  is public, and the log names private projects and home paths. Project,
  client and change names, ticket keys and absolute paths are replaced as
  `CLAUDE.md` says.
- **End verification runs at the end of implement, and its fixes are a
  milestone**: the fix gets the same fresh implementer and orchestrator
  check as any other milestone, before self-review's quality passes. Not
  taken: a pass inside self-review (its fixes would skip the milestone
  gate); a `selfReview.reviewers` entry (a project list could drop it);
  folding conformance into the audit's prompt (mixes two jobs, bends a
  third-party skill). The coding principles (the plugin's, or the
  project's replacement) are kentra-rpir's rules,
  graded like a milestone's `rules`, so grading them is still conformance.
- **Conformance has no `roles` entry:** implement always dispatches
  `kentra-rpir:conformance`, whose model is set in its agent definition.
  Its finding groups, for requirement 28, are check, criterion, paths,
  build, intent, rules, principles, local setup and docs.
- **The retro recognises agents by their dispatch description**:
  `Implement M<n> <slug>` and `Conformance <repo>`.
- **A mode switch is recorded in `rpir` state**, not in the spec, so it
  can change mid-implementation without amending an approved spec.
  Planning's own hands-off session mode is separate: going hands-off in a
  planning session does not set the change's implementation mode unless
  the user says so.

## Open questions

<!-- writer-gaps: technical gaps the review found and fixed, one per line
req 22: a mode switch applies the new limit to each milestone's count so far
goal 1, Design, open question 2: placement now names requirement 26's file
req 24: full check after the last round; open question 1 matches the pass order
P3, P4: status unverified with the user's accepted risk; P6 added
joint review: evidence lines for P5-P7; req 22 more iterations; req 23 which blocks end a run; req 24 any reviewer; rpir minimum; one fix milestone per repository; old roles on a change with no implementer
req 24: the decisions list survives a resume; the source cites ponytail 5.4.0
req 23: a resumed blocked milestone starts a fresh iteration count
req 28: open findings counted; the pass-recorded event, its identity and source of lines
reqs 12, 20: the full check runs at the end; conformance once every milestone is merged; the fix milestone's identity and resume
compat removed per the user, 2026-12-14
-->
