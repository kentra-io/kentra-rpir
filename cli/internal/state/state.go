// Package state derives and stores a change's state.json from its event log.
package state

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"syscall"
	"time"

	"github.com/kentra-io/kentra-rpir/cli/internal/events"
)

const Schema = 1

type Repo struct {
	Integration string `json:"integration"`
	Branch      string `json:"branch"`
	Base        string `json:"base"`
	Head        string `json:"head"`
}

type Ms struct {
	Implementing int64 `json:"implementing"`
	Verifying    int64 `json:"verifying"`
	Fixing       int64 `json:"fixing"`
}

type Milestone struct {
	Number          int      `json:"number"`
	Goal            string   `json:"goal"`
	Repo            string   `json:"repo"`
	DependsOn       []string `json:"dependsOn"`
	Status          string   `json:"status"`
	Worktree        string   `json:"worktree"`
	Branch          string   `json:"branch"`
	Base            string   `json:"base"`
	LeadRounds      int      `json:"leadRounds"`
	VerifyRounds    int      `json:"verifyRounds"`
	Ms              Ms       `json:"ms"`
	StartedAt       string   `json:"startedAt"`
	DoneAt          string   `json:"doneAt"`
	BlockedReason   string   `json:"blockedReason"`
	Manual          bool     `json:"manual"`
	ContractChanged bool     `json:"contractChanged"`
	Agents          []string `json:"agents"`

	Content  string `json:"-"`
	Contract string `json:"-"`
	Started  bool   `json:"-"`
}

type Agent struct {
	Milestone string `json:"milestone"`
	Role      string `json:"role"`
	Rounds    int    `json:"rounds"`
	StartedAt string `json:"startedAt"`
	StoppedAt string `json:"stoppedAt"`
	Outcome   string `json:"outcome"`
}

type Dropped struct {
	Slug     string `json:"slug"`
	Lead     string `json:"lead"`
	Worktree string `json:"worktree"`
	Branch   string `json:"branch"`
}

type Claim struct {
	Label string `json:"label"`
	Stage string `json:"stage"`
	At    string `json:"at"`
}

type State struct {
	Schema     int                  `json:"schema"`
	Change     string               `json:"change"`
	Title      string               `json:"title"`
	Tier       string               `json:"tier"`
	Status     string               `json:"status"`
	Step       string               `json:"step"`
	Issue      string               `json:"issue"`
	Repos      map[string]Repo      `json:"repos"`
	Milestones map[string]Milestone `json:"milestones"`
	Agents     map[string]Agent     `json:"agents"`
	UpdatedAt  string               `json:"updatedAt"`
	Dropped    []Dropped            `json:"dropped"`
	Claim      *Claim               `json:"claim"`

	ImportedStatus string `json:"-"`
	RunStarted     bool   `json:"-"`
	ClaimSHA       string `json:"-"`
}

type SchemaError struct{ Schema int }

func (e *SchemaError) Error() string {
	return fmt.Sprintf("state.json schema %d is newer than this rpir knows (%d); a newer rpir is needed", e.Schema, Schema)
}

func Path(dir string) string { return filepath.Join(dir, "state.json") }

func str(f map[string]any, k string) string {
	s, _ := f[k].(string)
	return s
}

func num(f map[string]any, k string) int {
	switch v := f[k].(type) {
	case int:
		return v
	case float64:
		return int(v)
	}
	return 0
}

func flag(f map[string]any, k string) bool {
	b, _ := f[k].(bool)
	return b
}

func strList(f map[string]any, k string) []string {
	out := []string{}
	switch v := f[k].(type) {
	case []string:
		out = append(out, v...)
	case []any:
		for _, x := range v {
			if x, ok := x.(string); ok {
				out = append(out, x)
			}
		}
	}
	return out
}

// MilestoneStatuses lists every status a milestone can have.
var MilestoneStatuses = []string{"waiting", "ready", "implementing", "implemented", "verifying", "failed", "fixing", "passed", "done", "blocked", "waiting-on-user"}

type track struct {
	phase  string
	since  time.Time
	failed bool
}

