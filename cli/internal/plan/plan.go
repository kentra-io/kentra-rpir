// Package plan reads a plan through milestoned-plan-dag and reconciles it with a change's state.
package plan

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/kentra-io/kentra-rpir/cli/internal/events"
	"github.com/kentra-io/kentra-rpir/cli/internal/state"
)

type Milestone struct {
	Number           int
	Slug, Goal, Repo string
	DependsOn        []string
	Manual           bool
	Content          string
	Contract         string
}

type Plan struct {
	Order      []string
	Milestones []Milestone
}

func sum(v any) (string, error) {
	b, err := yaml.Marshal(v)
	if err != nil {
		return "", err
	}
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:]), nil
}

// Resolve runs milestoned-plan-dag resolve on the plan file.
func Resolve(planPath string) (Plan, error) {
	bin := os.Getenv("MILESTONED_PLAN_DAG")
	if bin == "" {
		bin = "milestoned-plan-dag"
	}
	cmd := exec.Command(bin, "resolve", planPath)
	var out, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &stderr
	if err := cmd.Run(); err != nil {
		return Plan{}, fmt.Errorf("milestoned-plan-dag resolve %s: %v: %s", planPath, err, strings.TrimSpace(stderr.String()))
	}
	var raw struct {
		Order      []string         `yaml:"order"`
		Milestones []map[string]any `yaml:"milestones"`
	}
	if err := yaml.Unmarshal(out.Bytes(), &raw); err != nil {
		return Plan{}, err
	}
	p := Plan{Order: raw.Order}
	for _, m := range raw.Milestones {
		var typed struct {
			Number    int      `yaml:"number"`
			Slug      string   `yaml:"slug"`
			Goal      string   `yaml:"goal"`
			Repo      string   `yaml:"repo"`
			DependsOn []string `yaml:"depends_on"`
			Contract  struct {
				Criteria struct {
					Cases []struct {
						Name string `yaml:"name"`
					} `yaml:"cases"`
				} `yaml:"criteria"`
			} `yaml:"contract"`
		}
		b, err := yaml.Marshal(m)
		if err != nil {
			return Plan{}, err
		}
		if err := yaml.Unmarshal(b, &typed); err != nil {
			return Plan{}, err
		}
		x := Milestone{Number: typed.Number, Slug: typed.Slug, Goal: typed.Goal, Repo: typed.Repo, DependsOn: typed.DependsOn}
		if x.Repo == "" {
			x.Repo = "."
		}
		if x.DependsOn == nil {
			x.DependsOn = []string{}
		}
		cases := typed.Contract.Criteria.Cases
		x.Manual = len(cases) > 0
		for _, c := range cases {
			x.Manual = x.Manual && strings.HasPrefix(c.Name, "human:")
		}
		if x.Contract, err = sum(m["contract"]); err != nil {
			return Plan{}, err
		}
		delete(m, "number")
		if x.Content, err = sum(m); err != nil {
			return Plan{}, err
		}
		p.Milestones = append(p.Milestones, x)
	}
	return p, nil
}

func fields(m Milestone, contractChanged *bool) map[string]any {
	f := map[string]any{"slug": m.Slug, "number": m.Number, "goal": m.Goal, "repo": m.Repo, "dependsOn": m.DependsOn, "manual": m.Manual, "content": m.Content, "contract": m.Contract}
	if contractChanged != nil {
		f["contractChanged"] = *contractChanged
	}
	return f
}

// Sync returns the events that bring the state's milestones in line with the plan; s must come from state.Derive.
func Sync(s state.State, p Plan) ([]events.Event, error) {
	if !slices.ContainsFunc(s.Passes, func(x state.Pass) bool { return x.Pass == "conformance" }) {
		for _, m := range p.Milestones {
			if m.Slug == "conformance-fixes" || strings.HasPrefix(m.Slug, "conformance-fixes-") {
				return nil, fmt.Errorf("milestone slug %s is reserved for the conformance fixes and needs a recorded conformance pass", m.Slug)
			}
		}
	}
	inPlan := map[string]bool{}
	for _, m := range p.Milestones {
		inPlan[m.Slug] = true
	}
	var drops, rest []events.Event
	var offending []string
	for slug, m := range s.Milestones {
		if inPlan[slug] {
			continue
		}
		if m.Status == "done" {
			offending = append(offending, slug)
		} else {
			drops = append(drops, events.Event{Name: "milestone-dropped", Fields: map[string]any{"slug": slug}})
		}
	}
	slices.SortFunc(drops, func(a, b events.Event) int {
		return strings.Compare(a.Fields["slug"].(string), b.Fields["slug"].(string))
	})
	for _, m := range p.Milestones {
		old, ok := s.Milestones[m.Slug]
		switch {
		case !ok:
			rest = append(rest, events.Event{Name: "milestone-added", Fields: fields(m, nil)})
		case old.Status == "done":
			if old.Content != m.Content {
				offending = append(offending, m.Slug)
				continue
			}
			if old.Number != m.Number {
				no := false
				rest = append(rest, events.Event{Name: "milestone-updated", Fields: fields(m, &no)})
			}
		case old.Content != m.Content || old.Number != m.Number:
			cc := old.Contract != m.Contract
			rest = append(rest, events.Event{Name: "milestone-updated", Fields: fields(m, &cc)})
		}
	}
	if len(offending) > 0 {
		slices.Sort(offending)
		return nil, fmt.Errorf("plan changes done milestones: %s", strings.Join(offending, ", "))
	}
	return append(drops, rest...), nil
}
