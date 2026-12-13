package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/kentra-io/kentra-rpir/cli/internal/claim"
	"github.com/kentra-io/kentra-rpir/cli/internal/spec"
	"github.com/kentra-io/kentra-rpir/cli/internal/state"
)

func cmdShow(c *ctx, args []string) error {
	fs := flag.NewFlagSet("show", flag.ContinueOnError)
	asJSON := fs.Bool("json", false, "print the derived state.json")
	pos, err := parseArgs(fs, args)
	if err != nil {
		return err
	}
	if len(pos) != 1 {
		return usage("want: show <change> [--json]")
	}
	rel, err := c.change(pos[0])
	if err != nil {
		return err
	}
	s, err := c.load(rel)
	if err != nil {
		return err
	}
	fm, _ := spec.ReadFrontMatter(filepath.Join(c.root, rel, "spec.md"))
	epic := str(fm, "epic")
	var held *claim.Claim
	if cs, err := claim.List(c.root); err != nil {
		fmt.Fprintf(os.Stderr, "rpir: warning: claims unavailable: %v\n", err)
	} else {
		for _, cl := range cs {
			if cl.Change == filepath.Base(rel) {
				held = &cl
			}
		}
	}
	if *asJSON {
		out, err := json.MarshalIndent(struct {
			state.State
			Epic        string       `json:"epic,omitempty"`
			RemoteClaim *claim.Claim `json:"remoteClaim"`
		}{s, epic, held}, "", "  ")
		fmt.Println(string(out))
		return err
	}
	fmt.Printf("change: %s\ntitle: %s\nstatus: %s\nstep: %s\n", s.Change, s.Title, s.Status, s.Step)
	if epic != "" {
		desc := epicOf(c.root, epic)
		fmt.Printf("epic: %s %s\n", epic, desc)
		if desc == missing {
			fmt.Fprintf(os.Stderr, "rpir: warning: epic %s not found; its Backlog.md task goes on the change's own board\n", epic)
		}
	}
	if held != nil {
		fmt.Printf("claim: %s for %s, %s ago\n", held.Label, held.Stage, claim.Age(held.At))
	}
	return nil
}
