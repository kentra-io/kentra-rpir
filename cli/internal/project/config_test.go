package project

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kentra-io/kentra-rpir/cli/internal/testtool"
)

func TestLoadConfig(t *testing.T) {
	tests := []struct {
		name, yaml string
		want       Config
		push       bool
	}{
		{"missing", "", Config{Track: true, Tracker: "none"}, true},
		{"partial", "factory: true\n", Config{Track: true, Tracker: "none", Factory: true}, true},
		{"full", "track: false\ntracker: backlog\nfactory: true\n", Config{Tracker: "backlog", Factory: true}, true},
		{"no push", "implement:\n  push: false\n", Config{Track: true, Tracker: "none"}, false},
		{"implement without push", "implement:\n  mode: handsoff\n", Config{Track: true, Tracker: "none"}, true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			if tc.yaml != "" {
				os.MkdirAll(filepath.Join(root, "rpir"), 0o755)
				os.WriteFile(filepath.Join(root, "rpir", "config.yaml"), []byte(tc.yaml), 0o644)
			}
			tc.want.Implement.Push = tc.push
			got, err := LoadConfig(root)
			if err != nil || got != tc.want {
				t.Fatalf("got %+v, %v", got, err)
			}
		})
	}
}

func TestCheckFactory(t *testing.T) {
	testtool.Require(t, "git")
	testtool.GitEnv(t)
	root := t.TempDir()
	testtool.Git(t, root, "init")
	if err := CheckFactory(root, Config{Track: true, Tracker: "none"}); err != nil {
		t.Fatalf("factory off: %v", err)
	}
	err := CheckFactory(root, Config{Track: false, Tracker: "none", Factory: true})
	if err == nil {
		t.Fatal("want error")
	}
	for _, s := range []string{"factory: true needs ", `tracker: backlog (it is "none")`, "track: true", "remote origin"} {
		if !strings.Contains(err.Error(), s) {
			t.Errorf("%q missing from %v", s, err)
		}
	}
	testtool.Git(t, root, "remote", "add", "origin", "https://example.com/x.git")
	if !HasRemote(root) {
		t.Error("HasRemote false")
	}
	if err := CheckFactory(root, Config{Track: true, Tracker: "backlog", Factory: true}); err != nil {
		t.Fatalf("all hold: %v", err)
	}
}

func TestUntracked(t *testing.T) {
	testtool.Require(t, "git")
	testtool.GitEnv(t)
	root := t.TempDir()
	testtool.Git(t, root, "init")
	if Untracked(root) {
		t.Error("plain repo reported untracked")
	}
	os.MkdirAll(filepath.Join(root, "rpir"), 0o755)
	os.WriteFile(filepath.Join(root, "rpir", "config.yaml"), []byte("track: false\n"), 0o644)
	if !Untracked(root) {
		t.Error("track: false not untracked")
	}
	os.Remove(filepath.Join(root, "rpir", "config.yaml"))
	os.WriteFile(filepath.Join(root, ".gitignore"), []byte("/rpir/\n"), 0o644)
	if !Untracked(root) {
		t.Error("ignored rpir/ not untracked")
	}
}

func TestFactoryNeedsTrackAndTracker(t *testing.T) {
	testtool.GitEnv(t)
	testtool.Require(t, "git")
	mk := func(cfg string, repo bool, bare bool) string {
		d := t.TempDir()
		if err := os.MkdirAll(filepath.Join(d, "rpir"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(d, "rpir", "config.yaml"), []byte("factory: true\n"+cfg), 0o644); err != nil {
			t.Fatal(err)
		}
		if repo {
			testtool.Git(t, d, "init", "-q")
		}
		if bare {
			b := filepath.Join(t.TempDir(), "origin.git")
			testtool.Git(t, d, "init", "-q", "--bare", b)
			testtool.Git(t, d, "remote", "add", "origin", b)
		}
		return d
	}
	cases := []struct {
		dir      string
		code     int
		has, not string
	}{
		{mk("tracker: none\n", false, false), 1, "tracker", ""},
		{mk("track: false\ntracker: backlog\n", false, false), 1, "track", "tracker"},
		{mk("track: true\ntracker: backlog\n", true, false), 1, "origin", ""},
		{mk("track: true\ntracker: backlog\n", true, true), 0, "", ""},
	}
	for i, c := range cases {
		_, e, code := testtool.Run(t, c.dir, "list")
		if code != c.code || !strings.Contains(e, c.has) || (c.not != "" && strings.Contains(e, c.not)) {
			t.Errorf("case %d: exit %d, stderr %q", i+1, code, e)
		}
	}
}
