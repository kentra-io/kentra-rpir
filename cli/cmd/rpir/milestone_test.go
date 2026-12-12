package main

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/kentra-io/kentra-rpir/cli/internal/testtool"
)

func TestStartRefusedOnImportedImplementing(t *testing.T) {
	dir := t.TempDir()
	writeSpec(t, dir, testChange, "implementing")
	mustRun(t, dir, "show", testChange)
	log := filepath.Join(dir, "rpir/changes", testChange, ".local/events.jsonl")
	for _, args := range [][]string{
		{"milestone", "start", testChange, "m", "--worktree", "w", "--branch", "b", "--base", "x"},
		{"repo", "add", testChange, ".", "--integration", "i", "--branch", "b", "--base", "x"},
	} {
		before := read(t, log)
		_, errOut, code := testtool.Run(t, dir, args...)
		if code != 1 || !strings.Contains(errOut, "finish implement on the machine that started it") {
			t.Fatalf("%v: exit %d, stderr %q", args, code, errOut)
		}
		if read(t, log) != before {
			t.Fatalf("%v changed the log", args)
		}
	}
}

func TestManualMilestone(t *testing.T) {
	work := plannedRepo(t, planYAML(msSpec{"alpha", "", "a_test.go::TestA"}, msSpec{"review", "alpha", "human: look"}))
	mustRun(t, work, "plan", "sync", testChange)
	if s := showJSON(t, work); s.Milestones["review"].Status != "waiting" || !s.Milestones["review"].Manual {
		t.Fatalf("review: %+v", s.Milestones["review"])
	}
	mustRun(t, work, "agent", "add", testChange, "alpha", "L", "--role", "lead")
	mustRun(t, work, "agent", "outcome", testChange, "L", "DONE")
	mustRun(t, work, "agent", "add", testChange, "alpha", "V", "--role", "verifier")
	mustRun(t, work, "agent", "outcome", testChange, "V", "PASS")
	mustRun(t, work, "milestone", "done", testChange, "alpha")
	if st := showJSON(t, work).Milestones["review"].Status; st != "waiting-on-user" {
		t.Fatalf("status %s", st)
	}
	mustRun(t, work, "milestone", "done", testChange, "review")
	m := showJSON(t, work).Milestones["review"]
	if m.Status != "done" || len(m.Agents) != 0 {
		t.Fatalf("review: %+v", m)
	}
}
