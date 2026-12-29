package main

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/kentra-io/kentra-rpir/cli/internal/testtool"
)

func TestStatusLifecycle(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "rpir", "config.yaml"), "track: true\n")
	mustRun(t, dir, "change", "create", "2026-12-01-alpha")
	for _, s := range []string{"agreed", "planned", "implementing", "in-review", "done"} {
		mustRun(t, dir, "change", "status", "2026-12-01-alpha", s)
		spec := read(t, filepath.Join(dir, "rpir/changes/2026-12-01-alpha/spec.md"))
		if !strings.Contains(spec, "status: "+s) || !strings.Contains(spec, "# draft | agreed") {
			t.Fatalf("after %s the spec is:\n%s", s, spec)
		}
	}
	_, errOut, code := testtool.Run(t, dir, "change", "status", "2026-12-01-alpha", "agreed")
	if code != 1 || !strings.Contains(errOut, "done") {
		t.Fatalf("done to agreed: exit %d, stderr %q", code, errOut)
	}

	mustRun(t, dir, "change", "create", "beta")
	mustRun(t, dir, "change", "status", "beta", "agreed")
	mustRun(t, dir, "change", "status", "beta", "planned")
	_, errOut, code = testtool.Run(t, dir, "change", "status", "beta", "done")
	if code != 1 || !strings.Contains(errOut, "implementing") || !strings.Contains(errOut, "cancelled") {
		t.Fatalf("planned to done: exit %d, stderr %q", code, errOut)
	}
	if _, _, code := testtool.Run(t, dir, "change", "status", "beta", "bogus"); code != 2 {
		t.Fatalf("unknown status: exit %d", code)
	}
	if _, _, code := testtool.Run(t, dir, "change", "step", "beta", "bogus"); code != 2 {
		t.Fatalf("unknown step: exit %d", code)
	}
	out := mustRun(t, dir, "change", "status", "beta", "planned", "--message", "m")
	if !strings.Contains(out, "already") {
		t.Fatalf("same status printed %q", out)
	}
}

func TestStatusCommitsOnlyAtBoundaries(t *testing.T) {
	gitSetup(t)
	const name, slug = "2026-12-01-alpha", "alpha"
	specRel := "rpir/changes/" + name + "/spec.md"
	work, bare := newRepo(t, true)
	writeSpec(t, work, name, "agreed")
	commitAll(t, work, "agreed")
	write(t, filepath.Join(work, "other.txt"), "two\n")

	before := testtool.Git(t, work, "rev-list", "--count", "HEAD")
	mustRun(t, work, "change", "status", name, "planned")
	if got := testtool.Git(t, work, "rev-list", "--count", "HEAD"); got != before {
		t.Fatalf("planned committed: %s -> %s", before, got)
	}
	if !strings.Contains(read(t, filepath.Join(work, specRel)), "status: planned") {
		t.Fatal("main spec is not planned")
	}
	testtool.Git(t, work, "add", specRel)
	testtool.Git(t, work, "commit", "-q", "-m", "plan", "--", specRel)
	testtool.Git(t, work, "branch", "rpir/"+slug)

	for _, s := range []string{"implementing", "in-review"} {
		n, err := strconv.Atoi(testtool.Git(t, work, "rev-list", "--count", "rpir/"+slug))
		if err != nil {
			t.Fatal(err)
		}
		mustRun(t, work, "change", "status", name, s)
		if got := testtool.Git(t, work, "rev-list", "--count", "rpir/"+slug); got != strconv.Itoa(n+1) {
			t.Fatalf("%s: want %d commits on rpir/%s, got %s", s, n+1, slug, got)
		}
		for _, f := range strings.Fields(testtool.Git(t, work, "show", "--name-only", "--format=", "rpir/"+slug)) {
			if !strings.HasPrefix(f, "rpir/changes/"+name+"/") {
				t.Fatalf("%s commit touches %s", s, f)
			}
		}
		if testtool.Git(t, bare, "rev-parse", "rpir/"+slug) != testtool.Git(t, work, "rev-parse", "rpir/"+slug) {
			t.Fatalf("origin lags after %s", s)
		}
	}
	if !strings.Contains(read(t, filepath.Join(work, specRel)), "status: planned") {
		t.Fatal("main spec changed")
	}
	if !strings.Contains(testtool.Git(t, work, "status", "--porcelain"), "M other.txt") {
		t.Fatal("other.txt no longer modified")
	}

	work, _ = newRepo(t, true, "rpir/")
	writeSpec(t, work, name, "agreed")
	commits := testtool.Git(t, work, "rev-list", "--count", "HEAD")
	branches := testtool.Git(t, work, "branch", "--list")
	for _, s := range []string{"planned", "implementing", "in-review"} {
		mustRun(t, work, "change", "status", name, s)
		if !strings.Contains(read(t, filepath.Join(work, specRel)), "status: "+s) {
			t.Fatalf("untracked spec not %s", s)
		}
	}
	if testtool.Git(t, work, "rev-list", "--count", "HEAD") != commits || testtool.Git(t, work, "branch", "--list") != branches {
		t.Fatal("untracked mode touched git")
	}
}

