package main

import (
	"reflect"
	"strings"
	"testing"

	"github.com/kentra-io/kentra-rpir/cli/internal/state"
	"github.com/kentra-io/kentra-rpir/cli/internal/testtool"
)

func TestPassRecorded(t *testing.T) {
	dir := t.TempDir()
	writeSpec(t, dir, testChange, "implementing")
	mustRun(t, dir, "show", testChange)
	counts := []string{"--fixed", "1", "--declined", "1", "--open", "0", "--lines", "12"}
	mustRun(t, dir, append([]string{"pass", "record", testChange, "conformance", "--repo", ".", "--found", "Must fix=2"}, counts...)...)
	mustRun(t, dir, append([]string{"pass", "record", testChange, "review", "--repo", ".", "--round", "1", "--found", "Must fix=1"}, counts...)...)
	mustRun(t, dir, "pass", "record", testChange, "review", "--repo", ".", "--round", "1", "--found", "Must fix=3,Should fix=4", "--fixed", "3", "--declined", "4", "--open", "0", "--lines", "40")
	for _, args := range [][]string{
		{"review", "--repo", ".", "--found", "Must fix=1"},
		{"simplify", "--repo", ".", "--round", "2", "--found", "applied=1"},
	} {
		_, errOut, code := testtool.Run(t, dir, append(append([]string{"pass", "record", testChange}, args...), counts...)...)
		if code != 1 || !strings.Contains(errOut, "a review needs --round 1 or more, conformance and simplify take no --round") {
			t.Fatalf("%v: exit %d, stderr %q", args, code, errOut)
		}
	}
	got := showJSON(t, dir).Passes
	if len(got) != 2 {
		t.Fatalf("passes %+v", got)
	}
	conf := state.Pass{Pass: "conformance", Repo: ".", Found: map[string]int{"Must fix": 2}, Fixed: 1, Declined: 1, LinesChanged: 12}
	review := state.Pass{Pass: "review", Round: 1, Repo: ".", Found: map[string]int{"Must fix": 3, "Should fix": 4}, Fixed: 3, Declined: 4, LinesChanged: 40}
	if !reflect.DeepEqual(got, []state.Pass{conf, review}) {
		t.Fatalf("passes %+v", got)
	}
}
