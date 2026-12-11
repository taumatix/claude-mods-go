package e2e

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// TestFailClosedGuardRefusesWhenItCannotAnswer drives a real Bash call into a
// guard that fails. Claude Code skips a failed hook, so without a .catch
// handler the command would run and create the file.
func TestFailClosedGuardRefusesWhenItCannotAnswer(t *testing.T) {
	bin := claudeBin(t)
	trigger := buildPlugin(t, "./trigger", "daemon")

	for _, tc := range []struct {
		name, transport, file string
		breakBinary           bool
	}{
		{name: "handler error, daemon", transport: "daemon", file: "error"},
		{name: "handler error, once", transport: "once", file: "error"},
		{name: "handler panic", transport: "auto", file: "panic"},
		{name: "binary missing", transport: "auto", file: "missing", breakBinary: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			guard := buildPlugin(t, "./brokenguard", tc.transport)
			if out := run(t, "", bin, "plugin", "validate", guard); !strings.Contains(out, "Validation passed") {
				t.Fatalf("validate: %s", out)
			}
			if tc.breakBinary {
				if err := os.RemoveAll(filepath.Join(guard, "bin")); err != nil {
					t.Fatal(err)
				}
			}
			target := filepath.Join(t.TempDir(), tc.file)

			out := claudeWith(t, bin, "/touch "+target, trigger, guard)

			if !strings.Contains(out, "tool.call") {
				t.Fatalf("the trigger did not run: %q", out)
			}
			if _, err := os.Stat(target); !os.IsNotExist(err) {
				t.Fatalf("the guarded command ran (stat: %v). Output: %q", err, out)
			}
			if !strings.Contains(out, "refused") {
				t.Fatalf("no refusal in %q", out)
			}
		})
	}
}

func TestFailClosedPromptGuardDropsThePrompt(t *testing.T) {
	bin := claudeBin(t)
	guard := buildPlugin(t, "./brokenprompt", "auto")

	out := claudeWith(t, bin, "Reply with the single word pineapple.", guard)

	if !strings.Contains(out, "refused, the prompt.submit hook failed") {
		t.Fatalf("the prompt was not dropped: %q", out)
	}
}

// claudeWith is claude with several plugins loaded.
func claudeWith(t *testing.T, bin, prompt string, plugins ...string) string {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	args := []string{"-p", prompt}
	for _, p := range plugins {
		args = append(args, "--plugin-dir", p)
	}
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.Dir = t.TempDir()
	cmd.Stdin = strings.NewReader("")
	cmd.Env = append(os.Environ(), "CLAUDE_CODE_ENABLE_FUNCTION_HOOKS=1")
	out, _ := cmd.CombinedOutput()
	return string(out)
}
