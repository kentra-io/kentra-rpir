package main

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/kentra-io/kentra-rpir/cli/internal/testtool"
)

func TestAgentAddSameLinkClearsContractChanged(t *testing.T) {
	work := plannedRepo(t, planYAML(msSpec{"alpha", "", "a_test.go::TestA"}))
	mustRun(t, work, "plan", "sync", testChange)
	mustRun(t, work, "agent", "add", testChange, "alpha", "L", "--role", "lead")
	write(t, filepath.Join(work, "rpir/changes", testChange, "plan.yaml"), planYAML(msSpec{"alpha", "", "a_test.go::TestA2"}))
	mustRun(t, work, "plan", "sync", testChange)
	if !showJSON(t, work).Milestones["alpha"].ContractChanged {
		t.Fatal("contractChanged not set")
	}
	mustRun(t, work, "agent", "add", testChange, "alpha", "L", "--role", "lead")
	if showJSON(t, work).Milestones["alpha"].ContractChanged {
		t.Fatal("contractChanged not cleared")
	}
}

func TestAgentAddOnLinkedIdRefused(t *testing.T) {
	work := plannedRepo(t, planYAML(msSpec{"m1", "", "a_test.go::TestA"}, msSpec{"m2", "", "b_test.go::TestB"}))
	mustRun(t, work, "plan", "sync", testChange)
	mustRun(t, work, "agent", "add", testChange, "m1", "L", "--role", "lead")
	for _, args := range [][]string{
		{"agent", "add", testChange, "m2", "L", "--role", "lead"},
		{"agent", "add", testChange, "m1", "L", "--role", "verifier"},
	} {
		_, errOut, code := testtool.Run(t, work, args...)
		if code != 1 || !strings.Contains(errOut, "milestone m1 as lead") {
			t.Fatalf("%v: exit %d, stderr %q", args, code, errOut)
		}
	}
}
