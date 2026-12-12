# Backlog.md 1.57.4 (npm release) supports the commands the rpir adapter projects cards with

## Conclusion

- **Answer:** On the released npm package backlog.md@1.57.4 (`backlog --version` prints 1.57.4) every listed behaviour reproduces: `task create -s` with labels, `task edit -s`, `--acceptance-criteria` replace-all (a check follows an item whose text is unchanged, even when the item moves; it is lost when the text changes), `--check-ac`, `task list --json` with `acceptanceCriteriaCompleted`/`acceptanceCriteriaCount`, `BACKLOG_CWD`, and `init --integration-mode none` writing only `backlog/config.yml`. `Draft` is reserved: `task create -s Draft` always moves the task to `backlog/drafts/` as `DRAFT-n`; `task edit -s Draft` does the same when `Draft` is in the configured statuses and is rejected ("Invalid status") otherwise.
- **Verdict:** verified
- **Confidence:** high
- **Rests on:** experiments on the released package (backlog.md 1.57.4, npm, Node 24.11.1, macOS), re-run by the advisor. The earlier spike's local build of commit 92be610 is not used.
- **Size:** the premise was seven or eight separate behaviours, all settled by one script; two extra checks (7-status config, concurrent edits) were asked for and are reported below.

Caveats: (1) The custom list Backlog, Drafting, Agreed, Planned, Implementing, In review, Done with `check_active_branches: false` is accepted and works for create, edit and list filters. (2) Six parallel `task edit` on one task: 2 exited 0, 4 exited 1 with "RPIR-2 is being modified by another process; retry if appropriate." and "No changes were applied."; only the winners' items landed. It is one run of a race, so the number of winners varies and the adapter must retry on that message. (3) `init --defaults` without `--integration-mode none` also writes `AGENTS.md`; with `none` it writes only `config.yml` and installs no git hooks. `init` still warns about no git remote until `remote_operations: false`. (4) `--acceptance-criteria` cannot be combined with `--ac`, `--check-ac`, `--uncheck-ac`, `--remove-ac` ("Cannot combine ... No changes were applied."). (5) Difference from the earlier spike: `task edit -s Draft` there moved the task; here it is rejected when `Draft` is not in `statuses`. Advisor's read: the conclusion holds; it re-ran e1 with an identical diff after masking timestamps. It pointed out that e1 could not tell a check kept by text from one kept by position; e4 (check A, reorder to C, A, B) shows the check follows the text.

## References

- [experiment] `sh e1-main.sh` — exit 0 — "- [x] #1 M1 x: planned / - [ ] #2 M2 y: merged" after replace-all (M2 text changed, check lost); "\"acceptanceCriteriaCompleted\": 1, \"acceptanceCriteriaCount\": 3"; init file list "./backlog/config.yml ./README"; "Invalid status: Draft. Valid statuses are: Backlog, Drafting, ..."; `create -s Draft` wrote "backlog/drafts/draft-1 - D.md"; `BACKLOG_CWD=<repo> backlog task list --json` run from another directory returned the task.
- [experiment] `sh e2-draft-conc.sh` — exit 0 — "run 2 exit 0 / run 5 exit 0" and four "exit 1" with "Edit failed: RPIR-2 is being modified by another process; retry if appropriate."; no git hooks; plain `init --defaults` produced "./AGENTS.md".
- [experiment] `sh e3-draft-edit.sh` — exit 0 — with Draft in statuses, `task edit RPIR-2 -s Draft` produced "backlog/drafts/draft-2 - C.md", "Task DRAFT-2 - C".
- [experiment] `sh e4-reorder.sh` — exit 0 — after reorder: "- [ ] #1 C / - [x] #2 A / - [ ] #3 B".
- [experiment] Advisor re-run of `bash e1-main.sh` — matches e1-main.out after masking timestamps; package.json version 1.57.4.
- [earlier report] backlogmd-rpir-spike.md (local build 92be610) — Q1, 6, 8, 9 — compared, same results except the Draft edit case.
