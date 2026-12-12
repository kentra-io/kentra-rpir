package main

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kentra-io/kentra-rpir/cli/internal/spec"
)

func TestListJSON(t *testing.T) {
	dir := t.TempDir()
	want := map[string]string{"a": "draft", "b": "planned", "c": "done"}
	for n, s := range want {
		writeSpec(t, dir, n, s)
	}
	var got struct {
		Changes []struct {
			Change     string
			Type       string
			Status     string
			Milestones map[string]int
		}
	}
	if err := json.Unmarshal([]byte(mustRun(t, dir, "list", "--json")), &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Changes) != 3 {
		t.Fatalf("got %+v", got)
	}
	for _, c := range got.Changes {
		n := c.Change[len("rpir/changes/"):]
		if c.Status != want[n] || c.Type != "feature" || c.Milestones["total"] != 0 {
			t.Fatalf("%s: %+v", n, c)
		}
	}
}

func writeEpic(t *testing.T, root, name string, changes ...string) {
	t.Helper()
	write(t, filepath.Join(root, "rpir", "changes", name, "spec.md"),
		"---\ntitle: "+name+"\ntype: epic\nstatus: agreed\ntier: standard\nchanges: ["+strings.Join(changes, ", ")+"]\n---\n")
}

func TestEpicListsMissingChange(t *testing.T) {
	dir := t.TempDir()
	writeSpec(t, dir, "one", "planned")
	writeEpic(t, dir, "epic", ".#one", ".#gone")
	out := mustRun(t, dir, "list")
	if !strings.Contains(out, ".#one  planned") || !strings.Contains(out, ".#gone  (missing)") {
		t.Fatalf("list output:\n%s", out)
	}
}

func TestEpicInShowAndList(t *testing.T) {
	base := t.TempDir()
	a, b := filepath.Join(base, "a"), filepath.Join(base, "b")
	writeSpec(t, a, "one", "draft")
	writeEpic(t, a, "epic", ".#one", "../b#two")
	writeSpec(t, b, "two", "planned")
	if err := spec.SetField(filepath.Join(b, "rpir/changes/two/spec.md"), "epic", "../a#epic"); err != nil {
		t.Fatal(err)
	}
	if out := mustRun(t, b, "show", "two"); !strings.Contains(out, "epic: ../a#epic") {
		t.Fatalf("show output:\n%s", out)
	}
	var got struct {
		Changes []struct {
			Change  string
			Changes []struct{ Ref, Status string }
		}
	}
	if err := json.Unmarshal([]byte(mustRun(t, a, "list", "--json")), &got); err != nil {
		t.Fatal(err)
	}
	for _, c := range got.Changes {
		if c.Change == "rpir/changes/epic" {
			if len(c.Changes) != 2 || c.Changes[0].Status != "draft" || c.Changes[1].Ref != "../b#two" || c.Changes[1].Status != "planned" {
				t.Fatalf("epic changes: %+v", c.Changes)
			}
			return
		}
	}
	t.Fatalf("no epic in %+v", got)
}
