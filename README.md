# kentra-rpir

A Claude Code plugin that runs one change (a feature, a bug or a chore) from
idea to merged code, in four stages:

| Stage | Skill | You | It writes |
|---|---|---|---|
| **plan** | `/kentra-rpir:plan` | answer questions, agree the spec, approve the plan | `spec.md`, `plan.yaml`, research reports |
| **implement** | `/kentra-rpir:implement`, ending in self-review | settle what the orchestrator asks, check the `human:` criteria | code, `impl-report.md` with the self-review findings |
| **review** | `/kentra-rpir:review` | review the code | your corrections as `R` findings in `impl-report.md` |
| **complete** | `/kentra-rpir:complete` | merge, then run it again | `spec-retro.md`, findings in the registries |

`/kentra-rpir:research` runs the research pool on its own, outside a change.
`/kentra-rpir:improve` and `/kentra-rpir:improve-plugin` turn the findings that
retros recorded into changes to your project and to the plugin.

It is RPI (Research → Plan → Implement) with an explicit Review stage, for a solo
founder:

- **Files are the handoff.** Each stage reads the previous stage's files, not
  its conversation.
- **One session plans.** It asks the questions, settles the layout and the main
  abstractions with you, writes the spec, and then writes a coarse plan: usually
  3 to 8 milestones, each with its scope, interfaces, criteria and check, and no code.
- **Research in the background.** Premises go to a session research pool while
  the conversation goes on: a lookup for a fact, a spike for a premise, a
  researcher for a survey. Each job writes a report, Conclusion first, and a row
  in a project-wide index that is checked before anything is researched again.
- **Two tiers.** `small`: the spec alone, built as one milestone. `standard`:
  spec and plan, built milestone by milestone.
- **One independent check per judgement.** One fresh reviewer reads spec and
  plan together before you approve, and a diff review follows each edit of
  substance. A spike-reasoner checks a spike's conclusion on a critical premise.
- **One implementer per milestone.** Milestones from the plan's DAG run in
  parallel git worktrees. An Opus implementer builds each milestone end to end,
  the orchestrator runs the milestone's check before it merges, and one
  conformance pass per repository grades the whole change at the end. The
  implementation mode sets how many iterations a milestone gets: `standard`
  asks you after 7, `handsoff` blocks the milestone after 20 and goes on.
- **The process records itself.** The planning sessions are kept as a trimmed,
  redacted log in the change folder; the retro reads every session's transcript,
  not the agents' account of their work.

Everything for one change lives in `rpir/changes/<date>-<slug>/`, and every
other kentra-rpir file of a project lives under the same `rpir/` folder. A plan
can span several repositories. See [`docs/process.md`](docs/process.md) for the
whole process.

## Install

```
/plugin marketplace add kentra-io/kentra-agentic-plugins
/plugin install kentra-rpir@kentra-agentic-plugins
brew install kentra-io/tap/milestoned-plan-dag
brew install kentra-io/tap/rpir
```

Needs `milestoned-plan-dag` 0.5.0 or later (`brew upgrade
kentra-io/tap/milestoned-plan-dag`) and `jq` 1.6 or later. `node` 18 or later is
optional: without it the findings are not recorded, and the nudge and the
`improve` skills do nothing.

The stages need the `rpir` CLI 0.9.0 or later on PATH (`brew install
kentra-io/tap/rpir`, `brew upgrade kentra-io/tap/rpir`); a stage stops with the
install line otherwise. `rpir` writes all of a change's state.

