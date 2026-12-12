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

func lead(sec int, id string) []events.Event {
	return []events.Event{ev(sec, "agent-added", F{"id": id, "milestone": "a", "role": "lead"})}
}

func verifier(sec int) events.Event {
	return ev(sec, "agent-added", F{"id": "v", "milestone": "a", "role": "verifier"})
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
		{"implementing", seq(added(2, "a", false), lead(3, "l"))},
		{"implementing", seq(added(2, "a", false), lead(3, "l"), outcome(4, "l", "WAITING"))},
		{"implemented", seq(added(2, "a", false), lead(3, "l"), outcome(4, "l", "DONE_WITH_CONCERNS"))},
		{"verifying", seq(added(2, "a", false), lead(3, "l"), outcome(4, "l", "DONE"), verifier(5))},
		{"passed", seq(added(2, "a", false), lead(3, "l"), outcome(4, "l", "DONE"), verifier(5), outcome(6, "v", "PASS"))},
		{"failed", seq(added(2, "a", false), lead(3, "l"), verifier(5), outcome(6, "v", "FAIL"))},
		{"fixing", seq(added(2, "a", false), lead(3, "l"), verifier(5), outcome(6, "v", "FAIL"), ev(7, "agent-started", F{"id": "l"}))},
		{"blocked", seq(added(2, "a", false), lead(3, "l"), outcome(4, "l", "NEEDS_CONTEXT"))},
		{"blocked", seq(added(2, "a", false), ev(3, "milestone-blocked", F{"slug": "a", "reason": "x"}))},
		{"done", seq(added(2, "a", false), lead(3, "l"), verifier(5), outcome(6, "v", "PASS"), ev(7, "milestone-done", F{"slug": "a"}), outcome(8, "v", "FAIL"))},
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
		lead(10, "l"),
		ev(11, "agent-started", F{"id": "l"}),
		ev(12, "agent-stopped", F{"id": "l"}),
		outcome(20, "l", "DONE"),
		verifier(21),
		ev(22, "agent-started", F{"id": "v"}),
		ev(23, "agent-stopped", F{"id": "v"}),
		outcome(30, "v", "FAIL"),
		ev(31, "agent-started", F{"id": "l"}),
		ev(32, "agent-stopped", F{"id": "l"}),
		outcome(40, "l", "DONE"),
		ev(41, "agent-started", F{"id": "v"}),
		outcome(50, "v", "PASS"),
	))
	if err != nil {
		t.Fatal(err)
	}
	m := s.Milestones["a"]
	if m.Ms != (Ms{Implementing: 10000, Verifying: 9000 + 9000, Fixing: 9000}) || m.LeadRounds != 2 || m.VerifyRounds != 2 || m.Status != "passed" {
		t.Fatalf("%+v", m)
	}
}
