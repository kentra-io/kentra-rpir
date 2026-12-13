package run

import (
	"strings"
	"testing"

	"github.com/kentra-io/kentra-rpir/cli/internal/state"
)

func fixture() state.State {
	return state.State{
		Change: "c", Status: "implementing",
		Repos: map[string]state.Repo{"r": {}},
		Milestones: map[string]state.Milestone{
			"ready":  {Status: "ready"},
			"passed": {Status: "passed"},
			"done":   {Status: "done"},
			"manual": {Status: "waiting-on-user", Manual: true},
		},
		Agents:  map[string]state.Agent{"l": {Milestone: "ready", Role: "lead"}, "v": {Milestone: "ready", Role: "verifier"}},
		Dropped: []state.Dropped{{Slug: "gone"}},
	}
}

func TestRefusals(t *testing.T) {
	imp := fixture()
	imp.ImportedStatus = "implementing"
	tests := []struct {
		name string
		call func(state.State) error
		s    state.State
		want string
	}{
		{"repo imported", func(s state.State) error { _, e := AddRepo(s, "r", "i", "b", "x"); return e }, imp, "c was imported while implementing; finish implement on the machine that started it"},
		{"start imported", func(s state.State) error { _, e := StartMilestone(s, "ready", "w", "b", "x"); return e }, imp, "was imported while implementing"},
		{"head unknown repo", func(s state.State) error { _, e := RepoHead(s, "q", "h"); return e }, fixture(), "not added"},
		{"start unknown", func(s state.State) error { _, e := StartMilestone(s, "q", "w", "b", "x"); return e }, fixture(), "unknown milestone"},
		{"start done", func(s state.State) error { _, e := StartMilestone(s, "done", "w", "b", "x"); return e }, fixture(), "is done"},
		{"start manual", func(s state.State) error { _, e := StartMilestone(s, "manual", "w", "b", "x"); return e }, fixture(), "is manual"},
		{"done unknown", func(s state.State) error { _, e := DoneMilestone(s, "q", ""); return e }, fixture(), "unknown milestone"},
		{"done done", func(s state.State) error { _, e := DoneMilestone(s, "done", ""); return e }, fixture(), "already done"},
		{"done not passed", func(s state.State) error { _, e := DoneMilestone(s, "ready", ""); return e }, fixture(), "is ready; it must be passed"},
		{"done manual wrong", func(s state.State) error {
			s.Milestones["manual"] = state.Milestone{Status: "blocked", Manual: true}
			_, e := DoneMilestone(s, "manual", "")
			return e
		}, fixture(), "must be waiting-on-user"},
		{"block unknown", func(s state.State) error { _, e := BlockMilestone(s, "q", "r"); return e }, fixture(), "unknown milestone"},
		{"block done", func(s state.State) error { _, e := BlockMilestone(s, "done", "r"); return e }, fixture(), "is done"},
		{"block empty", func(s state.State) error { _, e := BlockMilestone(s, "ready", ""); return e }, fixture(), "needs a reason"},
		{"clean unknown", func(s state.State) error { _, e := CleanMilestone(s, "ready"); return e }, fixture(), "not in the dropped list"},
		{"agent unknown ms", func(s state.State) error { _, e := AddAgent(s, "q", "x", "lead"); return e }, fixture(), "unknown milestone"},
		{"agent done ms", func(s state.State) error { _, e := AddAgent(s, "done", "x", "lead"); return e }, fixture(), "done"},
		{"agent manual ms", func(s state.State) error { _, e := AddAgent(s, "manual", "x", "lead"); return e }, fixture(), "manual"},
		{"agent role", func(s state.State) error { _, e := AddAgent(s, "ready", "x", "boss"); return e }, fixture(), "use lead or verifier"},
		{"agent linked elsewhere", func(s state.State) error { _, e := AddAgent(s, "passed", "l", "lead"); return e }, fixture(), "agent l is already linked to milestone ready as lead"},
		{"agent linked other role", func(s state.State) error { _, e := AddAgent(s, "ready", "l", "verifier"); return e }, fixture(), "agent l is already linked to milestone ready as lead"},
		{"outcome unlinked", func(s state.State) error { _, e := AgentOutcome(s, "x", "DONE"); return e }, fixture(), "not linked"},
		{"outcome lead PASS", func(s state.State) error { _, e := AgentOutcome(s, "l", "PASS"); return e }, fixture(), "use one of DONE"},
		{"outcome verifier WAITING", func(s state.State) error { _, e := AgentOutcome(s, "v", "WAITING"); return e }, fixture(), "use one of PASS"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.call(tc.s); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("err = %v, want %q", err, tc.want)
			}
		})
	}
}

func TestAccepted(t *testing.T) {
	s := fixture()
	s.Status = "implementing"
	calls := map[string]func() (string, error){
		"repo-added":        func() (string, error) { e, err := AddRepo(s, "r", "i", "b", "x"); return e.Name, err },
		"repo-head":         func() (string, error) { e, err := RepoHead(s, "r", "h"); return e.Name, err },
		"milestone-started": func() (string, error) { e, err := StartMilestone(s, "ready", "w", "b", "x"); return e.Name, err },
		"milestone-done":    func() (string, error) { e, err := DoneMilestone(s, "passed", "h"); return e.Name, err },
		"milestone-blocked": func() (string, error) { e, err := BlockMilestone(s, "ready", "why"); return e.Name, err },
		"milestone-cleaned": func() (string, error) { e, err := CleanMilestone(s, "gone"); return e.Name, err },
		"agent-added":       func() (string, error) { e, err := AddAgent(s, "ready", "l", "lead"); return e.Name, err },
		"agent-outcome":     func() (string, error) { e, err := AgentOutcome(s, "v", "FAIL"); return e.Name, err },
	}
	for want, f := range calls {
		if got, err := f(); err != nil || got != want {
			t.Errorf("%s: got %q, %v", want, got, err)
		}
	}
	if e, err := DoneMilestone(s, "manual", ""); err != nil || e.Name != "milestone-done" {
		t.Errorf("manual done: %v", err)
	}
}
