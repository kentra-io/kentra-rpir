// Package run builds and checks the event of each implement-run step against the derived state.
package run

import (
	"fmt"
	"slices"
	"strings"

	"github.com/kentra-io/kentra-rpir/cli/internal/events"
	"github.com/kentra-io/kentra-rpir/cli/internal/state"
)

var outcomes = []string{"DONE", "DONE_WITH_CONCERNS", "NEEDS_CONTEXT", "BLOCKED"}

func mk(name string, f map[string]any) events.Event { return events.Event{Name: name, Fields: f} }

func imported(s state.State) error {
	if s.Status == "implementing" && s.ImportedStatus == "implementing" && !s.RunStarted {
		return fmt.Errorf("%s was imported while implementing; finish implement on the machine that started it", s.Change)
	}
	return nil
}

func milestone(s state.State, slug string) (state.Milestone, error) {
	m, ok := s.Milestones[slug]
	if !ok {
		return m, fmt.Errorf("unknown milestone %q; known: %s", slug, strings.Join(sortedKeys(s.Milestones), ", "))
	}
	return m, nil
}

func sortedKeys[V any](m map[string]V) []string {
	k := make([]string, 0, len(m))
	for x := range m {
		k = append(k, x)
	}
	slices.Sort(k)
	return k
}

func AddRepo(s state.State, repo, integration, branch, base string) (events.Event, error) {
	if err := imported(s); err != nil {
		return events.Event{}, err
	}
	return mk("repo-added", map[string]any{"repo": repo, "integration": integration, "branch": branch, "base": base}), nil
}

func RepoHead(s state.State, repo, sha string) (events.Event, error) {
	if _, ok := s.Repos[repo]; !ok {
		return events.Event{}, fmt.Errorf("repo %q was not added; added: %s", repo, strings.Join(sortedKeys(s.Repos), ", "))
	}
	return mk("repo-head", map[string]any{"repo": repo, "head": sha}), nil
}

func StartMilestone(s state.State, slug, worktree, branch, base string) (events.Event, error) {
	if err := imported(s); err != nil {
		return events.Event{}, err
	}
	m, err := milestone(s, slug)
	if err != nil {
		return events.Event{}, err
	}
	if m.Status == "done" {
		return events.Event{}, fmt.Errorf("milestone %s is done; only milestones that are not done can start", slug)
	}
	if m.Manual {
		return events.Event{}, fmt.Errorf("milestone %s is manual; the user does it and it is closed with milestone done", slug)
	}
	return mk("milestone-started", map[string]any{"slug": slug, "worktree": worktree, "branch": branch, "base": base}), nil
}

func DoneMilestone(s state.State, slug, head string) (events.Event, error) {
	m, err := milestone(s, slug)
	if err != nil {
		return events.Event{}, err
	}
	need := "implemented"
	if m.Manual {
		need = "waiting-on-user"
	}
	if m.Status == "done" {
		return events.Event{}, fmt.Errorf("milestone %s is already done", slug)
	}
	if m.Status != need {
		return events.Event{}, fmt.Errorf("milestone %s is %s; it must be %s to be done", slug, m.Status, need)
	}
	return mk("milestone-done", map[string]any{"slug": slug, "head": head}), nil
}

func BlockMilestone(s state.State, slug, reason string) (events.Event, error) {
	m, err := milestone(s, slug)
	if err != nil {
		return events.Event{}, err
	}
	if m.Status == "done" {
		return events.Event{}, fmt.Errorf("milestone %s is done; a done milestone cannot be blocked", slug)
	}
	if reason == "" {
		return events.Event{}, fmt.Errorf("blocking milestone %s needs a reason", slug)
	}
	return mk("milestone-blocked", map[string]any{"slug": slug, "reason": reason}), nil
}

func CleanMilestone(s state.State, slug string) (events.Event, error) {
	for _, d := range s.Dropped {
		if d.Slug == slug {
			return mk("milestone-cleaned", map[string]any{"slug": slug}), nil
		}
	}
	return events.Event{}, fmt.Errorf("milestone %q is not in the dropped list; nothing to clean", slug)
}

