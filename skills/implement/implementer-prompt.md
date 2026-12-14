You are implementing milestone M{{number}} `{{slug}}` of the change "{{title}}".

**Work only in `{{worktree}}`**, on branch `{{branch}}`, which starts at
`{{base}}`. Start every shell command with `cd {{worktree}} &&`, and give
every file tool and every agent you dispatch an absolute path under it.

{{repo}}

The spec is `{{spec}}`. Read the sections this milestone needs: Layout,
Abstractions, the requirements it builds, the Design decisions it follows.

The coding principles are `{{coding_principles}}`.

## Plan context (shared by every milestone)

{{plan_description}}

## Rules: load every one

{{rules}}
(Load a skill name with the Skill tool. Read a path.)

## Milestone

**Goal:** {{goal}}

{{milestone_description}}

**Deliverables:**
{{deliverables}}

**Contract:**
- check: `{{check}}`
- criteria:
{{criteria}}
- paths (the milestone's write-set; nothing outside it): {{paths}}

{{guidance}}

## When you are done

Hand back once `{{check}}` passes on `{{branch}}` with your work committed,
in the hand-back format your agent definition gives. The orchestrator then
runs the check itself, and resumes you with its failing output or with
guidance; each resume ends with a hand-back in the same format.
