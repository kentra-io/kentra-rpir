package main

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kentra-io/kentra-rpir/cli/internal/testtool"
)

func TestClaimShownInListAndShow(t *testing.T) {
	gitSetup(t)
	const name = "2026-01-01-demo"
	work, bare := newRepo(t, true)
	writeSpec(t, work, name, "planned")
	commitAll(t, work, "demo")
	testtool.Git(t, work, "push", "-q", "origin", "main")
	other := filepath.Join(filepath.Dir(work), "b")
	testtool.Git(t, work, "clone", "-q", bare, other)

	xdg := t.TempDir()
	write(t, filepath.Join(xdg, "kentra-rpir", "config.yaml"), "claimLabel: factory-1\n")
	cmd := exec.Command(testtool.Rpir(t), "claim", "take", name, "--stage", "implement")
	cmd.Dir, cmd.Env = work, append(os.Environ(), "XDG_CONFIG_HOME="+xdg)
	var e bytes.Buffer
	cmd.Stderr = &e
	if err := cmd.Run(); err != nil {
		t.Fatalf("take: %v: %s", err, e.String())
	}

	for _, args := range [][]string{{"claim", "list"}, {"list"}, {"show", name}} {
		out := mustRun(t, other, args...)
		for _, want := range []string{"factory-1", "implement", "ago"} {
			if !strings.Contains(out, want) {
				t.Fatalf("rpir %v lacks %q:\n%s", args, want, out)
			}
		}
	}
	var got struct {
		RemoteClaim struct{ Label string } `json:"remoteClaim"`
	}
	if err := json.Unmarshal([]byte(mustRun(t, other, "show", name, "--json")), &got); err != nil || got.RemoteClaim.Label != "factory-1" {
		t.Fatalf("show --json: %v, %+v", err, got)
	}
}
