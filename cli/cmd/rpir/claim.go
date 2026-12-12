package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"slices"

	"github.com/kentra-io/kentra-rpir/cli/internal/claim"
	"github.com/kentra-io/kentra-rpir/cli/internal/project"
	"github.com/kentra-io/kentra-rpir/cli/internal/tracker"
)

func cmdClaim(c *ctx, args []string) error {
	if len(args) == 0 {
		return usage("want: claim take|release|list")
	}
	sub, rest := args[0], args[1:]
	if !slices.Contains([]string{"take", "release", "list"}, sub) {
		return usage("unknown claim command %q", sub)
	}
	fs := flag.NewFlagSet("claim "+sub, flag.ContinueOnError)
	stage := fs.String("stage", "", "plan|implement|review|complete|amend")
	force := fs.Bool("force", false, "release a claim another machine holds")
	asJSON := fs.Bool("json", false, "print JSON")
	pos, err := parseArgs(fs, rest)
	if err != nil {
		return err
	}
	if sub == "list" && len(pos) != 0 || sub != "list" && len(pos) != 1 {
		return usage("want: claim take <change> --stage S | release <change> [--force] | list [--json]")
	}
	if sub == "take" && !slices.Contains([]string{"plan", "implement", "review", "complete", "amend"}, *stage) {
		return usage("claim take wants --stage plan|implement|review|complete|amend")
	}
	if !project.HasRemote(c.root) {
		fmt.Println("skipping claims: no remote origin")
		return nil
	}
	if sub == "list" {
		claims, err := claim.List(c.root)
		if err != nil {
			return fail("%v", err)
		}
		if *asJSON {
			out, err := json.MarshalIndent(map[string]any{"claims": claims}, "", "  ")
			fmt.Println(string(out))
			return err
		}
		for _, cl := range claims {
			fmt.Printf("%s  %s\n", cl.Change, claimText(cl))
		}
		return nil
	}
	rel, err := c.change(pos[0])
	if err != nil {
		return err
	}
	if _, err := c.load(rel); err != nil {
		return err
	}
	if sub == "release" {
		if err := claim.Release(c.root, rel, *force); err != nil {
			return fail("%v", err)
		}
		if tracker.Enabled(c.root) {
			if err := tracker.Restore(c.root, rel); err != nil {
				tracker.Warn(err)
			}
		}
		fmt.Println("released")
		return nil
	}
	held, err := claim.Held(c.root, rel)
	if err != nil {
		return fail("%v", err)
	}
	if _, err := claim.Take(c.root, rel, *stage); err != nil {
		return fail("%v", err)
	}
	if held && *stage == "amend" {
		fmt.Println("held")
	} else {
		fmt.Println("taken")
	}
	return nil
}

func claimText(cl claim.Claim) string {
	return fmt.Sprintf("claimed by %s for %s, %s ago", cl.Label, cl.Stage, claim.Age(cl.At))
}
