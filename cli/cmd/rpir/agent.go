package main

import (
	"flag"

	"github.com/kentra-io/kentra-rpir/cli/internal/events"
	"github.com/kentra-io/kentra-rpir/cli/internal/hook"
	rn "github.com/kentra-io/kentra-rpir/cli/internal/run"
	"github.com/kentra-io/kentra-rpir/cli/internal/state"
)

func (c *ctx) addAgent(change, slug, id, role string) error {
	rel, err := c.change(change)
	if err != nil {
		return err
	}
	if _, err := c.load(rel); err != nil {
		return err
	}
	return hook.Link(c.root, id, func(pending []events.Event) error {
		_, err := state.Update(c.localDir(rel), func(s state.State) ([]events.Event, error) {
			e, err := rn.AddAgent(s, slug, id, role)
			if err != nil {
				return nil, fail("%v", err)
			}
			return append([]events.Event{e}, pending...), nil
		})
		return err
	})
}

func cmdAgent(c *ctx, args []string) error {
	if len(args) == 0 {
		return usage("want: agent add|outcome|resume ...")
	}
	fs := flag.NewFlagSet("agent", flag.ContinueOnError)
	role := fs.String("role", "", "implementer")
	reason := fs.String("for", "", "check or guidance")
	pos, err := parseArgs(fs, args[1:])
	if err != nil {
		return err
	}
	switch {
	case args[0] == "add" && len(pos) == 3 && *role != "":
		return c.addAgent(pos[0], pos[1], pos[2], *role)
	case args[0] == "outcome" && len(pos) == 3:
		return c.update(pos[0], func(s state.State) (events.Event, error) { return rn.AgentOutcome(s, pos[1], pos[2]) })
	case args[0] == "resume" && len(pos) == 2 && *reason != "":
		return c.update(pos[0], func(s state.State) (events.Event, error) { return rn.ResumeAgent(s, pos[1], *reason) })
	}
	return usage("want: agent add <change> <slug> <agent-id> --role implementer | agent outcome <change> <agent-id> <OUTCOME> | agent resume <change> <agent-id> --for check|guidance")
}
