package hook

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/kentra-io/kentra-rpir/cli/internal/events"
	"github.com/kentra-io/kentra-rpir/cli/internal/state"
	"github.com/kentra-io/kentra-rpir/cli/internal/testtool"
)

const change = "2026-12-01-foo"

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func mustRun(t *testing.T, dir string, args ...string) string {
	t.Helper()
	out, errOut, code := testtool.Run(t, dir, args...)
	if code != 0 {
		t.Fatalf("rpir %v: exit %d: %s", args, code, errOut)
	}
	return out
}

func newGit(t *testing.T) string {
	t.Helper()
	testtool.GitEnv(t)
	testtool.Require(t, "git")
	work := filepath.Join(t.TempDir(), "work")
	testtool.Git(t, filepath.Dir(work), "init", "-q", work)
	writeFile(t, filepath.Join(work, ".gitignore"), "rpir/**/.local/\n.worktrees/\n")
	writeFile(t, filepath.Join(work, "other.txt"), "one\n")
	testtool.Git(t, work, "add", "-A")
	testtool.Git(t, work, "commit", "-m", "init")
	return work
}

// plannedProject makes a repo with a planned change and one synced milestone, alpha.
func plannedProject(t *testing.T) string {
	t.Helper()
	testtool.Require(t, "milestoned-plan-dag")
	work := newGit(t)
	writeFile(t, filepath.Join(work, "rpir/changes", change, "spec.md"),
		"---\ntitle: foo\ntype: feature\nstatus: planned\ntier: standard\n---\n\nBody.\n")
	writeFile(t, filepath.Join(work, "rpir/changes", change, "plan.yaml"), `schemaVersion: 0.5.0
description: |
  An invented tool.
milestones:
  - number: 1
    slug: alpha
    goal: Goal
    description: |
      Why: alpha.
    deliverables: |
      alpha.go
    contract:
      check: "go test ./..."
      criteria:
        - name: "a_test.go::TestA"
          given: "x"
          when: "y"
          then: "z"
      paths: ["alpha/**"]
    depends-on: []
`)
	testtool.Git(t, work, "add", "-A")
	testtool.Git(t, work, "commit", "-m", "change")
	mustRun(t, work, "plan", "sync", change)
	return work
}

func localDir(work string) string { return filepath.Join(work, "rpir/changes", change, ".local") }
func pendingFile(work string) string {
	return filepath.Join(work, "rpir/.local/pending-agent-events.jsonl")
}

// hookRun runs the built binary with stdin and reports stdout, exit code and elapsed time.
func hookRun(t *testing.T, dir, stdin string, args ...string) (string, int, time.Duration) {
	t.Helper()
	cmd := exec.Command(testtool.Rpir(t), append([]string{"hook"}, args...)...)
	cmd.Dir = dir
	cmd.Stdin = strings.NewReader(stdin)
	var o bytes.Buffer
	cmd.Stdout = &o
	start := time.Now()
	err := cmd.Run()
	el := time.Since(start)
	code := 0
	if ee, ok := err.(*exec.ExitError); ok {
		code = ee.ExitCode()
	} else if err != nil {
		t.Fatal(err)
	}
	return o.String(), code, el
}

func in(work, id string, extra ...string) string {
	b, _ := json.Marshal(work)
	s := fmt.Sprintf(`{"agent_id":%q,"cwd":%s`, id, b)
	for _, e := range extra {
		s += "," + e
	}
	return s + "}"
}

// snapshot lists every file outside .git with its size and mtime.
func snapshot(t *testing.T, work string) string {
	t.Helper()
	var out []string
	filepath.Walk(work, func(p string, info os.FileInfo, err error) error {
		if err == nil && info.Name() == ".git" {
			return filepath.SkipDir
		}
		if err == nil && !info.IsDir() {
			b, _ := os.ReadFile(p)
			out = append(out, p+"|"+string(b))
		}
		return nil
	})
	sort.Strings(out)
	return strings.Join(out, "\n")
}

func readLog(t *testing.T, work string) []events.Event {
	t.Helper()
	evs, err := events.Read(localDir(work))
	if err != nil {
		t.Fatal(err)
	}
	return evs
}

func TestHookBeforeLink(t *testing.T) {
	work := plannedProject(t)
	hookRun(t, work, in(work, "L"), "subagent-start")
	pend, _ := os.ReadFile(pendingFile(work))
	if !strings.Contains(string(pend), `"id":"L"`) {
		t.Fatalf("pending: %q", pend)
	}
	var at string
	var m map[string]any
	json.Unmarshal(bytes.Split(pend, []byte("\n"))[0], &m)
	at, _ = m["at"].(string)

	mustRun(t, work, "agent", "add", change, "alpha", "L", "--role", "implementer")
	evs := readLog(t, work)
	n := len(evs)
	if evs[n-2].Name != "agent-added" || evs[n-1].Name != "agent-started" || evs[n-1].Fields["id"] != "L" {
		t.Fatalf("tail: %+v", evs[n-2:])
	}
	if got := evs[n-1].At.Format(time.RFC3339Nano); got != at {
		t.Fatalf("at %s, want %s", got, at)
	}
	if _, err := os.Stat(pendingFile(work)); err == nil {
		t.Fatal("pending file remains")
	}
}

