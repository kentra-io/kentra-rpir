package main

import (
	"flag"

	"github.com/kentra-io/kentra-rpir/cli/internal/events"
	rn "github.com/kentra-io/kentra-rpir/cli/internal/run"
	"github.com/kentra-io/kentra-rpir/cli/internal/state"
)

func cmdRepo(c *ctx, args []string) error {
	if len(args) == 0 {
		return usage("want: repo add|head ...")
	}
	fs := flag.NewFlagSet("repo", flag.ContinueOnError)
	integration := fs.String("integration", "", "integration worktree path")
	branch := fs.String("branch", "", "integration branch")
	base := fs.String("base", "", "base sha")
	pos, err := parseArgs(fs, args[1:])
	if err != nil {
		return err
	}
	switch {
	case args[0] == "add" && len(pos) == 2 && *integration != "" && *branch != "" && *base != "":
		return c.update(pos[0], func(s state.State) (events.Event, error) {
			return rn.AddRepo(s, pos[1], *integration, *branch, *base)
		})
	case args[0] == "head" && len(pos) == 3:
		return c.update(pos[0], func(s state.State) (events.Event, error) { return rn.RepoHead(s, pos[1], pos[2]) })
	}
	return usage("want: repo add <change> <repo> --integration <path> --branch <name> --base <sha> | repo head <change> <repo> <sha>")
}
