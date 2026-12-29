package tracker_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kentra-io/kentra-rpir/cli/internal/testtool"
)

func TestStatusHookNeedsUserConsent(t *testing.T) {
	testtool.GitEnv(t)
	marker := filepath.Join(t.TempDir(), "ran")
	hook := "touch " + marker
	for _, where := range []string{"board", "task"} {
		t.Run(where, func(t *testing.T) {
			t.Setenv("XDG_CONFIG_HOME", t.TempDir())
			os.Remove(marker)
			work := boardRepo(t, t.TempDir())
			rpir(t, work, "change", "create", alpha)
			file := filepath.Join(work, "backlog/config.yml")
			if where == "task" {
				file = filepath.Join(work, taskFileOf(t, work))
				write(t, file, strings.Replace(read(t, file), "\nstatus:", "\nonStatusChange: "+hook+"\nstatus:", 1))
			} else {
				write(t, file, read(t, file)+"onStatusChange: \""+hook+"\"\n")
			}

			_, errOut := rpir(t, work, "change", "status", alpha, "agreed")
			if _, err := os.Stat(marker); err == nil || !strings.Contains(errOut, "allowOnStatusChange") || !strings.Contains(errOut, hook) {
				t.Fatalf("hook ran: %v, stderr %q", err == nil, errOut)
			}

			write(t, filepath.Join(os.Getenv("XDG_CONFIG_HOME"), "kentra-rpir/config.yaml"), "allowOnStatusChange:\n  - "+hook+"\n")
			rpir(t, work, "state", "rebuild", alpha)
			if got := only(t, work); got.Status != "Agreed" {
				t.Fatalf("allowed, but the task is %s", got.Status)
			}
			if _, err := os.Stat(marker); err != nil {
				t.Fatal("allowed, but the hook did not run")
			}
		})
	}
}
