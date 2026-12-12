package main

import (
	"encoding/json"
	"testing"
)

func TestListJSON(t *testing.T) {
	dir := t.TempDir()
	want := map[string]string{"a": "draft", "b": "planned", "c": "done"}
	for n, s := range want {
		writeSpec(t, dir, n, s)
	}
	var got struct {
		Changes []struct {
			Change     string
			Type       string
			Status     string
			Milestones map[string]int
		}
	}
	if err := json.Unmarshal([]byte(mustRun(t, dir, "list", "--json")), &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Changes) != 3 {
		t.Fatalf("got %+v", got)
	}
	for _, c := range got.Changes {
		n := c.Change[len("rpir/changes/"):]
		if c.Status != want[n] || c.Type != "feature" || c.Milestones["total"] != 0 {
			t.Fatalf("%s: %+v", n, c)
		}
	}
}
