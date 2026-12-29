package tracker

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/kentra-io/kentra-rpir/cli/internal/project"
	"github.com/kentra-io/kentra-rpir/cli/internal/spec"
)

// statusHookAllowed refuses an edit of task id when Backlog.md would run a shell command from the repository that the user has not allowed.
func statusHookAllowed(board, id string) error {
	cfgPath := filepath.Join(board, "backlog", "config.yml")
	data, err := os.ReadFile(cfgPath)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	var cfg map[string]any
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return fmt.Errorf("%s: %w", cfgPath, err)
	}
	hooks := map[string]string{cfgPath: statusHook(cfg)}
	if file, err := TaskFile(board, id); err == nil {
		fm, err := spec.ReadFrontMatter(file)
		if err != nil {
			return err
		}
		hooks[file] = statusHook(fm)
	}
	user, err := project.LoadUserConfig()
	if err != nil {
		return err
	}
	for path, hook := range hooks {
		if hook != "" && !slices.Contains(user.AllowOnStatusChange, hook) {
			return notice(fmt.Sprintf("%s runs a command on every status change; Backlog.md task not updated. To allow it, add this line to allowOnStatusChange in %s: %q", path, project.UserConfigPath(), hook))
		}
	}
	return nil
}

func statusHook(m map[string]any) string {
	for k, v := range m {
		// Backlog.md also knows the spelling on_status_change.
		if strings.ToLower(strings.ReplaceAll(k, "_", "")) == "onstatuschange" && v != nil {
			return strings.TrimSpace(fmt.Sprint(v))
		}
	}
	return ""
}
