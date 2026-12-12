package main

import (
	"flag"

	"github.com/kentra-io/kentra-rpir/cli/internal/events"
	rn "github.com/kentra-io/kentra-rpir/cli/internal/run"
	"github.com/kentra-io/kentra-rpir/cli/internal/state"
)

func (c *ctx) addAgent(change, slug, id, role string) error {
	return c.update(change, func(s state.State) (events.Event, error) { return rn.AddAgent(s, slug, id, role) })
}

func cmdAgent(c *ctx, args []string) error {
	if len(args) == 0 {
		return usage("want: agent add|outcome ...")
	}
	fs := flag.NewFlagSet("agent", flag.ContinueOnError)
	role := fs.String("role", "", "lead or verifier")
	pos, err := parseArgs(fs, args[1:])
	if err != nil {
		return err
	}
	switch {
	case args[0] == "add" && len(pos) == 3 && *role != "":
		return c.addAgent(pos[0], pos[1], pos[2], *role)
	case args[0] == "outcome" && len(pos) == 3:
		return c.update(pos[0], func(s state.State) (events.Event, error) { return rn.AgentOutcome(s, pos[1], pos[2]) })
	}
	return usage("want: agent add <change> <slug> <agent-id> --role lead|verifier | agent outcome <change> <agent-id> <OUTCOME>")
}
