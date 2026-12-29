// Package tracker mirrors a change's state onto its Backlog.md task; it edits task files and commits them only through Commit.
package tracker

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/kentra-io/kentra-rpir/cli/internal/claim"
	"github.com/kentra-io/kentra-rpir/cli/internal/project"
	"github.com/kentra-io/kentra-rpir/cli/internal/spec"
	"github.com/kentra-io/kentra-rpir/cli/internal/state"
)

const minVersion = "2.1.1"

var columns = []string{"Backlog", "Drafting", "Agreed", "Planned", "Implementing", "Blocked", "In review", "Done"}

var columnOf = map[string]string{
	"draft": "Drafting", "agreed": "Agreed", "planned": "Planned", "implementing": "Implementing", "blocked": "Blocked",
	"in-review": "In review", "done": "Done", "cancelled": "Done",
}

// notice is a warning whose text stands on its own.
type notice string

func (n notice) Error() string { return string(n) }

var (
	warnMu sync.Mutex
	warned = map[string]bool{}
)

type retryable struct{ error }

func (r retryable) Unwrap() error { return r.error }

// Retryable marks a projection failure that rpir state rebuild retries; Warn adds that hint.
func Retryable(err error) error { return retryable{err} }

// Warn prints err as a warning on stderr, each distinct message once per process.
func Warn(err error) {
	msg := "Backlog.md task not updated: " + err.Error()
	var n notice
	var r retryable
	if errors.As(err, &n) {
		msg = string(n)
	} else if errors.As(err, &r) {
		msg += "; rpir state rebuild <change> retries"
	}
	warnMu.Lock()
	defer warnMu.Unlock()
	if !warned[msg] {
		warned[msg] = true
		fmt.Fprintf(os.Stderr, "rpir: warning: %s\n", msg)
	}
}

// Enabled reports whether the project at root turns the Backlog.md adapter on.
func Enabled(root string) bool {
	cfg, err := project.LoadConfig(root)
	return err == nil && cfg.Tracker == "backlog"
}

var (
	verOnce sync.Once
	verErr  error
	verRe   = regexp.MustCompile(`\d+\.\d+\.\d+`)
)

func older(v, min string) bool {
	a, b := strings.Split(v, "."), strings.Split(min, ".")
	for i := range b {
		x, _ := strconv.Atoi(a[i])
		y, _ := strconv.Atoi(b[i])
		if x != y {
			return x < y
		}
	}
	return false
}

// ready checks the backlog version once per process.
func ready() error {
	verOnce.Do(func() {
		out, err := exec.Command("backlog", "--version").Output()
		if err != nil {
			verErr = fmt.Errorf("backlog --version: %v", err)
			return
		}
		v := verRe.FindString(string(out))
		if v == "" || older(v, minVersion) {
			if v == "" {
				v = strings.TrimSpace(string(out))
			}
			verErr = notice(fmt.Sprintf("backlog %s is older than %s; Backlog.md task not updated", v, minVersion))
		} else if major, _, _ := strings.Cut(minVersion, "."); !strings.HasPrefix(v, major+".") {
			verErr = notice(fmt.Sprintf("backlog %s is newer than the %s.x this rpir supports; Backlog.md task not updated", v, major))
		}
	})
	return verErr
}

// run executes backlog against the board's main checkout, retrying when another process holds the task.
func run(board string, args ...string) (string, error) {
	if err := ready(); err != nil {
		return "", err
	}
	if len(args) > 2 && args[0] == "task" && args[1] == "edit" {
		if err := statusHookAllowed(board, args[2]); err != nil {
			return "", err
		}
	}
	delay := 100 * time.Millisecond
	for try := 0; ; try++ {
		cmd := exec.Command("backlog", args...)
		cmd.Dir = board
		cmd.Env = append(os.Environ(), "BACKLOG_CWD="+board)
		var o, e bytes.Buffer
		cmd.Stdout, cmd.Stderr = &o, &e
		err := cmd.Run()
		if err == nil {
			return o.String(), nil
		}
		msg := strings.TrimSpace(e.String() + o.String())
		// The claim decides who holds a change, so a reassignment needs no confirmation.
		if m := takeOverRe.FindStringSubmatch(msg); try < 3 && m != nil {
			args = append(slices.Clone(args), "--take-over", m[1])
			continue
		}
		if try < 3 && strings.Contains(msg, "is being modified by another process") {
			time.Sleep(delay)
			delay *= 2
			continue
		}
		return "", fmt.Errorf("backlog %s: %v: %s", strings.Join(args[:min(2, len(args))], " "), err, msg)
	}
}

