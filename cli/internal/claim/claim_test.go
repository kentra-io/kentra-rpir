package claim_test

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/kentra-io/kentra-rpir/cli/internal/testtool"
)

const change = "2026-01-01-demo"

type clone struct{ dir, xdg string }

func (c clone) run(t *testing.T, args ...string) (string, string, int) {
	t.Helper()
	cmd := exec.Command(testtool.Rpir(t), args...)
	cmd.Dir = c.dir
	cmd.Env = append(os.Environ(), "XDG_CONFIG_HOME="+c.xdg)
	var o, e bytes.Buffer
	cmd.Stdout, cmd.Stderr = &o, &e
	err := cmd.Run()
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		return o.String(), e.String(), ee.ExitCode()
	}
	if err != nil {
		t.Fatal(err)
	}
	return o.String(), e.String(), 0
}

func (c clone) must(t *testing.T, args ...string) string {
	t.Helper()
	out, errOut, code := c.run(t, args...)
	if code != 0 {
		t.Fatalf("rpir %v: exit %d: %s", args, code, errOut)
	}
	return out
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func newClone(t *testing.T, dir, label string) clone {
	t.Helper()
	xdg := filepath.Join(t.TempDir(), "xdg")
	if label != "" {
		writeFile(t, filepath.Join(xdg, "kentra-rpir", "config.yaml"), "claimLabel: "+label+"\n")
	}
	return clone{dir, xdg}
}

// setup returns clones A and B of one bare repo holding the planned demo change.
func setup(t *testing.T, labelA, labelB string) (a, b clone, bare string) {
	t.Helper()
	testtool.GitEnv(t)
	testtool.Require(t, "git")
	base := t.TempDir()
	work, bare := filepath.Join(base, "a"), filepath.Join(base, "origin.git")
	testtool.Git(t, base, "init", "-q", work)
	testtool.Git(t, base, "init", "-q", "--bare", bare)
	writeFile(t, filepath.Join(work, ".gitignore"), "rpir/**/.local/\n.worktrees/\n")
	writeFile(t, filepath.Join(work, "rpir/changes", change, "spec.md"),
		"---\ntitle: Demo\ntype: feature\nstatus: planned            # draft | agreed | planned\ntier: standard\n---\n\nBody.\n")
	testtool.Git(t, work, "add", "-A")
	testtool.Git(t, work, "commit", "-q", "-m", "init")
	testtool.Git(t, work, "remote", "add", "origin", bare)
	testtool.Git(t, work, "push", "-q", "origin", "main")
	other := filepath.Join(base, "b")
	testtool.Git(t, base, "clone", "-q", bare, other)
	return newClone(t, work, labelA), newClone(t, other, labelB), bare
}

func refs(t *testing.T, bare string) string {
	return testtool.Git(t, bare, "for-each-ref", "refs/rpir/claims")
}

func TestClaimRace(t *testing.T) {
	a, b, bare := setup(t, "factory-1", "factory-2")
	a.must(t, "show", change)
	b.must(t, "show", change)
	for round := 0; round < 5; round++ {
		type res struct {
			errOut string
			code   int
		}
		out := make([]res, 2)
		start := make(chan struct{})
		var wg sync.WaitGroup
		for i, c := range []clone{a, b} {
			wg.Add(1)
			go func() {
				defer wg.Done()
				<-start
				_, e, code := c.run(t, "claim", "take", change, "--stage", "implement")
				out[i] = res{e, code}
			}()
		}
		close(start)
		wg.Wait()
		win := 0
		if out[0].code != 0 {
			win = 1
		}
		if out[win].code != 0 || out[1-win].code != 1 {
			t.Fatalf("round %d: exits %d and %d", round, out[0].code, out[1].code)
		}
		winner := []string{"factory-1", "factory-2"}[win]
		if !strings.Contains(out[1-win].errOut, winner) {
			t.Fatalf("round %d: loser stderr %q does not name %s", round, out[1-win].errOut, winner)
		}
		[]clone{a, b}[1-win].must(t, "claim", "release", change, "--force")
		if r := refs(t, bare); r != "" {
			t.Fatalf("round %d: ref left: %s", round, r)
		}
	}
}

func TestOnlyHolderReleases(t *testing.T) {
	a, b, bare := setup(t, "factory-1", "factory-2")
	a.must(t, "claim", "take", change, "--stage", "implement")
	_, errOut, code := b.run(t, "claim", "release", change)
	if code != 1 || !strings.Contains(errOut, "factory-1") || refs(t, bare) == "" {
		t.Fatalf("B release: exit %d, stderr %q, refs %q", code, errOut, refs(t, bare))
	}
	b.must(t, "claim", "release", change, "--force")
	if refs(t, bare) != "" {
		t.Fatal("ref survived forced release")
	}
	a.must(t, "claim", "take", change, "--stage", "implement")
	a.must(t, "claim", "release", change)
	if refs(t, bare) != "" {
		t.Fatal("ref survived holder release")
	}
}

func TestClaimSkippedWithoutRemote(t *testing.T) {
	testtool.GitEnv(t)
	testtool.Require(t, "git")
	dir := t.TempDir()
	testtool.Git(t, dir, "init", "-q")
	writeFile(t, filepath.Join(dir, "rpir/changes", change, "spec.md"), "---\ntitle: Demo\ntype: feature\nstatus: planned\ntier: standard\n---\n")
	c := newClone(t, dir, "factory-1")
	for _, args := range [][]string{{"take", change, "--stage", "implement"}, {"release", change}, {"list"}} {
		out := c.must(t, append([]string{"claim"}, args...)...)
		if !strings.Contains(out, "skipping") {
			t.Fatalf("%v printed %q", args, out)
		}
	}
	if r := testtool.Git(t, dir, "for-each-ref", "refs/rpir"); r != "" {
		t.Fatalf("refs: %s", r)
	}
}

func TestHolderRetakes(t *testing.T) {
	a, b, bare := setup(t, "factory-1", "factory-2")
	a.must(t, "claim", "take", change, "--stage", "implement")
	old := testtool.Git(t, bare, "for-each-ref", "--format=%(objectname)", "refs/rpir/claims")
	if _, _, code := b.run(t, "claim", "take", change, "--stage", "review"); code != 1 {
		t.Fatalf("B retake exit %d", code)
	}
	other := testtool.Git(t, bare, "rev-parse", "main")
	testtool.Git(t, bare, "update-ref", "refs/rpir/claims/"+change, other)
	if _, _, code := a.run(t, "claim", "take", change, "--stage", "review"); code != 1 || testtool.Git(t, bare, "for-each-ref", "--format=%(objectname)", "refs/rpir/claims") != other {
		t.Fatalf("A retake over a moved ref: exit %d", code)
	}
	testtool.Git(t, bare, "update-ref", "refs/rpir/claims/"+change, old)
	a.must(t, "claim", "take", change, "--stage", "review")
	cur := testtool.Git(t, bare, "for-each-ref", "--format=%(objectname)", "refs/rpir/claims")
	if cur == old || !strings.HasSuffix(testtool.Git(t, bare, "log", "-1", "--format=%s", cur), "review") {
		t.Fatalf("ref %s -> %s", old, cur)
	}
	log := filepath.Join(a.dir, "rpir/changes", change, ".local/events.jsonl")
	data, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	if i, j := strings.Index(string(data), old), strings.Index(string(data), cur); i < 0 || j < i {
		t.Fatalf("log claim-taken order wrong:\n%s", data)
	}
	if out := a.must(t, "claim", "take", change, "--stage", "amend"); !strings.Contains(out, "held") {
		t.Fatalf("amend printed %q", out)
	}
	if testtool.Git(t, bare, "for-each-ref", "--format=%(objectname)", "refs/rpir/claims") != cur {
		t.Fatal("amend moved the ref")
	}
}

func TestBoundaryRefusedAfterForcedTakeover(t *testing.T) {
	a, b, _ := setup(t, "factory-1", "factory-2")
	testtool.Git(t, a.dir, "branch", "rpir/demo")
	a.must(t, "claim", "take", change, "--stage", "implement")
	a.must(t, "change", "status", change, "implementing")
	b.must(t, "claim", "release", change, "--force")
	b.must(t, "claim", "take", change, "--stage", "implement")
	before := testtool.Git(t, a.dir, "rev-list", "--branches", "--count")
	_, errOut, code := a.run(t, "change", "status", change, "in-review")
	if code != 1 || !strings.Contains(errOut, "factory-2") {
		t.Fatalf("exit %d, stderr %q", code, errOut)
	}
	if got := testtool.Git(t, a.dir, "rev-list", "--branches", "--count"); got != before {
		t.Fatalf("commits %s -> %s", before, got)
	}
}

func TestBoundaryWithoutClaim(t *testing.T) {
	a, _, _ := setup(t, "factory-1", "factory-2")
	before := testtool.Git(t, a.dir, "rev-list", "--branches", "--count")
	a.must(t, "change", "cancel", change)
	if got := testtool.Git(t, a.dir, "rev-list", "--branches", "--count"); got == before {
		t.Fatal("no commit")
	}
}

func TestClaimNeedsLabel(t *testing.T) {
	a, _, bare := setup(t, "", "")
	_, errOut, code := a.run(t, "claim", "take", change, "--stage", "implement")
	if code != 1 || !strings.Contains(errOut, "claimLabel") || refs(t, bare) != "" {
		t.Fatalf("exit %d, stderr %q", code, errOut)
	}
}

func TestRejectedPushIsNotReportedAsClaimed(t *testing.T) {
	a, _, bare := setup(t, "factory-1", "factory-2")
	hook := filepath.Join(bare, "hooks", "pre-receive")
	writeFile(t, hook, "#!/bin/sh\necho no write access >&2\nexit 1\n")
	if err := os.Chmod(hook, 0o755); err != nil {
		t.Fatal(err)
	}
	_, errOut, code := a.run(t, "claim", "take", change, "--stage", "implement")
	if code == 0 || strings.Contains(errOut, "is claimed") {
		t.Fatalf("exit %d, stderr %q", code, errOut)
	}
}

func TestRejectedPushOnHeldClaimIsNotReportedAsClaimed(t *testing.T) {
	a, _, bare := setup(t, "factory-1", "factory-2")
	if _, errOut, code := a.run(t, "claim", "take", change, "--stage", "implement"); code != 0 {
		t.Fatalf("take: exit %d, stderr %q", code, errOut)
	}
	hook := filepath.Join(bare, "hooks", "pre-receive")
	writeFile(t, hook, "#!/bin/sh\necho no write access >&2\nexit 1\n")
	if err := os.Chmod(hook, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"claim", "release", change}, {"claim", "take", change, "--stage", "implement"}} {
		_, errOut, code := a.run(t, args...)
		if code == 0 || strings.Contains(errOut, "is claimed") {
			t.Fatalf("%v: exit %d, stderr %q", args, code, errOut)
		}
	}
}
