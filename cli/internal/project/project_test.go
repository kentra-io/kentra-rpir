package project

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kentra-io/kentra-rpir/cli/internal/testtool"
)

func real(t *testing.T, p string) string {
	r, err := filepath.EvalSymlinks(p)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestRootFromLinkedWorktree(t *testing.T) {
	testtool.Require(t, "git")
	testtool.GitEnv(t)
	main := t.TempDir()
	testtool.Git(t, main, "init")
	testtool.Git(t, main, "commit", "--allow-empty", "-m", "init")
	wt := filepath.Join(main, ".worktrees", "w")
	testtool.Git(t, main, "worktree", "add", "-b", "w", wt)
	sub := filepath.Join(wt, "a")
	os.MkdirAll(sub, 0o755)
	for _, from := range []string{main, wt, sub} {
		got, err := Root(from)
		if err != nil || got != real(t, main) {
			t.Errorf("Root(%s) = %q, %v; want %q", from, got, err, real(t, main))
		}
	}
}

func TestRootInSubmodule(t *testing.T) {
	testtool.Require(t, "git")
	testtool.GitEnv(t)
	lib := t.TempDir()
	testtool.Git(t, lib, "init")
	testtool.Git(t, lib, "commit", "--allow-empty", "-m", "init")
	parent := t.TempDir()
	testtool.Git(t, parent, "init")
	testtool.Git(t, parent, "-c", "protocol.file.allow=always", "submodule", "add", lib, "lib")
	sub := filepath.Join(parent, "lib")
	wt := filepath.Join(sub, ".worktrees", "w")
	testtool.Git(t, sub, "worktree", "add", "-b", "w", wt)
	for _, from := range []string{sub, wt} {
		got, err := Root(from)
		if err != nil || got != real(t, sub) {
			t.Errorf("Root(%s) = %q, %v; want %q", from, got, err, real(t, sub))
		}
	}
}

func TestRootOutsideGit(t *testing.T) {
	testtool.Require(t, "git")
	testtool.GitEnv(t)
	t.Setenv("GIT_CEILING_DIRECTORIES", filepath.Dir(t.TempDir()))
	d := t.TempDir()
	if _, err := Root(d); err == nil || err.Error() != "not in a kentra-rpir project (no rpir/ folder)" {
		t.Fatalf("err = %v", err)
	}
	deep := filepath.Join(d, "x", "y")
	os.MkdirAll(deep, 0o755)
	os.MkdirAll(filepath.Join(d, "rpir"), 0o755)
	if got, err := Root(deep); err != nil || got != real(t, d) {
		t.Fatalf("Root = %q, %v", got, err)
	}
}

func TestChange(t *testing.T) {
	root := "/proj"
	tests := []struct {
		arg, want string
		ok        bool
	}{
		{"rpir/changes/2026-01-01-x", "rpir/changes/2026-01-01-x", true},
		{"rpir/changes/2026-01-01-x/", "rpir/changes/2026-01-01-x", true},
		{"2026-01-01-x", "rpir/changes/2026-01-01-x", true},
		{"/proj/rpir/changes/2026-01-01-x", "rpir/changes/2026-01-01-x", true},
		{"/other/rpir/changes/x", "", false},
		{"rpir/changes/x/y", "", false},
		{"docs/x", "", false},
		{"", "", false},
		{"/proj/rpir/changes", "", false},
	}
	for _, tc := range tests {
		got, err := Change(root, tc.arg)
		if (err == nil) != tc.ok || got != tc.want {
			t.Errorf("Change(%q) = %q, %v", tc.arg, got, err)
		}
	}
}

func TestSlug(t *testing.T) {
	for in, want := range map[string]string{
		"rpir/changes/2026-11-30-state-cli": "state-cli",
		"rpir/changes/nodate":               "nodate",
	} {
		if got := Slug(in); got != want {
			t.Errorf("Slug(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestGitErrorCarriesStderr(t *testing.T) {
	testtool.Require(t, "git")
	testtool.GitEnv(t)
	_, err := Git(t.TempDir(), "rev-parse", "--verify", "no-such-ref")
	if err == nil || !strings.Contains(err.Error(), "git rev-parse --verify no-such-ref") || !strings.Contains(err.Error(), "fatal") {
		t.Fatalf("err = %v", err)
	}
}
