package plan

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/kentra-io/kentra-rpir/cli/internal/events"
	"github.com/kentra-io/kentra-rpir/cli/internal/run"
	"github.com/kentra-io/kentra-rpir/cli/internal/state"
	"github.com/kentra-io/kentra-rpir/cli/internal/testtool"
)

func ev(name string, kv ...any) events.Event {
	f := map[string]any{}
	for i := 0; i < len(kv); i += 2 {
		f[kv[i].(string)] = kv[i+1]
	}
	return events.Event{Name: name, Fields: f}
}

func resolve(t *testing.T, name string) Plan {
	t.Helper()
	testtool.Require(t, "milestoned-plan-dag")
	p, err := Resolve(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// running derives the state of a change that synced base.yaml and then ran extra.
func running(t *testing.T, extra ...events.Event) []events.Event {
	t.Helper()
	evs := []events.Event{ev("change-created", "change", "c", "status", "implementing")}
	add, err := Sync(mustDerive(t, evs), resolve(t, "base.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	return append(append(evs, add...), extra...)
}

func mustDerive(t *testing.T, evs []events.Event) state.State {
	t.Helper()
	s, err := state.Derive(evs)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestSyncInsertsEditsDrops(t *testing.T) {
	evs := running(t, ev("milestone-started", "slug", "alpha", "worktree", "w", "branch", "b", "base", "x"), ev("agent-added", "id", "L", "milestone", "alpha", "role", "lead"))
	add, err := Sync(mustDerive(t, evs), resolve(t, "inserted.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	s := mustDerive(t, append(evs, add...))
	if !slices.Equal(s.Milestones["delta"].DependsOn, []string{"alpha"}) || !slices.Equal(s.Milestones["beta"].DependsOn, []string{"delta"}) {
		t.Fatalf("edges: %+v", s.Milestones)
	}
	if !s.Milestones["gamma"].ContractChanged || s.Milestones["beta"].ContractChanged {
		t.Fatalf("contractChanged: gamma %v beta %v", s.Milestones["gamma"].ContractChanged, s.Milestones["beta"].ContractChanged)
	}
	add, err = Sync(mustDerive(t, evs), resolve(t, "dropped.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	s = mustDerive(t, append(evs, add...))
	if _, ok := s.Milestones["gamma"]; ok || len(s.Dropped) != 0 {
		t.Fatalf("gamma %v dropped %v", s.Milestones["gamma"], s.Dropped)
	}
	if add, _ := Sync(s, resolve(t, "dropped.yaml")); len(add) != 0 {
		t.Fatalf("second sync: %v", add)
	}
}

func TestSyncDropsStartedMilestone(t *testing.T) {
	evs := running(t, ev("milestone-started", "slug", "gamma", "worktree", "w", "branch", "b", "base", "x"), ev("agent-added", "id", "L", "milestone", "gamma", "role", "lead"))
	add, err := Sync(mustDerive(t, evs), resolve(t, "dropped.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	s := mustDerive(t, append(evs, add...))
	want := []state.Dropped{{Slug: "gamma", Lead: "L", Worktree: "w", Branch: "b"}}
	if _, ok := s.Milestones["gamma"]; ok || !slices.Equal(s.Dropped, want) {
		t.Fatalf("milestones %v dropped %v", s.Milestones, s.Dropped)
	}
	clean, err := run.CleanMilestone(s, "gamma")
	if err != nil {
		t.Fatal(err)
	}
	if s = mustDerive(t, append(append(evs, add...), clean)); len(s.Dropped) != 0 {
		t.Fatalf("dropped after clean: %v", s.Dropped)
	}
}

func TestSyncRejectsDoneEdits(t *testing.T) {
	var done []events.Event
	for _, slug := range []string{"alpha", "beta", "gamma"} {
		done = append(done, ev("milestone-done", "slug", slug))
	}
	evs := running(t, done...)
	dir := t.TempDir()
	for _, e := range evs {
		if err := events.Append(dir, e); err != nil {
			t.Fatal(err)
		}
	}
	before, _ := os.ReadFile(events.Path(dir))
	p := resolve(t, "done-edit.yaml")
	_, err := state.Update(dir, func(s state.State) ([]events.Event, error) { return Sync(s, p) })
	if err == nil || !strings.Contains(err.Error(), "plan changes done milestones: beta, gamma") {
		t.Fatalf("err %v", err)
	}
	if after, _ := os.ReadFile(events.Path(dir)); string(after) != string(before) {
		t.Fatal("log changed")
	}
	add, err := Sync(mustDerive(t, evs), resolve(t, "renumber.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if s := mustDerive(t, append(evs, add...)); s.Milestones["gamma"].Number != 5 {
		t.Fatalf("number %d", s.Milestones["gamma"].Number)
	}
}
