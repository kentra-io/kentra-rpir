package spec

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func write(t *testing.T, fm string) string {
	p := filepath.Join(t.TempDir(), "spec.md")
	if err := os.WriteFile(p, []byte("---\n"+fm+"---\n\n# Body\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func content(t *testing.T, p string) string {
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestSetField(t *testing.T) {
	tests := []struct{ name, in, want string }{
		{"comment kept", "title: T\nstatus: draft            # draft | agreed\nx: 1\n", "title: T\nstatus: agreed           # draft | agreed\nx: 1\n"},
		{"comment min space", "status: draft # c\n", "status: agreed # c\n"},
		{"plain", "status: draft\n", "status: agreed\n"},
		{"absent", "title: T\n", "title: T\nstatus: agreed\n"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			p := write(t, tc.in)
			if err := SetStatus(p, "agreed"); err != nil {
				t.Fatal(err)
			}
			if got, want := content(t, p), "---\n"+tc.want+"---\n\n# Body\n"; got != want {
				t.Fatalf("got\n%s\nwant\n%s", got, want)
			}
		})
	}
}

func TestAddChange(t *testing.T) {
	tests := []struct{ name, in, want string }{
		{"flow", "changes: [a, b]\n", "changes: [a, b, c]\n"},
		{"empty flow", "changes: []\n", "changes: [c]\n"},
		{"block", "changes:\n  - a\n  - b\nx: 1\n", "changes:\n  - a\n  - b\n  - c\nx: 1\n"},
		{"block indent", "changes:\n    - a\n", "changes:\n    - a\n    - c\n"},
		{"absent", "title: T\n", "title: T\nchanges: [c]\n"},
		{"dup flow", "changes: [a, c]\n", "changes: [a, c]\n"},
		{"dup block", "changes:\n  - c\n", "changes:\n  - c\n"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			p := write(t, tc.in)
			if err := AddChange(p, "c"); err != nil {
				t.Fatal(err)
			}
			if got, want := content(t, p), "---\n"+tc.want+"---\n\n# Body\n"; got != want {
				t.Fatalf("got\n%s\nwant\n%s", got, want)
			}
		})
	}
}

func TestReadFrontMatter(t *testing.T) {
	p := write(t, "status: draft # c\nempty:\nchanges: [a, 2]\nblock:\n  - x\n")
	m, err := ReadFrontMatter(p)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]any{"status": "draft", "empty": "", "changes": []string{"a", "2"}, "block": []string{"x"}}
	if !reflect.DeepEqual(m, want) {
		t.Fatalf("got %#v", m)
	}
}
