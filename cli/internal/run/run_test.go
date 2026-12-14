package run

import (
	"strings"
	"testing"

	"github.com/kentra-io/kentra-rpir/cli/internal/events"
	"github.com/kentra-io/kentra-rpir/cli/internal/state"
)

func fixture() state.State {
	return state.State{
		Change: "c", Status: "implementing",
		Repos: map[string]state.Repo{"r": {}},
		Milestones: map[string]state.Milestone{
			"ready":       {Status: "ready"},
			"implemented": {Status: "implemented"},
			"done":        {Status: "done"},
			"manual":      {Status: "waiting-on-user", Manual: true},
		},
		Agents:  map[string]state.Agent{"l": {Milestone: "ready", Role: "implementer"}, "d": {Milestone: "done", Role: "implementer"}},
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
		{"done not passed", func(s state.State) error { _, e := DoneMilestone(s, "ready", ""); return e }, fixture(), "is ready; it must be implemented"},
		{"done manual wrong", func(s state.State) error {
			s.Milestones["manual"] = state.Milestone{Status: "blocked", Manual: true}
			_, e := DoneMilestone(s, "manual", "")
			return e
		}, fixture(), "must be waiting-on-user"},
		{"block unknown", func(s state.State) error { _, e := BlockMilestone(s, "q", "r"); return e }, fixture(), "unknown milestone"},
		{"block done", func(s state.State) error { _, e := BlockMilestone(s, "done", "r"); return e }, fixture(), "is done"},
		{"block empty", func(s state.State) error { _, e := BlockMilestone(s, "ready", ""); return e }, fixture(), "needs a reason"},
		{"clean unknown", func(s state.State) error { _, e := CleanMilestone(s, "ready"); return e }, fixture(), "not in the dropped list"},
		{"agent unknown ms", func(s state.State) error { _, e := AddAgent(s, "q", "x", "implementer"); return e }, fixture(), "unknown milestone"},
		{"agent done ms", func(s state.State) error { _, e := AddAgent(s, "done", "x", "implementer"); return e }, fixture(), "done"},
		{"agent manual ms", func(s state.State) error { _, e := AddAgent(s, "manual", "x", "implementer"); return e }, fixture(), "manual"},
		{"agent role", func(s state.State) error { _, e := AddAgent(s, "ready", "x", "boss"); return e }, fixture(), "use implementer"},
		{"agent linked elsewhere", func(s state.State) error { _, e := AddAgent(s, "implemented", "l", "implementer"); return e }, fixture(), "agent l is already linked to milestone ready as implementer"},
		{"outcome unlinked", func(s state.State) error { _, e := AgentOutcome(s, "x", "DONE"); return e }, fixture(), "not linked"},
		{"outcome PASS", func(s state.State) error { _, e := AgentOutcome(s, "l", "PASS"); return e }, fixture(), "use one of DONE"},
		{"outcome WAITING", func(s state.State) error { _, e := AgentOutcome(s, "l", "WAITING"); return e }, fixture(), "use one of DONE"},
		{"resume unlinked", func(s state.State) error { _, e := ResumeAgent(s, "x", "check"); return e }, fixture(), "not linked"},
		{"resume reason", func(s state.State) error { _, e := ResumeAgent(s, "l", "retry"); return e }, fixture(), "use check or guidance"},
		{"resume done", func(s state.State) error { _, e := ResumeAgent(s, "d", "check"); return e }, fixture(), "is done"},
		{"fail not implemented", func(s state.State) error { _, e := FailMilestone(s, "ready", "r"); return e }, fixture(), "must be implemented"},
		{"fail empty reason", func(s state.State) error { _, e := FailMilestone(s, "implemented", ""); return e }, fixture(), "needs a reason"},
		{"mode", func(s state.State) error { _, e := SetMode(s, "fast"); return e }, fixture(), "use standard or handsoff"},
		{"pass not implementing", func(s state.State) error {
			s.Status = "in-review"
			_, e := RecordPass(s, state.Pass{Pass: "simplify", Repo: "r"})
			return e
		}, fixture(), "only while it is implementing"},
		{"pass unknown", func(s state.State) error { _, e := RecordPass(s, state.Pass{Pass: "lint", Repo: "r"}); return e }, fixture(), "use conformance, simplify or review"},
		{"pass negative", func(s state.State) error {
			_, e := RecordPass(s, state.Pass{Pass: "simplify", Repo: "r", Fixed: -1})
			return e
		}, fixture(), "0 or more"},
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
		"milestone-done":    func() (string, error) { e, err := DoneMilestone(s, "implemented", "h"); return e.Name, err },
		"milestone-failed":  func() (string, error) { e, err := FailMilestone(s, "implemented", "check failed"); return e.Name, err },
		"milestone-blocked": func() (string, error) { e, err := BlockMilestone(s, "ready", "why"); return e.Name, err },
		"milestone-cleaned": func() (string, error) { e, err := CleanMilestone(s, "gone"); return e.Name, err },
		"agent-added":       func() (string, error) { e, err := AddAgent(s, "ready", "l", "implementer"); return e.Name, err },
		"agent-outcome":     func() (string, error) { e, err := AgentOutcome(s, "l", "BLOCKED"); return e.Name, err },
		"agent-resumed":     func() (string, error) { e, err := ResumeAgent(s, "l", "guidance"); return e.Name, err },
		"mode-set":          func() (string, error) { e, err := SetMode(s, "handsoff"); return e.Name, err },
		"pass-recorded": func() (string, error) {
			e, err := RecordPass(s, state.Pass{Pass: "review", Round: 1, Repo: "r"})
			return e.Name, err
		},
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

func derive(t *testing.T, evs []events.Event) state.State {
	t.Helper()
	s, err := state.Derive(evs)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func readyChange() []events.Event {
	return []events.Event{
		mk("change-created", map[string]any{"change": "c", "status": "implementing"}),
		mk("milestone-added", map[string]any{"slug": "m", "number": 1, "repo": "."}),
	}
}

func TestImplementerRole(t *testing.T) {
	evs := readyChange()
	e, err := AddAgent(derive(t, evs), "m", "i", "implementer")
	if err != nil {
		t.Fatal(err)
	}
	s := derive(t, append(evs, e))
	if s.Agents["i"].Role != "implementer" || s.Agents["i"].Milestone != "m" || s.Milestones["m"].Status != "implementing" {
		t.Fatalf("not linked: %+v %+v", s.Agents, s.Milestones["m"])
	}
	for _, role := range []string{"lead", "verifier"} {
		if _, err := AddAgent(s, "m", role[:1], role); err == nil || !strings.Contains(err.Error(), "implementer") {
			t.Errorf("%s: err = %v", role, err)
		}
	}
}

func TestOldRolesRefused(t *testing.T) {
	fresh := readyChange()
	e, err := AddAgent(derive(t, fresh), "m", "i", "implementer")
	if err != nil {
		t.Fatal(err)
	}
	linked := append(readyChange(), e)
	for _, evs := range [][]events.Event{fresh, linked} {
		for _, role := range []string{"lead", "verifier"} {
			if _, err := AddAgent(derive(t, evs), "m", "x", role); err == nil || !strings.Contains(err.Error(), "implementer") {
				t.Errorf("%s after %d events: err = %v", role, len(evs), err)
			}
		}
	}
}

func TestDoneFromImplemented(t *testing.T) {
	s := state.State{Milestones: map[string]state.Milestone{
		"implemented":  {Status: "implemented"},
		"implementing": {Status: "implementing"},
		"failed":       {Status: "failed"},
		"manual":       {Status: "waiting-on-user", Manual: true},
	}}
	for _, slug := range []string{"implemented", "manual"} {
		if e, err := DoneMilestone(s, slug, ""); err != nil || e.Name != "milestone-done" {
			t.Errorf("%s: %v", slug, err)
		}
	}
	for _, slug := range []string{"implementing", "failed"} {
		if _, err := DoneMilestone(s, slug, ""); err == nil || !strings.Contains(err.Error(), "must be implemented") {
			t.Errorf("%s: err = %v", slug, err)
		}
	}
}
