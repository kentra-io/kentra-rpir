package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/kentra-io/kentra-rpir/cli/internal/state"
	"github.com/kentra-io/kentra-rpir/cli/internal/testtool"
)

func TestImportsAndRefuses(t *testing.T) {
	dir := t.TempDir()
	writeSpec(t, dir, "a", "planned")
	writeSpec(t, dir, "b", "planned")
	write(t, filepath.Join(dir, "rpir/changes/b/.local/implement-state.json"), `{"milestones":{"1":{"phase":"lead"}}}`)

	out := mustRun(t, dir, "show", "a")
	if !strings.Contains(out, "status: planned") {
		t.Fatalf("show: %s", out)
	}
	log := read(t, filepath.Join(dir, "rpir/changes/a/.local/events.jsonl"))
	if first, _, _ := strings.Cut(log, "\n"); !strings.Contains(first, `"event":"change-imported"`) {
		t.Fatalf("first event: %s", first)
	}
	_, errOut, code := testtool.Run(t, dir, "show", "b")
	if code != 1 || !strings.Contains(errOut, "finish this change on kentra-rpir 0.7.x") {
		t.Fatalf("exit %d, stderr %q", code, errOut)
	}
}

func clone(t *testing.T, bare string) string {
	t.Helper()
	dst := filepath.Join(t.TempDir(), "clone")
	testtool.Git(t, filepath.Dir(dst), "clone", "-q", bare, dst)
	return dst
}

func TestImportFromIntegrationBranch(t *testing.T) {
	gitSetup(t)
	const name = "2026-12-01-foo"
	seed, bare := newRepo(t, true)
	writeSpec(t, seed, name, "planned")
	commitAll(t, seed, "plan")
	testtool.Git(t, seed, "push", "-q", "origin", "main")
	early := clone(t, bare)

	testtool.Git(t, seed, "checkout", "-q", "-b", "rpir/foo")
	writeSpec(t, seed, name, "in-review")
	commitAll(t, seed, "review")
	testtool.Git(t, seed, "push", "-q", "origin", "rpir/foo")

	if out := mustRun(t, early, "show", name); !strings.Contains(out, "status: in-review") {
		t.Fatalf("with branch: %s", out)
	}
	seed2, bare2 := newRepo(t, true)
	writeSpec(t, seed2, name, "planned")
	commitAll(t, seed2, "plan")
	testtool.Git(t, seed2, "push", "-q", "origin", "main")
	if out := mustRun(t, clone(t, bare2), "show", name); !strings.Contains(out, "status: planned") {
		t.Fatalf("without branch: %s", out)
	}
}

func TestStaleRemoteBranchIgnored(t *testing.T) {
	gitSetup(t)
	seed, bare := newRepo(t, true)
	testtool.Git(t, seed, "checkout", "-q", "-b", "rpir/foo")
	writeSpec(t, seed, "2026-11-30-foo", "done")
	commitAll(t, seed, "old foo")
	testtool.Git(t, seed, "push", "-q", "origin", "rpir/foo")
	testtool.Git(t, seed, "checkout", "-q", "main")
	writeSpec(t, seed, "2027-01-05-foo", "planned")
	commitAll(t, seed, "new foo")
	testtool.Git(t, seed, "push", "-q", "origin", "main")

	c := clone(t, bare)
	mustRun(t, c, "show", "2027-01-05-foo")
	log := read(t, filepath.Join(c, "rpir/changes/2027-01-05-foo/.local/events.jsonl"))
	if !strings.Contains(log, `"source":"main"`) || !strings.Contains(log, `"status":"planned"`) {
		t.Fatalf("log: %s", log)
	}
	n := testtool.Git(t, c, "rev-list", "--all", "--count")
	_, errOut, code := testtool.Run(t, c, "change", "status", "2027-01-05-foo", "implementing")
	if code != 1 || !strings.Contains(errOut, "rpir/foo") {
		t.Fatalf("exit %d, stderr %q", code, errOut)
	}
	if testtool.Git(t, c, "rev-list", "--all", "--count") != n {
		t.Fatal("commits changed")
	}
}

func TestConcurrentRecordsKeepStateCurrent(t *testing.T) {
	dir := t.TempDir()
	const name = "2026-12-01-busy"
	write(t, filepath.Join(dir, "rpir/changes/.keep"), "")
	mustRun(t, dir, "change", "create", name)
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func(step string) {
			defer wg.Done()
			if _, errOut, code := testtool.Run(t, dir, "change", "step", name, step); code != 0 {
				t.Errorf("step %s: exit %d: %s", step, code, errOut)
			}
		}([]string{"milestones", "report", "self-review"}[i%3])
	}
	wg.Wait()
	statePath := filepath.Join(dir, "rpir/changes", name, ".local/state.json")
	before := []byte(read(t, statePath))
	mustRun(t, dir, "state", "rebuild", name)
	if !bytes.Equal(before, []byte(read(t, statePath))) {
		t.Fatal("state.json lacked an event")
	}
	if n := strings.Count(read(t, filepath.Join(dir, "rpir/changes", name, ".local/events.jsonl")), "\n"); n != 21 {
		t.Fatalf("log has %d lines", n)
	}
}

func TestRecordWaitsOnStateLock(t *testing.T) {
	dir := t.TempDir()
	const name = "2026-12-01-locked"
	write(t, filepath.Join(dir, "rpir/changes/.keep"), "")
	mustRun(t, dir, "change", "create", name)
	done := make(chan int, 1)
	err := state.Lock(filepath.Join(dir, "rpir/changes", name, ".local"), func() error {
		go func() {
			_, _, code := testtool.Run(t, dir, "change", "step", name, "report")
			done <- code
		}()
		select {
		case code := <-done:
			t.Errorf("record ran while state.Lock was held (exit %d)", code)
			done <- code
		case <-time.After(300 * time.Millisecond):
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if code := <-done; code != 0 {
		t.Fatalf("change step: exit %d", code)
	}
}

func TestImportWritesThroughNoSymlink(t *testing.T) {
	gitSetup(t)
	const name = "2026-12-01-foo"
	local := filepath.Join("rpir/changes", name, ".local")
	for _, file := range []string{"imported-spec.tmp", "events.jsonl"} {
		t.Run(file, func(t *testing.T) {
			dir, _ := newRepo(t, true)
			writeSpec(t, dir, name, "planned")
			commitAll(t, dir, "plan")
			testtool.Git(t, dir, "push", "-q", "origin", "main", "main:rpir/foo")
			outside := filepath.Join(t.TempDir(), "outside")
			if err := os.MkdirAll(filepath.Join(dir, local), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(outside, filepath.Join(dir, local, file)); err != nil {
				t.Fatal(err)
			}
			testtool.Run(t, dir, "list")
			if data, err := os.ReadFile(outside); err == nil {
				t.Fatalf("wrote %q outside the project", data)
			}
		})
	}
}