func TestStatusAddsIntegrationWorktree(t *testing.T) {
	gitSetup(t)
	const one, two = "2026-12-01-one", "2026-12-01-two"
	seed, bare := newRepo(t, true)
	writeSpec(t, seed, one, "planned")
	writeSpec(t, seed, two, "planned")
	commitAll(t, seed, "plans")
	testtool.Git(t, seed, "push", "-q", "origin", "main")
	testtool.Git(t, seed, "checkout", "-q", "-b", "rpir/one")
	writeSpec(t, seed, one, "implementing")
	commitAll(t, seed, "implementing")
	testtool.Git(t, seed, "push", "-q", "origin", "rpir/one")

	clone := filepath.Join(t.TempDir(), "clone")
	testtool.Git(t, filepath.Dir(clone), "clone", "-q", bare, clone)
	mustRun(t, clone, "change", "status", one, "in-review")
	wt := filepath.Join(clone, ".worktrees", "one")
	if got := testtool.Git(t, wt, "branch", "--show-current"); got != "rpir/one" {
		t.Fatalf("worktree branch %q", got)
	}
	if !strings.Contains(read(t, filepath.Join(wt, "rpir/changes", one, "spec.md")), "status: in-review") {
		t.Fatal("worktree spec not in-review")
	}
	if testtool.Git(t, bare, "rev-parse", "rpir/one") != testtool.Git(t, wt, "rev-parse", "HEAD") {
		t.Fatal("origin lags")
	}

	_, errOut, code := testtool.Run(t, clone, "change", "status", two, "implementing")
	if code != 1 || !strings.Contains(errOut, "rpir/two") {
		t.Fatalf("exit %d, stderr %q", code, errOut)
	}
}

