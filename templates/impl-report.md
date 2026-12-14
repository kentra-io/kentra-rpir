# Implementation report — <title>

- **Change:** rpir/changes/<folder> · **Tier:** small · standard
- **Branch:** rpir/<slug> (one per repository: `<repo>: rpir/<slug>`) · **Pull request:** <url or "none">
- **Orchestrator session:** <session id> · **Models:** orchestrator <model>, implementer <model>, conformance <model>
- **Plugin:** kentra-rpir <version> · **Claude Code:** <version> · **maxParallel:** <n>

## Repositories

One row per repository; a single-repository change has one row. Copy them from
the state file's `repos`: review reads them here after the state file is gone.

| Repository (`repo`) | Path (absolute) | Integration worktree | Branch | Base (sha the branch was cut from) |
|---|---|---|---|---|
| <repo, or `.`> | <abs> | <abs> | <branchPrefix><slug> | <sha> |

## Merge order

Only for a plan that spans several repositories; omit it for one. List the
repositories in the order their pull requests merge: a repository whose
milestones others depend on merges first; repositories with dependency edges
both ways merge together, named as such.

## Milestones

One table per repository under a `### <repo>` heading; a single-repository
report keeps one table and no heading.

### <repo>

| # | Slug | Outcome | Iterations | Merge commit |
|---|---|---|---|---|
| 1 | <slug> | merged · blocked · dropped | <n> | <sha> |

Iterations: the milestone's `iterations` from `rpir show --json`; each resume
of its implementer, for a failed check or for guidance, counts one.

#### M<n> <slug>

- **Check failures:** <the first failing line of each failed check, one line each — or "none">
- **Concerns (DONE_WITH_CONCERNS):** <the implementer's CONCERNS line, verbatim, and how each was settled — or "none">
- **Questions and blockers:** <each QUESTION or BLOCKER line of the implementer's hand-backs, verbatim, and the answer or outcome — or "none">
- **Implementer decisions:** <the DECISIONS lines of the implementer's hand-backs — or "none">
- **Implementer replaced:** <when and why a fresh implementer took over — or "none">
- **Observed, not fixed:** <the implementer's final OBSERVED line, verbatim — or "none">
- **External results:** <the hand-back's EXTERNAL line: merge request URLs or other results outside the branch — or "none">

## Plan adjustments

| Milestone | Change | Reason | Commit |
|---|---|---|---|

In untracked mode there are no commits: record each adjustment as a diff
against `<change>/.local/reviewed/plan.yaml`.

## Decisions the orchestrator made

The orchestrator's own calls, one line each, in plain words.

## Decisions the user made

| Question | Decision |
|---|---|

## Merge conflicts resolved

| Milestones | Files | Resolution |
|---|---|---|

## Blocked

Only in a run that ends `blocked`; omit it otherwise. One row per blocked
milestone.

| milestone | iterations | last failure |
|---|---|---|
| M<n> <slug> | <n> | <the first failing line of its last check, or its BLOCKER line> |

## Conformance

One row per conformance finding, from each repository's FINDINGS lines, with
how it was settled. A conformance pass with no findings holds the single line
`No findings.`

| id | group | location | text | resolution |
|---|---|---|---|---|
| C1 | check · criterion · paths · build · intent · rules · principles · local-setup · docs | <repo>:<path>:<line> | <finding> | fixed <sha> · open |

## Human criteria

One row per `human:` criterion from the conformance HUMAN lines; review fills
in the user's answer.

| milestone | criterion | the user's answer |
|---|---|---|
| M<n> <slug> | <criterion name> | <answer> |

## Pass metrics

One row per `pass-recorded` event, from the `passes` of `rpir show --json`.
Round is 0 except for review passes, which count from 1.

| pass | round | repo | found by group | fixed | declined | open | lines changed |
|---|---|---|---|---|---|---|---|
| conformance · simplify · review | <n> | <repo> | <group: n, …> | <n> | <n> | <n> | <n> |

## Self-review

Written by the self-review stage: one row per finding of each reviewer, with
how it was settled. A self-review whose `/simplify` pass could not run
starts with the line `Simplify not run: <reason>.`; one that ran no reviewer
holds the single line `No reviewer ran: <reason>.`

| id | source | severity | location | text | resolution |
|---|---|---|---|---|---|
| S1 | <reviewer skill or agent> | high · medium · low | <repo>:<path>:<line> | <finding> | fixed <sha>: <reason> · declined: <reason> · open |

## Review

Written by the review stage: one row per correction the user asks for.

| id | source | severity | location | text | resolution |
|---|---|---|---|---|---|
