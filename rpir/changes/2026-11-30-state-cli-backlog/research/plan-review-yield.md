# Plan review yield

## Conclusion

**Answer.** Keep the plan review. Every one of the 9 changes that had a plan got at least one valuable plan finding: 9 of 9 (100%). Counting only the first full review, the one that runs before implementation, the rate is also 9 of 9. The user's rule keeps the review when the rate is above 1 in 3. The measured rate is three times that bar.

The first full reviews alone produced 116 valuable plan findings, 5 to 22 per plan. Across all 39 plan-stage reviews, 281 of 326 plan findings were valuable (86%). Revised plans kept producing new valuable findings in later diff reviews, so plans do not come out of authoring clean.

About half of the valuable findings are defects that an implement orchestrator would not see. Its checks go green, so nothing tells it to look:
- criteria that pass vacuously: commands that exit 0 whatever the outcome, greps that match the base tree, tests that accept wrong or skipped work;
- requirements with no criterion;
- interface names left unfixed between parallel milestones, which come out as divergent builds.

A smaller group cannot be fixed once implementation runs into it. Release-order findings, for example, would have published an artifact that cannot be changed afterwards. The rest would surface during implementation at the cost of a failed check and a fix round. These are milestone paths that miss files, checks that fail on correct work and commands that cannot run from a worktree.

**Confidence.** High that the rate is above 1 in 3. The margin is wide enough to absorb a large misclassification. The classifiers marked about 86% of plan findings valuable. Even if half of those calls were wrong, every plan would still clear the bar, because each first review has at least 5 valuable findings. Confidence is moderate on how much implementation cost the findings save. No counterfactual exists, and "valuable" was judged from the report text, not from outcomes.

**Rests on.** 9 planning sessions with 11 changes: 9 at the standard tier with a plan, and 2 at the small tier without one, which are excluded. The 39 plan-stage reviews of the 9 planned changes run from 2026-11-11 to 2026-12-11. Eight of the nine sessions come from one workspace, and all come from one user.

**Untested and limits.**
- Valuable means that a classifier, with a spot check of the raw reports, judged the finding would change what gets built or whether a check can tell right from wrong. Nobody checked whether each finding was acted on, or whether implementation would have run into it anyway.
- The reviewer and the plan author are the same model family. The reviewer also writes some of the plans' later fixes, so the diff-review yield may partly be churn from its own edits.
- The review header carries no mode (`mode=?`). Full and diff reviews were told apart from their content, so the "first full review" for each change is inferred.
- The cost side was not measured: tokens and wall time per plan review, and fix rounds a dropped review would add.
- Re-check against the raw reports changed 5 classifications. Three valuable calls became not valuable: two restated another finding, and one was a spec-side conflict. Two duplicates were merged. One not-valuable call became valuable: an unpinned build dependency, which matches how another change's unpinned test dependency was rated. Two labelling errors in the classifier output were also corrected. One change was split into six "changes" by review title, and is merged back into change I here. A follow-up note that contained no review was dropped from the count. None of these corrections moves the rate.

## Data

Reviews are the plan-stage reviews of the change. Valuable counts are after the re-check.

| Change | Reviews | Plan findings | Valuable | First review valuable | Main categories of valuable findings |
|---|---|---|---|---|---|
| change A | 3 | 25 | 20 | 13 | check commands, paths or deliverables, requirement coverage, cross-milestone contracts, ordering |
| change B | 5 | 24 | 18 | 8 | check commands that cannot fail, paths, missing criteria |
| change C | 5 | 43 | 38 | 19 | requirement coverage, check commands, paths, interface between milestones |
| change D | 2 | 13 | 10 | 7 | contracts, requirement coverage, check commands |
| change E | 3 | 17 | 14 | 5 | requirement coverage, check commands, dependency order |
| change F | 4 | 39 | 29 | 12 | requirement coverage, check commands that pass broken work, paths |
| change G | 5 | 51 | 45 | 22 | release ordering, interfaces, paths, check commands |
| change H | 6 | 50 | 49 | 14 | paths, contracts, check commands that cannot pass |
| change I | 8 | 64 | 58 | 6 | criteria that pass on wrong content, stale milestone references, requirement coverage |
| **Total** | **41** | **326** | **281** | **116** | |

