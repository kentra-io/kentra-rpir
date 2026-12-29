// Package project locates the project root and a change, and reads rpir/config.yaml.
package project

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	"go.yaml.in/yaml/v3"
)

// Git runs git in dir and returns trimmed stdout; a failure carries stderr.
func Git(dir string, args ...string) (string, error) {
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	var stderr strings.Builder
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("git %s: %v: %s", strings.Join(args, " "), err, strings.TrimSpace(stderr.String()))
	}
	return strings.TrimSpace(string(out)), nil
}

func isWorkTree(dir string) bool {
	_, err := Git(dir, "rev-parse", "--is-inside-work-tree")
	return err == nil
}

func Root(cwd string) (string, error) {
	cwd, err := filepath.Abs(cwd)
	if err != nil {
		return "", err
	}
	root := ""
	if isWorkTree(cwd) {
		out, err := Git(cwd, "worktree", "list", "--porcelain")
		if err != nil {
			return "", err
		}
		first, _, _ := strings.Cut(out, "\n")
		// In a submodule the first entry is its git dir under .git/modules, not its checkout.
		root, err = Git(strings.TrimPrefix(first, "worktree "), "rev-parse", "--show-toplevel")
		if err != nil {
			return "", err
		}
	} else {
		for d := cwd; ; d = filepath.Dir(d) {
			if st, err := os.Stat(filepath.Join(d, "rpir")); err == nil && st.IsDir() {
				root = d
				break
			}
			if filepath.Dir(d) == d {
				return "", errors.New("not in a kentra-rpir project (no rpir/ folder)")
			}
		}
	}
	return filepath.EvalSymlinks(root)
}

var changeRe = regexp.MustCompile(`^rpir/changes/[^/]+$`)

func Change(root, arg string) (string, error) {
	rel := strings.TrimRight(arg, "/")
	if filepath.IsAbs(rel) {
		r, err := filepath.Rel(root, rel)
		if err != nil {
			return "", err
		}
		rel = filepath.ToSlash(r)
	} else if rel != "" && !strings.Contains(rel, "/") {
		rel = "rpir/changes/" + rel
	}
	if !changeRe.MatchString(rel) || strings.HasSuffix(rel, "/..") || strings.HasSuffix(rel, "/.") {
		return "", fmt.Errorf("%q is not a change: want rpir/changes/<name> or <name>", arg)
	}
	return rel, nil
}

var dateRe = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}-`)

func Slug(changeRel string) string {
	return dateRe.ReplaceAllString(filepath.Base(changeRel), "")
}

type Config struct {
	Track     bool   `yaml:"track"`
	Tracker   string `yaml:"tracker"`
	Factory   bool   `yaml:"factory"`
	Implement struct {
		Push bool `yaml:"push"`
	} `yaml:"implement"`
}

func LoadConfig(root string) (Config, error) {
	c := Config{Track: true, Tracker: "none"}
	c.Implement.Push = true
	data, err := os.ReadFile(filepath.Join(root, "rpir", "config.yaml"))
	if errors.Is(err, os.ErrNotExist) {
		return c, nil
	}
	if err != nil {
		return c, err
	}
	if err := yaml.Unmarshal(data, &c); err != nil {
		return c, fmt.Errorf("rpir/config.yaml: %w", err)
	}
	return c, nil
}

func HasRemote(root string) bool {
	_, err := Git(root, "remote", "get-url", "origin")
	return err == nil
}

// MayPush reports whether the project at root lets rpir push commits to repo's origin.
func MayPush(root, repo string) bool {
	c, err := LoadConfig(root)
	return err == nil && c.Implement.Push && HasRemote(repo)
}

func CheckFactory(root string, c Config) error {
	if !c.Factory {
		return nil
	}
	var missing []string
	if c.Tracker != "backlog" {
		missing = append(missing, fmt.Sprintf("tracker: backlog (it is %q)", c.Tracker))
	}
	if !c.Track {
		missing = append(missing, "track: true")
	}
	if _, err := Git(root, "remote", "get-url", "--push", "origin"); err != nil {
		missing = append(missing, "a remote origin with a push URL")
	}
	if len(missing) == 0 {
		return nil
	}
	return errors.New("factory: true needs " + strings.Join(missing, "; "))
}

func Untracked(root string) bool {
	if !isWorkTree(root) {
		return true
	}
	if _, err := Git(root, "check-ignore", "-q", "--no-index", "rpir/.kentra-rpir-probe"); err == nil {
		return true
	}
	c, err := LoadConfig(root)
	return err == nil && !c.Track
}

// SplitRef splits "<repo>#<change folder>"; ok is false unless the folder is a single path element.
func SplitRef(ref string) (repo, folder string, ok bool) {
	repo, folder, ok = strings.Cut(ref, "#")
	ok = ok && repo != "" && folder != "" && !strings.Contains(folder, "/") && folder != ".." && folder != "."
	return
}

// SpecOf returns the spec path of "<repo>#<folder>", repo taken relative to base.
func SpecOf(base, ref string) (string, error) {
	repo, folder, ok := SplitRef(ref)
	if !ok {
		return "", fmt.Errorf("%q is not <repo>#<change folder>", ref)
	}
	dir := filepath.Join(base, repo)
	if st, err := os.Stat(dir); err != nil || !st.IsDir() {
		return "", os.ErrNotExist
	}
	root, err := Root(dir)
	if err != nil {
		return "", err
	}
	return filepath.Join(root, "rpir", "changes", folder, "spec.md"), nil
}