func TestCancelCommitsOnlyTheSpec(t *testing.T) {
	gitSetup(t)
	const one, two, three = "2026-12-01-one", "2026-12-01-two", "2026-12-01-three"
	work, bare := newRepo(t, true)
	writeSpec(t, work, one, "planned")
	writeSpec(t, work, two, "planned")
	writeSpec(t, work, three, "planned")
	commitAll(t, work, "plans")
	testtool.Git(t, work, "push", "-q", "origin", "main")
	testtool.Git(t, work, "worktree", "add", "-q", "-b", "rpir/two", ".worktrees/two")
	testtool.Git(t, work, "checkout", "-q", "-b", "rpir/three")
	writeSpec(t, work, three, "implementing")
	commitAll(t, work, "implementing")
	testtool.Git(t, work, "push", "-q", "origin", "rpir/three")
	testtool.Git(t, work, "checkout", "-q", "main")
	testtool.Git(t, work, "branch", "-q", "-D", "rpir/three")
	mustRun(t, work, "change", "status", two, "implementing")
	write(t, filepath.Join(work, "other.txt"), "two\n")

	before, err := strconv.Atoi(testtool.Git(t, work, "rev-list", "--count", "main"))
	if err != nil {
		t.Fatal(err)
	}
	mustRun(t, work, "change", "cancel", one)
	if got := testtool.Git(t, work, "rev-list", "--count", "main"); got != strconv.Itoa(before+1) {
		t.Fatalf("want %d commits on main, got %s", before+1, got)
	}
	spec1 := "rpir/changes/" + one + "/spec.md"
	if got := testtool.Git(t, work, "show", "--name-only", "--format=", "main"); got != spec1 {
		t.Fatalf("cancel commit touches %q", got)
	}
	if !strings.Contains(read(t, filepath.Join(work, spec1)), "status: cancelled") ||
		!strings.Contains(testtool.Git(t, work, "status", "--porcelain"), "M other.txt") {
		t.Fatal("main spec or other.txt wrong")
	}

	mustRun(t, work, "change", "cancel", two)
	if got := testtool.Git(t, work, "log", "-1", "--format=%s", "rpir/two"); got != "cancel: "+two {
		t.Fatalf("branch commit %q", got)
	}
	if !strings.Contains(read(t, filepath.Join(work, "rpir/changes", two, "spec.md")), "status: planned") {
		t.Fatal("main spec of the second change changed")
	}

	mainHead := testtool.Git(t, work, "rev-parse", "main")
	mustRun(t, work, "change", "cancel", three)
	wt := filepath.Join(work, ".worktrees", "three")
	if got := testtool.Git(t, wt, "log", "-1", "--format=%s"); got != "cancel: "+three {
		t.Fatalf("remote-only branch commit %q", got)
	}
	if testtool.Git(t, bare, "rev-parse", "rpir/three") != testtool.Git(t, wt, "rev-parse", "HEAD") {
		t.Fatal("origin lags")
	}
	if testtool.Git(t, work, "rev-parse", "main") != mainHead ||
		!strings.Contains(read(t, filepath.Join(work, "rpir/changes", three, "spec.md")), "status: planned") {
		t.Fatal("main moved or its spec changed for the remote-only change")
	}
}

func TestCreateWritesSpecWhenMissing(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "rpir/changes/.keep"), "")
	mustRun(t, dir, "change", "create", "2026-12-01-new")
	if !strings.Contains(read(t, filepath.Join(dir, "rpir/changes/2026-12-01-new/spec.md")), "status: draft") {
		t.Fatal("spec not written at draft")
	}
	if !strings.Contains(mustRun(t, dir, "show", "2026-12-01-new"), "status: draft") {
		t.Fatal("state not draft")
	}
}

func TestCreateImportsExistingSpec(t *testing.T) {
	dir := t.TempDir()
	const name = "2026-12-01-old"
	writeSpec(t, dir, name, "planned")
	specPath := filepath.Join(dir, "rpir/changes", name, "spec.md")
	before := read(t, specPath)
	mustRun(t, dir, "change", "create", name)
	if read(t, specPath) != before {
		t.Fatal("spec bytes changed")
	}
	log := read(t, filepath.Join(dir, "rpir/changes", name, ".local/events.jsonl"))
	if first, _, _ := strings.Cut(log, "\n"); !strings.Contains(first, `"event":"change-imported"`) {
		t.Fatalf("first event: %s", first)
	}
	if !strings.Contains(mustRun(t, dir, "show", name), "status: planned") {
		t.Fatal("state not planned")
	}
}

func TestCreateRefusesWhenLogExists(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "rpir/changes/.keep"), "")
	mustRun(t, dir, "change", "create", "2026-12-01-new")
	if _, _, code := testtool.Run(t, dir, "change", "create", "2026-12-01-new"); code != 1 {
		t.Fatalf("exit %d", code)
	}
}

func TestWorksFromAWorktree(t *testing.T) {
	gitSetup(t)
	const name = "2026-12-01-alpha"
	work, _ := newRepo(t, false)
	writeSpec(t, work, name, "draft")
	commitAll(t, work, "spec")
	mustRun(t, work, "change", "create", name)
	mustRun(t, work, "change", "status", name, "agreed")
	wt := filepath.Join(work, ".worktrees", "side")
	testtool.Git(t, work, "worktree", "add", "-q", "-b", "side", wt)

	out := mustRun(t, wt, "show", name, "--json")
	if !strings.Contains(out, `"status": "agreed"`) {
		t.Fatalf("show from worktree: %s", out)
	}
	if m, _ := filepath.Glob(filepath.Join(wt, "rpir/changes", name, ".local")); len(m) != 0 {
		t.Fatal(".local created in the worktree")
	}
}

