package state

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/kentra-io/kentra-rpir/cli/internal/events"
	"github.com/kentra-io/kentra-rpir/cli/internal/testtool"
)

func ev(sec int, name string, f map[string]any) events.Event {
	return events.Event{At: time.Date(2026, 1, 1, 0, 0, sec, 0, time.UTC), Name: name, Fields: f}
}

func TestDerive(t *testing.T) {
	created := ev(1, "change-created", map[string]any{"change": "rpir/changes/2026-01-01-x", "title": "X", "tier": "standard", "status": "draft"})
	tests := []struct {
		name   string
		evs    []events.Event
		check  func(State) bool
		errSub string
	}{
		{"empty", nil, nil, "does not start"},
		{"wrong first", []events.Event{ev(1, "status-changed", nil)}, nil, "does not start"},
		{"created", []events.Event{created}, func(s State) bool {
			return s.Change == "rpir/changes/2026-01-01-x" && s.Title == "X" && s.Tier == "standard" && s.Status == "draft" && s.UpdatedAt == "2026-01-01T00:00:01Z"
		}, ""},
		{"imported", []events.Event{ev(1, "change-imported", map[string]any{"title": "Y", "status": "done", "source": "s"})}, func(s State) bool {
			return s.Title == "Y" && s.Status == "done"
		}, ""},
		{"changes and unknown", []events.Event{created, ev(2, "status-changed", map[string]any{"status": "agreed"}), ev(3, "step-changed", map[string]any{"step": "plan"}), ev(4, "issue-set", map[string]any{"issue": "#1"}), ev(5, "future-event", nil)}, func(s State) bool {
			return s.Status == "agreed" && s.Step == "plan" && s.Issue == "#1" && s.UpdatedAt == "2026-01-01T00:00:05Z"
		}, ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			s, err := Derive(tc.evs)
			if tc.errSub != "" {
				if err == nil || !strings.Contains(err.Error(), tc.errSub) {
					t.Fatalf("err = %v", err)
				}
				return
			}
			if err != nil || !tc.check(s) {
				t.Fatalf("%+v, %v", s, err)
			}
		})
	}
}

func TestWriteReadRoundTrip(t *testing.T) {
	dir := t.TempDir()
	if _, ok, err := Read(dir); ok || err != nil {
		t.Fatalf("missing: %v %v", ok, err)
	}
	s, _ := Derive([]events.Event{ev(1, "change-created", map[string]any{"title": "X"})})
	if err := Write(dir, s); err != nil {
		t.Fatal(err)
	}
	got, ok, err := Read(dir)
	if err != nil || !ok || !reflect.DeepEqual(got, s) {
		t.Fatalf("%+v %v %v", got, ok, err)
	}
	raw, _ := os.ReadFile(Path(dir))
	for _, key := range []string{`"repos": {}`, `"milestones": {}`, `"agents": {}`, `"dropped": []`, `"claim": null`} {
		if !strings.Contains(string(raw), key) {
			t.Errorf("missing %s in %s", key, raw)
		}
	}
}

func TestSchemaRefused(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(Path(dir), []byte(`{"schema":2}`), 0o644)
	_, _, err := Read(dir)
	var se *SchemaError
	if !errors.As(err, &se) || err.Error() != "state.json schema 2 is newer than this rpir knows (1); a newer rpir is needed" {
		t.Fatalf("err = %v", err)
	}
}

func TestTransitions(t *testing.T) {
	ok := map[[2]string]bool{
		{"draft", "agreed"}: true, {"agreed", "planned"}: true, {"planned", "implementing"}: true,
		{"implementing", "in-review"}: true, {"in-review", "done"}: true,
		{"implementing", "blocked"}: true, {"blocked", "implementing"}: true,
	}
	for _, from := range ChangeStatuses {
		for _, to := range ChangeStatuses {
			want := ok[[2]string{from, to}] || (to == "cancelled" && from != "done" && from != "cancelled")
			if got := CanMove(from, to); got != want {
				t.Errorf("CanMove(%s,%s) = %v, want %v", from, to, got, want)
			}
		}
	}
	if CanMove("agreed", "draft") || CanMove("bogus", "agreed") {
		t.Error("illegal move allowed")
	}
}

