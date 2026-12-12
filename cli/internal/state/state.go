// Package state derives and stores a change's state.json from its event log.
package state

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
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
	for _, e := range evs {
		switch e.Name {
		case "change-created", "change-imported":
			s.Change = str(e.Fields, "change")
			s.Title = str(e.Fields, "title")
			s.Tier = str(e.Fields, "tier")
			s.Status = str(e.Fields, "status")
		case "status-changed":
			s.Status = str(e.Fields, "status")
		case "step-changed":
			s.Step = str(e.Fields, "step")
		case "issue-set":
			s.Issue = str(e.Fields, "issue")
		}
		s.UpdatedAt = e.At.UTC().Format(time.RFC3339Nano)
	}
	return s, nil
}

func Write(dir string, s State) error {
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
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
	return os.Rename(f.Name(), Path(dir))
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
