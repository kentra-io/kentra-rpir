package tracker

import (
	"strings"

	"github.com/kentra-io/kentra-rpir/cli/internal/project"
)

// IntegrationWorktree returns the path of the worktree checked out on rpir/<slug of change>, wherever it is; "" when there is none.
func IntegrationWorktree(root, change string) (string, error) {
	list, err := project.Git(root, "worktree", "list", "--porcelain")
	if err != nil {
		return "", err
	}
	want := "branch refs/heads/rpir/" + project.Slug(change)
	for _, rec := range strings.Split(list, "\n\n") {
		path, onBranch := "", false
		for _, l := range strings.Split(rec, "\n") {
			if p, ok := strings.CutPrefix(l, "worktree "); ok {
				path = p
			}
			onBranch = onBranch || l == want
		}
		if onBranch {
			return path, nil
		}
	}
	return "", nil
}

// hasBranch reports whether the change's integration branch exists locally or on origin.
func hasBranch(root, change string) bool {
	branch := "rpir/" + project.Slug(change)
	for _, ref := range []string{"refs/heads/", "refs/remotes/origin/"} {
		if _, err := project.Git(root, "show-ref", "--verify", "--quiet", ref+branch); err == nil {
			return true
		}
	}
	return false
}
