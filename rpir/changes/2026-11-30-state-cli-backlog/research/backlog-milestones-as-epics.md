# Backlog.md 1.57.4 milestones as rpir epics

## Conclusion

- **Answer:** Yes. A milestone is a file `backlog/milestones/m-N - slug.md` (`id`, `title`), created by `backlog milestone add`. `task create -m` and `task edit -m` (title or id) store the id `m-N` in the task's `milestone:` frontmatter, `task list --json` returns it as `"milestone"`, and a hand-written task file carries it to another checkout through git. The adapter must write the id and commit the milestone file first.
- **Verdict:** verified
- **Confidence:** high
- **Rests on:** source code (v1.57.4, 3f6349b), experiments (backlog.md 1.57.4 npm, macOS arm64, 2026-12-12)
- **Size:** the premise is several: create, assign, JSON read-back, web/list grouping, cross-checkout carry, links.

Details the adapter needs:
- `task list --json` returns the raw stored value: the id after a CLI assignment, but the title if a file was hand-written with a title. Compare against ids only, so write `m-N`, never the title.
- Rename keeps the id (`m-0`), renames the file, and rewrites title-valued tasks to the id; id-valued tasks stay valid. The "Updated N local tasks" count includes tasks that needed no rewrite.
- A task naming an undefined milestone (`-m Ghost`, or a title no file defines) is accepted, stored verbatim and listed in JSON with no error. `milestone list` shows it as an implicit milestone `Ghost: Ghost`, and `task list -m Ghost` filters it. A title does not link across checkouts when the milestone file there has another title (an uncommitted or unpulled rename leaves an orphan).
- `references` accepts `../other-repo/rpir/changes/x/spec.md` verbatim (no resolution or existence check) and appears in `task list --json` as `references`. `documentation` (`--doc`) is stored in the file and shown by `task view`, but is absent from `task list --json`. Use `--ref` for the change-folder link.
- `backlog board --milestones` (TUI) and the web Milestones page group by it; the web `/api/milestones` returns defined milestones only, and per the source the web buckets also include task-only values. No browser rendering was run: the web grouping rests on source (`src/core/milestones.ts` `buildMilestoneBuckets`, `collectMilestoneIds`), the CLI behaviour on experiments.
- Advisor (opus) re-ran the decisive steps and agreed on the core. It found e3's clone step flawed (cloned before the rename was committed, so it showed an orphan, not a link). e5 repeats it with a committed rename: written with `m-0`, the clone resolves it. It also stressed the id-only rule above.

## References

- [source] MrLesk/Backlog.md, tag v1.57.4 (3f6349b) — src/core/milestones.ts `buildMilestoneBuckets` — "const allMilestoneIds = collectMilestoneIds(normalizedTasks, filteredMilestones);"
- [source] MrLesk/Backlog.md, v1.57.4 — src/markdown/parser.ts:115 — "milestone: frontmatter.milestone ? String(frontmatter.milestone) : undefined,"
- [experiment] `sh e1.sh` — exit 0 — "Created milestone \"Epic One\" (m-0)."; task file has `milestone: m-0` and `references: - ../other-repo/rpir/changes/x/spec.md`; JSON `"milestone": "Ghost"` for the undefined one; `task list -m 'Epic One'` lists TASK-1, 2, 4
- [experiment] `sh e3.sh` — exit 0 — "Renamed milestone \"Epic One\" (m-0) → \"Epic Uno\" (m-0). Updated 3 local tasks"; files keep `milestone: m-0`
- [experiment] `sh e4.sh` — exit 0 — `/api/milestones` returns only `m-0` "Epic Uno"; `/api/tasks` has one "Ghost" and three "m-0"; server bound to 127.0.0.1:6499 and killed
- [experiment] `sh e5.sh` — exit 0 — output in e5.out (clone after committed rename)
- Experiment files and outputs: .local/spikes/backlog-milestones-as-epics/e1..e5 (.sh, .out)
