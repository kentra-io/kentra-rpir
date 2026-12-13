package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kentra-io/kentra-rpir/cli/internal/testtool"
)

func gitSetup(t *testing.T) {
	t.Helper()
	testtool.GitEnv(t)
	testtool.Require(t, "git")
}

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func writeSpec(t *testing.T, root, name, status string) {
	t.Helper()
	write(t, filepath.Join(root, "rpir", "changes", name, "spec.md"),
		"---\ntitle: "+name+"\ntype: feature\nstatus: "+status+"            # draft | agreed | planned\ntier: standard\n---\n\nBody.\n")
}

func commitAll(t *testing.T, dir, msg string) {
	t.Helper()
	testtool.Git(t, dir, "add", "-A")
	testtool.Git(t, dir, "commit", "-m", msg)
}

// newRepo makes a git project with the standard .gitignore; bare is "" when withOrigin is false.
func newRepo(t *testing.T, withOrigin bool, ignore ...string) (work, bare string) {
	t.Helper()
	base := t.TempDir()
	work = filepath.Join(base, "work")
	testtool.Git(t, base, "init", "-q", work)
	write(t, filepath.Join(work, ".gitignore"), strings.Join(append([]string{"rpir/**/.local/", ".worktrees/"}, ignore...), "\n")+"\n")
	write(t, filepath.Join(work, "other.txt"), "one\n")
	commitAll(t, work, "init")
	if withOrigin {
		bare = filepath.Join(base, "origin.git")
		testtool.Git(t, base, "init", "-q", "--bare", bare)
		testtool.Git(t, work, "remote", "add", "origin", bare)
		testtool.Git(t, work, "push", "-q", "origin", "main")
	}
	return work, bare
}

func mustRun(t *testing.T, dir string, args ...string) string {
	t.Helper()
	out, errOut, code := testtool.Run(t, dir, args...)
	if code != 0 {
		t.Fatalf("rpir %v: exit %d: %s", args, code, errOut)
	}
	return out
}
