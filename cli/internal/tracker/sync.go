package tracker

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/kentra-io/kentra-rpir/cli/internal/claim"
	"github.com/kentra-io/kentra-rpir/cli/internal/project"
	"github.com/kentra-io/kentra-rpir/cli/internal/spec"
	"github.com/kentra-io/kentra-rpir/cli/internal/state"
)

var milestoneIDRe = regexp.MustCompile(`^m-\d+$`)

// behind reports whether the repository's checked-out branch trails its upstream after a fetch.
func behind(repo string) bool {
	if !project.HasRemote(repo) {
		return false
	}
	if _, err := project.Git(repo, "fetch"); err != nil {
		return false
	}
	n, err := project.Git(repo, "rev-list", "--count", "HEAD..@{upstream}")
	return err == nil && n != "0"
}

// SyncAll creates the tasks and milestones that changes and epics lack, commits them, and never edits an existing task.
func SyncAll(root string) error {
	if !Enabled(root) {
		fmt.Println("tracker is not backlog; nothing to sync")
		return nil
	}
	specs, _ := filepath.Glob(filepath.Join(root, "rpir", "changes", "*", "spec.md"))
	type item struct{ rel, board string }
	var epics []string
	var changes []item
	repos := []string{root}
	for _, sp := range specs {
		rel, _ := filepath.Rel(root, filepath.Dir(sp))
		rel = filepath.ToSlash(rel)
		if field(sp, "type") == "epic" {
			epics = append(epics, rel)
			continue
		}
		board, _, err := Board(root, rel)
		if err != nil {
			Warn(err)
			continue
		}
		changes = append(changes, item{rel, board})
		if !slices.Contains(repos, board) {
			repos = append(repos, board)
		}
	}
	for _, r := range repos {
		if behind(r) {
			fmt.Fprintf(os.Stderr, "rpir: warning: %s is behind its upstream; pull, then run rpir tracker sync again\n", r)
			return nil
		}
	}

	created := map[string][]string{}
	add := func(repo, file string) { created[repo] = append(created[repo], file) }

	if len(epics) > 0 {
		board, err := boardAt(root, ".")
		if err != nil {
			Warn(err)
		}
		for _, rel := range epics {
			if err != nil {
				break
			}
			epicSpec := filepath.Join(root, rel, "spec.md")
			_, id, _ := strings.Cut(field(epicSpec, "issue"), "#")
			if id != "" {
				if !milestoneIDRe.MatchString(id) {
					continue
				}
				if m, _ := filepath.Glob(filepath.Join(board, "backlog", "milestones", id+" - *.md")); len(m) > 0 {
					continue
				}
			}
			newID, err := addMilestone(board, epicSpec)
			if err != nil {
				Warn(err)
				continue
			}
			m, _ := filepath.Glob(filepath.Join(board, "backlog", "milestones", newID+" - *.md"))
			for _, f := range m {
				add(board, f)
			}
			add(root, epicSpec)
		}
	}

	claims := map[string]claim.Claim{}
	cs, claimsErr := claim.List(root)
	for _, c := range cs {
		claims[c.Change] = c
	}
	if claimsErr != nil {
		remote, err := project.Git(root, "remote", "get-url", "origin")
		if err != nil {
			remote = "origin"
		}
		Warn(notice(fmt.Sprintf("cannot read claims on %s: %v; skipping changes with an integration branch", remote, claimsErr)))
	}
	for _, it := range changes {
		sp := SpecOf(root, it.rel)
		status := field(sp, "status")
		if status == "done" || status == "cancelled" {
			continue
		}
		repo, id, ok := strings.Cut(field(sp, "issue"), "#")
		if field(sp, "issue") != "" {
			if !ok || id == "" {
				continue
			}
			board, err := boardAt(root, repo)
			if err != nil {
				Warn(err)
				continue
			}
			if _, err := TaskFile(board, id); err == nil {
				continue
			}
		}
		if wt, _ := IntegrationWorktree(root, it.rel); claimsErr != nil && (wt != "" || hasBranch(root, it.rel)) {
			continue
		}
		if _, held := claims[filepath.Base(it.rel)]; held && claim.CheckHolder(root, it.rel) != nil {
			Warn(notice(fmt.Sprintf("%s is claimed by another machine; no task created", it.rel)))
			continue
		}
		ref, made, err := Create(root, it.rel)
		for _, f := range made {
			add(it.board, f)
		}
		if err != nil {
			Warn(err)
			continue
		}
		_, newID, _ := strings.Cut(ref, "#")
		if col := columnOf[status]; col != "" {
			if _, err := run(it.board, "task", "edit", newID, "-s", col); err != nil {
				Warn(err)
			}
		}
		file, err := TaskFile(it.board, newID)
		if err != nil {
			Warn(err)
			continue
		}
		add(it.board, file)
		if err := writeIssue(root, it.rel, sp, ref); err != nil {
			Warn(err)
			continue
		}
		if sp == filepath.Join(root, it.rel, "spec.md") {
			add(root, sp)
		}
		if s, ok, err := state.Read(filepath.Join(root, it.rel, ".local")); err == nil && ok {
			if err := Project(root, s); err != nil {
				Warn(Retryable(err))
			}
		}
	}

	for repo, files := range created {
		if err := commitCreated(root, repo, files); err != nil {
			return err
		}
	}
	return nil
}

// writeIssue records ref in the change's spec; a spec in the integration worktree is committed alone on its branch.
func writeIssue(root, rel, sp, ref string) error {
	if field(sp, "issue") == ref {
		return nil
	}
	if err := spec.SetField(sp, "issue", ref); err != nil {
		return err
	}
	if sp == filepath.Join(root, rel, "spec.md") {
		return nil
	}
	wt, err := IntegrationWorktree(root, rel)
	if err != nil || wt == "" {
		return fmt.Errorf("no worktree on rpir/%s: %v", project.Slug(rel), err)
	}
	specRel := rel + "/spec.md"
	if _, err := project.Git(wt, "add", "--", specRel); err != nil {
		return err
	}
	if _, err := project.Git(wt, "commit", "-m", "tracker sync: "+field(sp, "title"), "--", specRel); err != nil {
		return err
	}
	if project.MayPush(root, root) {
		if _, err := project.Git(wt, "push", "origin", "rpir/"+project.Slug(rel)); err != nil {
			Warn(notice(fmt.Sprintf("committed the issue on rpir/%s but the push failed; it stays local: %v", project.Slug(rel), err)))
		}
	}
	return nil
}

// commitCreated commits exactly files in repo, then pushes when the project at root allows it.
func commitCreated(root, repo string, files []string) error {
	if project.Untracked(repo) {
		return nil
	}
	if _, err := project.Git(repo, append([]string{"add", "--"}, files...)...); err != nil {
		return err
	}
	if _, err := project.Git(repo, append([]string{"commit", "-m", "tracker sync: create Backlog.md tasks", "--"}, files...)...); err != nil {
		return err
	}
	if project.MayPush(root, repo) {
		if err := Push(repo); err != nil {
			Warn(notice(fmt.Sprintf("committed the new tasks in %s but the push failed; they stay local: %v", repo, err)))
		}
	}
	return nil
}
