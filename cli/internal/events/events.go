// Package events is the append-only event log of a change.
package events

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
	"time"
)

const Version = 1

type Event struct {
	At     time.Time
	Name   string
	Fields map[string]any
}

type VersionError struct{ Version int }

func (e *VersionError) Error() string {
	return fmt.Sprintf("log version %d is newer than this rpir knows (%d); a newer rpir is needed", e.Version, Version)
}

func Path(dir string) string { return filepath.Join(dir, "events.jsonl") }

func Append(dir string, e Event) error {
	for _, k := range []string{"v", "at", "event"} {
		if _, ok := e.Fields[k]; ok {
			return fmt.Errorf("event field %q is reserved", k)
		}
	}
	if e.At.IsZero() {
		e.At = time.Now()
	}
	m := map[string]any{"v": Version, "at": e.At.UTC().Format(time.RFC3339Nano), "event": e.Name}
	for k, v := range e.Fields {
		m[k] = v
	}
	line, err := json.Marshal(m)
	if err != nil {
		return err
	}
	line = append(line, '\n')
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	// A cloned repository can commit .local/events.jsonl as a symlink to a file outside it.
	f, err := os.OpenFile(Path(dir), os.O_APPEND|os.O_CREATE|os.O_WRONLY|syscall.O_NOFOLLOW, 0o644)
	if err != nil {
		return err
	}
	if _, err := f.Write(line); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

func Read(dir string) ([]Event, error) {
	data, err := os.ReadFile(Path(dir))
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []Event
	sc := bufio.NewScanner(bytes.NewReader(data))
	sc.Buffer(nil, 16<<20)
	for n := 1; sc.Scan(); n++ {
		if len(bytes.TrimSpace(sc.Bytes())) == 0 {
			continue
		}
		var m map[string]any
		if err := json.Unmarshal(sc.Bytes(), &m); err != nil {
			return nil, fmt.Errorf("%s line %d: %w", Path(dir), n, err)
		}
		v, _ := m["v"].(float64)
		if int(v) > Version {
			return nil, &VersionError{Version: int(v)}
		}
		name, _ := m["event"].(string)
		at, _ := m["at"].(string)
		t, err := time.Parse(time.RFC3339Nano, at)
		if name == "" || err != nil {
			return nil, fmt.Errorf("%s line %d: missing event name or valid at", Path(dir), n)
		}
		delete(m, "v")
		delete(m, "at")
		delete(m, "event")
		out = append(out, Event{At: t.UTC(), Name: name, Fields: m})
	}
	return out, sc.Err()
}