func TestChangeEpicLinksBoth(t *testing.T) {
	gitSetup(t)
	base := t.TempDir()
	a, b := filepath.Join(base, "a"), filepath.Join(base, "b")
	for _, d := range []string{a, b} {
		testtool.Git(t, base, "init", "-q", d)
		write(t, filepath.Join(d, ".gitignore"), "rpir/**/.local/\n")
	}
	writeEpic(t, a, "2026-12-01-epic")
	commitAll(t, a, "epic")
	writeSpec(t, b, "2026-12-02-work", "planned")
	commitAll(t, b, "work")
	before := testtool.Git(t, a, "rev-list", "--count", "HEAD")

	mustRun(t, b, "change", "epic", "2026-12-02-work", "../a#2026-12-01-epic")
	mustRun(t, b, "change", "epic", "2026-12-02-work", "../a#2026-12-01-epic")

	if got := read(t, filepath.Join(b, "rpir/changes/2026-12-02-work/spec.md")); !strings.Contains(got, "epic: ../a#2026-12-01-epic") {
		t.Fatalf("change spec:\n%s", got)
	}
	epic := read(t, filepath.Join(a, "rpir/changes/2026-12-01-epic/spec.md"))
	if strings.Count(epic, "../b#2026-12-02-work") != 1 || !strings.Contains(epic, "changes: [../b#2026-12-02-work]") {
		t.Fatalf("epic spec:\n%s", epic)
	}
	if got := testtool.Git(t, a, "rev-list", "--count", "HEAD"); got != "2" || before != "1" {
		t.Fatalf("commits %s -> %s", before, got)
	}
	if got := testtool.Git(t, a, "show", "--name-only", "--format=", "HEAD"); got != "rpir/changes/2026-12-01-epic/spec.md" {
		t.Fatalf("commit touched %q", got)
	}
	if got := testtool.Git(t, a, "status", "--porcelain"); got != "" {
		t.Fatalf("a is dirty: %q", got)
	}
	if _, _, code := testtool.Run(t, b, "change", "epic", "2026-12-02-work", "nohash"); code != 2 {
		t.Fatalf("malformed ref: exit %d", code)
	}
}

// backlogRepo is a repository with an origin, an initialised board and one planned change per name, each with its task, all committed and pushed.
func backlogRepo(t *testing.T, names ...string) (work, bare string) {
	t.Helper()
	testtool.Require(t, "backlog")
	gitSetup(t)
	work, bare = newRepo(t, true)
	write(t, filepath.Join(work, "rpir/config.yaml"), "track: true\ntracker: backlog\n")
	mustRun(t, work, "tracker", "init")
	for _, n := range names {
		writeSpec(t, work, n, "planned")
		mustRun(t, work, "change", "create", n)
	}
	commitAll(t, work, "board")
	testtool.Git(t, work, "push", "-q", "-u", "origin", "main")
	return work, bare
}

func taskFileOf(t *testing.T, work, name string) string {
	t.Helper()
	m := regexp.MustCompile(`issue: \.#(\S+)`).FindStringSubmatch(read(t, filepath.Join(work, "rpir/changes", name, "spec.md")))
	if m == nil {
		t.Fatalf("%s has no issue", name)
	}
	files, _ := filepath.Glob(filepath.Join(work, "backlog/tasks", strings.ToLower(m[1])+" - *.md"))
	if len(files) != 1 {
		t.Fatalf("task files for %s: %v", m[1], files)
	}
	rel, _ := filepath.Rel(work, files[0])
	return rel
}

func commitCount(t *testing.T, work, ref string) int {
	t.Helper()
	n, err := strconv.Atoi(testtool.Git(t, work, "rev-list", "--count", ref))
	if err != nil {
		t.Fatal(err)
	}
	return n
}

