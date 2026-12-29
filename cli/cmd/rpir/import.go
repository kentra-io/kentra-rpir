package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/kentra-io/kentra-rpir/cli/internal/events"
	"github.com/kentra-io/kentra-rpir/cli/internal/project"
	"github.com/kentra-io/kentra-rpir/cli/internal/spec"
	"github.com/kentra-io/kentra-rpir/cli/internal/state"
	"github.com/kentra-io/kentra-rpir/cli/internal/tracker"
)

func (c *ctx) localDir(rel string) string { return filepath.Join(c.root, rel, ".local") }

func rebuild(dir string) (s state.State, err error) {
	err = state.Lock(dir, func() error {
		evs, err := events.Read(dir)
		if err != nil {
			return err
		}
		if s, err = state.Derive(evs); err != nil {
			return err
		}
		return state.Write(dir, s)
	})
	return s, err
}

func (c *ctx) record(rel, name string, fields map[string]any) error {
	_, err := state.Update(c.localDir(rel), func(state.State) ([]events.Event, error) {
		return []events.Event{{Name: name, Fields: fields}}, nil
	})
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
		// Update hands fn a zero State only for an empty log
		_, err := state.Update(dir, func(s state.State) ([]events.Event, error) {
			if s.Schema != 0 {
				return nil, nil
			}
			return c.importChange(rel)
		})
		if err != nil {
			return state.State{}, err
		}
	}
	return rebuild(dir)
}

func (c *ctx) importChange(rel string) ([]events.Event, error) {
	name := filepath.Join(c.root, rel, "spec.md")
	data, err := os.ReadFile(name)
	if err != nil {
		return nil, fail("%s has no spec.md", rel)
	}
	source := "main"
	if slug := project.Slug(rel); project.HasRemote(c.root) {
		c.fetch()
		ref, local := "origin/rpir/"+slug, "rpir/"+slug
		_, missing := project.Git(c.root, "rev-parse", "--verify", "--quiet", ref)
		if _, err := project.Git(c.root, "merge-base", "--is-ancestor", ref, local); err == nil || missing != nil {
			ref = local
		}
		if out, err := project.Git(c.root, "show", ref+":"+rel+"/spec.md"); err == nil {
			name, data, source = ref+":"+rel+"/spec.md", []byte(out+"\n"), ref
		}
	}
	fm, err := spec.ParseFrontMatter(name, data)
	if err != nil {
		return nil, fail("%v", err)
	}
	status := str(fm, "status")
	if status == "" {
		return nil, fail("%s: spec.md has no status: line; set one of %v and retry", rel, state.ChangeStatuses)
	}
	return []events.Event{{Name: "change-imported", Fields: map[string]any{
		"change": rel, "title": str(fm, "title"), "tier": str(fm, "tier"), "status": status, "source": source,
	}}}, nil
}

func cmdState(c *ctx, args []string) error {
	if len(args) != 2 || args[0] != "rebuild" {
		return usage("want: state rebuild <change>")
	}
	rel, err := c.change(args[1])
	if err != nil {
		return err
	}
	old, _ := os.ReadFile(state.Path(c.localDir(rel)))
	s, err := rebuild(c.localDir(rel))
	if err != nil {
		var ve *events.VersionError
		if errors.As(err, &ve) {
			return fail("%v", err)
		}
		return fail("%s: %v", rel, err)
	}
	if cur, _ := os.ReadFile(state.Path(c.localDir(rel))); bytes.Equal(old, cur) {
		if err := tracker.Project(c.root, s); err != nil {
			tracker.Warn(tracker.Retryable(err))
		}
	}
	fmt.Printf("rebuilt %s\n", filepath.Join(rel, ".local", "state.json"))
	return nil
}