Optional: [`adr-sourced-constitution`](https://github.com/kentra-io/adr-sourced-constitution)
for a project constitution that the plan stage and its reviewer read.

**Projects on the old layout.** A project without `rpir/config.yaml`
is on the layout of kentra-rpir 0.6.x and earlier. Every stage stops on it and names `scripts/migrate-layout.sh`,
which moves the files into `rpir/`. Run it by hand, review `git status`, and
commit.

**Changes started on 0.5.x.** A spec with `tier: full` or `tier: light` belongs
to a change started on kentra-rpir 0.5.x. Finish it on 0.5.x: this version's
stages stop on it and do not migrate it.

## Usage

1. `/kentra-rpir:plan` with the idea, bug or chore. Answer the questions, confirm
   the tier, agree the spec, and approve the plan. The stage commits the change
   folder, the first of the commits `rpir` makes at stage boundaries.
2. `/kentra-rpir:implement` builds it on an integration branch in
   `.worktrees/<slug>/`, pushes it, and opens a pull request when the remote is GitHub and gh is
   authenticated. It runs self-review on the result and ends ready for review.
3. `/kentra-rpir:review` is your code review: it presents the change and the
   self-review findings, fixes what you ask for and records each correction.
4. `/kentra-rpir:complete` marks the change done, runs the retro, which records
   its findings in the registries, and removes the milestone worktrees. Run it
   again after merging to remove the integration branch.
5. `/kentra-rpir:improve` ranks the findings recorded in the project, proposes
   the top five, and carries out the ones you accept.
   `/kentra-rpir:improve-plugin` does the same for kentra-rpir itself.

Each stage ends with one line naming the next. A SessionStart nudge reminds you
to run `improve` when enough findings have piled up.

## Configure

**Project.** The first stage run in a project writes `rpir/config.yaml` with a
stable `project:` id (the directory name). The first `/kentra-rpir:plan` also asks
three questions: the issue tracker, whether to read a constitution, and whether
`rpir/` is committed (`track`, default yes; `track: false` gitignores all of
`rpir/` and every stage then works untracked). Missing keys take the defaults in
[`templates/config.yaml`](templates/config.yaml): the agent and model per role,
the question batch size, the research pool's limits, the standalone switch, the
implementation mode (`implement.mode`), the number of milestones in progress at
once, the worktree location, the self-review rounds (`selfReview.rounds`) and
reviewers, and the `audit`. [`docs/process.md`](docs/process.md#rpirconfigyaml)
explains every key.

**Coding principles.** The implementer builds by, and the conformance agent
grades against, the plugin's [`docs/coding-principles.md`](docs/coding-principles.md).
A project's own `rpir/coding-principles.md`, beside `rpir/config.yaml`, replaces
it for every repository of the change.

**User.** The first stage run on a machine asks five questions in one message and
writes `${XDG_CONFIG_HOME:-~/.config}/kentra-rpir/config.yaml` from
[`templates/user-config.yaml`](templates/user-config.yaml): record plugin
findings from retros (default yes), nudge about them at session start (default
no), the path of the plugin source (asked only when the nudge is on), a
default audit skill (default none), and this machine's label for change claims
(such as `factory-1`, never a hostname or username). [`docs/process.md`](docs/process.md#the-user-config)
describes the keys.

**Audit.** Set `audit: { skill: ponytail:ponytail-audit, args: "" }` in
`rpir/config.yaml` or the user config, and self-review runs that skill on each
repository when `/kentra-rpir:implement` finishes, after a `/simplify` pass, for
up to `selfReview.rounds` rounds: it is the default entry of
`selfReview.reviewers`. List more reviewers, each `{ skill | agent, args }`, under
`selfReview.reviewers` in `rpir/config.yaml`. Self-review fixes or declines
each finding and records it in `impl-report.md`.

## Watching an implement run

While `/kentra-rpir:implement` runs, a side pane draws the plan as a
graph. A small-tier change has a one-milestone plan, so it shows as one
milestone.

- **One box per milestone**, in dependency order, with lanes in a
  gutter on the left that run from each milestone down to the
  milestones that depend on it. A box that the pane is too narrow to
  draw every lane for says `+N edges` in its header, and every box
  lists its dependencies as `needs M<a>, M<b>`.
- **Each box** shows `M<n> <slug>`, the goal (after the repository
  in a multi-repository plan), the status, and once the milestone has
  started `impl <time> · fix <time> · iterations <n>`: the
  implementer's time implementing and fixing, and how many times it
  was resumed. A done box adds `wall <time>`, and a box whose
  implementer is running shows the tool call it is making right now.
  The status is one of waiting, ready, implementing, implemented,
  failed, fixing, done, blocked or waiting on user. `implementing`
  and `fixing` mean the implementer is running, and only then do the
  times count. Two statuses mean the milestone waits for the
  orchestrator, and the box says what for:
  `implemented · awaiting check` and `failed · awaiting fix`.
  `blocked` means the milestone reached its iteration limit or its
  implementer handed back `BLOCKED` or `NEEDS_CONTEXT`; `waiting on
  user` is a manual milestone that waits for you.
- **Colours.** Implementing, fixing and implemented boxes are light
  blue, done boxes are green, waiting boxes (not yet ready) are grey,
  ready boxes take the theme's default text colour, failed and
  waiting-on-user boxes are orange (the theme's warning colour) and a
  blocked box is red.
- **The pane header** shows the change's title, a count per status
  and the run's elapsed time. When no subagent is running it shows
  the time up to the last agent's end followed by `· idle`, and once
  every milestone is done it ends `· done` instead. While the change
  is blocked, it ends `· blocked`.

While a run is tracked, a one-line band above the prompt summarises
it: the done count, then each milestone that is implementing or
fixing, or that waits for the orchestrator or for you, with its
status, then `· idle` when no milestone is implementing or fixing,
and `· blocked` while the change is blocked (for example
`rpir: 1 done · M2 fixing · M3 implemented`,
`rpir: 1 done · M2 implemented · idle`, or
`rpir: 2 done · M3 blocked · idle · blocked`). You can follow the
run there in a terminal too narrow for the pane.

**Opening and closing.** The pane opens by itself on the first
milestone dispatch when Claude Code runs in the fullscreen terminal
layout at 144 columns or wider. Narrower, it waits and the band keeps
the summary. `/rpir-graph` toggles the pane at any time; asked for,
it docks from 110 columns. Closing the pane does not stop tracking:
reopen it and it shows the current state.

**Trying it.** `sh tests/demo/run-demo.sh` from this checkout builds
a throwaway git repository with a four-milestone diamond plan (M1,
then M2 and M3 in parallel, then M4, each sleeping 30 seconds and
writing one dummy file), Haiku implementers, and a bare `origin` beside it, in a new temporary
directory (or in `<dir>` with `sh tests/demo/run-demo.sh <dir>`; the
repository goes in `<dir>/project`). It then starts
`/kentra-rpir:implement` there with this checkout's plugin
(`claude --plugin-dir`), so the pane runs this branch's code. Run it
in the fullscreen layout at 144 columns or wider and answer the
skill's confirmation prompt: the boxes move through implementing,
implemented and done, and the header ends
`· done`. `--print-only` builds the repository and prints its path
and the command without starting Claude Code. The run spends model
tokens.

**Keys in the pane.** Up and Down select the previous or next box,
Enter opens the transcript of the selected milestone's implementer
(the running one, or else the most recent one), and `ctrl+x x` closes the
pane. PageUp, PageDown, Home, End and the mouse wheel scroll.

**Optional hotkey.** A plugin cannot add a chord of its own, so the
band's `graph` button borrows the engine action `app:toggleDiffPreSession`.
Bind a chord to it in `~/.claude/keybindings.json`, and that chord
toggles the pane from the prompt while a run is tracked:

```json
{
  "bindings": [
    {
      "context": "Global",
      "bindings": { "ctrl+x g": "app:toggleDiffPreSession" }
    }
  ]
}
```

If the file already exists, add the block to its `bindings` array.
`ctrl+x g` is a suggestion; any free chord works. While the diff panel is
open, the engine handles `app:toggleDiffPreSession` itself, and the chord does
that instead of toggling the pane.

**Requirements and limits.** The pane needs Claude Code 2.1.287 or
later. On older versions the rest of the plugin should work as
before, without the pane. The pane reads the change's `state.json`
and `activity.json`, written by `rpir`, so any session, also after the
orchestrator ended, shows the same graph. It shows nothing for a `state.json` whose `schema` it does not know.

## History

This repository was `spec-lifecycle`: a gated, OpenSpec-format lifecycle with a
Go CLI. Its last release is v0.2.0; the history is in git.

## License

MIT