// boardAt returns the main checkout of the repository repo (relative to root), which must hold a Backlog.md board.
func boardAt(root, repo string) (string, error) {
	dir := filepath.Join(root, repo)
	board, err := project.Root(dir)
	if err != nil {
		return "", err
	}
	if _, err := os.Stat(filepath.Join(board, "backlog", "config.yml")); err != nil {
		return "", notice(fmt.Sprintf("%s has no Backlog.md board (run rpir tracker init there); nothing written", board))
	}
	return board, nil
}

func field(path, key string) string {
	fm, err := spec.ReadFrontMatter(path)
	if err != nil {
		return ""
	}
	s, _ := fm[key].(string)
	return s
}

// epicOf returns the root and spec of the epic the change names, when that epic's folder exists.
func epicOf(root, change string) (epicRoot, epicSpec string, ok bool) {
	epicSpec, err := project.SpecOf(root, field(filepath.Join(root, change, "spec.md"), "epic"))
	if err != nil {
		return "", "", false
	}
	epicRoot = filepath.Dir(filepath.Dir(filepath.Dir(filepath.Dir(epicSpec)))) // <root>/rpir/changes/<folder>/spec.md
	_, err = os.Stat(epicSpec)
	return epicRoot, epicSpec, err == nil
}

// Board returns the main checkout of the repository that holds the change's task, and its path relative to root.
func Board(root, change string) (boardRoot, repoRel string, err error) {
	boardRoot = root
	if epicRoot, _, ok := epicOf(root, change); ok {
		boardRoot = epicRoot
	}
	rel, err := filepath.Rel(root, boardRoot)
	if err != nil {
		return "", "", err
	}
	repoRel = filepath.ToSlash(rel)
	boardRoot, err = boardAt(root, repoRel)
	return boardRoot, repoRel, err
}

// TaskFile returns the task file of task id on the board.
func TaskFile(boardRoot, id string) (string, error) {
	m, _ := filepath.Glob(filepath.Join(boardRoot, "backlog", "tasks", strings.ToLower(id)+" - *.md"))
	if len(m) == 0 {
		return "", fmt.Errorf("no task file for %s in %s", id, boardRoot)
	}
	return m[0], nil
}

var (
	taskRe      = regexp.MustCompile(`(?m)^Created task (\S+)`)
	takeOverRe  = regexp.MustCompile(`--take-over (\w+)`)
	milestoneRe = regexp.MustCompile(`\((m-\d+)\)`)
)

// milestoneFiles returns the board's files of milestone id.
func milestoneFiles(board, id string) []string {
	m, _ := filepath.Glob(filepath.Join(board, "backlog", "milestones", id+" - *.md"))
	return m
}

// epicMilestone returns the Backlog.md milestone id of the epic, creating it, and reporting its files, when the spec names none or a missing one.
func epicMilestone(board, epicSpec string) (id string, made []string, err error) {
	if _, id, ok := strings.Cut(field(epicSpec, "issue"), "#"); ok && id != "" && len(milestoneFiles(board, id)) > 0 {
		return id, nil, nil
	}
	id, err = addMilestone(board, epicSpec)
	if err != nil {
		return "", nil, err
	}
	return id, append(milestoneFiles(board, id), epicSpec), nil
}

// addMilestone creates the epic's milestone and writes issue: .#<id> in the epic spec.
func addMilestone(board, epicSpec string) (string, error) {
	out, err := run(board, "milestone", "add", field(epicSpec, "title"))
	if err != nil {
		return "", err
	}
	m := milestoneRe.FindStringSubmatch(out)
	if m == nil {
		return "", fmt.Errorf("backlog milestone add: no milestone id in %q", strings.TrimSpace(out))
	}
	return m[1], spec.SetField(epicSpec, "issue", ".#"+m[1])
}

// Create makes the change's task and returns its issue reference, <repo>#<task id>, and the new milestone file and epic spec it wrote, if any.
func Create(root, change string) (ref string, made []string, err error) {
	board, repo, err := Board(root, change)
	if err != nil {
		return "", nil, err
	}
	specPath := filepath.Join(root, change, "spec.md")
	title := field(specPath, "title")
	if title == "" {
		title = project.Slug(change)
	}
	tier := field(specPath, "tier")
	if tier == "" {
		tier = "standard"
	}
	specRel, err := filepath.Rel(board, specPath)
	if err != nil {
		return "", nil, err
	}
	args := []string{"task", "create", title, "-s", "Drafting", "-l", "tier:" + tier, "--ref", filepath.ToSlash(specRel), "--plain"}
	if epicRoot, epicSpec, ok := epicOf(root, change); ok {
		m, files, err := epicMilestone(epicRoot, epicSpec)
		if err != nil {
			return "", nil, err
		}
		made = files
		args = append(args, "-m", m)
	}
	out, err := run(board, args...)
	if err != nil {
		return "", made, err
	}
	m := taskRe.FindStringSubmatch(out)
	if m == nil {
		return "", made, fmt.Errorf("backlog task create: no task id in %q", strings.TrimSpace(out))
	}
	return repo + "#" + m[1], made, nil
}

