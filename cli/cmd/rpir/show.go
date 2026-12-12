package main

import (
	"encoding/json"
	"flag"
	"fmt"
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
	if *asJSON {
		out, err := json.MarshalIndent(s, "", "  ")
		fmt.Println(string(out))
		return err
	}
	fmt.Printf("change: %s\ntitle: %s\nstatus: %s\nstep: %s\n", s.Change, s.Title, s.Status, s.Step)
	return nil
}