func Derive(evs []events.Event) (State, error) {
	s := State{
		Schema:     Schema,
		Repos:      map[string]Repo{},
		Milestones: map[string]Milestone{},
		Agents:     map[string]Agent{},
		Dropped:    []Dropped{},
	}
	if len(evs) == 0 || (evs[0].Name != "change-created" && evs[0].Name != "change-imported") {
		return s, errors.New("event log does not start with change-created or change-imported")
	}
	if evs[0].Name == "change-imported" {
		s.ImportedStatus = str(evs[0].Fields, "status")
	}
	tr := map[string]*track{}
	stamp := func(t time.Time) string { return t.UTC().Format(time.RFC3339Nano) }
	setPhase := func(slug, p string, t time.Time) {
		k := tr[slug]
		m, ok := s.Milestones[slug]
		if k == nil || !ok || k.phase == "done" || k.phase == p {
			return
		}
		d := max(t.Sub(k.since).Milliseconds(), 0)
		switch k.phase {
		case "implementing":
			m.Ms.Implementing += d
		case "verifying":
			m.Ms.Verifying += d
		case "fixing":
			m.Ms.Fixing += d
		}
		s.Milestones[slug] = m
		k.phase, k.since = p, t
	}
	running := func(slug, role string, t time.Time) {
		k := tr[slug]
		if k == nil {
			return
		}
		switch {
		case role == "verifier":
			setPhase(slug, "verifying", t)
		case k.failed:
			setPhase(slug, "fixing", t)
		default:
			setPhase(slug, "implementing", t)
		}
	}
	setMilestone := func(m Milestone, f map[string]any) Milestone {
		m.Number = num(f, "number")
		m.Goal = str(f, "goal")
		m.Repo = str(f, "repo")
		m.DependsOn = strList(f, "dependsOn")
		m.Manual = flag(f, "manual")
		m.Content = str(f, "content")
		m.Contract = str(f, "contract")
		return m
	}
	for _, e := range evs {
		f := e.Fields
		slug := str(f, "slug")
		switch e.Name {
		case "change-created", "change-imported":
			s.Change = str(f, "change")
			s.Title = str(f, "title")
			s.Tier = str(f, "tier")
			s.Status = str(f, "status")
		case "status-changed":
			s.Status = str(f, "status")
		case "step-changed":
			s.Step = str(f, "step")
		case "issue-set":
			s.Issue = str(f, "issue")
		case "repo-added":
			s.RunStarted = true
			s.Repos[str(f, "repo")] = Repo{Integration: str(f, "integration"), Branch: str(f, "branch"), Base: str(f, "base")}
		case "repo-head":
			if r, ok := s.Repos[str(f, "repo")]; ok {
				r.Head = str(f, "head")
				s.Repos[str(f, "repo")] = r
			}
		case "milestone-added":
			s.Milestones[slug] = setMilestone(Milestone{Agents: []string{}}, f)
			tr[slug] = &track{}
		case "milestone-updated":
			if m, ok := s.Milestones[slug]; ok {
				m = setMilestone(m, f)
				m.ContractChanged = m.ContractChanged || flag(f, "contractChanged")
				s.Milestones[slug] = m
			}
		case "milestone-dropped":
			if m, ok := s.Milestones[slug]; ok {
				if m.Started {
					d := Dropped{Slug: slug, Worktree: m.Worktree, Branch: m.Branch}
					for _, id := range slices.Backward(m.Agents) {
						if s.Agents[id].Role == "lead" {
							d.Lead = id
							break
						}
					}
					s.Dropped = append(s.Dropped, d)
				}
				delete(s.Milestones, slug)
				delete(tr, slug)
			}
		case "milestone-cleaned":
			s.Dropped = slices.DeleteFunc(s.Dropped, func(d Dropped) bool { return d.Slug == slug })
		case "milestone-started":
			if m, ok := s.Milestones[slug]; ok {
				s.RunStarted = true
				m.Worktree, m.Branch, m.Base = str(f, "worktree"), str(f, "branch"), str(f, "base")
				m.StartedAt, m.Started = stamp(e.At), true
				s.Milestones[slug] = m
			}
		case "milestone-done":
			if m, ok := s.Milestones[slug]; ok {
				setPhase(slug, "done", e.At)
				if tr[slug].phase == "done" && m.DoneAt == "" {
					m = s.Milestones[slug]
					m.DoneAt = stamp(e.At)
					if h := str(f, "head"); h != "" {
						if r, ok := s.Repos[m.Repo]; ok {
							r.Head = h
							s.Repos[m.Repo] = r
						}
					}
					s.Milestones[slug] = m
				}
			}
		case "milestone-blocked":
			if m, ok := s.Milestones[slug]; ok && tr[slug].phase != "done" {
				setPhase(slug, "blocked", e.At)
				m = s.Milestones[slug]
				m.BlockedReason = str(f, "reason")
				s.Milestones[slug] = m
			}
		case "agent-added":
			id, ms, role := str(f, "id"), str(f, "milestone"), str(f, "role")
			m, ok := s.Milestones[ms]
			if !ok {
				break
			}
			a := s.Agents[id]
			a.Milestone, a.Role = ms, role
			s.Agents[id] = a
			if !slices.Contains(m.Agents, id) {
				m.Agents = append(m.Agents, id)
			}
			m.ContractChanged, m.Started = false, true
			s.Milestones[ms] = m
			running(ms, role, e.At)
		case "agent-started":
			id := str(f, "id")
			if a, ok := s.Agents[id]; ok {
				a.Rounds++
				a.StartedAt = stamp(e.At)
				s.Agents[id] = a
				running(a.Milestone, a.Role, e.At)
			}
		case "agent-stopped":
			id := str(f, "id")
			if a, ok := s.Agents[id]; ok && a.Rounds > 0 {
				a.StoppedAt = stamp(e.At)
				s.Agents[id] = a
			}
		case "agent-outcome":
			id, out := str(f, "id"), str(f, "outcome")
			a, ok := s.Agents[id]
			if !ok {
				break
			}
			a.Outcome = out
			s.Agents[id] = a
			k := tr[a.Milestone]
			if k == nil {
				break
			}
			next := ""
			switch {
			case out == "BLOCKED" || out == "NEEDS_CONTEXT":
				next = "blocked"
			case a.Role == "lead" && (out == "DONE" || out == "DONE_WITH_CONCERNS"):
				next = "implemented"
			case a.Role == "verifier" && out == "PASS":
				next = "passed"
			case a.Role == "verifier" && out == "FAIL":
				next = "failed"
				k.failed = true
			}
			if next != "" {
				setPhase(a.Milestone, next, e.At)
			}
		case "claim-taken":
			s.Claim = &Claim{Label: str(f, "label"), Stage: str(f, "stage"), At: stamp(e.At)}
			s.ClaimSHA = str(f, "sha")
		case "claim-released":
			s.Claim, s.ClaimSHA = nil, ""
		}
		s.UpdatedAt = stamp(e.At)
	}
	for slug, m := range s.Milestones {
		for _, a := range s.Agents {
			if a.Milestone != slug {
				continue
			}
			if a.Role == "lead" {
				m.LeadRounds += a.Rounds
			} else if a.Role == "verifier" {
				m.VerifyRounds += a.Rounds
			}
		}
		m.Status = tr[slug].phase
		s.Milestones[slug] = m
	}
	for slug, m := range s.Milestones {
		if m.Status != "" {
			continue
		}
		m.Status = "ready"
		for _, d := range m.DependsOn {
			if k := tr[d]; k == nil || k.phase != "done" {
				m.Status = "waiting"
			}
		}
		if m.Status == "ready" && m.Manual {
			m.Status = "waiting-on-user"
		}
		s.Milestones[slug] = m
	}
	return s, nil
}

