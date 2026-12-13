package mods

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

// A guard that never returns used to hold the call for ever, because Claude Code does not count time in the Go
// program against the hook's limit. With a deadline it is refused.
func TestAGuardPastItsDeadlineIsRefused(t *testing.T) {
	release := make(chan struct{})
	later := make(chan error, 1)
	app := New("g").FailClosed().GuardDeadline(50 * time.Millisecond).Uses(FSRead)
	app.OnToolCall("Bash", func(c *Ctx, _ ToolCallEvent) (any, error) {
		<-release
		_, err := c.FS.Read("/x") // after the deadline: the run is over
		later <- err
		return nil, nil
	})
	h := app.Harness()
	h.Host = func(Method, []json.RawMessage) (any, error) { return "content", nil }

	start := time.Now()
	res, err := h.Fire("tool.call", map[string]any{"tool": "Bash"})
	elapsed := time.Since(start)

	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(res.Value), `"deny"`) || !strings.Contains(string(res.Value), "did not answer") {
		t.Errorf("value = %s, want a refusal that says the guard did not answer", res.Value)
	}
	if elapsed > 2*time.Second {
		t.Errorf("Fire took %s for a 50ms deadline", elapsed)
	}

	close(release)
	select {
	case err := <-later:
		if err == nil {
			t.Error("a call from a handler whose run was refused went through")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("the abandoned handler never finished")
	}
}

func TestAGuardInsideItsDeadlineAnswersNormally(t *testing.T) {
	app := New("g").FailClosed().GuardDeadline(time.Second)
	app.OnToolCall("Bash", func(*Ctx, ToolCallEvent) (any, error) { return Deny("no"), nil })

	res, err := app.Harness().Fire("tool.call", map[string]any{"tool": "Bash"})

	if err != nil || string(res.Value) != `{"deny":"no"}` {
		t.Errorf("value %s, err %v, want the handler's own answer", res.Value, err)
	}
}

func TestADeadlineOnlyAppliesToGuardsOfAFailClosedMod(t *testing.T) {
	release := make(chan struct{})
	defer close(release)
	slow := func(*Ctx, json.RawMessage) (any, error) {
		select {
		case <-release:
		case <-time.After(300 * time.Millisecond):
		}
		return "late", nil
	}

	notClosed := New("a").GuardDeadline(20 * time.Millisecond)
	notClosed.On("tool.call", slow)
	if res, _ := notClosed.Harness().Fire("tool.call", map[string]any{}); string(res.Value) != `"late"` {
		t.Errorf("a mod that is not fail-closed was cut short: %s", res.Value)
	}

	notAGuard := New("b").FailClosed().GuardDeadline(20 * time.Millisecond)
	notAGuard.On("session.start", slow)
	if res, _ := notAGuard.Harness().Fire("session.start", map[string]any{}); string(res.Value) != `"late"` {
		t.Errorf("a hook that cannot refuse was cut short: %s", res.Value)
	}
}

// The case the roadmap entry is about: the guard is stuck inside a host call, such as an HTTP fetch that never answers,
// and so holds the Ctx's lock. The deadline must not wait for it.
func TestAGuardStuckInsideAHostCallIsStillRefusedOnTime(t *testing.T) {
	release := make(chan struct{})
	defer close(release)
	app := New("g").FailClosed().GuardDeadline(50 * time.Millisecond).Uses(HTTPFetch)
	app.OnToolCall("Bash", func(c *Ctx, _ ToolCallEvent) (any, error) {
		_, err := c.Call(HTTPFetch, "http://example.invalid")
		return nil, err
	})
	h := app.Harness()
	h.Host = func(Method, []json.RawMessage) (any, error) { <-release; return nil, nil }

	start := time.Now()
	res, err := h.Fire("tool.call", map[string]any{"tool": "Bash"})

	if err != nil || !strings.Contains(string(res.Value), "did not answer") {
		t.Fatalf("value %s, err %v, want a refusal", res.Value, err)
	}
	if elapsed := time.Since(start); elapsed > 2*time.Second {
		t.Errorf("Fire took %s: the deadline waited for the host call", elapsed)
	}
}
