package testtool

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

const missingTool = "rpir-no-such-tool"

func TestHelperRequire(t *testing.T) {
	if os.Getenv("RPIR_HELPER_REQUIRE") != "1" {
		t.Skip("helper for TestRequireFailsWhenRequired")
	}
	Require(t, missingTool)
}

func TestRequireFailsWhenRequired(t *testing.T) {
	run := func(require string) (string, int) {
		cmd := exec.Command(os.Args[0], "-test.run=^TestHelperRequire$", "-test.v")
		cmd.Env = append(os.Environ(), "RPIR_HELPER_REQUIRE=1", "RPIR_REQUIRE_TOOLS="+require)
		out, err := cmd.CombinedOutput()
		if ee, ok := err.(*exec.ExitError); ok {
			return string(out), ee.ExitCode()
		}
		if err != nil {
			t.Fatal(err)
		}
		return string(out), 0
	}
	out, code := run("")
	if code != 0 || !strings.Contains(out, "--- SKIP") || !strings.Contains(out, missingTool) {
		t.Errorf("without the variable: exit %d\n%s", code, out)
	}
	out, code = run("1")
	if code == 0 || !strings.Contains(out, "--- FAIL") || !strings.Contains(out, missingTool) {
		t.Errorf("with the variable: exit %d\n%s", code, out)
	}
}
