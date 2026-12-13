// Package claim keeps a change's claim as a ref on the remote: refs/rpir/claims/<change folder>.
package claim

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/kentra-io/kentra-rpir/cli/internal/events"
	"github.com/kentra-io/kentra-rpir/cli/internal/project"
	"github.com/kentra-io/kentra-rpir/cli/internal/state"
)

type Claim struct {
	Change string    `json:"change"`
	Label  string    `json:"label"`
	Stage  string    `json:"stage"`
	At     time.Time `json:"at"`
	SHA    string    `json:"sha"`
}

const refPrefix = "refs/rpir/claims/"

func ref(change string) string { return refPrefix + filepath.Base(change) }

func git(root string, args ...string) (string, error) {
	cmd := exec.Command("git", append([]string{"-C", root}, args...)...)
	var stderr strings.Builder
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("git %s: %v: %s", strings.Join(args, " "), err, strings.TrimSpace(stderr.String()))
	}
	return strings.TrimSpace(string(out)), nil
}

func configPath() string {
	dir := os.Getenv("XDG_CONFIG_HOME")
	if dir == "" {
		dir = filepath.Join(os.Getenv("HOME"), ".config")
	}
	return filepath.Join(dir, "kentra-rpir", "config.yaml")
}

func Label() (string, error) {
	data, err := os.ReadFile(configPath())
	if os.IsNotExist(err) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	var cfg struct {
		ClaimLabel string `yaml:"claimLabel"`
	}
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return "", fmt.Errorf("%s: %w", configPath(), err)
	}
	return cfg.ClaimLabel, nil
}

func logSHA(root, change string) (string, error) {
	s, err := state.Update(filepath.Join(root, change, ".local"), func(state.State) ([]events.Event, error) { return nil, nil })
	return s.ClaimSHA, err
}

func record(root, change, name string, fields map[string]any) error {
	_, err := state.Update(filepath.Join(root, change, ".local"), func(state.State) ([]events.Event, error) {
		return []events.Event{{Name: name, Fields: fields}}, nil
	})
	return err
}

func remoteSHA(root, change string) (string, error) {
	out, err := git(root, "ls-remote", "origin", ref(change))
	if err != nil {
		return "", err
	}
	f := strings.Fields(out)
	if len(f) == 0 {
		return "", nil
	}
	return f[0], nil
}

// holder reads the claim commit at the ref; <label> <time> <stage> is its message.
func holder(root, name, sha string) (Claim, error) {
	subject, err := git(root, "log", "-1", "--format=%s", sha)
	if err != nil {
		return Claim{}, err
	}
	f := strings.Fields(subject)
	if len(f) != 3 {
		return Claim{}, fmt.Errorf("claim %s on %s has an unreadable message %q", sha, name, subject)
	}
	at, err := time.Parse(time.RFC3339, f[1])
	if err != nil {
		return Claim{}, err
	}
	return Claim{Change: name, Label: f[0], At: at, Stage: f[2], SHA: sha}, nil
}

func fetchHolder(root, change string) (Claim, error) {
	r := ref(change)
	if _, err := git(root, "fetch", "origin", "+"+r+":"+r); err != nil {
		return Claim{}, err
	}
	sha, err := git(root, "rev-parse", r)
	if err != nil {
		return Claim{}, err
	}
	return holder(root, filepath.Base(change), sha)
}

func claimedBy(root, change string) error {
	h, err := fetchHolder(root, change)
	if err != nil {
		return fmt.Errorf("%s is claimed; reading the holder failed: %w", filepath.Base(change), err)
	}
	return fmt.Errorf("%s is claimed by %s for %s since %s", h.Change, h.Label, h.Stage, h.At.Format(time.RFC3339))
}

// pushFailed reports a lost lease as a claim held by someone else, and any other push failure as itself.
func pushFailed(root, change string, pushErr error) error {
	if remote, err := remoteSHA(root, change); err == nil && remote != "" {
		return claimedBy(root, change)
	}
	return pushErr
}

// Held reports whether this machine's log claim is still the remote's.
func Held(root, change string) (bool, error) {
	if !project.HasRemote(root) {
		return false, nil
	}
	mine, err := logSHA(root, change)
	if err != nil || mine == "" {
		return false, err
	}
	remote, err := remoteSHA(root, change)
	return remote == mine, err
}