func TestRebuildEqualsIncremental(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "rpir", "changes"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, a := range [][]string{
		{"change", "create", "x"}, {"change", "status", "x", "agreed"},
		{"change", "status", "x", "planned"}, {"change", "step", "x", "milestones"},
	} {
		if _, e, code := testtool.Run(t, dir, a...); code != 0 {
			t.Fatalf("%v: %s", a, e)
		}
	}
	path := filepath.Join(dir, "rpir", "changes", "x", ".local", "state.json")
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	os.Remove(path)
	if _, e, code := testtool.Run(t, dir, "state", "rebuild", "x"); code != 0 {
		t.Fatal(e)
	}
	got, _ := os.ReadFile(path)
	if string(got) != string(want) {
		t.Fatalf("rebuilt:\n%s\nincremental:\n%s", got, want)
	}
}

func TestDeriveRunEvents(t *testing.T) {
	start := ev(5, "milestone-started", F{"slug": "a", "worktree": "w", "branch": "b", "base": "x"})
	tests := []struct {
		name  string
		evs   []events.Event
		check func(State) bool
	}{
		{"dropped started", seq(added(2, "a", false), start, impl(6, "l1"), impl(7, "l2"), ev(8, "milestone-dropped", F{"slug": "a"})), func(s State) bool {
			return len(s.Milestones) == 0 && len(s.Dropped) == 1 && s.Dropped[0] == Dropped{Slug: "a", Agent: "l2", Worktree: "w", Branch: "b"}
		}},
		{"dropped unstarted", seq(added(2, "a", false), ev(8, "milestone-dropped", F{"slug": "a"})), func(s State) bool {
			return len(s.Milestones) == 0 && len(s.Dropped) == 0
		}},
		{"cleaned", seq(added(2, "a", false), start, ev(8, "milestone-dropped", F{"slug": "a"}), ev(9, "milestone-cleaned", F{"slug": "a"})), func(s State) bool {
			return len(s.Dropped) == 0
		}},
		{"claim", seq(ev(2, "claim-taken", F{"stage": "implement", "sha": "abc", "label": "L"})), func(s State) bool {
			return s.Claim != nil && s.Claim.Label == "L" && s.Claim.At == "2026-01-01T00:00:02Z" && s.ClaimSHA == "abc"
		}},
		{"claim released", seq(ev(2, "claim-taken", F{"sha": "abc"}), ev(3, "claim-released", nil)), func(s State) bool {
			return s.Claim == nil && s.ClaimSHA == ""
		}},
		{"repo head and done head", seq(ev(2, "repo-added", F{"repo": "r", "integration": "i", "branch": "b", "base": "x"}), ev(3, "repo-head", F{"repo": "r", "head": "h1"}), added(4, "a", true), ev(5, "milestone-done", F{"slug": "a", "head": "h2"})), func(s State) bool {
			return s.RunStarted && s.Repos["r"].Head == "h2" && s.Repos["r"].Integration == "i"
		}},
		{"contractChanged cleared by agent-added", seq(added(2, "a", false), ev(3, "milestone-updated", F{"slug": "a", "contractChanged": true, "contract": "k2"}), ev(4, "milestone-updated", F{"slug": "a"}), impl(5, "l")), func(s State) bool {
			return !s.Milestones["a"].ContractChanged && s.Milestones["a"].Started
		}},
		{"contractChanged kept", seq(added(2, "a", false), ev(3, "milestone-updated", F{"slug": "a", "contractChanged": true, "contract": "k2"}), ev(4, "milestone-updated", F{"slug": "a", "contract": "k2"})), func(s State) bool {
			m := s.Milestones["a"]
			return m.ContractChanged && m.Contract == "k2" && m.DependsOn != nil && m.Agents != nil
		}},
		{"imported", []events.Event{ev(1, "change-imported", F{"status": "implementing"})}, func(s State) bool {
			return s.ImportedStatus == "implementing" && !s.RunStarted
		}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			s, err := Derive(tc.evs)
			if err != nil || !tc.check(s) {
				t.Fatalf("%+v, %v", s, err)
			}
		})
	}
}

