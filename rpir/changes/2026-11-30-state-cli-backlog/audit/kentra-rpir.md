# Audit: ponytail:ponytail-review on kentra-rpir

Range: 95d22398487c387c47c9badb8c64daba2b8ec14d..8f9bd65f4e8b309808a4d8a0254be91c08353571 in /path/to/project/kentra-rpir/.worktrees/2026-11-30-state-cli-backlog

What this change does: It adds `rpir`, a Go CLI that becomes the only writer of a change's state. The CLI keeps an append-only event log per change, derives `state.json` from it, takes claims through refs on the remote, and mirrors each change onto a Backlog.md task. The plugin's skills, scripts and pane now go through `rpir`. The TypeScript plan, tracker and transcript parsing and the vendored js-yaml are deleted.

Assumed load: one user, or a few factory machines sharing one remote. Each project has tens of changes, and every stage start runs `rpir list`. A few subagents run in parallel, and each one fires the hooks.

**Must fix**

1. **Read-only commands rewrite every Backlog.md task** (`cli/cmd/rpir/import.go:L35-53,L126`, `cli/internal/state/state.go:L385-413`, `cli/cmd/rpir/main.go:L40`, `scripts/stage-start.sh:L102`)
   - **What this is:** `c.load` ends in `rebuild`, which always calls `state.Write`. `state.Write` always runs the `AfterWrite` hook, and that hook runs `tracker.Project`. `rpir list` calls `load` for every change, and `stage-start.sh` runs `rpir list` at the start of every stage.
   - **Problem:** Every `rpir list` or `rpir show` runs `backlog task edit` (plus `task list --json` for done imports) on every change that has an issue, including done and cancelled ones. A stub `backlog` confirmed it: two `rpir list` runs on one done change made two `task list --json` calls and two `task edit TASK-1 -s Done -l tier:standard -a ` calls. With 30 changes, each stage start spawns about 30 to 60 Node processes. On machine B, B's log for a change that machine A holds has no claim, so `-a ""` clears the assignee and B's imported state rewrites the column. This leaves uncommitted edits to other changes' task files in B's board checkout. Later, `Push` runs `pull --rebase --autostash` over those edits.
   - **Fix:** In `state.Write`, read the existing `state.json`. When its bytes equal the new data, return before the rename and before `AfterWrite`. `Derive` is deterministic, so an unchanged log gives identical bytes. This is about 4 lines, and every real event still projects.
   - **If we skip it:** Stage starts slow down as changes pile up. Every machine's board fills with stray task-file edits for changes it does not hold, which can cause autostash conflicts on the next boundary push.

**Should fix**

2. **A failed claim push is reported as "claimed by someone"** (`cli/internal/claim/claim.go:L178-181,L206-208`)
   - **What this is:** `Take` and `Release` push the claim ref with a lease. On any push error they return `claimedBy`.
   - **Problem:** When the push fails for a reason other than the lease, such as the network or auth, nobody holds the claim. `claimedBy` then fetches, fails too, and says "<change> is claimed; reading the holder failed: git fetch …". `stage-start.sh` prints that and exits 3, so the user goes looking for another machine.
   - **Fix:** After the push fails, call `remoteSHA`. Return `claimedBy` only when the ref exists and is not ours. Otherwise return the push error as it is.
   - **If we skip it:** Network and permission problems look like claim conflicts, and someone may `--force` release a claim to "fix" them.

3. **`withLock` is a copy of `state.Lock`, and `record`/`rebuild` repeat `state.Update`** (`cli/cmd/rpir/import.go:L20-65` vs `cli/internal/state/state.go:L449-495`)
   - **What this is:** Two functions open `.local/lock` and flock it. The comment on `state.Lock` says they must lock the same file.
   - **Problem:** These are near-copies that must change together. If either the file name or the lock kind changes on one side only, `rpir change …` and `rpir milestone …` stop excluding each other, and two writers can interleave appends.
   - **Fix:** Delete `withLock` and call `state.Lock`. `record` becomes a `state.Update` that returns one event, and `deriveAndWrite` plus `recordLocked` collapse into it.
   - **If we skip it:** Two lock implementations stay to keep in sync by hand.

4. **Two resolvers for `<repo>#<folder>`, and only one checks the folder** (`cli/cmd/rpir/epic.go:L25-40` vs `cli/internal/tracker/tracker.go:L150-166`)
   - **What this is:** Both turn an epic ref into `<repo root>/rpir/changes/<folder>/spec.md`.
   - **Problem:** `specOf` rejects a folder with `/`, `.` or `..`, but `tracker.epicOf` does not. A spec with `epic: .#../../x` passes the tracker side and reads a spec outside `rpir/changes`.
   - **Fix:** Move `specOf` (with `splitRef`) into `tracker` or `project`, and have both callers use it.
   - **If we skip it:** The two copies drift, and the tracker resolves refs that `rpir change epic` refuses.

5. **Four copies of the git runner** (`cli/internal/project/project.go:L16`, `cli/internal/claim/claim.go:L32`, `cli/internal/tracker/tracker.go:L441`, `cli/cmd/rpir/main.go:L153`)
   - **What this is:** Each copy runs `git -C dir …`, and each formats errors a little differently (stderr only, combined output, or none).
   - **Problem:** These are near-copies. Error text differs by package, and the `project` copy drops stderr, so its failures carry no reason.
   - **Fix:** Export one runner from `project` (the `claim` version, with stderr in the error) and delete the other three.
   - **If we skip it:** About 25 extra lines, and error messages that differ by package.

**Nice to have**

6. **`criteriaCount` parses JSON with a regex** (`cli/internal/tracker/tracker.go:L360-376`)
   - **What this is:** It reads `backlog task list --json` and pairs each `"id"` with the next `"acceptanceCriteriaCount"`.
   - **Problem:** It depends on key order and on no nested string `"id"` appearing between them. `tracker_test.go` already unmarshals the same output with a struct.
   - **Fix:** `json.Unmarshal` into `struct{ Tasks []struct{ ID string; Count int \`json:"acceptanceCriteriaCount"\` } }`. The code is the same size and does not depend on key order.
   - **If we skip it:** A Backlog.md release that reorders keys leaves done imports with unchecked criteria.

Verdict: fix 1 first.
Lean: -45 lines possible.
Not checked: the pane (`hooks/register.tsx`), the skill and doc prose, and how Backlog.md's `pull --autostash` really behaves after the stray edits in finding 1. Go tests pass (`go test ./...`), and `go vet` is clean.

## Decisions

- 1. Read-only commands rewrite every Backlog.md task — decision: applied (4e12bd7; `tracker sync` projection and the `state rebuild` retry in beab5fe, 58e6864) — size: large
- 2. A failed claim push is reported as "claimed by someone" — decision: applied (e8f97b9, beab5fe, c66373c) — size: large
- 3. `withLock` is a copy of `state.Lock`, and `record`/`rebuild` repeat `state.Update` — decision: applied (104cbfa) — size: large
- 4. Two resolvers for `<repo>#<folder>`, and only one checks the folder — decision: applied (8a498b9) — size: large
- 5. Four copies of the git runner — decision: applied (ef21a0e) — size: large
- 6. `criteriaCount` parses JSON with a regex — decision: skipped: Backlog.md is pinned at 1.57.4 and the tests cover its output; a key reorder would show up when the pin moves — size: small
