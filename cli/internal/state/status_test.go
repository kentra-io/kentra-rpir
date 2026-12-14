package state

import (
	"testing"

	"github.com/kentra-io/kentra-rpir/cli/internal/events"
)

type F = map[string]any

func created() events.Event {
	return ev(1, "change-created", F{"change": "c", "title": "T", "tier": "standard", "status": "implementing"})
}

func added(sec int, slug string, manual bool, deps ...string) events.Event {
	return ev(sec, "milestone-added", F{"slug": slug, "number": 1, "goal": "g", "repo": "r", "dependsOn": deps, "manual": manual, "content": "c", "contract": "k"})
}

func impl(sec int, id string) []events.Event {
	return []events.Event{ev(sec, "agent-added", F{"id": id, "milestone": "a", "role": "implementer"})}
}

func resumed(sec int, id, reason string) events.Event {
	return ev(sec, "agent-resumed", F{"id": id, "milestone": "a", "for": reason})
}

func outcome(sec int, id, o string) events.Event {
	return ev(sec, "agent-outcome", F{"id": id, "outcome": o})
}

func seq(parts ...any) []events.Event {
	out := []events.Event{created()}
	for _, p := range parts {
		switch v := p.(type) {
		case events.Event:
			out = append(out, v)
		case []events.Event:
			out = append(out, v...)
		}
	}
	return out
}

func TestMilestoneStatusFromEvents(t *testing.T) {
	tests := []struct {
		want string
		evs  []events.Event
	}{
		{"waiting", seq(added(2, "z", false), added(3, "a", false, "z"))},
		{"ready", seq(added(2, "a", false))},
		{"waiting-on-user", seq(added(2, "a", true))},
		{"implementing", seq(added(2, "a", false), impl(3, "l"))},
		{"implemented", seq(added(2, "a", false), impl(3, "l"), outcome(4, "l", "DONE_WITH_CONCERNS"))},
		{"failed", seq(added(2, "a", false), impl(3, "l"), outcome(4, "l", "DONE"), ev(5, "milestone-failed", F{"slug": "a", "reason": "r"}))},
		{"fixing", seq(added(2, "a", false), impl(3, "l"), outcome(4, "l", "DONE"), ev(5, "milestone-failed", F{"slug": "a", "reason": "r"}), ev(7, "agent-started", F{"id": "l"}))},
		{"blocked", seq(added(2, "a", false), impl(3, "l"), outcome(4, "l", "NEEDS_CONTEXT"))},
		{"blocked", seq(added(2, "a", false), ev(3, "milestone-blocked", F{"slug": "a", "reason": "x"}))},
		{"done", seq(added(2, "a", false), impl(3, "l"), outcome(4, "l", "DONE"), ev(7, "milestone-done", F{"slug": "a"}), outcome(8, "l", "BLOCKED"))},
		{"ready", seq(added(2, "z", false), added(3, "a", false, "z"), ev(4, "milestone-done", F{"slug": "z"}))},
	}
	for _, tc := range tests {
		s, err := Derive(tc.evs)
		if err != nil || s.Milestones["a"].Status != tc.want {
			t.Errorf("want %s, got %q (%v)", tc.want, s.Milestones["a"].Status, err)
		}
	}
	for _, st := range MilestoneStatuses {
		found := false
		for _, tc := range tests {
			found = found || tc.want == st
		}
		if !found {
			t.Errorf("status %s untested", st)
		}
	}
}

func TestTimersAndRounds(t *testing.T) {
	s, err := Derive(seq(
		added(2, "a", false),
		impl(10, "l"),
		ev(11, "agent-started", F{"id": "l"}),
		ev(12, "agent-stopped", F{"id": "l"}),
		outcome(20, "l", "DONE"),
		ev(30, "milestone-failed", F{"slug": "a", "reason": "r"}),
		resumed(31, "l", "check"),
		ev(32, "agent-stopped", F{"id": "l"}),
		outcome(40, "l", "DONE"),
	))
	if err != nil {
		t.Fatal(err)
	}
	m := s.Milestones["a"]
	if m.Ms != (Ms{Implementing: 10000, Fixing: 9000}) || m.Iterations != 1 || s.Agents["l"].Rounds != 1 || m.Status != "implemented" {
		t.Fatalf("%+v", m)
	}
}

func TestImplementerGateFlow(t *testing.T) {
	evs := seq(added(2, "a", false), impl(3, "l"))
	steps := []struct {
		e    events.Event
		want string
	}{
		{events.Event{}, "implementing"},
		{outcome(4, "l", "DONE"), "implemented"},
		{ev(5, "milestone-failed", F{"slug": "a", "reason": "check failed"}), "failed"},
		{resumed(6, "l", "check"), "fixing"},
		{outcome(7, "l", "DONE"), "implemented"},
		{ev(8, "milestone-done", F{"slug": "a"}), "done"},
	}
	var m Milestone
	for _, st := range steps {
		if st.e.Name != "" {
			evs = append(evs, st.e)
		}
		s, err := Derive(evs)
		if err != nil {
			t.Fatal(err)
		}
		m = s.Milestones["a"]
		if m.Status != st.want || m.Status == "verifying" || m.Status == "passed" {
			t.Fatalf("after %s: want %s, got %s", st.e.Name, st.want, m.Status)
		}
	}
	if m.Iterations != 1 {
		t.Fatalf("iterations %d, want 1", m.Iterations)
	}
}

func TestIterationsCountResumes(t *testing.T) {
	evs := seq(added(2, "a", false), impl(3, "l"))
	steps := []struct {
		e    events.Event
		want int
	}{
		{resumed(4, "l", "check"), 1},
		{resumed(5, "l", "guidance"), 2},
		{impl(6, "l2")[0], 2},
		{outcome(7, "l2", "BLOCKED"), 2},
		{ev(8, "status-changed", F{"status": "blocked"}), 2},
		{ev(9, "status-changed", F{"status": "implementing"}), 0},
	}
	for _, st := range steps {
		evs = append(evs, st.e)
		s, err := Derive(evs)
		if err != nil {
			t.Fatal(err)
		}
		if got := s.Milestones["a"].Iterations; got != st.want {
			t.Fatalf("after %s: iterations %d, want %d", st.e.Name, got, st.want)
		}
	}
}

func TestResumeClearsBlockedReason(t *testing.T) {
	s, err := Derive(seq(added(2, "a", false), impl(3, "l"),
		ev(4, "milestone-blocked", F{"slug": "a", "reason": "iteration limit"}), resumed(5, "l", "guidance")))
	if err != nil {
		t.Fatal(err)
	}
	if m := s.Milestones["a"]; m.Status != "implementing" || m.BlockedReason != "" {
		t.Fatalf("status %q, blockedReason %q", m.Status, m.BlockedReason)
	}
}
