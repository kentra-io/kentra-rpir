// Package hook handles the plugin's Claude Code hooks: agent starts and stops, and the activity of linked agents.
package hook

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/kentra-io/kentra-rpir/cli/internal/events"
	"github.com/kentra-io/kentra-rpir/cli/internal/project"
	"github.com/kentra-io/kentra-rpir/cli/internal/state"
)

const (
	maxAge     = 24 * time.Hour
	maxSummary = 120
)

var summaryKeys = []string{"description", "command", "file_path", "pattern", "url", "query", "prompt"}

type input struct {
	AgentID   string `json:"agent_id"`
	Cwd       string `json:"cwd"`
	ToolName  string `json:"tool_name"`
	ToolInput any    `json:"tool_input"`
}

func pendingDir(root string) string { return filepath.Join(root, "rpir", ".local") }
func pendingPath(root string) string {
	return filepath.Join(pendingDir(root), "pending-agent-events.jsonl")
}

// Handle runs one hook; it never prints, and bad input or a non-rpir directory is not an error.
func Handle(kind string, stdin io.Reader) error {
	data, err := io.ReadAll(stdin)
	if err != nil {
		return nil
	}
	var in input
	if json.Unmarshal(data, &in) != nil || in.AgentID == "" || in.Cwd == "" {
		return nil
	}
	root, err := project.Root(in.Cwd)
	if err != nil {
		return nil
	}
	if st, err := os.Stat(filepath.Join(root, "rpir")); err != nil || !st.IsDir() {
		return nil
	}
	switch kind {
	case "subagent-start", "subagent-stop":
		return state.Lock(pendingDir(root), func() error { return startStop(root, kind, in.AgentID) })
	case "post-tool-use":
		if dir, ok := linked(root, in.AgentID); ok {
			return activity(dir, in)
		}
	}
	return nil
}

// linked returns the .local directory of the change the agent is linked to.
func linked(root, id string) (string, bool) {
	paths, _ := filepath.Glob(filepath.Join(root, "rpir", "changes", "*", ".local", "state.json"))
	for _, p := range paths {
		dir := filepath.Dir(p)
		if s, ok, err := state.Read(dir); err == nil && ok {
			if _, ok := s.Agents[id]; ok {
				return dir, true
			}
		}
	}
	return "", false
}

func startStop(root, kind, id string) error {
	name := "agent-started"
	if kind == "subagent-stop" {
		name = "agent-stopped"
	}
	now := time.Now()
	if dir, ok := linked(root, id); ok {
		_, err := state.Update(dir, func(s state.State) ([]events.Event, error) {
			if name == "agent-stopped" && s.Agents[id].Rounds == 0 {
				return nil, nil
			}
			return []events.Event{{At: now, Name: name, Fields: map[string]any{"id": id}}}, nil
		})
		return err
	}
	pending, err := readPending(root)
	if err != nil {
		return err
	}
	if name == "agent-stopped" {
		started := false
		for _, e := range pending {
			started = started || (e.Name == "agent-started" && e.Fields["id"] == id)
		}
		if !started {
			return nil
		}
	}
	return writePending(root, append(pending, events.Event{At: now, Name: name, Fields: map[string]any{"id": id}}))
}

// Link calls fn with the agent's pending events and drops them from the pending file when fn succeeds.
func Link(root, id string, fn func(pending []events.Event) error) error {
	if st, err := os.Stat(pendingDir(root)); err != nil || !st.IsDir() {
		return fn(nil)
	}
	return state.Lock(pendingDir(root), func() error {
		all, err := readPending(root)
		if err != nil {
			return err
		}
		var mine, rest []events.Event
		for _, e := range all {
			if e.Fields["id"] == id {
				mine = append(mine, e)
			} else {
				rest = append(rest, e)
			}
		}
		if err := fn(mine); err != nil {
			return err
		}
		if len(mine) == 0 && len(rest) == len(all) {
			return nil
		}
		return writePending(root, rest)
	})
}

// readPending returns the pending events under 24 hours old.
func readPending(root string) ([]events.Event, error) {
	data, err := os.ReadFile(pendingPath(root))
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []events.Event
	for _, line := range bytes.Split(data, []byte("\n")) {
		var m map[string]any
		if json.Unmarshal(line, &m) != nil {
			continue
		}
		name, _ := m["event"].(string)
		at, _ := m["at"].(string)
		t, err := time.Parse(time.RFC3339Nano, at)
		if name == "" || err != nil || time.Since(t) > maxAge {
			continue
		}
		out = append(out, events.Event{At: t.UTC(), Name: name, Fields: map[string]any{"id": m["id"]}})
	}
	return out, nil
}

func writePending(root string, evs []events.Event) error {
	if len(evs) == 0 {
		err := os.Remove(pendingPath(root))
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	var b bytes.Buffer
	for _, e := range evs {
		line, err := json.Marshal(map[string]any{"v": events.Version, "at": e.At.UTC().Format(time.RFC3339Nano), "event": e.Name, "id": e.Fields["id"]})
		if err != nil {
			return err
		}
		b.Write(line)
		b.WriteByte('\n')
	}
	return writeAtomic(pendingPath(root), b.Bytes())
}

func writeAtomic(path string, data []byte) error {
	f, err := os.CreateTemp(filepath.Dir(path), "hook-*.tmp")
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
	return os.Rename(f.Name(), path)
}

type entry struct {
	Tool    string `json:"tool"`
	Summary string `json:"summary"`
	At      string `json:"at"`
}

func activity(dir string, in input) error {
	return state.Lock(dir, func() error {
		path := filepath.Join(dir, "activity.json")
		doc := struct {
			Agents map[string]entry `json:"agents"`
		}{}
		if data, err := os.ReadFile(path); err == nil {
			_ = json.Unmarshal(data, &doc)
		}
		if doc.Agents == nil {
			doc.Agents = map[string]entry{}
		}
		doc.Agents[in.AgentID] = entry{in.ToolName, summary(in.ToolInput), time.Now().UTC().Format(time.RFC3339Nano)}
		data, err := json.MarshalIndent(doc, "", "  ")
		if err != nil {
			return err
		}
		return writeAtomic(path, append(data, '\n'))
	})
}

func summary(toolInput any) string {
	m, _ := toolInput.(map[string]any)
	for _, k := range summaryKeys {
		if s, _ := m[k].(string); s != "" {
			s, _, _ = strings.Cut(strings.TrimSpace(s), "\n")
			if r := []rune(s); len(r) > maxSummary {
				s = string(r[:maxSummary])
			}
			return s
		}
	}
	return ""
}