func TestBacklogTaskNeverOnBranch(t *testing.T) {
	const name = "2026-12-01-alpha"
	work, _ := backlogRepo(t, name)
	testtool.Git(t, work, "branch", "rpir/alpha")
	file := taskFileOf(t, work, name)
	base := testtool.Git(t, work, "rev-parse", "rpir/alpha")

	for _, s := range []string{"implementing", "in-review"} {
		n := commitCount(t, work, "main")
		mustRun(t, work, "change", "status", name, s)
		if got := commitCount(t, work, "main"); got != n+1 {
			t.Fatalf("%s: want %d commits on main, got %d", s, n+1, got)
		}
		if got := testtool.Git(t, work, "show", "--name-only", "--format=", "main"); got != file {
			t.Fatalf("%s: main commit holds %q, want %q", s, got, file)
		}
	}
	if got := testtool.Git(t, work, "diff", "--name-only", base, "rpir/alpha"); strings.Contains(got, "backlog/") {
		t.Fatalf("branch holds %q", got)
	}
	if got := testtool.Git(t, work, "show", "main:"+file); !strings.Contains(got, "status: In review") {
		t.Fatalf("task file on main:\n%s", got)
	}

	n := commitCount(t, work, "main")
	mustRun(t, work, "change", "status", name, "done")
	if got := commitCount(t, work, "main"); got != n+1 {
		t.Fatalf("done: want %d commits on main, got %d", n+1, got)
	}
	if got := testtool.Git(t, work, "show", "--name-only", "--format=", "main"); got != file {
		t.Fatalf("done: main commit holds %q, want %q", got, file)
	}
	if got := testtool.Git(t, work, "show", "main:"+file); !strings.Contains(got, "status: Done") {
		t.Fatalf("task file on main:\n%s", got)
	}
	if got := testtool.Git(t, work, "diff", "--name-only", base, "rpir/alpha"); strings.Contains(got, "backlog/") {
		t.Fatalf("branch holds %q", got)
	}
	if got := testtool.Git(t, work, "log", "--name-only", "--format=", base+"..rpir/alpha"); strings.Contains(got, "backlog/") {
		t.Fatalf("branch commits hold %q", got)
	}
}

func TestCancelCommitsSpecAndBacklogTask(t *testing.T) {
	const one, two = "2026-12-01-one", "2026-12-01-two"
	work, _ := backlogRepo(t, one, two)
	testtool.Git(t, work, "branch", "rpir/two")
	mustRun(t, work, "change", "status", two, "implementing")
	spec1, file1, spec2, file2 := "rpir/changes/"+one+"/spec.md", taskFileOf(t, work, one), "rpir/changes/"+two+"/spec.md", taskFileOf(t, work, two)

	n := commitCount(t, work, "main")
	mustRun(t, work, "change", "cancel", one)
	if got := commitCount(t, work, "main"); got != n+1 {
		t.Fatalf("want %d commits on main, got %d", n+1, got)
	}
	got := strings.Split(testtool.Git(t, work, "show", "--name-only", "--format=", "main"), "\n")
	if want := []string{file1, spec1}; !slices.Equal(got, want) {
		t.Fatalf("cancel commit holds %v, want %v", got, want)
	}

	n = commitCount(t, work, "main")
	mustRun(t, work, "change", "cancel", two)
	if got := testtool.Git(t, work, "show", "--name-only", "--format=", "rpir/two"); got != spec2 {
		t.Fatalf("branch commit holds %q, want %q", got, spec2)
	}
	if got := commitCount(t, work, "main"); got != n+1 {
		t.Fatalf("want %d commits on main, got %d", n+1, got)
	}
	if got := testtool.Git(t, work, "show", "--name-only", "--format=", "main"); got != file2 {
		t.Fatalf("main commit holds %q, want %q", got, file2)
	}
}

func TestCancelPushesJointCommit(t *testing.T) {
	const name = "2026-12-01-one"
	work, bare := backlogRepo(t, name)
	spec, file := "rpir/changes/"+name+"/spec.md", taskFileOf(t, work, name)
	mustRun(t, work, "change", "cancel", name)
	if got, want := testtool.Git(t, bare, "rev-parse", "main"), testtool.Git(t, work, "rev-parse", "main"); got != want {
		t.Fatalf("origin main is %s, want %s", got, want)
	}
	got := strings.Split(testtool.Git(t, bare, "show", "--name-only", "--format=", "main"), "\n")
	if want := []string{file, spec}; !slices.Equal(got, want) {
		t.Fatalf("pushed commit holds %v, want %v", got, want)
	}
}

