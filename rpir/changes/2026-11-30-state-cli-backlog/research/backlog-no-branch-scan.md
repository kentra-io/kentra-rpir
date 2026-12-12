# Backlog.md 1.57.4: check_active_branches false makes board and task list read only the current checkout

## Conclusion

- **Answer:** With `check_active_branches: false`, the board and `task list` build their task set from the current checkout's task files only. They run no branch scan, so no branch can override a card. Sibling worktrees' task files are never loaded into the board or the task list. They are read only for new-ID allocation.
- **Verdict:** verified
- **Confidence:** high
- **Rests on:** source code (Backlog.md tag v1.57.4, package.json 1.57.4, resolves to commit 3f6349b)
- **Size:** plain fact, read from source; no experiments were needed.

The key is `check_active_branches` in `backlog/config.yml`. `parseConfig` maps it to `checkActiveBranches` by `readScalar().toLowerCase() === "true"`, so any value other than `true` reads as false. Absent means true. The tag v1.57.4 resolves to 3f6349b, not the 92be610 named in the task (not an ancestor of the tag). The code read is the tag's. One path is not gated by the flag but needs no branch scan: `task list` and the board call `queryTasks`, whose `includeCrossBranch: false` mode lists only the local filesystem. The web server defaults `crossBranch` to true, but it reaches `Core.loadTasks`, where the config flag gates the scan. The web server path was read only to that depth.

## References

- [source] MrLesk/Backlog.md, tag v1.57.4 — src/file-system/operations.ts:2491 — "case \"check_active_branches\": config.checkActiveBranches = readScalar().toLowerCase() === \"true\";"
- [source] same — src/core/backlog.ts:5334 (loadTasksWithStableBranchSnapshot) — "const shouldLoadBranches = config?.checkActiveBranches !== false && config?.filesystemOnly !== true;" and `branchTaskLoader.load(...)` runs only inside `if (shouldLoadBranches)`; otherwise `branchStateEntries` stays empty and the task set is `localTasks` from `this.listTasksWithMetadata` (current project root)
- [source] same — src/core/backlog.ts:1008 (computeActiveBranchSnapshot) — "if (!settings.checkActiveBranches || settings.filesystemOnly) { return { branchTips: [], ..." (no git branch listing)
- [source] same — src/core/task-loader.ts:264 chooseHydrationCandidates — consumes only the branch index built by BranchTaskLoader.load; that is the "later status wins" mechanism (strategy most_progressed) and is never called when the flag is false
- [source] same — src/core/backlog.ts:1393-1415 (queryTasks) — `includeCrossBranch === false` returns `filesystem.listTasks()` only; src/cli.ts:2932 interactive list loader uses that mode
- [source] same — src/core/backlog.ts:2016-2036, 2102 (loadTaskFileNameEntries, called from the ID-allocation function) — "Task files found by name in this project's tasks folder ... and, inside a Git repository, in the same folders of every other worktree"; the only caller is ID allocation, not board or list loading
- [source] same — src/core/duplicate-task-repair.ts:108 — "corpus.config?.checkActiveBranches === false) return [];" (repair also skips branches)
