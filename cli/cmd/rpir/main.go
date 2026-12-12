// Command rpir manages the lifecycle and state of a kentra-rpir change.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/kentra-io/kentra-rpir/cli/internal/project"
	"github.com/kentra-io/kentra-rpir/cli/internal/state"
	"github.com/kentra-io/kentra-rpir/cli/internal/tracker"
)

var version = "dev"

const usageLine = "usage: rpir [--version] change create|status|step|cancel|epic ... | show <change> [--json] | list [--json] | state rebuild <change> | plan sync <change> | repo add|head ... | milestone start|done|block|cleaned ... | agent add|outcome ... | claim take|release|list ... | tracker init|link|commit|sync ... | hook subagent-start|subagent-stop|post-tool-use"

type cliErr struct {
	code int
	msg  string
}

func (e *cliErr) Error() string { return e.msg }

func fail(format string, a ...any) error  { return &cliErr{1, fmt.Sprintf(format, a...)} }
func usage(format string, a ...any) error { return &cliErr{2, fmt.Sprintf(format, a...)} }

type ctx struct {
	root    string
	cfg     project.Config
	fetched bool
}

func main() {
	state.AfterWrite = func(dir string, s state.State) {
		suffix := string(filepath.Separator) + filepath.Join(filepath.FromSlash(s.Change), ".local")
		root, ok := strings.CutSuffix(dir, suffix)
		if !ok {
			return
		}
		if err := tracker.Project(root, s); err != nil {
			tracker.Warn(err)
		}
	}
	err := run(os.Args[1:])
	if err == nil {
		return
	}
	var ce *cliErr
	if !errors.As(err, &ce) {
		ce = &cliErr{1, err.Error()}
	}
	fmt.Fprintln(os.Stderr, "rpir: "+ce.msg)
	if ce.code == 2 {
		fmt.Fprintln(os.Stderr, usageLine)
	}
	os.Exit(ce.code)
}

func run(args []string) error {
	if len(args) > 0 && args[0] == "hook" {
		kind := ""
		if len(args) > 1 {
			kind = args[1]
		}
		cmdHook(kind, os.Stdin)
		return nil
	}
	if len(args) == 0 {
		return usage("no command")
	}
	cmd, rest := args[0], args[1:]
	if cmd == "--version" {
		fmt.Println("rpir " + version)
		return nil
	}
	var fn func(*ctx, []string) error
	switch cmd {
	case "change":
		fn = cmdChange
	case "show":
		fn = cmdShow
	case "list":
		fn = cmdList
	case "state":
		fn = cmdState
	case "plan":
		fn = cmdPlan
	case "repo":
		fn = cmdRepo
	case "milestone":
		fn = cmdMilestone
	case "agent":
		fn = cmdAgent
	case "claim":
		fn = cmdClaim
	case "tracker":
		fn = cmdTracker
	default:
		return usage("unknown command %q", cmd)
	}
	cwd, err := os.Getwd()
	if err != nil {
		return err
	}
	root, err := project.Root(cwd)
	if err != nil {
		return fail("%v", err)
	}
	cfg, err := project.LoadConfig(root)
	if err != nil {
		return fail("%v", err)
	}
	if err := project.CheckFactory(root, cfg); err != nil {
		return fail("%v", err)
	}
	return fn(&ctx{root: root, cfg: cfg}, rest)
}

// parseArgs lets flags and positionals come in any order.
func parseArgs(fs *flag.FlagSet, args []string) ([]string, error) {
	var flags, pos []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if len(a) < 2 || a[0] != '-' {
			pos = append(pos, a)
			continue
		}
		flags = append(flags, a)
		name := strings.TrimLeft(a, "-")
		if strings.Contains(name, "=") {
			continue
		}
		if f := fs.Lookup(name); f != nil && i+1 < len(args) {
			if b, ok := f.Value.(interface{ IsBoolFlag() bool }); !ok || !b.IsBoolFlag() {
				i++
				flags = append(flags, args[i])
			}
		}
	}
	fs.SetOutput(io.Discard)
	if err := fs.Parse(flags); err != nil {
		return nil, usage("%v", err)
	}
	return pos, nil
}

func (c *ctx) git(dir string, args ...string) (string, error) {
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	var stderr strings.Builder
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("git %s: %v: %s", strings.Join(args, " "), err, strings.TrimSpace(stderr.String()))
	}
	return strings.TrimSpace(string(out)), nil
}

func (c *ctx) fetch() {
	if c.fetched {
		return
	}
	c.fetched = true
	if _, err := c.git(c.root, "fetch", "origin"); err != nil {
		fmt.Fprintf(os.Stderr, "rpir: warning: %v\n", err)
	}
}

func (c *ctx) change(arg string) (string, error) {
	rel, err := project.Change(c.root, arg)
	if err != nil {
		return "", usage("%v", err)
	}
	return rel, nil
}
