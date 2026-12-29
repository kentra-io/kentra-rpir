// Package spec reads and edits the YAML front matter of a change's spec.md.
package spec

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"go.yaml.in/yaml/v3"
)

// split returns the lines of the file and the indexes of the two --- fences.
func split(data []byte) (lines []string, open, closing int, err error) {
	lines = strings.SplitAfter(string(data), "\n")
	open, closing = -1, -1
	for i, l := range lines {
		if strings.TrimRight(l, "\r\n") == "---" {
			if open < 0 {
				open = i
			} else {
				closing = i
				break
			}
		}
	}
	if open != 0 || closing < 0 {
		return nil, 0, 0, errors.New("no YAML front matter")
	}
	return lines, open, closing, nil
}

func ReadFrontMatter(path string) (map[string]any, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return ParseFrontMatter(path, data)
}

// ParseFrontMatter reads the front matter of data; name says where it came from in errors.
func ParseFrontMatter(name string, data []byte) (map[string]any, error) {
	lines, open, closing, err := split(data)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	var m map[string]any
	if err := yaml.Unmarshal([]byte(strings.Join(lines[open+1:closing], "")), &m); err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	for k, v := range m {
		switch x := v.(type) {
		case nil:
			m[k] = ""
		case []any:
			l := make([]string, len(x))
			for i, e := range x {
				l[i] = fmt.Sprint(e)
			}
			m[k] = l
		}
	}
	return m, nil
}

func keyLine(lines []string, open, closing int, key string) int {
	re := regexp.MustCompile(`^` + regexp.QuoteMeta(key) + `:`)
	for i := open + 1; i < closing; i++ {
		if re.MatchString(lines[i]) {
			return i
		}
	}
	return -1
}

func nl(l string) string {
	if strings.HasSuffix(l, "\r\n") {
		return "\r\n"
	}
	if strings.HasSuffix(l, "\n") {
		return "\n"
	}
	return ""
}

// setLine replaces the value on a `key: value  # comment` line, keeping the comment's column.
func setLine(old, key, value string) string {
	end := nl(old)
	rest := strings.TrimSuffix(old, end)[len(key)+1:]
	out := key + ": " + value
	if i := strings.Index(rest, " #"); i >= 0 {
		col := len(key) + 1 + i + 1
		out += strings.Repeat(" ", max(1, col-len(out))) + strings.TrimLeft(rest[i:], " ")
	}
	return out + end
}

func rewrite(path string, edit func(lines []string, open, closing int) ([]string, error)) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	lines, open, closing, err := split(data)
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	lines, err = edit(lines, open, closing)
	if err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".spec-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if _, err := f.WriteString(strings.Join(lines, "")); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	if st, err := os.Stat(path); err == nil {
		os.Chmod(f.Name(), st.Mode())
	}
	return os.Rename(f.Name(), path)
}

func insertBeforeClose(lines []string, closing int, text string) []string {
	return insertAt(lines, closing, text+"\n")
}

func SetField(path, key, value string) error {
	return rewrite(path, func(lines []string, open, closing int) ([]string, error) {
		if i := keyLine(lines, open, closing, key); i >= 0 {
			lines[i] = setLine(lines[i], key, value)
			return lines, nil
		}
		return insertBeforeClose(lines, closing, key+": "+value), nil
	})
}

func SetStatus(path, status string) error { return SetField(path, "status", status) }

var flowRe = regexp.MustCompile(`^changes:\s*\[(.*)\]\s*$`)

func AddChange(path, ref string) error {
	return rewrite(path, func(lines []string, open, closing int) ([]string, error) {
		i := keyLine(lines, open, closing, "changes")
		if i < 0 {
			return insertBeforeClose(lines, closing, "changes: ["+ref+"]"), nil
		}
		end := nl(lines[i])
		body := strings.TrimSuffix(lines[i], end)
		if m := flowRe.FindStringSubmatch(body); m != nil {
			var items []string
			for _, p := range strings.Split(m[1], ",") {
				if p = strings.TrimSpace(p); p != "" {
					items = append(items, p)
				}
			}
			for _, it := range items {
				if strings.Trim(it, `"'`) == ref {
					return lines, nil
				}
			}
			lines[i] = "changes: [" + strings.Join(append(items, ref), ", ") + "]" + end
			return lines, nil
		}
		if strings.TrimSpace(strings.TrimPrefix(body, "changes:")) != "" {
			return nil, errors.New("changes: has an unsupported shape")
		}
		last, indent := i, "  "
		for j := i + 1; j < closing; j++ {
			t := strings.TrimLeft(lines[j], " ")
			if !strings.HasPrefix(t, "- ") {
				break
			}
			if strings.Trim(strings.TrimSpace(t[2:]), `"'`) == ref {
				return lines, nil
			}
			last, indent = j, lines[j][:len(lines[j])-len(t)]
		}
		return insertAt(lines, last+1, indent+"- "+ref+"\n"), nil
	})
}

func insertAt(lines []string, at int, text string) []string {
	if at > 0 && !strings.HasSuffix(lines[at-1], "\n") {
		lines[at-1] += "\n"
	}
	return append(lines[:at], append([]string{text}, lines[at:]...)...)
}
