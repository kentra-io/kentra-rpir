package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/kentra-io/kentra-rpir/cli/internal/claim"
	"github.com/kentra-io/kentra-rpir/cli/internal/spec"
)

type listed struct {
	Change     string         `json:"change"`
	Title      string         `json:"title"`
	Type       string         `json:"type"`
	Status     string         `json:"status"`
	Milestones map[string]int `json:"milestones"`
	Epic       string         `json:"epic,omitempty"`
	Changes    []epicChange   `json:"changes,omitempty"`
	Claim      *claim.Claim   `json:"claim,omitempty"`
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
	claims := map[string]claim.Claim{}
	if cs, err := claim.List(c.root); err != nil {
		fmt.Fprintf(os.Stderr, "rpir: warning: claims unavailable: %v\n", err)
	} else {
		for _, cl := range cs {
			claims[cl.Change] = cl
		}
	}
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
		it := listed{Change: rel, Title: s.Title, Type: str(fm, "type"), Status: s.Status, Milestones: ms, Epic: str(fm, "epic")}
		if cl, ok := claims[e.Name()]; ok {
			it.Claim = &cl
		}
		if it.Type == "epic" {
			it.Changes = epicChanges(c.root, fm)
		}
		items = append(items, it)
	}
	if *asJSON {
		out, err := json.MarshalIndent(map[string]any{"changes": items}, "", "  ")
		if err != nil {
			return err
		}
		fmt.Println(string(out))
	} else {
		for _, it := range items {
			fmt.Printf("%s  %s  milestones %d/%d", filepath.Base(it.Change), it.Status, it.Milestones["done"], it.Milestones["total"])
			if it.Epic != "" {
				fmt.Printf("  epic %s", it.Epic)
			}
			if it.Claim != nil {
				fmt.Printf("  %s", claimText(*it.Claim))
			}
			fmt.Println()
			for _, ch := range it.Changes {
				fmt.Printf("  %s  %s\n", ch.Ref, ch.Status)
			}
		}
	}
	if failed {
		return fail("some changes could not be listed")
	}
	return nil
}