func AddAgent(s state.State, slug, id, role string) (events.Event, error) {
	m, err := milestone(s, slug)
	if err != nil {
		return events.Event{}, err
	}
	if m.Status == "done" || m.Manual {
		return events.Event{}, fmt.Errorf("milestone %s is %s; agents link only to a milestone that is not done and not manual", slug, map[bool]string{true: "manual", false: "done"}[m.Manual])
	}
	if role != "implementer" {
		return events.Event{}, fmt.Errorf("role %q is not allowed; use implementer", role)
	}
	if a, ok := s.Agents[id]; ok && (a.Milestone != slug || a.Role != role) {
		return events.Event{}, fmt.Errorf("agent %s is already linked to milestone %s as %s", id, a.Milestone, a.Role)
	}
	return mk("agent-added", map[string]any{"id": id, "milestone": slug, "role": role}), nil
}

func AgentOutcome(s state.State, id, outcome string) (events.Event, error) {
	a, ok := s.Agents[id]
	if !ok {
		return events.Event{}, fmt.Errorf("agent %s is not linked to a milestone; link it with agent add first", id)
	}
	if !slices.Contains(outcomes, outcome) {
		return events.Event{}, fmt.Errorf("outcome %q is not allowed for an %s; use one of %s", outcome, a.Role, strings.Join(outcomes, ", "))
	}
	return mk("agent-outcome", map[string]any{"id": id, "outcome": outcome}), nil
}

func ResumeAgent(s state.State, id, reason string) (events.Event, error) {
	a, ok := s.Agents[id]
	if !ok {
		return events.Event{}, fmt.Errorf("agent %s is not linked to a milestone; link it with agent add first", id)
	}
	if reason != "check" && reason != "guidance" {
		return events.Event{}, fmt.Errorf("resume reason %q is not allowed; use check or guidance", reason)
	}
	m, err := milestone(s, a.Milestone)
	if err != nil {
		return events.Event{}, err
	}
	if m.Status == "done" {
		return events.Event{}, fmt.Errorf("milestone %s is done; its implementer cannot be resumed", a.Milestone)
	}
	return mk("agent-resumed", map[string]any{"id": id, "milestone": a.Milestone, "for": reason}), nil
}

func FailMilestone(s state.State, slug, reason string) (events.Event, error) {
	m, err := milestone(s, slug)
	if err != nil {
		return events.Event{}, err
	}
	if m.Status != "implemented" {
		return events.Event{}, fmt.Errorf("milestone %s is %s; it must be implemented to fail its check", slug, m.Status)
	}
	if reason == "" {
		return events.Event{}, fmt.Errorf("failing milestone %s needs a reason", slug)
	}
	return mk("milestone-failed", map[string]any{"slug": slug, "reason": reason}), nil
}

func SetMode(s state.State, mode string) (events.Event, error) {
	if mode != "standard" && mode != "handsoff" {
		return events.Event{}, fmt.Errorf("mode %q is not allowed; use standard or handsoff", mode)
	}
	return mk("mode-set", map[string]any{"mode": mode}), nil
}

func RecordPass(s state.State, p state.Pass) (events.Event, error) {
	if s.Status != "implementing" {
		return events.Event{}, fmt.Errorf("%s is %s; passes are recorded only while it is implementing", s.Change, s.Status)
	}
	if !slices.Contains([]string{"conformance", "simplify", "review"}, p.Pass) {
		return events.Event{}, fmt.Errorf("pass %q is not allowed; use conformance, simplify or review", p.Pass)
	}
	if (p.Pass == "review") != (p.Round >= 1) || p.Round < 0 {
		return events.Event{}, fmt.Errorf("pass %s has round %d; a review needs --round 1 or more, conformance and simplify take no --round", p.Pass, p.Round)
	}
	if p.Repo == "" {
		return events.Event{}, fmt.Errorf("pass %s needs a repo", p.Pass)
	}
	for g, n := range p.Found {
		if g == "" || n < 0 {
			return events.Event{}, fmt.Errorf("found group %q=%d needs a name and a count of 0 or more", g, n)
		}
	}
	if min(p.Fixed, p.Declined, p.Open, p.LinesChanged) < 0 {
		return events.Event{}, fmt.Errorf("pass %s counts must be 0 or more", p.Pass)
	}
	return mk("pass-recorded", map[string]any{"pass": p.Pass, "round": p.Round, "repo": p.Repo, "found": p.Found,
		"fixed": p.Fixed, "declined": p.Declined, "open": p.Open, "linesChanged": p.LinesChanged}), nil
}