func TestPushFalseKeepsCommitsLocal(t *testing.T) {
	const one, two, three = "2026-12-01-one", "2026-12-01-two", "2026-12-01-three"
	work, bare := backlogRepo(t, one, two)
	cfg := filepath.Join(work, "rpir/config.yaml")
	write(t, cfg, read(t, cfg)+"implement:\n  push: false\n")
	writeSpec(t, work, three, "planned")
	commitAll(t, work, "stop pushing")
	testtool.Git(t, work, "push", "-q", "origin", "main")
	testtool.Git(t, work, "branch", "rpir/one")
	origin := testtool.Git(t, bare, "for-each-ref", "refs/heads")
	onMain, onBranch := commitCount(t, work, "main"), commitCount(t, work, "rpir/one")

	mustRun(t, work, "change", "status", one, "implementing")
	mustRun(t, work, "change", "cancel", two)
	mustRun(t, work, "tracker", "sync")

	if got := testtool.Git(t, bare, "for-each-ref", "refs/heads"); got != origin {
		t.Fatalf("origin changed:\n%s\nwant\n%s", got, origin)
	}
	if commitCount(t, work, "main") < onMain+3 || commitCount(t, work, "rpir/one") != onBranch+1 {
		t.Fatal("the commits were not made locally")
	}

	if err := os.RemoveAll(filepath.Join(work, "rpir/changes", one, ".local")); err != nil {
		t.Fatal(err)
	}
	if got := mustRun(t, work, "show", one, "--json"); !strings.Contains(got, `"status": "implementing"`) {
		t.Fatalf("reimported from an older copy: %s", got)
	}
}

func TestCancelFailedCommitExits1(t *testing.T) {
	const name = "2026-12-01-one"
	work, _ := backlogRepo(t, name)
	spec, file := "rpir/changes/"+name+"/spec.md", taskFileOf(t, work, name)
	hook := filepath.Join(work, ".git/hooks/pre-commit")
	write(t, hook, "#!/bin/sh\nexit 1\n")
	if err := os.Chmod(hook, 0o755); err != nil {
		t.Fatal(err)
	}
	n := commitCount(t, work, "main")
	_, errOut, code := testtool.Run(t, work, "change", "cancel", name)
	if code != 1 || !strings.HasPrefix(errOut, "rpir:") || !strings.Contains(errOut, "commit failed") || !strings.Contains(errOut, spec) {
		t.Fatalf("exit %d, stderr %q", code, errOut)
	}
	if got := mustRun(t, work, "show", "rpir/changes/"+name, "--json"); !strings.Contains(got, "cancelled") {
		t.Fatalf("status does not say cancelled: %s", got)
	}
	if got := commitCount(t, work, "main"); got != n {
		t.Fatalf("want %d commits, got %d", n, got)
	}
	if err := os.Remove(hook); err != nil {
		t.Fatal(err)
	}
	testtool.Git(t, work, "commit", "-q", "-m", "retry", "--", spec, file)
	got := strings.Split(testtool.Git(t, work, "show", "--name-only", "--format=", "main"), "\n")
	if want := []string{file, spec}; !slices.Equal(got, want) {
		t.Fatalf("retry commit holds %v, want %v", got, want)
	}
}