// AfterWrite, when set, runs after every successful Write, inside the change's lock.
var AfterWrite func(dir string, s State)

func Write(dir string, s State) error {
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	if old, err := os.ReadFile(Path(dir)); err == nil && bytes.Equal(old, data) {
		return nil
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, "state-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if _, err := f.Write(data); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	if err := os.Chmod(f.Name(), 0o644); err != nil {
		return err
	}
	if err := os.Rename(f.Name(), Path(dir)); err != nil {
		return err
	}
	if AfterWrite != nil {
		AfterWrite(dir, s)
	}
	return nil
}

func Read(dir string) (State, bool, error) {
	data, err := os.ReadFile(Path(dir))
	if errors.Is(err, os.ErrNotExist) {
		return State{}, false, nil
	}
	if err != nil {
		return State{}, false, err
	}
	var s State
	if err := json.Unmarshal(data, &s); err != nil {
		return State{}, false, fmt.Errorf("%s: %w", Path(dir), err)
	}
	if s.Schema > Schema {
		return State{}, false, &SchemaError{Schema: s.Schema}
	}
	return s, true, nil
}

var ChangeStatuses = []string{"draft", "agreed", "planned", "implementing", "in-review", "done", "cancelled"}

func Allowed(from string) []string {
	i := slices.Index(ChangeStatuses, from)
	if i < 0 || from == "done" || from == "cancelled" {
		return nil
	}
	return []string{ChangeStatuses[i+1], "cancelled"}
}

func CanMove(from, to string) bool { return slices.Contains(Allowed(from), to) }

// Lock serialises writers of one change's log and state.json; it locks the same file as the rpir import command.
func Lock(dir string, fn func() error) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(filepath.Join(dir, "lock"), os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX); err != nil {
		return err
	}
	return fn()
}

// Update runs fn on the freshly derived state and appends the events it returns, then rewrites state.json.
func Update(dir string, fn func(s State) ([]events.Event, error)) (s State, err error) {
	err = Lock(dir, func() error {
		evs, err := events.Read(dir)
		if err != nil {
			return err
		}
		// an empty log has no state yet: the first writer appends change-created
		if s = (State{}); len(evs) > 0 {
			if s, err = Derive(evs); err != nil {
				return err
			}
		}
		add, err := fn(s)
		if err != nil || len(add) == 0 {
			return err
		}
		for _, e := range add {
			if err := events.Append(dir, e); err != nil {
				return err
			}
		}
		if evs, err = events.Read(dir); err != nil {
			return err
		}
		if s, err = Derive(evs); err != nil {
			return err
		}
		return Write(dir, s)
	})
	return s, err
}
