package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/kentra-io/kentra-rpir/cli/internal/spec"
)

type listed struct {
	Change     string         `json:"change"`
	Title      string         `json:"title"`
	Type       string         `json:"type"`
	Status     string         `json:"status"`
	Milestones map[string]int `json:"milestones"`
}

func cmdList(c *ctx, args []string) error {
	fs := flag.NewFlagSet("list", flag.ContinueOnError)
	asJSON := fs.Bool("json", false, "print JSON")
	pos, err := parseArgs(fs, args)
	if err != nil {
		return err
	}
	if len(pos) != 0 {
		return usage("list takes no arguments")
	}
	entries, err := os.ReadDir(filepath.Join(c.root, "rpir", "changes"))
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].Name() < entries[j].Name() })
	items := []listed{}
	failed := false
	for _, e := range entries {
		rel := "rpir/changes/" + e.Name()
		specPath := filepath.Join(c.root, rel, "spec.md")
		if _, err := os.Stat(specPath); err != nil {
			continue
		}
		s, err := c.load(rel)
		if err != nil {
			fmt.Fprintf(os.Stderr, "rpir: %s: %v\n", rel, err)
			failed = true
			continue
		}
		fm, _ := spec.ReadFrontMatter(specPath)
		ms := map[string]int{"total": len(s.Milestones)}
		for _, m := range s.Milestones {
			ms[m.Status]++
		}
		items = append(items, listed{rel, s.Title, str(fm, "type"), s.Status, ms})
	}
	if *asJSON {
		out, err := json.MarshalIndent(map[string]any{"changes": items}, "", "  ")
		if err != nil {
			return err
		}
		fmt.Println(string(out))
	} else {
		for _, it := range items {
			fmt.Printf("%s  %s  milestones %d/%d\n", filepath.Base(it.Change), it.Status, it.Milestones["done"], it.Milestones["total"])
		}
	}
	if failed {
		return fail("some changes could not be listed")
	}
	return nil
}
