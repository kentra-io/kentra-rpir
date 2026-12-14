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
	mustRun(t, work, "agent", "add", testChange, "alpha", "L", "--role", "implementer")
	write(t, filepath.Join(work, "rpir/changes", testChange, "plan.yaml"), planYAML(msSpec{"alpha", "", "a_test.go::TestA2"}))
	mustRun(t, work, "plan", "sync", testChange)
	if !showJSON(t, work).Milestones["alpha"].ContractChanged {
		t.Fatal("contractChanged not set")
	}
	mustRun(t, work, "agent", "add", testChange, "alpha", "L", "--role", "implementer")
	if showJSON(t, work).Milestones["alpha"].ContractChanged {
		t.Fatal("contractChanged not cleared")
	}
}

func TestAgentAddOnLinkedIdRefused(t *testing.T) {
	work := plannedRepo(t, planYAML(msSpec{"m1", "", "a_test.go::TestA"}, msSpec{"m2", "", "b_test.go::TestB"}))
	mustRun(t, work, "plan", "sync", testChange)
	mustRun(t, work, "agent", "add", testChange, "m1", "L", "--role", "implementer")
	for _, args := range [][]string{
		{"agent", "add", testChange, "m2", "L", "--role", "implementer"},
	} {
		_, errOut, code := testtool.Run(t, work, args...)
		if code != 1 || !strings.Contains(errOut, "milestone m1 as implementer") {
			t.Fatalf("%v: exit %d, stderr %q", args, code, errOut)
		}
	}
}

func TestResumeAndFail(t *testing.T) {
	work := plannedRepo(t, planYAML(msSpec{"alpha", "", "a_test.go::TestA"}))
	mustRun(t, work, "plan", "sync", testChange)
	mustRun(t, work, "agent", "add", testChange, "alpha", "I", "--role", "implementer")
	mustRun(t, work, "agent", "outcome", testChange, "I", "DONE")
	mustRun(t, work, "milestone", "fail", testChange, "alpha", "--reason", "check failed")
	mustRun(t, work, "agent", "resume", testChange, "I", "--for", "check")
	if m := showJSON(t, work).Milestones["alpha"]; m.Status != "fixing" || m.Iterations != 1 {
		t.Fatalf("alpha: %+v", m)
	}
	for _, tc := range []struct {
		want string
		args []string
	}{
		{"check or guidance", []string{"agent", "resume", testChange, "I", "--for", "later"}},
		{"implemented", []string{"milestone", "fail", testChange, "alpha", "--reason", "r"}},
		{"implementer", []string{"agent", "add", testChange, "alpha", "X", "--role", "lead"}},
	} {
		_, errOut, code := testtool.Run(t, work, tc.args...)
		if code != 1 || !strings.Contains(errOut, tc.want) {
			t.Fatalf("%v: exit %d, stderr %q", tc.args, code, errOut)
		}
	}
}