func TestAgentAddRefusalKeepsPending(t *testing.T) {
	work := plannedProject(t)
	mustRun(t, work, "agent", "add", change, "alpha", "L", "--role", "implementer")
	hookRun(t, work, in(work, "V"), "subagent-start")
	before := snapshot(t, work)
	if _, _, code := testtool.Run(t, work, "agent", "add", change, "alpha", "V", "--role", "boss"); code == 0 {
		t.Fatal("want refusal")
	}
	if snapshot(t, work) != before {
		t.Fatal("files changed")
	}
}

func TestHookIsSilentAndFast(t *testing.T) {
	work := plannedProject(t)
	mustRun(t, work, "agent", "add", change, "alpha", "L", "--role", "implementer")
	before := snapshot(t, work)
	for _, kind := range []string{"subagent-start", "subagent-stop", "post-tool-use"} {
		inputs := []string{"", fmt.Sprintf(`{"cwd":%q}`, work), "{not json"}
		if kind == "post-tool-use" {
			inputs = append(inputs, in(work, "unlinked", `"tool_name":"Bash"`))
		}
		for _, input := range inputs {
			out, code, el := hookRun(t, work, input, kind)
			if code != 0 || out != "" || el > 200*time.Millisecond {
				t.Fatalf("%s %q: exit %d, out %q, %v", kind, input, code, out, el)
			}
			if snapshot(t, work) != before {
				t.Fatalf("%s %q changed files", kind, input)
			}
		}
	}
	if _, code, _ := hookRun(t, work, in(work, "L"), "bogus"); code != 0 {
		t.Fatal("unknown kind")
	}
}

func TestPostToolUseWritesActivity(t *testing.T) {
	work := plannedProject(t)
	mustRun(t, work, "agent", "add", change, "alpha", "L", "--role", "implementer")
	log, _ := os.ReadFile(filepath.Join(localDir(work), "events.jsonl"))
	hookRun(t, work, in(work, "L", `"tool_name":"Bash"`, `"tool_input":{"command":"ls -la\nsecond"}`), "post-tool-use")
	var doc struct {
		Agents map[string]struct{ Tool, Summary, At string }
	}
	data, err := os.ReadFile(filepath.Join(localDir(work), "activity.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatal(err)
	}
	a := doc.Agents["L"]
	if _, err := time.Parse(time.RFC3339Nano, a.At); err != nil || a.Tool != "Bash" || a.Summary != "ls -la" {
		t.Fatalf("entry %+v", a)
	}
	if after, _ := os.ReadFile(filepath.Join(localDir(work), "events.jsonl")); !bytes.Equal(log, after) {
		t.Fatal("log changed")
	}
}

func TestHookOutsideRpirProjectWritesNothing(t *testing.T) {
	work := newGit(t)
	before := snapshot(t, work)
	for _, kind := range []string{"subagent-start", "subagent-stop", "post-tool-use"} {
		hookRun(t, work, in(work, "L", `"tool_name":"Bash"`), kind)
	}
	if snapshot(t, work) != before {
		t.Fatal("files changed")
	}
}

func TestResumeIsANewRound(t *testing.T) {
	work := plannedProject(t)
	mustRun(t, work, "agent", "add", change, "alpha", "L", "--role", "implementer")
	for i := 0; i < 3; i++ {
		hookRun(t, work, in(work, "L"), "subagent-start")
		hookRun(t, work, in(work, "L"), "subagent-stop")
	}
	var s state.State
	if err := json.Unmarshal([]byte(mustRun(t, work, "show", change, "--json")), &s); err != nil {
		t.Fatal(err)
	}
	a := s.Agents["L"]
	if a.Rounds != 3 || a.StoppedAt < a.StartedAt || s.Milestones["alpha"].Status != "implementing" {
		t.Fatalf("agent %+v, milestone %s", a, s.Milestones["alpha"].Status)
	}
}

func TestStopWithoutStartIgnored(t *testing.T) {
	work := plannedProject(t)
	mustRun(t, work, "agent", "add", change, "alpha", "L", "--role", "implementer")
	hookRun(t, work, in(work, "L"), "subagent-stop")
	hookRun(t, work, in(work, "U"), "subagent-stop")
	if _, err := os.Stat(pendingFile(work)); err == nil {
		t.Fatal("pending file created")
	}
	for _, e := range readLog(t, work) {
		if e.Name == "agent-stopped" {
			t.Fatal("stop appended")
		}
	}
}

func TestLinkDropsStaleLines(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(pendingDir(root), 0o755); err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	line := func(at time.Time, id string) string {
		return fmt.Sprintf(`{"v":1,"at":%q,"event":"agent-started","id":%q}`+"\n", at.Format(time.RFC3339Nano), id)
	}
	old := line(now.Add(-25*time.Hour), "A")
	writeFile(t, pendingPath(root), old+line(now.Add(-time.Hour), "A")+line(now, "B"))
	err := Link(root, "A", func(p []events.Event) error {
		if len(p) != 1 {
			t.Fatalf("pending %+v", p)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(pendingPath(root))
	if strings.Count(string(data), "\n") != 1 || !strings.Contains(string(data), `"id":"B"`) {
		t.Fatalf("file %q", data)
	}
}
