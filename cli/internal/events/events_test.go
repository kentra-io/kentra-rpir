package events

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/kentra-io/kentra-rpir/cli/internal/testtool"
)

func TestAppendIsAtomicUnderConcurrentWriters(t *testing.T) {
	dir := filepath.Join(t.TempDir(), ".local")
	pad := strings.Repeat("x", 200)
	var wg sync.WaitGroup
	for g := 0; g < 20; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 50; i++ {
				if err := Append(dir, Event{Name: "t", Fields: map[string]any{"g": g, "i": i, "pad": pad}}); err != nil {
					t.Error(err)
				}
			}
		}()
	}
	wg.Wait()
	raw, err := os.ReadFile(Path(dir))
	if err != nil {
		t.Fatal(err)
	}
	lines := bytes.Split(bytes.TrimSuffix(raw, []byte("\n")), []byte("\n"))
	if len(lines) != 1000 {
		t.Fatalf("got %d lines, want 1000", len(lines))
	}
	seen := map[[2]int]bool{}
	for _, l := range lines {
		var m map[string]any
		if err := json.Unmarshal(l, &m); err != nil {
			t.Fatalf("bad line %q: %v", l, err)
		}
		if m["v"] != float64(1) {
			t.Fatalf("v = %v", m["v"])
		}
		seen[[2]int{int(m["g"].(float64)), int(m["i"].(float64))}] = true
	}
	if len(seen) != 1000 {
		t.Fatalf("got %d distinct pairs, want 1000", len(seen))
	}
}

func TestRoundTrip(t *testing.T) {
	dir := t.TempDir()
	at := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	if got, err := Read(dir); got != nil || err != nil {
		t.Fatalf("missing log: %v %v", got, err)
	}
	if err := Append(dir, Event{At: at, Name: "a", Fields: map[string]any{"k": "v"}}); err != nil {
		t.Fatal(err)
	}
	got, err := Read(dir)
	if err != nil || len(got) != 1 || !got[0].At.Equal(at) || got[0].Name != "a" || got[0].Fields["k"] != "v" {
		t.Fatalf("got %+v, %v", got, err)
	}
	if len(got[0].Fields) != 1 {
		t.Fatalf("reserved keys leaked: %v", got[0].Fields)
	}
}

func TestAppendRejectsReservedField(t *testing.T) {
	for _, k := range []string{"v", "at", "event"} {
		if err := Append(t.TempDir(), Event{Name: "a", Fields: map[string]any{k: 1}}); err == nil {
			t.Errorf("%s accepted", k)
		}
	}
}

func TestReadRefusals(t *testing.T) {
	good := `{"v":1,"at":"2026-01-01T00:00:00Z","event":"a"}`
	tests := []struct {
		name, content, want string
		version             bool
	}{
		{"newer version", good + "\n" + `{"v":2,"at":"2026-01-01T00:00:00Z","event":"a"}` + "\n", "log version 2 is newer than this rpir knows (1); a newer rpir is needed", true},
		{"malformed", good + "\n{nope\n", "line 2", false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			if err := os.WriteFile(Path(dir), []byte(tc.content), 0o644); err != nil {
				t.Fatal(err)
			}
			_, err := Read(dir)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("err = %v, want %q", err, tc.want)
			}
			var ve *VersionError
			if errors.As(err, &ve) != tc.version {
				t.Fatalf("VersionError = %v, want %v", !tc.version, tc.version)
			}
		})
	}
}

func TestUnknownVersionRefused(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "rpir", "changes"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, e, code := testtool.Run(t, dir, "change", "create", "a"); code != 0 {
		t.Fatal(e)
	}
	local := filepath.Join(dir, "rpir", "changes", "a", ".local")
	f, err := os.OpenFile(Path(local), os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	f.WriteString(`{"v":2,"at":"2026-12-01T00:00:00Z","event":"future"}` + "\n")
	f.Close()

	if _, e, code := testtool.Run(t, dir, "change", "create", "b"); code != 0 {
		t.Fatal(e)
	}
	stateB := filepath.Join(dir, "rpir", "changes", "b", ".local", "state.json")
	if err := os.WriteFile(stateB, []byte(`{"schema":2}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(Path(filepath.Join(dir, "rpir", "changes", "b", ".local"))); err != nil {
		t.Fatal(err)
	}

	for _, c := range []struct {
		name  string
		files []string
	}{
		{"a", []string{Path(local)}},
		{"b", []string{stateB}},
	} {
		var before [][]byte
		for _, p := range c.files {
			b, _ := os.ReadFile(p)
			before = append(before, b)
		}
		_, e, code := testtool.Run(t, dir, "show", c.name)
		if code != 1 || !strings.Contains(e, "2") || !strings.Contains(e, "newer rpir") {
			t.Fatalf("%s: exit %d, stderr %q", c.name, code, e)
		}
		for i, p := range c.files {
			if b, _ := os.ReadFile(p); !bytes.Equal(b, before[i]) {
				t.Fatalf("%s changed", p)
			}
		}
	}
}
