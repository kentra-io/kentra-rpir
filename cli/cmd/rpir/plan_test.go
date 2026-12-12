package main

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kentra-io/kentra-rpir/cli/internal/state"
	"github.com/kentra-io/kentra-rpir/cli/internal/testtool"
)

const testChange = "2026-12-01-foo"

type msSpec struct{ slug, deps, caseName string }

// planYAML renders a valid plan whose milestones are numbered in order.
func planYAML(ms ...msSpec) string {
	var b strings.Builder
	b.WriteString("schemaVersion: 0.5.0\ndescription: |\n  An invented tool.\nmilestones:\n")
	for i, m := range ms {
		fmt.Fprintf(&b, `  - number: %d
    slug: %s
    goal: Goal of %s
    description: |
      Why: %s.
    deliverables: |
      %s.go
    contract:
      check: "go test ./..."
      criteria:
        - name: %q
          given: "x"
          when: "y"
          then: "z"
      paths: ["%s/**"]
    depends-on: [%s]
`, i+1, m.slug, m.slug, m.slug, m.slug, m.caseName, m.slug, m.deps)
	}
	return b.String()
}

// plannedRepo makes a git repo with the change planned and plan.yaml written (not committed).
func plannedRepo(t *testing.T, plan string) string {
	t.Helper()
	gitSetup(t)
	testtool.Require(t, "milestoned-plan-dag")
	work, _ := newRepo(t, false)
	writeSpec(t, work, testChange, "planned")
	write(t, filepath.Join(work, "rpir/changes", testChange, "plan.yaml"), plan)
	commitAll(t, work, "change")
	return work
}

func showJSON(t *testing.T, dir string) state.State {
	t.Helper()
	var s state.State
	if err := json.Unmarshal([]byte(mustRun(t, dir, "show", testChange, "--json")), &s); err != nil {
		t.Fatal(err)
	}
	return s
}

func TestSyncReadsIntegrationPlan(t *testing.T) {
	work := plannedRepo(t, planYAML(msSpec{"alpha", "", "a_test.go::TestA"}))
	testtool.Git(t, work, "worktree", "add", "-q", filepath.Join(work, ".worktrees/foo"), "-b", "rpir/foo")
	write(t, filepath.Join(work, ".worktrees/foo/rpir/changes", testChange, "plan.yaml"),
		planYAML(msSpec{"alpha", "", "a_test.go::TestA"}, msSpec{"beta", "alpha", "b_test.go::TestB"}))

	if out := mustRun(t, work, "plan", "sync", testChange); out != "synced: 2 added, 0 updated, 0 dropped\n" {
		t.Fatalf("out %q", out)
	}
	if _, ok := showJSON(t, work).Milestones["beta"]; !ok {
		t.Fatal("beta missing")
	}
}