func TestRebuildEqualsIncrementalRun(t *testing.T) {
	dir := t.TempDir()
	log := seq(
		added(2, "a", false), added(3, "b", false, "a"), added(4, "c", true),
		ev(5, "agent-started", F{"id": "l"}),
		impl(6, "l"),
		ev(5, "agent-started", F{"id": "l"}),
		ev(7, "milestone-updated", F{"slug": "a", "contractChanged": true, "contract": "k2"}),
		outcome(8, "l", "DONE"), ev(9, "milestone-failed", F{"slug": "a", "reason": "r"}), resumed(10, "l", "check"), outcome(10, "l", "DONE"),
		ev(11, "milestone-blocked", F{"slug": "b", "reason": "r"}),
		ev(12, "milestone-done", F{"slug": "a"}),
	)
	for _, e := range log {
		if _, err := Update(dir, func(State) ([]events.Event, error) { return []events.Event{e}, nil }); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(Path(dir))
	if err != nil {
		t.Fatal(err)
	}
	if all, err := events.Read(dir); err != nil {
		t.Fatal(err)
	} else if cur, err := Derive(all); err != nil || cur.Agents["l"].Rounds < 1 {
		t.Fatalf("moved start not counted: %+v, %v", cur, err)
	}
	os.Remove(Path(dir))
	evs, err := events.Read(dir)
	if err != nil {
		t.Fatal(err)
	}
	s, err := Derive(evs)
	if err != nil || Write(dir, s) != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(Path(dir))
	if string(got) != string(want) {
		t.Fatalf("rebuild differs:\n%s\n%s", got, want)
	}
}

func TestUpdateErrorAppendsNothing(t *testing.T) {
	dir := t.TempDir()
	if _, err := Update(dir, func(State) ([]events.Event, error) { return []events.Event{created()}, nil }); err != nil {
		t.Fatal(err)
	}
	if _, err := Update(dir, func(State) ([]events.Event, error) {
		return []events.Event{ev(2, "issue-set", F{"issue": "x"})}, errors.New("no")
	}); err == nil {
		t.Fatal("want error")
	}
	if evs, _ := events.Read(dir); len(evs) != 1 {
		t.Fatalf("%d events", len(evs))
	}
}

func TestWriteSkipsUnchangedState(t *testing.T) {
	dir := t.TempDir()
	calls := 0
	AfterWrite = func(string, State) { calls++ }
	t.Cleanup(func() { AfterWrite = nil })
	created := ev(1, "change-created", map[string]any{"title": "X"})
	s, _ := Derive([]events.Event{created})
	if err := Write(dir, s); err != nil || calls != 1 {
		t.Fatalf("first write: %v, %d hook calls", err, calls)
	}
	old := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	if err := os.Chtimes(Path(dir), old, old); err != nil {
		t.Fatal(err)
	}
	if err := Write(dir, s); err != nil || calls != 1 {
		t.Fatalf("unchanged write: %v, %d hook calls", err, calls)
	}
	if fi, _ := os.Stat(Path(dir)); !fi.ModTime().Equal(old) {
		t.Fatalf("state.json touched: %v", fi.ModTime())
	}
	s, _ = Derive([]events.Event{created, ev(2, "status-changed", map[string]any{"status": "planned"})})
	if err := Write(dir, s); err != nil || calls != 2 {
		t.Fatalf("changed write: %v, %d hook calls", err, calls)
	}
}

func TestNoVerifyingOrPassed(t *testing.T) {
	for _, st := range MilestoneStatuses {
		if st == "verifying" || st == "passed" {
			t.Fatalf("MilestoneStatuses holds %s", st)
		}
	}
	dir := t.TempDir()
	log := seq(
		added(2, "a", false),
		impl(3, "l"),
		ev(4, "agent-started", F{"id": "l"}),
		outcome(5, "l", "DONE"),
		ev(6, "milestone-failed", F{"slug": "a", "reason": "r"}),
		resumed(7, "l", "check"),
		outcome(8, "l", "DONE"),
		ev(9, "milestone-done", F{"slug": "a"}),
	)
	for _, e := range log {
		if _, err := Update(dir, func(State) ([]events.Event, error) { return []events.Event{e}, nil }); err != nil {
			t.Fatal(err)
		}
	}
	incremental, err := os.ReadFile(Path(dir))
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range []string{"verifying", "passed"} {
		if strings.Contains(string(incremental), w) {
			t.Fatalf("state.json holds %s:\n%s", w, incremental)
		}
	}
	var raw struct {
		Milestones map[string]struct {
			Ms map[string]any `json:"ms"`
		} `json:"milestones"`
	}
	if err := json.Unmarshal(incremental, &raw); err != nil {
		t.Fatal(err)
	}
	if _, ok := raw.Milestones["a"].Ms["verifying"]; ok || raw.Milestones["a"].Ms == nil {
		t.Fatalf("ms: %v", raw.Milestones["a"].Ms)
	}
	os.Remove(Path(dir))
	evs, err := events.Read(dir)
	if err != nil {
		t.Fatal(err)
	}
	s, err := Derive(evs)
	if err != nil || Write(dir, s) != nil {
		t.Fatal(err)
	}
	if rebuilt, _ := os.ReadFile(Path(dir)); string(rebuilt) != string(incremental) {
		t.Fatalf("rebuild differs:\n%s\n%s", rebuilt, incremental)
	}
}
