package tracker_test

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/kentra-io/kentra-rpir/cli/internal/testtool"
)

const (
	alpha     = "2026-12-01-alpha"
	alphaSpec = "rpir/changes/" + alpha + "/spec.md"
)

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

func specText(title, status, extra string) string {
	return "---\ntitle: " + title + "\ntype: feature\nstatus: " + status + "\ntier: standard\n" + extra + "---\n\nBody.\n"
}

func rpir(t *testing.T, dir string, args ...string) (string, string) {
	t.Helper()
	out, errOut, code := testtool.Run(t, dir, args...)
	if code != 0 {
		t.Fatalf("rpir %v: exit %d: %s", args, code, errOut)
	}
	return out, errOut
}

// gitRepo makes a committed git project whose config sets the tracker.
func gitRepo(t *testing.T, dir, tracker string) string {
	t.Helper()
	testtool.Git(t, filepath.Dir(dir), "init", "-q", dir)
	write(t, filepath.Join(dir, ".gitignore"), "rpir/**/.local/\n.worktrees/\n")
	write(t, filepath.Join(dir, "rpir/config.yaml"), "track: true\ntracker: "+tracker+"\n")
	testtool.Git(t, dir, "add", "-A")
	testtool.Git(t, dir, "commit", "-q", "-m", "init")
	return dir
}

func commitAll(t *testing.T, dir, msg string) {
	t.Helper()
	testtool.Git(t, dir, "add", "-A")
	testtool.Git(t, dir, "commit", "-q", "-m", msg)
}

// boardRepo is a git project with tracker backlog and an initialised board.
func boardRepo(t *testing.T, dir string) string {
	t.Helper()
	gitRepo(t, dir, "backlog")
	rpir(t, dir, "tracker", "init")
	commitAll(t, dir, "board")
	return dir
}

type task struct {
	ID        string   `json:"id"`
	Status    string   `json:"status"`
	Labels    []string `json:"labels"`
	Milestone string   `json:"milestone"`
	Done      int      `json:"acceptanceCriteriaCompleted"`
	Count     int      `json:"acceptanceCriteriaCount"`
}

func tasks(t *testing.T, board string) []task {
	t.Helper()
	cmd := exec.Command("backlog", "task", "list", "--json")
	cmd.Dir = board
	cmd.Env = append(os.Environ(), "BACKLOG_CWD="+board)
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("backlog task list: %v", err)
	}
	var v struct{ Tasks []task }
	if err := json.Unmarshal(out, &v); err != nil {
		t.Fatal(err)
	}
	return v.Tasks
}

func only(t *testing.T, board string) task {
	t.Helper()
	ts := tasks(t, board)
	if len(ts) != 1 {
		t.Fatalf("want one task, got %+v", ts)
	}
	slices.Sort(ts[0].Labels)
	return ts[0]
}

func expect(t *testing.T, step string, got task, status string, done, count int, labels ...string) {
	t.Helper()
	slices.Sort(labels)
	if got.Status != status || got.Done != done || got.Count != count || !slices.Equal(got.Labels, labels) {
		t.Fatalf("after %s: got %+v, want %s %d/%d %v", step, got, status, done, count, labels)
	}
}

func issueLine(t *testing.T, specPath string) string {
	t.Helper()
	for _, l := range strings.Split(read(t, specPath), "\n") {
		if v, ok := strings.CutPrefix(l, "issue:"); ok {
			v, _, _ = strings.Cut(v, " #")
			return strings.TrimSpace(v)
		}
	}
	return ""
}

