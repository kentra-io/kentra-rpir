package main

import (
	"fmt"
	"path/filepath"

	"github.com/kentra-io/kentra-rpir/cli/internal/events"
	"github.com/kentra-io/kentra-rpir/cli/internal/plan"
	"github.com/kentra-io/kentra-rpir/cli/internal/state"
	"github.com/kentra-io/kentra-rpir/cli/internal/tracker"
)

// update loads the change, then runs one run-event constructor under the state lock.
func (c *ctx) update(arg string, fn func(s state.State) (events.Event, error)) error {
	rel, err := c.change(arg)
	if err != nil {
		return err
	}
	if _, err := c.load(rel); err != nil {
		return err
	}
	_, err = state.Update(c.localDir(rel), func(s state.State) ([]events.Event, error) {
		e, err := fn(s)
		if err != nil {
			return nil, fail("%v", err)
		}
		return []events.Event{e}, nil
	})
	return err
}

func cmdPlan(c *ctx, args []string) error {
	if len(args) != 2 || args[0] != "sync" {
		return usage("want: plan sync <change>")
	}
	rel, err := c.change(args[1])
	if err != nil {
		return err
	}
	if _, err := c.load(rel); err != nil {
		return err
	}
	root := c.root
	wt, err := tracker.IntegrationWorktree(c.root, rel)
	if err != nil {
		return err
	}
	if wt != "" {
		root = wt
	}
	p, err := plan.Resolve(filepath.Join(root, rel, "plan.yaml"))
	if err != nil {
		return fail("%v", err)
	}
	var added, updated, dropped int
	_, err = state.Update(c.localDir(rel), func(s state.State) ([]events.Event, error) {
		evs, err := plan.Sync(s, p)
		if err != nil {
			return nil, fail("%v", err)
		}
		for _, e := range evs {
			switch e.Name {
			case "milestone-added":
				added++
			case "milestone-updated":
				updated++
			default:
				dropped++
			}
		}
		return evs, nil
	})
	if err != nil {
		return err
	}
	fmt.Printf("synced: %d added, %d updated, %d dropped\n", added, updated, dropped)
	return nil
}
