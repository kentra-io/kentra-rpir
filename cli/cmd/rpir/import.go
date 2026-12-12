package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"syscall"

	"github.com/kentra-io/kentra-rpir/cli/internal/events"
	"github.com/kentra-io/kentra-rpir/cli/internal/project"
	"github.com/kentra-io/kentra-rpir/cli/internal/spec"
	"github.com/kentra-io/kentra-rpir/cli/internal/state"
)

func (c *ctx) localDir(rel string) string { return filepath.Join(c.root, rel, ".local") }

// withLock serialises writers of one change's log and state.json; flock is per open file, so it holds across goroutines and processes.
func withLock(dir string, fn func() error) error {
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

func rebuild(dir string) (s state.State, err error) {
	err = withLock(dir, func() error {
		s, err = deriveAndWrite(dir)
		return err
	})
	return s, err
}

func deriveAndWrite(dir string) (state.State, error) {
	evs, err := events.Read(dir)
	if err != nil {
		return state.State{}, err
	}
	s, err := state.Derive(evs)
	if err != nil {
		return s, err
	}
	return s, state.Write(dir, s)
}

func (c *ctx) record(rel, name string, fields map[string]any) error {
	dir := c.localDir(rel)
	return withLock(dir, func() error { return c.recordLocked(rel, name, fields) })
}

func (c *ctx) recordLocked(rel, name string, fields map[string]any) error {
	dir := c.localDir(rel)
	if err := events.Append(dir, events.Event{Name: name, Fields: fields}); err != nil {
		return err
	}
	_, err := deriveAndWrite(dir)
	return err
}

func str(m map[string]any, k string) string {
	s, _ := m[k].(string)
	return s
}

func (c *ctx) checkLegacy(rel string) error {
	data, err := os.ReadFile(filepath.Join(c.localDir(rel), "implement-state.json"))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	var legacy struct {
		Milestones map[string]struct {
			Phase string `json:"phase"`
		} `json:"milestones"`
	}
	if json.Unmarshal(data, &legacy) != nil {
		return nil
	}
	for _, m := range legacy.Milestones {
		if m.Phase != "merged" {
			return fail("%s has an unfinished kentra-rpir 0.7.x implement run; finish this change on kentra-rpir 0.7.x", rel)
		}
	}
	return nil
}

// load returns the change's state, importing it from its spec when it has no log.
func (c *ctx) load(rel string) (state.State, error) {
	if err := c.checkLegacy(rel); err != nil {
		return state.State{}, err
	}
	dir := c.localDir(rel)
	if _, _, err := state.Read(dir); err != nil {
		return state.State{}, fail("%v", err)
	}
	evs, err := events.Read(dir)
	if err != nil {
		var ve *events.VersionError
		if errors.As(err, &ve) {
			return state.State{}, fail("%v", err)
		}
		return state.State{}, err
	}
	if len(evs) == 0 {
		err := withLock(dir, func() error {
			if evs, err := events.Read(dir); err != nil || len(evs) > 0 {
				return err
			}
			return c.importChange(rel)
		})
		if err != nil {
			return state.State{}, err
		}
	}
	return rebuild(dir)
}

func (c *ctx) importChange(rel string) error {
	path := filepath.Join(c.root, rel, "spec.md")
	if _, err := os.Stat(path); err != nil {
		return fail("%s has no spec.md", rel)
	}
	source := "main"
	if slug := project.Slug(rel); project.HasRemote(c.root) {
		c.fetch()
		ref := "origin/rpir/" + slug
		if out, err := c.git(c.root, "show", ref+":"+rel+"/spec.md"); err == nil {
			tmp := filepath.Join(c.localDir(rel), "imported-spec.tmp")
			if err := os.MkdirAll(filepath.Dir(tmp), 0o755); err != nil {
				return err
			}
			if err := os.WriteFile(tmp, []byte(out+"\n"), 0o644); err != nil {
				return err
			}
			defer os.Remove(tmp)
			path, source = tmp, ref
		}
	}
	fm, err := spec.ReadFrontMatter(path)
	if err != nil {
		return fail("%v", err)
	}
	status := str(fm, "status")
	if status == "" {
		return fail("%s: spec.md has no status: line; set one of %v and retry", rel, state.ChangeStatuses)
	}
	return c.recordLocked(rel, "change-imported", map[string]any{
		"change": rel, "title": str(fm, "title"), "tier": str(fm, "tier"), "status": status, "source": source,
	})
}

func cmdState(c *ctx, args []string) error {
	if len(args) != 2 || args[0] != "rebuild" {
		return usage("want: state rebuild <change>")
	}
	rel, err := c.change(args[1])
	if err != nil {
		return err
	}
	if _, err := rebuild(c.localDir(rel)); err != nil {
		var ve *events.VersionError
		if errors.As(err, &ve) {
			return fail("%v", err)
		}
		return fail("%s: %v", rel, err)
	}
	fmt.Printf("rebuilt %s\n", filepath.Join(rel, ".local", "state.json"))
	return nil
}