func TestCancelCommitsNewEpicMilestone(t *testing.T) {
	const epic, change = "2026-12-01-epic", "2026-12-02-work"
	epicSpec, changeSpec := "rpir/changes/"+epic+"/spec.md", "rpir/changes/"+change+"/spec.md"
	setup := func(t *testing.T, name string) string {
		t.Helper()
		dir := filepath.Join(t.TempDir(), name)
		testtool.Git(t, filepath.Dir(dir), "init", "-q", dir)
		write(t, filepath.Join(dir, ".gitignore"), "rpir/**/.local/\n")
		write(t, filepath.Join(dir, "rpir/config.yaml"), "track: true\ntracker: backlog\n")
		return dir
	}
	epicBody := "---\ntitle: Big epic\ntype: epic\nstatus: draft\ntier: standard\nissue:\n---\n"
	changeBody := func(ref string) string {
		return "---\ntitle: Work\ntype: feature\nstatus: planned\ntier: standard\nepic: " + ref + "\nissue:\n---\n\nBody.\n"
	}
	milestoneIn := func(t *testing.T, dir string) string {
		t.Helper()
		m, _ := filepath.Glob(filepath.Join(dir, "backlog/milestones/m-* - *.md"))
		if len(m) != 1 {
			t.Fatalf("milestone files: %v", m)
		}
		rel, _ := filepath.Rel(dir, m[0])
		return rel
	}

	t.Run("same repository", func(t *testing.T) {
		testtool.Require(t, "backlog")
		testtool.GitEnv(t)
		work := setup(t, "work")
		mustRun(t, work, "tracker", "init")
		write(t, filepath.Join(work, epicSpec), epicBody)
		write(t, filepath.Join(work, changeSpec), changeBody(".#"+epic))
		commitAll(t, work, "board")
		mustRun(t, work, "change", "create", change)
		task, milestone := taskFileOf(t, work, change), milestoneIn(t, work)

		n := commitCount(t, work, "main")
		mustRun(t, work, "change", "cancel", change)
		if got := commitCount(t, work, "main"); got != n+1 {
			t.Fatalf("want %d commits on main, got %d", n+1, got)
		}
		got := strings.Split(testtool.Git(t, work, "show", "--name-only", "--format=", "main"), "\n")
		slices.Sort(got)
		if want := []string{changeSpec, epicSpec, milestone, task}; !slices.Equal(got, slices.Sorted(slices.Values(want))) {
			t.Fatalf("cancel commit holds %v, want %v", got, want)
		}
		if got := testtool.Git(t, work, "show", "main:"+epicSpec); !strings.Contains(got, "issue: .#m-") {
			t.Fatalf("committed epic spec:\n%s", got)
		}
		if got := testtool.Git(t, work, "status", "--porcelain"); got != "" {
			t.Fatalf("dirty: %q", got)
		}
	})

	t.Run("sibling repository", func(t *testing.T) {
		testtool.Require(t, "backlog")
		testtool.GitEnv(t)
		sib := setup(t, "sib")
		work := filepath.Join(filepath.Dir(sib), "work")
		testtool.Git(t, filepath.Dir(work), "init", "-q", work)
		write(t, filepath.Join(work, ".gitignore"), "rpir/**/.local/\n")
		write(t, filepath.Join(work, "rpir/config.yaml"), "track: true\ntracker: backlog\n")
		mustRun(t, sib, "tracker", "init")
		write(t, filepath.Join(sib, epicSpec), epicBody)
		commitAll(t, sib, "board")
		write(t, filepath.Join(work, changeSpec), changeBody("../sib#"+epic))
		commitAll(t, work, "change")
		mustRun(t, work, "change", "create", change)
		tasks, _ := filepath.Glob(filepath.Join(sib, "backlog/tasks/*.md"))
		if len(tasks) != 1 {
			t.Fatalf("task files: %v", tasks)
		}
		task, _ := filepath.Rel(sib, tasks[0])
		milestone := milestoneIn(t, sib)

		n, nw := commitCount(t, sib, "main"), commitCount(t, work, "main")
		mustRun(t, work, "change", "cancel", change)
		if got := commitCount(t, sib, "main"); got != n+1 {
			t.Fatalf("want %d commits in the sibling, got %d", n+1, got)
		}
		got := strings.Split(testtool.Git(t, sib, "show", "--name-only", "--format=", "main"), "\n")
		if want := []string{epicSpec, milestone, task}; !slices.Equal(got, slices.Sorted(slices.Values(want))) {
			t.Fatalf("sibling commit holds %v, want %v", got, want)
		}
		if got := testtool.Git(t, sib, "show", "main:"+epicSpec); !strings.Contains(got, "issue: .#m-") {
			t.Fatalf("committed epic spec:\n%s", got)
		}
		if got := commitCount(t, work, "main"); got != nw+1 {
			t.Fatalf("want %d commits in the change repository, got %d", nw+1, got)
		}
		if got := testtool.Git(t, work, "show", "--name-only", "--format=", "main"); got != changeSpec {
			t.Fatalf("change commit holds %q", got)
		}
		for _, d := range []string{sib, work} {
			if got := testtool.Git(t, d, "status", "--porcelain"); got != "" {
				t.Fatalf("%s dirty: %q", d, got)
			}
		}
	})
}

