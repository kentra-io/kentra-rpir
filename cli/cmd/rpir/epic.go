package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/kentra-io/kentra-rpir/cli/internal/events"
	"github.com/kentra-io/kentra-rpir/cli/internal/project"
	"github.com/kentra-io/kentra-rpir/cli/internal/spec"
	"github.com/kentra-io/kentra-rpir/cli/internal/state"
	"github.com/kentra-io/kentra-rpir/cli/internal/tracker"
)

const missing = "(missing)"

func splitRef(ref string) (repo, folder string, ok bool) {
	repo, folder, ok = strings.Cut(ref, "#")
	ok = ok && repo != "" && folder != "" && !strings.Contains(folder, "/") && folder != ".." && folder != "."
	return
}

// specOf returns the spec path of "<repo>#<folder>", repo taken relative to base.
func specOf(base, ref string) (string, error) {
	repo, folder, ok := splitRef(ref)
	if !ok {
		return "", fmt.Errorf("%q is not <repo>#<change folder>", ref)
	}
	dir := filepath.Join(base, repo)
	if st, err := os.Stat(dir); err != nil || !st.IsDir() {
		return "", os.ErrNotExist
	}
	root, err := project.Root(dir)
	if err != nil {
		return "", err
	}
	return filepath.Join(root, "rpir", "changes", folder, "spec.md"), nil
}

func (c *ctx) linkEpic(rel, ref string) error {
	repo, folder, ok := splitRef(ref)
	if !ok {
		return usage("%q is not <repo>#<epic folder>", ref)
	}
	epicSpec, err := specOf(c.root, ref)
	var efm map[string]any
	if err == nil {
		efm, err = spec.ReadFrontMatter(epicSpec)
	}
	if err != nil || str(efm, "type") != "epic" {
		return fail("%s is not an epic", ref)
	}
	if _, err := c.load(rel); err != nil {
		return err
	}
	ref = filepath.ToSlash(filepath.Clean(repo)) + "#" + folder
	target := filepath.Join(c.root, rel, "spec.md")
	if wt, err := tracker.IntegrationWorktree(c.root, rel); err != nil {
		return err
	} else if wt != "" {
		target = filepath.Join(wt, rel, "spec.md")
	}
	if err := spec.SetField(target, "epic", ref); err != nil {
		return fail("%v", err)
	}

	epicRoot := filepath.Dir(filepath.Dir(filepath.Dir(filepath.Dir(epicSpec))))
	back, err := filepath.Rel(epicRoot, c.root)
	if err != nil {
		return err
	}
	changeRef := filepath.ToSlash(back) + "#" + filepath.Base(rel)
	before, err := os.ReadFile(epicSpec)
	if err != nil {
		return err
	}
	if err := spec.AddChange(epicSpec, changeRef); err != nil {
		return fail("%v", err)
	}
	after, err := os.ReadFile(epicSpec)
	if err != nil {
		return err
	}
	if string(before) == string(after) || project.Untracked(epicRoot) {
		return nil
	}
	epicRel, err := filepath.Rel(epicRoot, epicSpec)
	if err != nil {
		return err
	}
	if _, err := c.git(epicRoot, "add", "--", epicRel); err != nil {
		return err
	}
	_, err = c.git(epicRoot, "commit", "-m", "epic: "+str(efm, "title")+": add "+changeRef, "--", epicRel)
	return err
}

// epicOf describes the epic a spec names: its title and status in parentheses, or (missing).
func epicOf(base, ref string) string {
	if p, err := specOf(base, ref); err == nil {
		if fm, err := spec.ReadFrontMatter(p); err == nil {
			return fmt.Sprintf("(%s, %s)", str(fm, "title"), str(fm, "status"))
		}
	}
	return missing
}

type epicChange struct {
	Ref     string `json:"ref"`
	Title   string `json:"title,omitempty"`
	Status  string `json:"status"`
	Missing bool   `json:"missing,omitempty"`
}

// epicChanges lists the changes an epic's spec names, reading other repositories without writing to them.
func epicChanges(base string, fm map[string]any) []epicChange {
	out := []epicChange{}
	list, _ := fm["changes"].([]string)
	for _, ref := range list {
		p, err := specOf(base, ref)
		var cfm map[string]any
		if err == nil {
			cfm, err = spec.ReadFrontMatter(p)
		}
		if err != nil {
			out = append(out, epicChange{Ref: ref, Status: missing, Missing: true})
			continue
		}
		status := str(cfm, "status")
		evs, _ := events.Read(filepath.Join(filepath.Dir(p), ".local"))
		if len(evs) > 0 {
			if s, err := state.Derive(evs); err == nil {
				status = s.Status
			}
		}
		out = append(out, epicChange{Ref: ref, Title: str(cfm, "title"), Status: status})
	}
	return out
}
