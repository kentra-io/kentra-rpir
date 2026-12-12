// Package testtool holds helpers shared by the tests: tool lookup, an isolated git and the rpir binary.
package testtool

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func Require(t *testing.T, tool string) string {
	t.Helper()
	p, err := exec.LookPath(tool)
	if err == nil {
		return p
	}
	if os.Getenv("RPIR_REQUIRE_TOOLS") == "1" {
		t.Fatalf("%s not on PATH and RPIR_REQUIRE_TOOLS=1", tool)
	}
	t.Skipf("skipping: %s not on PATH", tool)
	return ""
}

func GitEnv(t *testing.T) {
	t.Helper()
	cfg := filepath.Join(t.TempDir(), "gitconfig")
	if err := os.WriteFile(cfg, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	for k, v := range map[string]string{
		"GIT_CONFIG_GLOBAL":   cfg,
		"GIT_CONFIG_NOSYSTEM": "1",
		"GIT_AUTHOR_NAME":     "Test", "GIT_AUTHOR_EMAIL": "test@example.com",
		"GIT_COMMITTER_NAME": "Test", "GIT_COMMITTER_EMAIL": "test@example.com",
		"GIT_CONFIG_COUNT": "1", "GIT_CONFIG_KEY_0": "init.defaultBranch", "GIT_CONFIG_VALUE_0": "main",
	} {
		t.Setenv(k, v)
	}
}

func Git(t *testing.T, dir string, args ...string) string {
	t.Helper()
	out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput()
	if err != nil {
		t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, out)
	}
	return strings.TrimSpace(string(out))
}

var (
	buildOnce sync.Once
	binPath   string
	buildErr  string
)

func Rpir(t *testing.T) string {
	t.Helper()
	goBin := Require(t, "go")
	buildOnce.Do(func() {
		dir, err := os.MkdirTemp("", "rpir-bin-")
		if err != nil {
			buildErr = err.Error()
			return
		}
		binPath = filepath.Join(dir, "rpir")
		if out, err := exec.Command(goBin, "build", "-o", binPath, "github.com/kentra-io/kentra-rpir/cli/cmd/rpir").CombinedOutput(); err != nil {
			buildErr = err.Error() + "\n" + string(out)
		}
	})
	if buildErr != "" {
		t.Fatalf("building rpir: %s", buildErr)
	}
	return binPath
}

func Run(t *testing.T, dir string, args ...string) (stdout, stderr string, code int) {
	t.Helper()
	cmd := exec.Command(Rpir(t), args...)
	cmd.Dir = dir
	var o, e bytes.Buffer
	cmd.Stdout, cmd.Stderr = &o, &e
	err := cmd.Run()
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		code = ee.ExitCode()
	} else if err != nil {
		t.Fatalf("running rpir: %v", err)
	}
	return o.String(), e.String(), code
}
