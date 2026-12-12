package main

import (
	"os"
	"path/filepath"

	"github.com/kentra-io/kentra-rpir/cli/internal/project"
	"github.com/kentra-io/kentra-rpir/cli/internal/spec"
	"github.com/kentra-io/kentra-rpir/cli/internal/tracker"
)

func cmdTracker(c *ctx, args []string) error {
	want := map[string]int{"init": 1, "link": 3, "commit": 3, "sync": 1}[append(args, "")[0]]
	if want == 0 || len(args) != want {
		return usage("want: tracker init | link <change> <repo>#<task id> | commit <change> <message> | sync")
	}
	if args[0] == "sync" {
		if err := tracker.SyncAll(c.root); err != nil {
			return fail("%v", err)
		}
		return nil
	}
	if args[0] == "init" {
		if err := tracker.Init(c.root); err != nil {
			return fail("%v", err)
		}
		return nil
	}
	rel, err := c.change(args[1])
	if err != nil {
		return err
	}
	if args[0] == "commit" {
		if err := tracker.Commit(c.root, rel, args[2]); err != nil {
			return fail("%v", err)
		}
		return nil
	}
	if err := tracker.Link(c.root, rel, args[2]); err != nil {
		return fail("%v", err)
	}
	if _, err := os.Stat(filepath.Join(c.localDir(rel), "events.jsonl")); err != nil {
		return nil
	}
	return c.record(rel, "issue-set", map[string]any{"issue": args[2]})
}

// trackerCommit commits the change's task at a stage boundary; failures only warn.
func (c *ctx) trackerCommit(rel, message string) {
	if !tracker.Enabled(c.root) || project.Untracked(c.root) {
		return
	}
	if err := tracker.Commit(c.root, rel, message); err != nil {
		tracker.Warn(err)
	}
}

// createTask gives a new change its Backlog.md task unless its spec already names an issue; failures only warn.
func (c *ctx) createTask(rel string) {
	if !tracker.Enabled(c.root) {
		return
	}
	path := filepath.Join(c.root, rel, "spec.md")
	if fm, err := spec.ReadFrontMatter(path); err != nil || str(fm, "issue") != "" {
		return
	}
	ref, err := tracker.Create(c.root, rel)
	if err == nil {
		err = spec.SetField(path, "issue", ref)
	}
	if err == nil {
		err = c.record(rel, "issue-set", map[string]any{"issue": ref})
	}
	if err != nil {
		tracker.Warn(err)
	}
}
