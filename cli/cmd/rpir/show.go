package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"path/filepath"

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
	if *asJSON {
		out, err := json.MarshalIndent(struct {
			state.State
			Epic string `json:"epic,omitempty"`
		}{s, epic}, "", "  ")
		fmt.Println(string(out))
		return err
	}
	fmt.Printf("change: %s\ntitle: %s\nstatus: %s\nstep: %s\n", s.Change, s.Title, s.Status, s.Step)
	if epic != "" {
		fmt.Printf("epic: %s %s\n", epic, epicOf(c.root, epic))
	}
	return nil
}