func Take(root, change, stage string) (Claim, error) {
	if !project.HasRemote(root) {
		return Claim{}, nil
	}
	label, err := Label()
	if err != nil {
		return Claim{}, err
	}
	if label == "" {
		return Claim{}, fmt.Errorf("claimLabel is not set in %s; set it to a name for this machine, such as workstation", configPath())
	}
	mine, err := logSHA(root, change)
	if err != nil {
		return Claim{}, err
	}
	remote, err := remoteSHA(root, change)
	if err != nil {
		return Claim{}, err
	}
	held := mine != "" && remote == mine
	if held && stage == "amend" {
		return fetchHolder(root, change)
	}
	lease := ""
	if held {
		lease = mine
	}
	tree, err := git(root, "hash-object", "-t", "tree", "/dev/null")
	if err != nil {
		return Claim{}, err
	}
	now := time.Now().UTC().Truncate(time.Second)
	sha, err := git(root, "commit-tree", tree, "-m", fmt.Sprintf("%s %s %s", label, now.Format(time.RFC3339), stage))
	if err != nil {
		return Claim{}, err
	}
	r := ref(change)
	if _, err := git(root, "push", "--force-with-lease="+r+":"+lease, "origin", sha+":"+r); err != nil {
		return Claim{}, pushFailed(root, change, err)
	}
	if err := record(root, change, "claim-taken", map[string]any{"stage": stage, "sha": sha, "label": label}); err != nil {
		return Claim{}, err
	}
	return Claim{Change: filepath.Base(change), Label: label, Stage: stage, At: now, SHA: sha}, nil
}

func Release(root, change string, force bool) error {
	if !project.HasRemote(root) {
		return nil
	}
	mine, err := logSHA(root, change)
	if err != nil {
		return err
	}
	remote, err := remoteSHA(root, change)
	if err != nil {
		return err
	}
	if remote == "" {
		if mine != "" {
			return record(root, change, "claim-released", map[string]any{})
		}
		return nil
	}
	if !force && remote != mine {
		return claimedBy(root, change)
	}
	lease := mine
	if force {
		lease = remote
	}
	r := ref(change)
	if _, err := git(root, "push", "--force-with-lease="+r+":"+lease, "origin", ":"+r); err != nil {
		return pushFailed(root, change, err)
	}
	return record(root, change, "claim-released", map[string]any{})
}

func List(root string) ([]Claim, error) {
	if !project.HasRemote(root) {
		return nil, nil
	}
	out, err := git(root, "ls-remote", "origin", refPrefix+"*")
	if err != nil {
		return nil, err
	}
	claims := []Claim{}
	if out == "" {
		return claims, nil
	}
	spec := "+" + refPrefix + "*:" + refPrefix + "*"
	if _, err := git(root, "fetch", "origin", spec); err != nil {
		return nil, err
	}
	for _, line := range strings.Split(out, "\n") {
		f := strings.Fields(line)
		if len(f) != 2 {
			continue
		}
		c, err := holder(root, strings.TrimPrefix(f[1], refPrefix), f[0])
		if err != nil {
			return nil, err
		}
		claims = append(claims, c)
	}
	sort.Slice(claims, func(i, j int) bool { return claims[i].Change < claims[j].Change })
	return claims, nil
}

// CheckHolder passes when this machine holds the claim, or when nobody does and this machine never took one.
func CheckHolder(root, change string) error {
	if !project.HasRemote(root) {
		return nil
	}
	mine, err := logSHA(root, change)
	if err != nil {
		return err
	}
	remote, err := remoteSHA(root, change)
	if err != nil {
		return err
	}
	if remote == mine {
		return nil
	}
	if remote == "" {
		return fmt.Errorf("the claim this machine took on %s was released elsewhere; take it again with rpir claim take", filepath.Base(change))
	}
	err = claimedBy(root, change)
	return fmt.Errorf("%v; only the holder commits its boundaries", err)
}

func Age(t time.Time) string {
	d := time.Since(t)
	switch {
	case d >= 24*time.Hour:
		return fmt.Sprintf("%dd", int(d/(24*time.Hour)))
	case d >= time.Hour:
		return fmt.Sprintf("%dh", int(d/time.Hour))
	case d >= time.Minute:
		return fmt.Sprintf("%dm", int(d/time.Minute))
	}
	return fmt.Sprintf("%ds", max(0, int(d/time.Second)))
}