// SpecOf returns the change's spec in its integration worktree when there is one, else on the main checkout.
func SpecOf(root, change string) string {
	if wt, _ := IntegrationWorktree(root, change); wt != "" {
		p := filepath.Join(wt, change, "spec.md")
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	return filepath.Join(root, change, "spec.md")
}

// issueOf reads the change's issue from its spec, the integration worktree's first, falling back to the state.
func issueOf(root string, s state.State) string {
	if v := field(SpecOf(root, s.Change), "issue"); v != "" {
		return v
	}
	return s.Issue
}

// Project edits the change's task to follow s; it never writes state.
func Project(root string, s state.State) error {
	if !Enabled(root) {
		return nil
	}
	// An epic's issue is a Backlog.md milestone, not a task.
	if field(SpecOf(root, s.Change), "type") == "epic" {
		return nil
	}
	repo, id, ok := strings.Cut(issueOf(root, s), "#")
	if !ok || id == "" {
		return nil
	}
	board, err := boardAt(root, repo)
	if err != nil {
		return err
	}
	tier := s.Tier
	if tier == "" {
		tier = "standard"
	}
	labels := []string{"tier:" + tier}
	waiting := s.Status == "in-review" || s.Status == "blocked"
	for _, m := range s.Milestones {
		waiting = waiting || m.Status == "waiting-on-user"
	}
	if waiting {
		labels = append(labels, "waiting:owner")
	}
	if s.Status == "cancelled" {
		labels = append(labels, "cancelled")
	}
	args := []string{"task", "edit", id, "-s", columnOf[s.Status], "-l", strings.Join(labels, ",")}
	if s.Claim != nil {
		args = append(args, "-a", s.Claim.Label)
	} else {
		args = append(args, "--clear-assignees")
	}
	if columnOf[s.Status] == "Done" {
		// Backlog.md otherwise refuses to finish a task with unchecked items, such as a cancelled change's.
		args = append(args, "--force")
	}

	var done []string
	if importOnly := s.ImportedStatus != "" && !s.RunStarted && len(s.Milestones) == 0; importOnly {
		if s.Status == "done" {
			n, err := criteriaCount(board, id)
			if err != nil {
				return err
			}
			for i := 1; i <= n; i++ {
				done = append(done, strconv.Itoa(i))
			}
		}
	} else if len(s.Milestones) > 0 {
		slugs := make([]string, 0, len(s.Milestones))
		for slug := range s.Milestones {
			slugs = append(slugs, slug)
		}
		slices.SortFunc(slugs, func(a, b string) int { return s.Milestones[a].Number - s.Milestones[b].Number })
		for i, slug := range slugs {
			m := s.Milestones[slug]
			args = append(args, "--acceptance-criteria", slug+": "+m.Status)
			if m.Status == "done" {
				done = append(done, strconv.Itoa(i+1))
			}
		}
	}
	if _, err := run(board, args...); err != nil {
		return err
	}
	if len(done) == 0 {
		return nil
	}
	check := []string{"task", "edit", id}
	for _, n := range done {
		check = append(check, "--check-ac", n)
	}
	_, err = run(board, check...)
	return err
}

var countRe = regexp.MustCompile(`"id":\s*"([^"]+)"|"acceptanceCriteriaCount":\s*(\d+)`)

// criteriaCount returns the number of acceptance criteria on task id.
func criteriaCount(board, id string) (int, error) {
	out, err := run(board, "task", "list", "--json")
	if err != nil {
		return 0, err
	}
	cur := ""
	for _, m := range countRe.FindAllStringSubmatch(out, -1) {
		if m[1] != "" {
			cur = m[1]
		} else if strings.EqualFold(cur, id) {
			return strconv.Atoi(m[2])
		}
	}
	return 0, fmt.Errorf("task %s not in backlog task list", id)
}

// Init sets up a Backlog.md board in the repository at root, with rpir's columns and nothing else written.
func Init(root string) error {
	cfgPath := filepath.Join(root, "backlog", "config.yml")
	if _, err := os.Stat(cfgPath); err != nil {
		if _, err := run(root, "init", filepath.Base(root), "--defaults", "--no-agent-instructions"); err != nil {
			return err
		}
	}
	data, err := os.ReadFile(cfgPath)
	if err != nil {
		return err
	}
	quoted := make([]string, len(columns))
	for i, c := range columns {
		quoted[i] = strconv.Quote(c)
	}
	for k, v := range map[string]string{
		"statuses":              "[" + strings.Join(quoted, ", ") + "]",
		"default_status":        strconv.Quote(columns[0]),
		"check_active_branches": "false",
		"remote_operations":     "false",
	} {
		re := regexp.MustCompile(`(?m)^` + k + `:.*$`)
		line := []byte(k + ": " + v)
		if re.Match(data) {
			data = re.ReplaceAllLiteral(data, line)
		} else {
			data = append(append(data, line...), '\n')
		}
	}
	return os.WriteFile(cfgPath, data, 0o644)
}

// Link points the change at the existing task ref (<repo>#<task id>) by writing issue: in its spec; it commits nothing.
func Link(root, change, ref string) error {
	repo, id, ok := strings.Cut(ref, "#")
	if !ok || repo == "" || id == "" {
		return fmt.Errorf("want <repo>#<task id>, got %q", ref)
	}
	board, err := boardAt(root, repo)
	if err != nil {
		return err
	}
	if _, err := TaskFile(board, id); err != nil {
		return err
	}
	return spec.SetField(SpecOf(root, change), "issue", ref)
}

// TaskOf returns the board and the task file of the change's issue; file is "" when it has none.
func TaskOf(root, change string) (boardRoot, file string, err error) {
	repo, id, ok := strings.Cut(field(SpecOf(root, change), "issue"), "#")
	if !ok || id == "" {
		return "", "", nil
	}
	if boardRoot, err = boardAt(root, repo); err != nil {
		return "", "", err
	}
	file, err = TaskFile(boardRoot, id)
	return boardRoot, file, err
}

// BoundaryFiles returns the board and the files a boundary commit carries: the change's task file, and its epic's spec and milestone files when the epic is on that board; only files git shows modified or untracked.
func BoundaryFiles(root, change string) (board string, files []string, err error) {
	board, file, err := TaskOf(root, change)
	if err != nil || file == "" {
		return "", nil, err
	}
	cands := []string{file}
	if epicRoot, epicSpec, ok := epicOf(root, change); ok && epicRoot == board {
		cands = append(cands, epicSpec)
		if _, id, _ := strings.Cut(field(epicSpec, "issue"), "#"); id != "" {
			cands = append(cands, milestoneFiles(board, id)...)
		}
	}
	for _, f := range cands {
		out, err := project.Git(board, "status", "--porcelain", "--", f)
		if err != nil {
			return "", nil, err
		}
		if out != "" {
			files = append(files, f)
		}
	}
	return board, files, nil
}

// Commit commits the change's task file on the board's main checkout, with the epic's milestone file and spec when they are new or modified, then pushes.
func Commit(root, change, message string) error {
	if !Enabled(root) {
		return nil
	}
	board, files, err := BoundaryFiles(root, change)
	if err != nil {
		return err
	}
	if len(files) == 0 {
		return nil
	}
	if err := claim.CheckHolder(root, change); err != nil {
		return err
	}
	if _, err := project.Git(board, append([]string{"add", "--"}, files...)...); err != nil {
		return err
	}
	if _, err := project.Git(board, append([]string{"commit", "-m", message, "--"}, files...)...); err != nil {
		return err
	}
	if !project.MayPush(root, board) {
		return nil
	}
	if err := Push(board); err != nil {
		Warn(notice(fmt.Sprintf("committed %s in %s but the push failed; it stays local: %v", strings.Join(files, ", "), board, err)))
	}
	return nil
}

// Push pulls and pushes the repository current branch to origin, retrying once.
func Push(board string) error {
	branch, err := project.Git(board, "rev-parse", "--abbrev-ref", "HEAD")
	if err != nil {
		return err
	}
	if _, err := project.Git(board, "ls-remote", "--exit-code", "origin", "refs/heads/"+branch); err != nil {
		_, err := project.Git(board, "push", "-u", "origin", "HEAD:"+branch)
		return err
	}
	try := func() error {
		if _, err := project.Git(board, "pull", "--rebase", "--autostash", "origin", branch); err != nil {
			return err
		}
		_, err := project.Git(board, "push", "origin", "HEAD:"+branch)
		return err
	}
	if err := try(); err != nil {
		return try()
	}
	return nil
}

// Restore puts the committed task file back when the board's checkout holds uncommitted edits to it.
func Restore(root, change string) error {
	board, file, err := TaskOf(root, change)
	if err != nil || file == "" {
		return err
	}
	if _, err := project.Git(board, "diff", "--quiet", "HEAD", "--", file); err == nil {
		return nil
	}
	_, err = project.Git(board, "checkout", "--", file)
	return err
}
