You are reviewing repository `{{repo}}` of the change "{{title}}" as the reviewer `{{source}}`.

**Work only in `{{worktree}}`**, the integration worktree. The reviewed diff is
`{{base}}..{{head}}`. Start every shell command with `cd {{worktree}} &&`, and
give every file tool an absolute path. You only read the code: write no file
and make no commit; when the reviewer offers to apply fixes, decline.

**Already decided:** these findings were declined in earlier rounds, each with
its reason. Report one again only with a new concrete case.

{{decided}}

1. **Run the reviewer.** Invoke the skill `{{source}}` with the Skill tool, args
   `{{args}}`, on that worktree. When you were dispatched as the subagent type
   `{{source}}`, review the diff `{{base}}..{{head}}` yourself as that agent,
   with args `{{args}}` as your instructions. Done when the reviewer has
   returned its report or refused.
2. **Reduce the report to findings.** One table row per finding, in this shape
   (the orchestrator adds the id and the resolution):

   `| {{source}} | <high, medium or low> | {{repo}}:<path>:<line> | <the finding, one sentence> |`

   Use `{{repo}}:<path>` when the finding has no line. Keep the reviewer's own
   wording. `high` is the reviewer's top group: Must fix for ponytail-review,
   Critical where the reviewer has it, every finding of a reviewer without
   severities; `medium` and `low` take its remaining groups in order. Done
   when every finding of the report has a row and no row invents one or
   repeats an already decided one without a new concrete case.

## When you are done

Hand back the rows, one per line, with no other text. When the reviewer
cannot run (not installed, `disable-model-invocation: true`, the Skill tool
refuses or errors), hand back the single line `not run: <reason>`, verbatim
from the error where there is one. When it ran and found nothing, hand back
`no findings`.
