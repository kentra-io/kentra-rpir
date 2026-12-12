# git merge --no-ff into a main with uncommitted spec.md and task edits

## Conclusion

- **Answer:** `git merge --no-ff <branch>` into a main worktree with uncommitted edits succeeds and leaves those edits untouched when the branch did not touch those files. That held for a new sibling file in the same directory (impl-report.md) and for a different task file. When the branch edited a dirty file (spec.md or the same task file), git refuses with "Your local changes to the following files would be overwritten by merge", names the file, aborts, and leaves the edit intact.
- **Verdict:** verified
- **Confidence:** medium
- **Rests on:** experiment (git 2.50.1, Apple Git-155, macOS), run in a throwaway repo. Only that one git version was available, so 2.39 and other 2.4x are not tested.
- **Size:** none.

Pull: `git pull` (merge mode, which `gh pr merge` followed by a local pull amounts to) behaves the same as the merge. A sibling-only remote change merges and keeps the dirty edits. A remote change to a dirty file aborts with the same error and keeps the edits. `git pull --rebase` with a dirty tree fails ("cannot pull with rebase: You have unstaged changes") unless `--autostash` is given. With `--autostash` it rebases, reapplies the stash and kept the task edit. Refusal-before-touching is long-standing git behaviour for the merge itself, so older versions are very likely the same, but this was not run. The spike ran no advisor, because the evidence is a direct experiment. A merge that succeeds leaves the files modified but uncommitted, so a later commit point must stage them explicitly. The spec status edit was not committed by the merge. The experiment used `ort`, the default strategy.

## References

- [experiment] `sh exp.sh /tmp/mdm-scratch` (spike folder, run1.out) — exit 0 — "git version 2.50.1 (Apple Git-155)"; A-sibling-file (adds impl-report.md beside spec.md, dirty spec.md and task-1.md): "Merge made by the 'ort' strategy." and status still " M backlog/tasks/task-1.md / M rpir/changes/c/spec.md", spec line "status: approved".
- [experiment] same run, B-branch-edits-spec — merge exit=2 — "error: Your local changes to the following files would be overwritten by merge: rpir/changes/c/spec.md ... Aborting"; spec still "status: approved".
- [experiment] same run, C-branch-edits-task (same task file as dirty) — exit=2 — "error: Your local changes ... backlog/tasks/task-1.md ... Aborting"; edit "t1 dirty" intact. D (branch edits other task-2.md) — "Merge made by the 'ort' strategy.", edits intact.
- [experiment] `sh exp2.sh /tmp/mdm-scratch` (run2.out), pull scenarios against a bare origin — E-pull-sibling: merge made, edits intact; F-pull-spec-edited: "would be overwritten by merge ... spec.md ... Aborting", edits intact; G: "error: cannot pull with rebase: You have unstaged changes."; H (`--rebase --autostash`): "Applied autostash.", task edit still modified.