// stub puts a backlog script first on PATH; it logs its calls to the returned file.
func stub(t *testing.T, script string) string {
	t.Helper()
	bin := t.TempDir()
	log := filepath.Join(t.TempDir(), "calls")
	write(t, filepath.Join(bin, "backlog"), "#!/bin/sh\necho \"$*\" >> \""+log+"\"\n"+script)
	if err := os.Chmod(filepath.Join(bin, "backlog"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+":"+os.Getenv("PATH"))
	return log
}

// stubProject is a plain directory project with a fake board and a change that already names an issue.
func stubProject(t *testing.T, tracker string) string {
	t.Helper()
	dir := t.TempDir()
	write(t, filepath.Join(dir, "rpir/config.yaml"), "track: true\ntracker: "+tracker+"\n")
	write(t, filepath.Join(dir, "backlog/config.yml"), "statuses: []\n")
	write(t, filepath.Join(dir, alphaSpec), specText("alpha", "draft", "issue: .#TASK-1\n"))
	return dir
}

func stateStatus(t *testing.T, dir string) string {
	t.Helper()
	var s struct{ Status string }
	if err := json.Unmarshal([]byte(read(t, filepath.Join(dir, "rpir/changes", alpha, ".local/state.json"))), &s); err != nil {
		t.Fatal(err)
	}
	return s.Status
}

func planYAML(slugs ...string) string {
	var b strings.Builder
	b.WriteString("schemaVersion: 0.5.0\ndescription: |\n  An invented tool.\nmilestones:\n")
	for i, s := range slugs {
		fmt.Fprintf(&b, `  - number: %d
    slug: %s
    goal: Goal of %s
    description: |
      Why: %s.
    deliverables: |
      %s.go
    contract:
      check: "go test ./..."
      criteria:
        - name: "a_test.go::TestA"
          given: "x"
          when: "y"
          then: "z"
      paths: ["%s/**"]
    depends-on: []
`, i+1, s, s, s, s, s)
	}
	return b.String()
}

func TestBacklogTaskFollowsLifecycle(t *testing.T) {
	testtool.Require(t, "backlog")
	testtool.Require(t, "milestoned-plan-dag")
	testtool.GitEnv(t)
	work := boardRepo(t, filepath.Join(t.TempDir(), "work"))
	tier := "tier:standard"

	rpir(t, work, "change", "create", alpha)
	expect(t, "create", only(t, work), "Drafting", 0, 0, tier)
	rpir(t, work, "change", "status", alpha, "agreed")
	expect(t, "agreed", only(t, work), "Agreed", 0, 0, tier)
	rpir(t, work, "change", "status", alpha, "planned")
	expect(t, "planned", only(t, work), "Planned", 0, 0, tier)

	write(t, filepath.Join(work, "rpir/changes", alpha, "plan.yaml"), planYAML("one", "two"))
	commitAll(t, work, "plan")
	testtool.Git(t, work, "branch", "rpir/alpha")
	rpir(t, work, "plan", "sync", alpha)
	expect(t, "plan sync", only(t, work), "Planned", 0, 2, tier)

	rpir(t, work, "change", "status", alpha, "implementing")
	expect(t, "implementing", only(t, work), "Implementing", 0, 2, tier)
	for i, m := range []string{"one", "two"} {
		rpir(t, work, "agent", "add", alpha, m, "L"+m, "--role", "implementer")
		rpir(t, work, "agent", "outcome", alpha, "L"+m, "DONE")
		rpir(t, work, "milestone", "done", alpha, m)
		expect(t, "milestone "+m, only(t, work), "Implementing", i+1, 2, tier)
	}
	rpir(t, work, "change", "status", alpha, "in-review")
	expect(t, "in-review", only(t, work), "In review", 2, 2, tier, "waiting:owner")
	rpir(t, work, "change", "status", alpha, "done")
	expect(t, "done", only(t, work), "Done", 2, 2, tier)
}

func TestCancelledIsDoneWithLabel(t *testing.T) {
	testtool.Require(t, "backlog")
	testtool.GitEnv(t)
	work := boardRepo(t, filepath.Join(t.TempDir(), "work"))
	rpir(t, work, "change", "create", alpha)
	rpir(t, work, "change", "status", alpha, "agreed")
	rpir(t, work, "change", "status", alpha, "planned")
	rpir(t, work, "change", "cancel", alpha)
	expect(t, "cancel", only(t, work), "Done", 0, 0, "tier:standard", "cancelled")
}

func TestProjectionFailureNeverFailsState(t *testing.T) {
	stub(t, "exit 1\n")
	dir := stubProject(t, "backlog")
	_, errOut := rpir(t, dir, "change", "status", alpha, "agreed")
	if !strings.Contains(errOut, "rpir: warning: Backlog.md task not updated") {
		t.Fatalf("stderr %q", errOut)
	}
	if stateStatus(t, dir) != "agreed" || !strings.Contains(read(t, filepath.Join(dir, alphaSpec)), "status: agreed") {
		t.Fatal("state or spec did not move to agreed")
	}
}

func TestEpicIsNotProjectedAsATask(t *testing.T) {
	log := stub(t, "[ \"$1\" = --version ] && echo 2.1.1\nexit 0\n")
	dir := stubProject(t, "backlog")
	write(t, filepath.Join(dir, "rpir/changes/epic/spec.md"), strings.Replace(specText("epic", "agreed", "issue: .#m-0\n"), "type: feature", "type: epic", 1))
	rpir(t, dir, "list")
	if b, _ := os.ReadFile(log); strings.Contains(string(b), "task edit m-0") {
		t.Fatalf("epic projected as a task:\n%s", b)
	}
}

func TestOffWithoutTrackerKey(t *testing.T) {
	log := stub(t, "exit 0\n")
	dir := stubProject(t, "none")
	write(t, filepath.Join(dir, "rpir/changes/beta/spec.md"), specText("beta", "draft", ""))
	rpir(t, dir, "change", "create", "beta")
	for _, s := range []string{"agreed", "planned", "implementing", "in-review", "done"} {
		rpir(t, dir, "change", "status", alpha, s)
		rpir(t, dir, "change", "status", "beta", s)
	}
	if _, err := os.Stat(log); err == nil {
		t.Fatalf("backlog was called:\n%s", read(t, log))
	}
}

func TestBacklogTaskOnEpicBoard(t *testing.T) {
	testtool.Require(t, "backlog")
	testtool.GitEnv(t)
	base := t.TempDir()
	first, second := boardRepo(t, filepath.Join(base, "first")), boardRepo(t, filepath.Join(base, "second"))
	write(t, filepath.Join(first, "rpir/changes/2026-12-01-ep/spec.md"), "---\ntitle: Big epic\ntype: epic\nstatus: draft\ntier: standard\nissue:\n---\n")
	commitAll(t, first, "epic")
	write(t, filepath.Join(second, alphaSpec), specText("alpha", "draft", "epic: ../first#2026-12-01-ep\nissue:\n"))
	commitAll(t, second, "change")

	rpir(t, second, "change", "create", alpha)
	got := only(t, first)
	if got.Milestone != "m-0" || got.Status != "Drafting" {
		t.Fatalf("task on the epic board: %+v", got)
	}
	if n := len(tasks(t, second)); n != 0 {
		t.Fatalf("second board has %d tasks", n)
	}
	if v := issueLine(t, filepath.Join(second, alphaSpec)); v != "../first#"+got.ID {
		t.Fatalf("issue %q", v)
	}
	if v := issueLine(t, filepath.Join(first, "rpir/changes/2026-12-01-ep/spec.md")); v != ".#m-0" {
		t.Fatalf("epic issue %q", v)
	}
}

func TestMissingEpicFallsBack(t *testing.T) {
	testtool.Require(t, "backlog")
	testtool.GitEnv(t)
	work := boardRepo(t, filepath.Join(t.TempDir(), "work"))
	write(t, filepath.Join(work, alphaSpec), specText("alpha", "draft", "epic: .#2026-12-01-nope\nissue:\n"))
	rpir(t, work, "change", "create", alpha)
	if got := only(t, work); got.Status != "Drafting" || got.Milestone != "" {
		t.Fatalf("task on the own board: %+v", got)
	}
	_, errOut := rpir(t, work, "show", alpha)
	if !strings.Contains(errOut, "epic .#2026-12-01-nope not found") {
		t.Fatalf("show stderr %q", errOut)
	}
}

func TestCreateWritesIssue(t *testing.T) {
	testtool.Require(t, "backlog")
	testtool.GitEnv(t)
	work := boardRepo(t, filepath.Join(t.TempDir(), "work"))
	rpir(t, work, "change", "create", alpha)
	got := only(t, work)
	if got.Status != "Drafting" {
		t.Fatalf("task %+v", got)
	}
	if v := issueLine(t, filepath.Join(work, alphaSpec)); v != ".#"+got.ID {
		t.Fatalf("issue %q, task %s", v, got.ID)
	}
}

func TestCreateKeepsLinkedBacklogTask(t *testing.T) {
	testtool.Require(t, "backlog")
	testtool.GitEnv(t)
	work := boardRepo(t, filepath.Join(t.TempDir(), "work"))
	cmd := exec.Command("backlog", "task", "create", "Linked", "-s", "Backlog")
	cmd.Dir = work
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	id := only(t, work).ID
	write(t, filepath.Join(work, alphaSpec), specText("alpha", "draft", "issue: .#"+id+"\n"))
	rpir(t, work, "change", "create", alpha)
	if got := only(t, work); got.ID != id {
		t.Fatalf("tasks: %+v", got)
	}
	if v := issueLine(t, filepath.Join(work, alphaSpec)); v != ".#"+id {
		t.Fatalf("issue %q", v)
	}
}

func TestRetriesConcurrentEdit(t *testing.T) {
	script := func(fails int) string {
		count := filepath.Join(t.TempDir(), "count")
		return fmt.Sprintf(`case "$1" in --version) echo 2.1.1; exit 0;; esac
n=$(cat "%s" 2>/dev/null || echo 0)
if [ "$n" -lt %d ]; then echo $((n+1)) > "%s"; echo "Edit failed: TASK-1 is being modified by another process; retry if appropriate." >&2; exit 1; fi
`, count, fails, count)
	}
	log := stub(t, script(2))
	dir := stubProject(t, "backlog")
	_, errOut := rpir(t, dir, "change", "status", alpha, "agreed")
	if errOut != "" {
		t.Fatalf("stderr %q", errOut)
	}
	if !strings.Contains(read(t, log), "task edit TASK-1 -s Drafting") || !strings.Contains(read(t, log), "task edit TASK-1 -s Agreed") {
		t.Fatalf("calls:\n%s", read(t, log))
	}

	stub(t, script(4))
	dir = stubProject(t, "backlog")
	_, errOut = rpir(t, dir, "change", "status", alpha, "agreed")
	if !strings.Contains(errOut, "is being modified by another process") || !strings.Contains(errOut, "warning") {
		t.Fatalf("stderr %q", errOut)
	}
}

func TestOldBacklogWarnsAndSkips(t *testing.T) {
	log := stub(t, "echo 1.50.0\n")
	dir := stubProject(t, "backlog")
	_, errOut := rpir(t, dir, "change", "status", alpha, "agreed")
	if !strings.Contains(errOut, "2.1.1") {
		t.Fatalf("stderr %q", errOut)
	}
	if got := strings.TrimSpace(read(t, log)); got != "--version" {
		t.Fatalf("calls:\n%s", got)
	}
}

func TestUninitialisedBoardWarns(t *testing.T) {
	testtool.Require(t, "backlog")
	testtool.GitEnv(t)
	base := t.TempDir()
	first := gitRepo(t, filepath.Join(base, "first"), "none")
	second := boardRepo(t, filepath.Join(base, "second"))
	write(t, filepath.Join(first, "rpir/changes/2026-12-01-ep/spec.md"), "---\ntitle: Big epic\ntype: epic\nstatus: draft\ntier: standard\nissue:\n---\n")
	commitAll(t, first, "epic")
	write(t, filepath.Join(second, alphaSpec), specText("alpha", "draft", "epic: ../first#2026-12-01-ep\nissue:\n"))

	_, errOut := rpir(t, second, "change", "create", alpha)
	if !strings.Contains(errOut, "has no Backlog.md board") || !strings.Contains(errOut, "first") {
		t.Fatalf("stderr %q", errOut)
	}
	if _, err := os.Stat(filepath.Join(first, "backlog")); err == nil {
		t.Fatal("first has a backlog directory")
	}
	if st := testtool.Git(t, first, "status", "--porcelain"); st != "" {
		t.Fatalf("first is dirty:\n%s", st)
	}
	if n := len(tasks(t, second)); n != 0 {
		t.Fatalf("second board has %d tasks", n)
	}
}

func TestInitWritesNoAgentFiles(t *testing.T) {
	testtool.Require(t, "backlog")
	testtool.GitEnv(t)
	dir := gitRepo(t, filepath.Join(t.TempDir(), "work"), "none")
	rpir(t, dir, "tracker", "init")
	if got := testtool.Git(t, dir, "status", "--porcelain", "-uall"); got != "?? backlog/config.yml" {
		t.Fatalf("untracked files:\n%s", got)
	}
	cfg := read(t, filepath.Join(dir, "backlog/config.yml"))
	for _, want := range []string{
		`statuses: ["Backlog", "Drafting", "Agreed", "Planned", "Implementing", "Blocked", "In review", "Done"]`,
		"check_active_branches: false", "remote_operations: false",
	} {
		if !strings.Contains(cfg, want) {
			t.Fatalf("config lacks %q:\n%s", want, cfg)
		}
	}
	for _, f := range []string{"AGENTS.md", "CLAUDE.md"} {
		if _, err := os.Stat(filepath.Join(dir, f)); err == nil {
			t.Fatalf("%s written", f)
		}
	}
	hooks, _ := os.ReadDir(filepath.Join(dir, ".git/hooks"))
	for _, h := range hooks {
		if !strings.HasSuffix(h.Name(), ".sample") {
			t.Fatalf("hook %s installed", h.Name())
		}
	}
}

func taskFileOf(t *testing.T, board string) string {
	t.Helper()
	m, _ := filepath.Glob(filepath.Join(board, "backlog/tasks/*.md"))
	if len(m) != 1 {
		t.Fatalf("task files: %v", m)
	}
	rel, _ := filepath.Rel(board, m[0])
	return rel
}

// withOrigin gives repo a bare origin it tracks.
func withOrigin(t *testing.T, repo string) string {
	t.Helper()
	bare := filepath.Join(t.TempDir(), "origin.git")
	testtool.Git(t, filepath.Dir(bare), "init", "-q", "--bare", bare)
	testtool.Git(t, repo, "remote", "add", "origin", bare)
	testtool.Git(t, repo, "push", "-q", "-u", "origin", "main")
	return bare
}

// reviewed runs alpha to in-review with milestones one..three, the first n done, and returns the repository.
func reviewed(t *testing.T, work string, n int) {
	t.Helper()
	rpir(t, work, "change", "create", alpha)
	rpir(t, work, "change", "status", alpha, "agreed")
	rpir(t, work, "change", "status", alpha, "planned")
	write(t, filepath.Join(work, "rpir/changes", alpha, "plan.yaml"), planYAML("one", "two", "three"))
	commitAll(t, work, "plan")
	testtool.Git(t, work, "branch", "rpir/alpha")
	rpir(t, work, "plan", "sync", alpha)
	rpir(t, work, "change", "status", alpha, "implementing")
	for _, m := range []string{"one", "two", "three"}[:n] {
		rpir(t, work, "agent", "add", alpha, m, "L"+m, "--role", "implementer")
		rpir(t, work, "agent", "outcome", alpha, "L"+m, "DONE")
		rpir(t, work, "milestone", "done", alpha, m)
	}
}

func TestLinkExistingBacklogTask(t *testing.T) {
	testtool.Require(t, "backlog")
	testtool.GitEnv(t)
	work := boardRepo(t, filepath.Join(t.TempDir(), "work"))
	cmd := exec.Command("backlog", "task", "create", "Linked", "-s", "Backlog")
	cmd.Dir = work
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	id := only(t, work).ID
	write(t, filepath.Join(work, alphaSpec), specText("alpha", "draft", ""))

	rpir(t, work, "tracker", "link", alpha, ".#"+id)
	if v := issueLine(t, filepath.Join(work, alphaSpec)); v != ".#"+id {
		t.Fatalf("issue %q", v)
	}
	rpir(t, work, "change", "create", alpha)
	rpir(t, work, "change", "status", alpha, "agreed")
	if got := only(t, work); got.ID != id || got.Status != "Agreed" {
		t.Fatalf("task %+v", got)
	}
	if _, _, code := testtool.Run(t, work, "tracker", "link", alpha, ".#task-99"); code != 1 {
		t.Fatalf("link to a missing task exited %d", code)
	}
}

func TestTrackerCommitRebasesOntoMovedMain(t *testing.T) {
	testtool.Require(t, "backlog")
	testtool.GitEnv(t)
	work := boardRepo(t, filepath.Join(t.TempDir(), "work"))
	rpir(t, work, "change", "create", alpha)
	write(t, filepath.Join(work, "other.txt"), "one\n")
	commitAll(t, work, "task")
	bare := withOrigin(t, work)

	other := filepath.Join(t.TempDir(), "other")
	testtool.Git(t, filepath.Dir(other), "clone", "-q", bare, other)
	write(t, filepath.Join(other, "moved.txt"), "x\n")
	commitAll(t, other, "moved")
	testtool.Git(t, other, "push", "-q", "origin", "main")
	moved := testtool.Git(t, other, "rev-parse", "HEAD")

	rpir(t, work, "change", "status", alpha, "agreed")
	write(t, filepath.Join(work, "other.txt"), "two\n")
	file := taskFileOf(t, work)
	rpir(t, work, "tracker", "commit", alpha, "task: agreed")

	if got := testtool.Git(t, bare, "rev-parse", "main^"); got != moved {
		t.Fatalf("origin main's parent %s, want %s", got, moved)
	}
	if got := testtool.Git(t, bare, "show", "--name-only", "--format=", "main"); got != file {
		t.Fatalf("pushed commit holds %q, want %q", got, file)
	}
	if got := testtool.Git(t, work, "status", "--porcelain"); !strings.Contains(got, "M other.txt") || strings.Contains(got, "backlog") {
		t.Fatalf("status %q", got)
	}
}

func TestReleaseRestoresTaskFile(t *testing.T) {
	testtool.Require(t, "backlog")
	testtool.Require(t, "milestoned-plan-dag")
	testtool.GitEnv(t)
	work := boardRepo(t, filepath.Join(t.TempDir(), "work"))
	withOrigin(t, work)
	xdg := t.TempDir()
	write(t, filepath.Join(xdg, "kentra-rpir", "config.yaml"), "claimLabel: tester\n")
	t.Setenv("XDG_CONFIG_HOME", xdg)
	rpir(t, work, "change", "create", alpha)
	rpir(t, work, "change", "status", alpha, "agreed")
	rpir(t, work, "change", "status", alpha, "planned")
	write(t, filepath.Join(work, "rpir/changes", alpha, "plan.yaml"), planYAML("one", "two"))
	commitAll(t, work, "plan")
	testtool.Git(t, work, "branch", "rpir/alpha")
	rpir(t, work, "plan", "sync", alpha)
	rpir(t, work, "claim", "take", alpha, "--stage", "implement")
	rpir(t, work, "change", "status", alpha, "implementing")
	rpir(t, work, "agent", "add", alpha, "one", "Lone", "--role", "implementer")
	rpir(t, work, "agent", "outcome", alpha, "Lone", "DONE")
	rpir(t, work, "milestone", "done", alpha, "one")
	file := taskFileOf(t, work)
	if testtool.Git(t, work, "status", "--porcelain") == "" {
		t.Fatal("the task file has no uncommitted progress")
	}

	rpir(t, work, "claim", "release", alpha)
	if got, want := read(t, filepath.Join(work, file)), testtool.Git(t, work, "show", "HEAD:"+file); strings.TrimSpace(got) != want {
		t.Fatalf("task file differs from HEAD:\n%s\n---\n%s", got, want)
	}
	if got := testtool.Git(t, work, "status", "--porcelain"); got != "" {
		t.Fatalf("status %q", got)
	}
}

func TestImportOnlyKeepsChecklist(t *testing.T) {
	testtool.Require(t, "backlog")
	testtool.Require(t, "milestoned-plan-dag")
	testtool.GitEnv(t)
	work := boardRepo(t, filepath.Join(t.TempDir(), "work"))
	bare := withOrigin(t, work)
	reviewed(t, work, 2)
	rpir(t, work, "change", "status", alpha, "in-review")

	clone := filepath.Join(t.TempDir(), "clone")
	testtool.Git(t, filepath.Dir(clone), "clone", "-q", bare, clone)
	rpir(t, clone, "change", "create", alpha)
	expect(t, "import", only(t, clone), "In review", 2, 3, "tier:standard", "waiting:owner")
	rpir(t, clone, "change", "status", alpha, "done")
	expect(t, "done", only(t, clone), "Done", 3, 3, "tier:standard")
}

const (
	epicText = "---\ntitle: Big epic\ntype: epic\nstatus: draft\ntier: standard\nissue:\n---\n"
	betaDir  = "rpir/changes/2026-12-02-beta/"
	epicDir  = "rpir/changes/2026-12-03-ep/"
)

func commitCount(t *testing.T, dir string) int {
	t.Helper()
	var n int
	fmt.Sscan(testtool.Git(t, dir, "rev-list", "--count", "HEAD"), &n)
	return n
}

// deletedTask creates the change's task plus a decoy, deletes the change's task file and commits; it returns the old issue.
func deletedTask(t *testing.T, work, change string) string {
	t.Helper()
	rpir(t, work, "change", "create", change)
	rpir(t, work, "change", "status", change, "agreed")
	rpir(t, work, "change", "status", change, "planned")
	cmd := exec.Command("backlog", "task", "create", "Decoy", "-s", "Backlog")
	cmd.Dir = work
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	commitAll(t, work, "tasks")
	oldRef := issueLine(t, filepath.Join(work, "rpir/changes", change, "spec.md"))
	files, _ := filepath.Glob(filepath.Join(work, "backlog/tasks/task-1 - *.md"))
	if len(files) != 1 {
		t.Fatalf("task-1 files: %v", files)
	}
	testtool.Git(t, work, "rm", "-q", files[0])
	testtool.Git(t, work, "commit", "-q", "-m", "delete task")
	return oldRef
}

func milestoneFiles(t *testing.T, board string) []string {
	t.Helper()
	m, _ := filepath.Glob(filepath.Join(board, "backlog/milestones/m-*.md"))
	return m
}

func TestSyncCreatesAndRecreates(t *testing.T) {
	testtool.Require(t, "backlog")
	testtool.GitEnv(t)
	work := boardRepo(t, filepath.Join(t.TempDir(), "work"))
	const gammaName = "2026-12-04-gamma"
	gammaSpec := "rpir/changes/" + gammaName + "/spec.md"
	oldRef := deletedTask(t, work, gammaName)
	write(t, filepath.Join(work, alphaSpec), specText("alpha", "agreed", "issue:\n"))
	write(t, filepath.Join(work, betaDir, "spec.md"), specText("beta", "done", "issue:\n"))
	write(t, filepath.Join(work, epicDir, "spec.md"), epicText)
	commitAll(t, work, "changes")
	before := commitCount(t, work)

	rpir(t, work, "tracker", "sync")

	if commitCount(t, work) != before+1 {
		t.Fatalf("want one new commit, got %d", commitCount(t, work)-before)
	}
	byID := map[string]task{}
	for _, tk := range tasks(t, work) {
		byID[strings.ToLower(tk.ID)] = tk
	}
	alphaID := strings.TrimPrefix(issueLine(t, filepath.Join(work, alphaSpec)), ".#")
	gammaRef := issueLine(t, filepath.Join(work, gammaSpec))
	gammaID := strings.TrimPrefix(gammaRef, ".#")
	if len(byID) != 3 || byID[strings.ToLower(alphaID)].Status != "Agreed" || byID[strings.ToLower(gammaID)].Status != "Planned" {
		t.Fatalf("tasks %+v; alpha %q gamma %q", byID, alphaID, gammaID)
	}
	if gammaRef == oldRef {
		t.Fatalf("gamma kept its old issue %s", oldRef)
	}
	if v := issueLine(t, filepath.Join(work, betaDir, "spec.md")); v != "" {
		t.Fatalf("done change got issue %q", v)
	}
	ms := milestoneFiles(t, work)
	if epic := issueLine(t, filepath.Join(work, epicDir, "spec.md")); len(ms) != 1 || !strings.HasPrefix(filepath.Base(ms[0]), strings.TrimPrefix(epic, ".#")+" - ") {
		t.Fatalf("epic issue %q, milestones %v", epic, ms)
	}
	want := []string{alphaSpec, gammaSpec, epicDir + "spec.md"}
	for _, f := range append([]string{ms[0]}, taskPaths(t, work, alphaID, gammaID)...) {
		rel, _ := filepath.Rel(work, f)
		want = append(want, rel)
	}
	slices.Sort(want)
	if got := strings.Split(testtool.Git(t, work, "show", "--name-only", "--format=", "HEAD"), "\n"); !slices.Equal(got, want) {
		t.Fatalf("commit holds %v, want %v", got, want)
	}
}

func taskPaths(t *testing.T, board string, ids ...string) []string {
	t.Helper()
	var out []string
	for _, id := range ids {
		f, _ := filepath.Glob(filepath.Join(board, "backlog/tasks", strings.ToLower(id)+" - *.md"))
		if len(f) != 1 {
			t.Fatalf("task file of %s: %v", id, f)
		}
		out = append(out, f[0])
	}
	return out
}

func TestSyncProjectsInReviewChange(t *testing.T) {
	testtool.Require(t, "backlog")
	testtool.Require(t, "milestoned-plan-dag")
	testtool.GitEnv(t)
	work := boardRepo(t, filepath.Join(t.TempDir(), "work"))
	reviewed(t, work, 2)
	rpir(t, work, "change", "status", alpha, "in-review")
	testtool.Git(t, work, "rm", "-q", strings.TrimSpace(taskPaths(t, work, strings.TrimPrefix(issueLine(t, filepath.Join(work, alphaSpec)), ".#"))[0]))
	testtool.Git(t, work, "commit", "-q", "-m", "drop task")

	rpir(t, work, "tracker", "sync")

	expect(t, "sync", only(t, work), "In review", 2, 3, "tier:standard", "waiting:owner")
}

func TestBlockedColumn(t *testing.T) {
	testtool.Require(t, "backlog")
	testtool.Require(t, "milestoned-plan-dag")
	testtool.GitEnv(t)
	work := boardRepo(t, filepath.Join(t.TempDir(), "work"))
	if cfg := read(t, filepath.Join(work, "backlog/config.yml")); !strings.Contains(cfg, `"Implementing", "Blocked", "In review"`) {
		t.Fatalf("board statuses:\n%s", cfg)
	}
	reviewed(t, work, 1)
	rpir(t, work, "agent", "add", alpha, "two", "Ltwo", "--role", "implementer")
	rpir(t, work, "agent", "outcome", alpha, "Ltwo", "BLOCKED")
	rpir(t, work, "change", "status", alpha, "blocked")

	rpir(t, work, "tracker", "sync")

	expect(t, "sync", only(t, work), "Blocked", 1, 3, "tier:standard", "waiting:owner")
}

func TestSyncRecreatesOnBranch(t *testing.T) {
	testtool.Require(t, "backlog")
	testtool.GitEnv(t)
	work := boardRepo(t, filepath.Join(t.TempDir(), "work"))
	oldRef := deletedTask(t, work, alpha)
	testtool.Git(t, work, "branch", "rpir/alpha")
	rpir(t, work, "change", "status", alpha, "implementing")
	mainSpec := read(t, filepath.Join(work, alphaSpec))
	if _, err := os.Stat(filepath.Join(work, ".worktrees/alpha", alphaSpec)); err != nil {
		t.Fatal(err)
	}

	rpir(t, work, "tracker", "sync")

	newRef := issueLine(t, filepath.Join(work, ".worktrees/alpha", alphaSpec))
	if newRef == oldRef || len(tasks(t, work)) != 2 {
		t.Fatalf("issue %q (old %q), tasks %+v", newRef, oldRef, tasks(t, work))
	}
	taskPaths(t, work, strings.TrimPrefix(newRef, ".#"))
	if got := testtool.Git(t, work, "show", "rpir/alpha:"+alphaSpec); !strings.Contains(got, "issue: "+newRef) {
		t.Fatalf("branch spec lacks %s:\n%s", newRef, got)
	}
	if read(t, filepath.Join(work, alphaSpec)) != mainSpec {
		t.Fatal("main's spec changed")
	}
}

func TestSyncTwiceChangesNothing(t *testing.T) {
	testtool.Require(t, "backlog")
	testtool.GitEnv(t)
	work := boardRepo(t, filepath.Join(t.TempDir(), "work"))
	write(t, filepath.Join(work, alphaSpec), specText("alpha", "draft", "issue:\n"))
	write(t, filepath.Join(work, betaDir, "spec.md"), specText("beta", "agreed", "issue:\n"))
	write(t, filepath.Join(work, epicDir, "spec.md"), epicText)
	commitAll(t, work, "changes")
	rpir(t, work, "tracker", "sync")
	head := testtool.Git(t, work, "rev-parse", "HEAD")
	epic := read(t, filepath.Join(work, epicDir, "spec.md"))

	rpir(t, work, "tracker", "sync")

	if len(milestoneFiles(t, work)) != 1 || len(tasks(t, work)) != 2 {
		t.Fatalf("milestones %v, tasks %+v", milestoneFiles(t, work), tasks(t, work))
	}
	if read(t, filepath.Join(work, epicDir, "spec.md")) != epic {
		t.Fatal("epic spec changed")
	}
	if got := testtool.Git(t, work, "status", "--porcelain"); got != "" {
		t.Fatalf("status %q", got)
	}
	if testtool.Git(t, work, "rev-parse", "HEAD") != head {
		t.Fatal("HEAD moved")
	}
}

func TestSyncNeverRewritesExisting(t *testing.T) {
	testtool.Require(t, "backlog")
	testtool.Require(t, "milestoned-plan-dag")
	testtool.GitEnv(t)
	work := boardRepo(t, filepath.Join(t.TempDir(), "work"))
	bare := withOrigin(t, work)
	rpir(t, work, "change", "create", alpha)
	rpir(t, work, "change", "status", alpha, "agreed")
	rpir(t, work, "change", "status", alpha, "planned")
	write(t, filepath.Join(work, "rpir/changes", alpha, "plan.yaml"), planYAML("one", "two"))
	commitAll(t, work, "plan")
	testtool.Git(t, work, "branch", "rpir/alpha")
	rpir(t, work, "plan", "sync", alpha)
	write(t, filepath.Join(work, alphaSpec), strings.Replace(read(t, filepath.Join(work, alphaSpec)), "status: planned", "status: implementing", 1))
	commitAll(t, work, "implementing")
	testtool.Git(t, work, "push", "-q", "origin", "main")
	clone := filepath.Join(t.TempDir(), "clone")
	testtool.Git(t, filepath.Dir(clone), "clone", "-q", bare, clone)
	file := taskFileOf(t, clone)
	before, head := read(t, filepath.Join(clone, file)), testtool.Git(t, clone, "rev-parse", "HEAD")
	if !strings.Contains(before, "Planned") {
		t.Fatalf("task is not Planned:\n%s", before)
	}

	rpir(t, clone, "tracker", "sync")

	if read(t, filepath.Join(clone, file)) != before || testtool.Git(t, clone, "rev-parse", "HEAD") != head {
		t.Fatal("sync rewrote the task or committed")
	}
}

func TestSyncRefusesWhenBehind(t *testing.T) {
	testtool.Require(t, "backlog")
	testtool.GitEnv(t)
	work := boardRepo(t, filepath.Join(t.TempDir(), "work"))
	bare := withOrigin(t, work)
	clone := filepath.Join(t.TempDir(), "clone")
	testtool.Git(t, filepath.Dir(clone), "clone", "-q", bare, clone)
	write(t, filepath.Join(work, "moved.txt"), "x\n")
	commitAll(t, work, "moved")
	testtool.Git(t, work, "push", "-q", "origin", "main")
	write(t, filepath.Join(clone, alphaSpec), specText("alpha", "agreed", "issue: .#task-9\n"))
	write(t, filepath.Join(clone, epicDir, "spec.md"), epicText)
	alphaText := read(t, filepath.Join(clone, alphaSpec))
	head := testtool.Git(t, clone, "rev-parse", "HEAD")

	_, errOut := rpir(t, clone, "tracker", "sync")

	if !strings.Contains(errOut, "is behind its upstream") {
		t.Fatalf("stderr %q", errOut)
	}
	if len(tasks(t, clone)) != 0 || len(milestoneFiles(t, clone)) != 0 {
		t.Fatal("sync created a task or milestone")
	}
	if read(t, filepath.Join(clone, alphaSpec)) != alphaText || read(t, filepath.Join(clone, epicDir, "spec.md")) != epicText {
		t.Fatal("sync edited an issue")
	}
	if testtool.Git(t, clone, "rev-parse", "HEAD") != head {
		t.Fatal("sync committed")
	}
}

func TestAssigneeFromClaim(t *testing.T) {
	testtool.Require(t, "backlog")
	testtool.GitEnv(t)
	xdg := t.TempDir()
	write(t, filepath.Join(xdg, "kentra-rpir", "config.yaml"), "claimLabel: factory-1\n")
	t.Setenv("XDG_CONFIG_HOME", xdg)
	a := boardRepo(t, filepath.Join(t.TempDir(), "a"))
	bare := withOrigin(t, a)
	rpir(t, a, "change", "create", alpha)
	rpir(t, a, "change", "status", alpha, "agreed")
	rpir(t, a, "change", "status", alpha, "planned")
	commitAll(t, a, "planned")
	testtool.Git(t, a, "push", "-q", "origin", "main")
	testtool.Git(t, a, "branch", "rpir/alpha")
	b := filepath.Join(t.TempDir(), "b")
	testtool.Git(t, filepath.Dir(b), "clone", "-q", bare, b)
	file := taskFileOf(t, a)

	rpir(t, a, "claim", "take", alpha, "--stage", "implement")
	rpir(t, a, "change", "status", alpha, "implementing")
	committed := testtool.Git(t, a, "show", "HEAD:"+file)
	if !strings.Contains(committed, "factory-1") {
		t.Fatalf("committed task lacks the assignee:\n%s", committed)
	}
	testtool.Git(t, b, "pull", "-q")
	pulled, head := read(t, filepath.Join(b, file)), testtool.Git(t, b, "rev-parse", "HEAD")
	if !strings.Contains(pulled, "factory-1") {
		t.Fatalf("pulled task lacks the assignee:\n%s", pulled)
	}

	rpir(t, b, "tracker", "sync")
	if read(t, filepath.Join(b, file)) != pulled || testtool.Git(t, b, "rev-parse", "HEAD") != head {
		t.Fatal("sync touched the claimed task")
	}
	rpir(t, a, "claim", "release", alpha)
	if got := read(t, filepath.Join(a, file)); strings.TrimSpace(got) != committed {
		t.Fatalf("task after release differs from the commit:\n%s\n---\n%s", got, committed)
	}
}

func TestTrackerCommitPushesToEmptyOrigin(t *testing.T) {
	testtool.Require(t, "backlog")
	testtool.GitEnv(t)
	work := boardRepo(t, filepath.Join(t.TempDir(), "work"))
	rpir(t, work, "change", "create", alpha)
	commitAll(t, work, "task")
	bare := filepath.Join(t.TempDir(), "origin.git")
	testtool.Git(t, filepath.Dir(bare), "init", "-q", "--bare", bare)
	testtool.Git(t, work, "remote", "add", "origin", bare)
	file := taskFileOf(t, work)

	rpir(t, work, "change", "status", alpha, "agreed")
	_, errOut := rpir(t, work, "tracker", "commit", alpha, "task: agreed")

	if strings.Contains(errOut, "stays local") {
		t.Fatalf("stderr %q", errOut)
	}
	if got := testtool.Git(t, bare, "show", "--name-only", "--format=", "main"); got != file {
		t.Fatalf("pushed commit holds %q, want %q", got, file)
	}
}

func TestSyncSkipsBranchesWhenClaimsUnreadable(t *testing.T) {
	testtool.Require(t, "backlog")
	testtool.GitEnv(t)
	work := boardRepo(t, filepath.Join(t.TempDir(), "work"))
	write(t, filepath.Join(work, alphaSpec), specText("alpha", "draft", "issue:\n"))
	write(t, filepath.Join(work, betaDir, "spec.md"), specText("beta", "draft", "issue:\n"))
	commitAll(t, work, "changes")
	testtool.Git(t, work, "branch", "rpir/alpha")
	withOrigin(t, work)
	testtool.Git(t, work, "remote", "set-url", "origin", filepath.Join(t.TempDir(), "gone.git"))

	_, errOut := rpir(t, work, "tracker", "sync")

	if !strings.Contains(errOut, "cannot read claims on") {
		t.Fatalf("stderr %q", errOut)
	}
	if len(tasks(t, work)) != 1 || issueLine(t, filepath.Join(work, betaDir, "spec.md")) == "" || issueLine(t, filepath.Join(work, alphaSpec)) != "" {
		t.Fatalf("tasks %+v, alpha issue %q, beta issue %q", tasks(t, work), issueLine(t, filepath.Join(work, alphaSpec)), issueLine(t, filepath.Join(work, betaDir, "spec.md")))
	}
}

func TestIntegrationWorktreeOutsideWorktreesDir(t *testing.T) {
	testtool.Require(t, "backlog")
	testtool.GitEnv(t)
	work := boardRepo(t, filepath.Join(t.TempDir(), "work"))
	rpir(t, work, "change", "create", alpha)
	cmd := exec.Command("backlog", "task", "create", "Linked", "-s", "Backlog")
	cmd.Dir = work
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	commitAll(t, work, "tasks")
	testtool.Git(t, work, "branch", "rpir/alpha")
	elsewhere := filepath.Join(t.TempDir(), "elsewhere")
	testtool.Git(t, work, "worktree", "add", "-q", elsewhere, "rpir/alpha")
	mainIssue := issueLine(t, filepath.Join(work, alphaSpec))

	rpir(t, work, "tracker", "link", alpha, ".#TASK-2")

	if v := issueLine(t, filepath.Join(elsewhere, alphaSpec)); v != ".#TASK-2" {
		t.Fatalf("worktree issue %q", v)
	}
	if v := issueLine(t, filepath.Join(work, alphaSpec)); v != mainIssue {
		t.Fatalf("main issue %q, was %q", v, mainIssue)
	}
	rpir(t, work, "change", "status", alpha, "agreed")
	for _, tk := range tasks(t, work) {
		if want := map[string]string{"TASK-1": "Drafting", "TASK-2": "Agreed"}[tk.ID]; tk.Status != want {
			t.Fatalf("task %+v, want %s", tk, want)
		}
	}
}

func TestCreateKeepsIssueFromWorktree(t *testing.T) {
	testtool.Require(t, "backlog")
	testtool.GitEnv(t)
	work := boardRepo(t, filepath.Join(t.TempDir(), "work"))
	cmd := exec.Command("backlog", "task", "create", "Linked", "-s", "Backlog")
	cmd.Dir = work
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	id := only(t, work).ID
	write(t, filepath.Join(work, alphaSpec), specText("alpha", "draft", ""))
	commitAll(t, work, "alpha")
	testtool.Git(t, work, "branch", "rpir/alpha")
	wt := filepath.Join(t.TempDir(), "wt")
	testtool.Git(t, work, "worktree", "add", "-q", wt, "rpir/alpha")
	write(t, filepath.Join(wt, alphaSpec), specText("alpha", "draft", "issue: .#"+id+"\n"))

	rpir(t, work, "change", "create", alpha)

	if got := only(t, work); got.ID != id {
		t.Fatalf("tasks: %+v", got)
	}
	if v := issueLine(t, filepath.Join(wt, alphaSpec)); v != ".#"+id {
		t.Fatalf("worktree issue %q", v)
	}
	if v := issueLine(t, filepath.Join(work, alphaSpec)); v != "" {
		t.Fatalf("main issue %q", v)
	}
}

const siblingEpic = "rpir/changes/2026-12-01-ep/spec.md"

// siblingLayout makes two committed board repositories: an epic with the given issue in the first, an agreed change naming it in the second.
func siblingLayout(t *testing.T, epicIssue string) (first, second string) {
	t.Helper()
	base := t.TempDir()
	first, second = boardRepo(t, filepath.Join(base, "first")), boardRepo(t, filepath.Join(base, "second"))
	write(t, filepath.Join(first, siblingEpic), "---\ntitle: Big epic\ntype: epic\nstatus: draft\ntier: standard\nissue:"+epicIssue+"\n---\n")
	commitAll(t, first, "epic")
	write(t, filepath.Join(second, alphaSpec), specText("alpha", "agreed", "epic: ../first#2026-12-01-ep\nissue:\n"))
	commitAll(t, second, "change")
	return first, second
}

// wantEpicCommit asserts the first repository gained one commit holding the task, a milestone and the epic spec, and is clean.
func wantEpicCommit(t *testing.T, first string, before int) (taskID, milestone string) {
	t.Helper()
	if n := commitCount(t, first) - before; n != 1 {
		t.Fatalf("first repository has %d new commits, want 1", n)
	}
	got := only(t, first)
	ms := milestoneFiles(t, first)
	epicIssue := issueLine(t, filepath.Join(first, siblingEpic))
	if len(ms) != 1 || !strings.HasPrefix(filepath.Base(ms[0]), strings.TrimPrefix(epicIssue, ".#")+" - ") || !strings.HasPrefix(epicIssue, ".#m-") {
		t.Fatalf("epic issue %q, milestones %v", epicIssue, ms)
	}
	want := []string{siblingEpic}
	for _, f := range append([]string{ms[0]}, taskPaths(t, first, got.ID)...) {
		rel, _ := filepath.Rel(first, f)
		want = append(want, rel)
	}
	slices.Sort(want)
	if files := strings.Split(testtool.Git(t, first, "show", "--name-only", "--format=", "HEAD"), "\n"); !slices.Equal(files, want) {
		t.Fatalf("commit holds %v, want %v", files, want)
	}
	if shown := testtool.Git(t, first, "show", "HEAD:"+siblingEpic); !strings.Contains(shown, "issue: "+epicIssue) {
		t.Fatalf("epic spec on the commit: %s", shown)
	}
	if st := testtool.Git(t, first, "status", "--porcelain"); st != "" {
		t.Fatalf("first not clean: %s", st)
	}
	return got.ID, epicIssue
}

func TestSyncCommitsSiblingEpicMilestone(t *testing.T) {
	testtool.Require(t, "backlog")
	testtool.GitEnv(t)
	for name, issue := range map[string]string{"empty issue": "", "deleted milestone": " .#m-7"} {
		t.Run(name, func(t *testing.T) {
			first, second := siblingLayout(t, issue)
			before, beforeSecond := commitCount(t, first), commitCount(t, second)

			rpir(t, second, "tracker", "sync")

			id, _ := wantEpicCommit(t, first, before)
			if n := commitCount(t, second) - beforeSecond; n != 1 {
				t.Fatalf("second repository has %d new commits, want 1", n)
			}
			if v := issueLine(t, filepath.Join(second, alphaSpec)); v != "../first#"+id {
				t.Fatalf("change issue %q, task %s", v, id)
			}
			if files := testtool.Git(t, second, "show", "--name-only", "--format=", "HEAD"); files != alphaSpec {
				t.Fatalf("second commit holds %q", files)
			}
			if st := testtool.Git(t, second, "status", "--porcelain"); st != "" {
				t.Fatalf("second not clean: %s", st)
			}
		})
	}
}

func TestTrackerCommitCarriesNewEpicMilestone(t *testing.T) {
	testtool.Require(t, "backlog")
	testtool.GitEnv(t)
	first, second := siblingLayout(t, "")
	before := commitCount(t, first)

	rpir(t, second, "change", "create", alpha)
	rpir(t, second, "tracker", "commit", "rpir/changes/"+alpha, "plan: x")

	wantEpicCommit(t, first, before)
}

func TestEpicFolderOutsideChangesIsRejected(t *testing.T) {
	testtool.Require(t, "backlog")
	testtool.GitEnv(t)
	for _, folder := range []string{"../../x", "/"} {
		base := t.TempDir()
		first, second := boardRepo(t, filepath.Join(base, "first")), boardRepo(t, filepath.Join(base, "second"))
		write(t, filepath.Join(first, "x/spec.md"), "---\ntitle: Not an epic folder\ntype: epic\nstatus: draft\ntier: standard\nissue:\n---\n")
		commitAll(t, first, "stray spec")
		write(t, filepath.Join(second, alphaSpec), specText("alpha", "draft", "epic: ../first#"+folder+"\nissue:\n"))
		commitAll(t, second, "change")

		rpir(t, second, "change", "create", alpha)
		if n := len(tasks(t, first)); n != 0 {
			t.Fatalf("folder %q: the other repository's board got %d tasks", folder, n)
		}
		if got := only(t, second); got.Milestone != "" {
			t.Fatalf("folder %q: task %+v", folder, got)
		}
	}
}

func TestImportedDoneMatchesLowercaseIssue(t *testing.T) {
	testtool.Require(t, "backlog")
	testtool.Require(t, "milestoned-plan-dag")
	testtool.GitEnv(t)
	work := boardRepo(t, filepath.Join(t.TempDir(), "work"))
	bare := withOrigin(t, work)
	reviewed(t, work, 2)
	rpir(t, work, "change", "status", alpha, "in-review")

	clone := filepath.Join(t.TempDir(), "clone")
	testtool.Git(t, filepath.Dir(clone), "clone", "-q", bare, clone)
	wt := filepath.Join(clone, ".worktrees", "alpha")
	testtool.Git(t, clone, "worktree", "add", "-q", "-b", "rpir/alpha", wt, "origin/rpir/alpha")
	spec := filepath.Join(wt, alphaSpec)
	write(t, spec, strings.Replace(read(t, spec), "TASK-1", "task-1", 1))
	rpir(t, clone, "change", "create", alpha)
	rpir(t, clone, "change", "status", alpha, "done")
	expect(t, "done", only(t, clone), "Done", 3, 3, "tier:standard")
}

func TestNewerMajorBacklogWarnsAndSkips(t *testing.T) {
	log := stub(t, "echo 3.0.0\n")
	dir := stubProject(t, "backlog")
	_, errOut := rpir(t, dir, "change", "status", alpha, "agreed")
	if !strings.Contains(errOut, "backlog 3.0.0 is newer") {
		t.Fatalf("stderr %q", errOut)
	}
	if got := strings.TrimSpace(read(t, log)); got != "--version" {
		t.Fatalf("calls:\n%s", got)
	}
}

func TestClaimTakesOverAManualAssignee(t *testing.T) {
	testtool.GitEnv(t)
	work := boardRepo(t, t.TempDir())
	rpir(t, work, "change", "create", alpha)
	cmd := exec.Command("backlog", "task", "edit", only(t, work).ID, "-a", "someone")
	cmd.Dir = work
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	if _, errOut := rpir(t, work, "change", "status", alpha, "agreed"); errOut != "" {
		t.Fatalf("stderr %q", errOut)
	}
	if got := only(t, work); got.Status != "Agreed" || strings.Contains(read(t, filepath.Join(work, taskFileOf(t, work))), "someone") {
		t.Fatalf("task %+v still has the manual assignee", got)
	}
}
