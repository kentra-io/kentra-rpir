package plan

import (
	"strings"
	"testing"

	"github.com/kentra-io/kentra-rpir/cli/internal/events"
)

func TestReservedConformanceSlug(t *testing.T) {
	p := Plan{Order: []string{"conformance-fixes"}, Milestones: []Milestone{{Number: 1, Slug: "conformance-fixes", Repo: ".", DependsOn: []string{}}}}
	evs := []events.Event{ev("change-created", "change", "c", "status", "implementing")}
	if _, err := Sync(mustDerive(t, evs), p); err == nil || !strings.Contains(err.Error(), "conformance-fixes is reserved") {
		t.Fatalf("authored reserved slug: %v", err)
	}
	evs = append(evs, ev("pass-recorded", "pass", "conformance", "round", 0, "repo", ".", "found", map[string]int{"Must fix": 1}))
	add, err := Sync(mustDerive(t, evs), p)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := mustDerive(t, append(evs, add...)).Milestones["conformance-fixes"]; !ok {
		t.Fatalf("milestone not synced: %v", add)
	}
}
