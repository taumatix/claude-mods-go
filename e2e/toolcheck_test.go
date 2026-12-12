package e2e

import (
	"strings"
	"testing"
)

// TestToolCheckAnswersReachClaudeCode asks Claude Code whether a Bash call is
// allowed with $.tool.check, which needs no model, and has a tool.check hook
// answer. The hook's decision and reason must come back as it gave them.
func TestToolCheckAnswersReachClaudeCode(t *testing.T) {
	bin := claudeBin(t)
	plugin := buildPlugin(t, "./toolcheck", "daemon")

	for _, tc := range []struct{ arg, decision, reason string }{
		{"hello", "allow", "the mod allows it"},
		{"forbidden", "deny", "the mod forbids it"},
		{"askme", "ask", "the mod wants a person to look"},
	} {
		t.Run(tc.arg, func(t *testing.T) {
			out := claude(t, bin, plugin, "/check "+tc.arg)
			t.Logf("output: %q", out)
			if !strings.Contains(out, tc.decision) || !strings.Contains(out, tc.reason) {
				t.Fatalf("/check %s = %q, want decision %q with reason %q", tc.arg, out, tc.decision, tc.reason)
			}
		})
	}
}

// A fail-closed guard whose tool.check hook errors must answer deny, not leave
// the call to Claude Code's default.
func TestFailClosedToolCheckDeniesWhenTheHookFails(t *testing.T) {
	bin := claudeBin(t)
	plugin := buildPlugin(t, "./brokencheck", "daemon")

	out := claude(t, bin, plugin, "/check")
	t.Logf("output: %q", out)
	if !strings.Contains(out, `"decision":"deny"`) {
		t.Fatalf("/check = %q, want a deny from the failing fail-closed hook", out)
	}
}
