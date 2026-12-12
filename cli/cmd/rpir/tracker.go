package main

import (
	"path/filepath"

	"github.com/kentra-io/kentra-rpir/cli/internal/spec"
	"github.com/kentra-io/kentra-rpir/cli/internal/tracker"
)

func cmdTracker(c *ctx, args []string) error {
	if len(args) != 1 || args[0] != "init" {
		return usage("want: tracker init")
	}
	if err := tracker.Init(c.root); err != nil {
		return fail("%v", err)
	}
	return nil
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