Changes A to I with a plan: 9. Plans with at least one valuable finding: 9. Plans with at least one valuable finding in the first full review: 9.

## Valuable findings

Representative findings, paraphrased. The categories carry the rest.

**change A**
- Many requirements had no criterion, so they could be left unmet with every check green.
- A milestone's check changed directory to a sibling path that does not exist in a worktree.
- The standard test suite failed at the base, so milestones could not go green within their own paths.
- A milestone migrated the change's own folder mid-run, so later worktrees would lose the spec.
- A criterion pinned an exact version, so the next required patch bump would fail the suite.
- A naming rule let two repositories map to the same audit file.

**change B**
- A shared test outside the milestone's paths would break once the milestone landed.
- A criterion's wording rejected message types that a later milestone adds.
- Several criteria could not fail: a listing command exits 0 without the expected artifacts, a diff command exits 0 when it shows changes, and a glob misses the real build layout.
- One milestone had no check at all, against the repository's own completion rule.
- A prefix test would accept a name that only shares the prefix.

**change C**
- A deletion milestone omitted a test file that imports the deleted classes, which breaks the build.
- An interface removed in one milestone was still used by units migrated two milestones later.
- Criterion helpers lived in an ignored folder that milestone worktrees cannot see.
- A grep used escapes the platform's git does not support, so it passed before any migration.
- Tests for a number-and-name rule had no case that would catch a checker using only one of them.

**change D**
- A requirement that no tag means no release had no criterion.
- A library name that one milestone depends on was never fixed by the milestone that provides it.
- A missing results file defaulted to "no break", so a dropped step would release a minor for a breaking change.
- Plan text let the first break move a pre-1.0 library to 1.0 automatically, against the rule.

**change E**
- Delivery milestones had no dependency path from the build milestones, so a branch could be pushed before the build finished.
- A check matched a commented-out line, so it passed a broken file.
- An unescaped anchor in a check made a correct milestone fail under the agent's shell.
- Delivery criteria let deleted tests and descriptions without the required cross-links through.

**change F**
- Criteria accepted runs with disabled tests.
- The standard test task does not compile the integration-test source set, so broken imports passed.
- An unquoted class name expanded to nothing in the shell, so the check failed on a correct build.
- A milestone put a local-only repository setting into committed build code, against a user decision.
- An interface copied from an earlier revision returned a different numeric type than the plan's tests expect.

**change G**
- A milestone's paths did not include the library folders, so no version bump and no release would happen.
- The planned release version already existed as a tag.
- The release job runs on merge, before the hand tags, so it would publish an artifact that cannot be changed, built against the old dependency.
- A rebase or squash after tagging would strand the tags. Nothing in the plan stopped it.
- The check for a native build used a task that does not build the native test set.
- Commits lacked the issue key that the remote's commit hook requires.

**change H**
- Renames reached files outside the milestone's paths.
- A milestone edited a document that does not exist at its base.
- Channels that one milestone provides and another uses were never named.
- Milestones that delete units needed a label on their gate, or the gate fails.
- A web server's fallback returns success for missing pages, so a "returns 404" criterion could never hold.
- Removal criteria passed with orphaned unit files left behind.

**change I**
- Combined-alternation greps passed a document that contained only one of the required terms.
- A duplicate-id check flagged ids mentioned twice in prose, not ids defined twice.
- Unmatched globs abort the shell, so the check fails on correct work.
- Milestone numbers went stale after the plan was renumbered, so a milestone pointed at the wrong dependency.
- A criterion's search term missed the spec's own hyphenated wording, so correct work failed.
- A cited research note contradicted the decision that the milestone carries out.
