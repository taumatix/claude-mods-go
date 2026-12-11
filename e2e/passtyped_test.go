package e2e

import (
	"os"
	"path/filepath"
	"testing"
)

// A typed tool.call event passed to next must still carry the tool's arguments:
// without the command, Bash fails with InputValidationError.
func TestTypedToolCallEventPassesThroughNext(t *testing.T) {
	bin := claudeBin(t)
	trigger := buildPlugin(t, "./trigger", "daemon")
	hook := buildPlugin(t, "./passtyped", "daemon")
	target := filepath.Join(t.TempDir(), "created")

	out := claudeWith(t, bin, "/touch "+target, trigger, hook)

	if _, err := os.Stat(target); err != nil {
		t.Fatalf("the command did not run: %v. Output: %q", err, out)
	}
}