func TestReadOnlyCommandsDoNotProject(t *testing.T) {
	const name = "2026-12-01-alpha"
	work, _ := backlogRepo(t, name)
	dir, log := t.TempDir(), filepath.Join(t.TempDir(), "calls")
	write(t, filepath.Join(dir, "backlog"), "#!/bin/sh\ncase \"$1\" in --version) echo 2.1.1; exit 0;; esac\necho \"$@\" >> "+log+"\n")
	if err := os.Chmod(filepath.Join(dir, "backlog"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	mustRun(t, work, "list")
	mustRun(t, work, "show", name)
	if b, _ := os.ReadFile(log); len(b) != 0 {
		t.Fatalf("read-only commands called backlog:\n%s", b)
	}
}

func TestStateRebuildRetriesProjection(t *testing.T) {
	const name = "2026-12-01-alpha"
	work, _ := backlogRepo(t, name)
	dir, log := t.TempDir(), filepath.Join(t.TempDir(), "calls")
	write(t, filepath.Join(dir, "backlog"), "#!/bin/sh\necho \"$@\" >> "+log+"\ncase \"$1\" in --version) echo 2.1.1;; esac\n")
	if err := os.Chmod(filepath.Join(dir, "backlog"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	mustRun(t, work, "state", "rebuild", "rpir/changes/"+name)
	if b, _ := os.ReadFile(log); len(b) == 0 {
		t.Fatal("rebuild did not project")
	}
}

func TestModeSwitch(t *testing.T) {
	work := plannedRepo(t, planYAML(msSpec{"alpha", "", "a_test.go::TestA"}))
	mustRun(t, work, "change", "mode", testChange, "handsoff")
	_, errOut, code := testtool.Run(t, work, "change", "mode", testChange, "fast")
	if code != 1 || !strings.Contains(errOut, "standard") || !strings.Contains(errOut, "handsoff") {
		t.Fatalf("fast: exit %d, stderr %q", code, errOut)
	}
	mustRun(t, work, "state", "rebuild", testChange)
	if m := showJSON(t, work).Mode; m != "handsoff" {
		t.Fatalf("mode %q after rebuild", m)
	}
}

func TestBlockedStatus(t *testing.T) {
	gitSetup(t)
	const name, slug, other = "2026-12-01-alpha", "alpha", "2026-12-02-beta"
	work, bare := newRepo(t, true)
	writeSpec(t, work, name, "planned")
	writeSpec(t, work, other, "planned")
	commitAll(t, work, "planned")
	testtool.Git(t, work, "branch", "rpir/"+slug)
	mustRun(t, work, "change", "status", name, "implementing")
	pushed := testtool.Git(t, bare, "rev-parse", "rpir/"+slug)
	n, err := strconv.Atoi(testtool.Git(t, work, "rev-list", "--count", "rpir/"+slug))
	if err != nil {
		t.Fatal(err)
	}

	mustRun(t, work, "change", "status", name, "blocked")
	if got := testtool.Git(t, work, "rev-list", "--count", "rpir/"+slug); got != strconv.Itoa(n+1) {
		t.Fatalf("want %d commits on rpir/%s, got %s", n+1, slug, got)
	}
	for _, f := range strings.Fields(testtool.Git(t, work, "show", "--name-only", "--format=", "rpir/"+slug)) {
		if !strings.HasPrefix(f, "rpir/changes/"+name+"/") {
			t.Fatalf("blocked commit touches %s", f)
		}
	}
	if !strings.Contains(testtool.Git(t, work, "show", "rpir/"+slug+":rpir/changes/"+name+"/spec.md"), "status: blocked") {
		t.Fatal("committed spec is not blocked")
	}
	if got := testtool.Git(t, bare, "rev-parse", "rpir/"+slug); got != pushed {
		t.Fatalf("blocked was pushed: origin %s, was %s", got, pushed)
	}
	for _, s := range []string{"implementing", "blocked", "cancelled"} {
		mustRun(t, work, "change", "status", name, s)
	}

	_, errOut, code := testtool.Run(t, work, "change", "status", other, "blocked")
	if code != 1 || !strings.Contains(errOut, "it can move to implementing, cancelled") {
		t.Fatalf("planned to blocked: exit %d, stderr %q", code, errOut)
	}
}
