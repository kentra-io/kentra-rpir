package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/kentra-io/kentra-rpir/cli/internal/claim"
	"github.com/kentra-io/kentra-rpir/cli/internal/events"
	"github.com/kentra-io/kentra-rpir/cli/internal/project"
	rn "github.com/kentra-io/kentra-rpir/cli/internal/run"
	"github.com/kentra-io/kentra-rpir/cli/internal/spec"
	"github.com/kentra-io/kentra-rpir/cli/internal/state"
	"github.com/kentra-io/kentra-rpir/cli/internal/tracker"
)

const specTemplate = `---
title: %s
type: feature            # feature | bug | chore | epic
status: draft            # draft | agreed | planned | implementing | blocked | in-review | done | cancelled
tier: standard           # small | standard
epic:                    # <repo>#<epic folder>, when the change belongs to an epic
issue:                   # tracker link, when a tracker is configured
---
`

var steps = []string{"milestones", "report", "self-review"}

func cmdChange(c *ctx, args []string) error {
	if len(args) == 0 {
		return usage("want: change create|status|step|cancel|epic|mode")
	}
	sub, rest := args[0], args[1:]
	fs := flag.NewFlagSet("change "+sub, flag.ContinueOnError)
	message := fs.String("message", "", "commit message for the status commit")
	pos, err := parseArgs(fs, rest)
	if err != nil {
		return err
	}
	want := map[string]int{"create": 1, "status": 2, "step": 2, "cancel": 1, "epic": 2, "mode": 2}[sub]
	if want == 0 {
		return usage("unknown change command %q", sub)
	}
	if len(pos) != want {
		return usage("change %s takes %d argument(s)", sub, want)
	}
	rel, err := c.change(pos[0])
	if err != nil {
		return err
	}
	switch sub {
	case "epic":
		return c.linkEpic(rel, pos[1])
	case "mode":
		return c.update(rel, func(s state.State) (events.Event, error) { return rn.SetMode(s, pos[1]) })
	case "create":
		if err := c.create(rel); err != nil {
			return err
		}
		c.createTask(rel)
		return nil
	case "status":
		return c.setStatus(rel, pos[1], *message)
	case "step":
		if !slices.Contains(steps, pos[1]) {
			return usage("step must be one of %s", strings.Join(steps, ", "))
		}
		if _, err := c.load(rel); err != nil {
			return err
		}
		return c.record(rel, "step-changed", map[string]any{"step": pos[1]})
	default:
		return c.cancel(rel, *message)
	}
}

func (c *ctx) create(rel string) error {
	if _, err := os.Stat(filepath.Join(c.localDir(rel), "events.jsonl")); err == nil {
		return fail("%s already has an event log; use change status to move it", rel)
	}
	path := filepath.Join(c.root, rel, "spec.md")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	if _, err := os.Stat(path); err == nil {
		_, err := c.load(rel)
		return err
	}
	if err := os.WriteFile(path, []byte(fmt.Sprintf(specTemplate, project.Slug(rel))), 0o644); err != nil {
		return err
	}
	fm, err := spec.ReadFrontMatter(path)
	if err != nil {
		return fail("%v", err)
	}
	tier := str(fm, "tier")
	if tier == "" {
		tier = "standard"
	}
	return c.record(rel, "change-created", map[string]any{"change": rel, "title": str(fm, "title"), "tier": tier, "status": "draft"})
}

func refuse(rel, cur string) error {
	allowed := strings.Join(state.Allowed(cur), ", ")
	if allowed == "" {
		allowed = "nowhere"
	}
	return fail("%s is %s; it can move to %s", rel, cur, allowed)
}

func (c *ctx) setStatus(rel, to, message string) error {
	if !slices.Contains(state.ChangeStatuses, to) {
		return usage("unknown status %q; one of %s", to, strings.Join(state.ChangeStatuses, ", "))
	}
	s, err := c.load(rel)
	if err != nil {
		return err
	}
	if s.Status == to {
		fmt.Printf("%s is already %s\n", rel, to)
		return nil
	}
	if !state.CanMove(s.Status, to) {
		return refuse(rel, s.Status)
	}
	if to == "cancelled" {
		return c.cancel(rel, message)
	}
	boundary := to == "implementing" || to == "blocked" || to == "in-review" || to == "done"
	if !boundary || project.Untracked(c.root) {
		if err := spec.SetStatus(filepath.Join(c.root, rel, "spec.md"), to); err != nil {
			return fail("%v", err)
		}
		return c.record(rel, "status-changed", map[string]any{"status": to})
	}
	slug := project.Slug(rel)
	wt, err := c.integrationWorktree(rel, slug)
	if err != nil {
		return err
	}
	if wt == "" {
		return fail("no integration branch rpir/%s holding %s; create it from the planned spec (git branch rpir/%s) or push it to origin, then retry", slug, rel, slug)
	}
	if message == "" {
		message = fmt.Sprintf("status: %s: %s", s.Title, to)
	}
	if err := claim.CheckHolder(c.root, rel); err != nil {
		return fail("%v", err)
	}
	push := to != "blocked"
	if err := c.commitIn(wt, rel, slug, to, message, push); err != nil {
		return err
	}
	if push {
		c.trackerCommit(rel, message)
	}
	return nil
}

