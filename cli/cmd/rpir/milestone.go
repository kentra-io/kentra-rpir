package main

import (
	"flag"

	"github.com/kentra-io/kentra-rpir/cli/internal/events"
	rn "github.com/kentra-io/kentra-rpir/cli/internal/run"
	"github.com/kentra-io/kentra-rpir/cli/internal/state"
)

func cmdMilestone(c *ctx, args []string) error {
	if len(args) == 0 {
		return usage("want: milestone start|done|fail|block|cleaned ...")
	}
	fs := flag.NewFlagSet("milestone", flag.ContinueOnError)
	worktree := fs.String("worktree", "", "milestone worktree path")
	branch := fs.String("branch", "", "milestone branch")
	base := fs.String("base", "", "base sha")
	head := fs.String("head", "", "integration head sha")
	reason := fs.String("reason", "", "why the milestone is blocked or failed")
	pos, err := parseArgs(fs, args[1:])
	if err != nil {
		return err
	}
	if len(pos) != 2 {
		return usage("want: milestone start|done|fail|block|cleaned <change> <slug> [flags]")
	}
	slug := pos[1]
	var fn func(s state.State) (events.Event, error)
	switch args[0] {
	case "start":
		if *worktree == "" || *branch == "" || *base == "" {
			return usage("milestone start needs --worktree, --branch and --base")
		}
		fn = func(s state.State) (events.Event, error) {
			return rn.StartMilestone(s, slug, *worktree, *branch, *base)
		}
	case "done":
		fn = func(s state.State) (events.Event, error) { return rn.DoneMilestone(s, slug, *head) }
	case "fail":
		fn = func(s state.State) (events.Event, error) { return rn.FailMilestone(s, slug, *reason) }
	case "block":
		if *reason == "" {
			return usage("milestone block needs --reason")
		}
		fn = func(s state.State) (events.Event, error) { return rn.BlockMilestone(s, slug, *reason) }
	case "cleaned":
		fn = func(s state.State) (events.Event, error) { return rn.CleanMilestone(s, slug) }
	default:
		return usage("unknown milestone command %q", args[0])
	}
	return c.update(pos[0], fn)
}
