package main

import (
	"flag"
	"strconv"
	"strings"

	"github.com/kentra-io/kentra-rpir/cli/internal/events"
	rn "github.com/kentra-io/kentra-rpir/cli/internal/run"
	"github.com/kentra-io/kentra-rpir/cli/internal/state"
)

const passUsage = "want: pass record <change> conformance|simplify|review --repo <repo> [--round <n>] --found <group>=<n>[,...] --fixed <n> --declined <n> --open <n> --lines <n>"

func cmdPass(c *ctx, args []string) error {
	if len(args) == 0 || args[0] != "record" {
		return usage(passUsage)
	}
	fs := flag.NewFlagSet("pass", flag.ContinueOnError)
	repo := fs.String("repo", "", "repository the pass ran over")
	round := fs.Int("round", 0, "review round, from 1")
	found := fs.String("found", "", "findings per group")
	fixed := fs.Int("fixed", 0, "findings fixed")
	declined := fs.Int("declined", 0, "findings declined")
	open := fs.Int("open", 0, "findings left open")
	lines := fs.Int("lines", 0, "lines the fixes changed")
	pos, err := parseArgs(fs, args[1:])
	if err != nil {
		return err
	}
	set := map[string]bool{}
	fs.Visit(func(f *flag.Flag) { set[f.Name] = true })
	for _, name := range []string{"repo", "found", "fixed", "declined", "open", "lines"} {
		if !set[name] {
			return usage("pass record needs --%s", name)
		}
	}
	if len(pos) != 2 {
		return usage(passUsage)
	}
	groups := map[string]int{}
	for _, kv := range strings.Split(*found, ",") {
		if kv == "" {
			continue
		}
		g, n, ok := strings.Cut(kv, "=")
		count, err := strconv.Atoi(n)
		if !ok || err != nil {
			return usage("--found wants <group>=<n>, got %q", kv)
		}
		groups[g] = count
	}
	p := state.Pass{Pass: pos[1], Round: *round, Repo: *repo, Found: groups, Fixed: *fixed, Declined: *declined, Open: *open, LinesChanged: *lines}
	return c.update(pos[0], func(s state.State) (events.Event, error) { return rn.RecordPass(s, p) })
}