// commitIn commits the spec status in the integration worktree, appends the event, then pushes when push is set.
func (c *ctx) commitIn(wt, rel, slug, to, message string, push bool) error {
	if err := spec.SetStatus(filepath.Join(wt, rel, "spec.md"), to); err != nil {
		return fail("%v", err)
	}
	if _, err := project.Git(wt, "add", "--", rel); err != nil {
		return err
	}
	if _, err := project.Git(wt, "diff", "--cached", "--quiet", "--", rel); err != nil {
		if _, err := project.Git(wt, "commit", "-m", message, "--", rel); err != nil {
			return err
		}
	}
	if err := c.record(rel, "status-changed", map[string]any{"status": to}); err != nil {
		return err
	}
	if push && project.MayPush(c.root, c.root) {
		if _, err := project.Git(wt, "push", "origin", "rpir/"+slug); err != nil {
			return fail("committed %s on rpir/%s but the push failed; retry git push origin rpir/%s", to, slug, slug)
		}
	}
	return nil
}

// integrationWorktree returns the worktree on rpir/<slug>, adding one when the branch exists; "" when none can be had.
func (c *ctx) integrationWorktree(rel, slug string) (string, error) {
	branch := "rpir/" + slug
	if path, err := tracker.IntegrationWorktree(c.root, rel); path != "" || err != nil {
		return path, err
	}
	wt := filepath.Join(c.root, ".worktrees", slug)
	var add []string
	if _, err := project.Git(c.root, "show-ref", "--verify", "--quiet", "refs/heads/"+branch); err == nil {
		add = []string{"worktree", "add", wt, branch}
	} else if project.HasRemote(c.root) {
		c.fetch()
		if _, err := project.Git(c.root, "cat-file", "-e", "origin/"+branch+":"+rel); err != nil {
			return "", nil
		}
		add = []string{"worktree", "add", "-b", branch, wt, "origin/" + branch}
	} else {
		return "", nil
	}
	if _, err := project.Git(c.root, "check-ignore", "-q", ".worktrees/x"); err != nil {
		if err := c.excludeWorktrees(); err != nil {
			return "", err
		}
	}
	if _, err := project.Git(c.root, add...); err != nil {
		return "", err
	}
	return wt, nil
}

func (c *ctx) excludeWorktrees() error {
	dir, err := project.Git(c.root, "rev-parse", "--path-format=absolute", "--git-common-dir")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Join(dir, "info"), 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(filepath.Join(dir, "info", "exclude"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = f.WriteString("\n.worktrees/\n")
	return err
}

func (c *ctx) cancel(rel, message string) error {
	s, err := c.load(rel)
	if err != nil {
		return err
	}
	if s.Status == "cancelled" {
		fmt.Printf("%s is already cancelled\n", rel)
		return nil
	}
	if !state.CanMove(s.Status, "cancelled") {
		return refuse(rel, s.Status)
	}
	if message == "" {
		message = "cancel: " + s.Title
	}
	mainSpec := filepath.Join(c.root, rel, "spec.md")
	if !project.Untracked(c.root) {
		if err := claim.CheckHolder(c.root, rel); err != nil {
			return fail("%v", err)
		}
		slug := project.Slug(rel)
		wt, err := c.integrationWorktree(rel, slug)
		if err != nil {
			return err
		}
		if wt != "" {
			if err := c.commitIn(wt, rel, slug, "cancelled", message, true); err != nil {
				return err
			}
			c.trackerCommit(rel, message)
			return nil
		}
		if err := spec.SetStatus(mainSpec, "cancelled"); err != nil {
			return fail("%v", err)
		}
		files, joint, other := []string{rel + "/spec.md"}, false, false
		if tracker.Enabled(c.root) {
			board, file, err := tracker.TaskOf(c.root, rel)
			if err != nil {
				tracker.Warn(err)
			} else if file != "" && board == c.root {
				joint = true
				// the projection edits the task only after this, so the task file is added whether or not it is modified yet
				_, boundary, _ := tracker.BoundaryFiles(c.root, rel)
				for _, f := range slices.Compact(slices.Sorted(slices.Values(append(boundary, file)))) {
					f, _ = filepath.Rel(c.root, f)
					files = append(files, f)
				}
			} else {
				other = file != ""
			}
		}
		record := func() error { return c.record(rel, "status-changed", map[string]any{"status": "cancelled"}) }
		if joint {
			if err := record(); err != nil {
				return err
			}
		}
		if _, err := project.Git(c.root, append([]string{"add", "--"}, files...)...); err != nil {
			return err
		}
		if _, err := project.Git(c.root, append([]string{"commit", "-m", message, "--"}, files...)...); err != nil {
			if joint {
				return fail("%s is cancelled in its log, but the commit failed: %v; fix the cause, then run git commit -m '%s' -- %s and push", rel, err, message, strings.Join(files, " "))
			}
			return err
		}
		if joint && project.MayPush(c.root, c.root) {
			if err := tracker.Push(c.root); err != nil {
				tracker.Warn(fmt.Errorf("committed the cancel of %s but the push failed; it stays local: %v", rel, err))
			}
		}
		if !joint {
			if err := record(); err != nil {
				return err
			}
		}
		if other {
			c.trackerCommit(rel, message)
		}
		return nil
	} else if err := spec.SetStatus(mainSpec, "cancelled"); err != nil {
		return fail("%v", err)
	}
	return c.record(rel, "status-changed", map[string]any{"status": "cancelled"})
}
