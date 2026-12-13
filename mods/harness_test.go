package mods

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func guardApp() *App {
	app := New("guard").FailClosed().Uses(ToolCall)
	app.OnToolCall("Bash", func(c *Ctx, e ToolCallEvent) (any, error) {
		if strings.Contains(string(e.Input), "rm -rf") {
			return Deny("no"), nil
		}
		return c.Next(e)
	})
	return app
}

func TestHarnessRunsAHandlerAndReturnsItsValue(t *testing.T) {
	h := guardApp().Harness()
	h.Next = func(e json.RawMessage) (any, error) { return map[string]string{"text": "ran"}, nil }

	res, err := h.Fire("tool.call", map[string]any{"tool": "Bash", "command": "ls"})
	if err != nil {
		t.Fatal(err)
	}

	if string(res.Value) != `{"text":"ran"}` {
		t.Errorf("value = %s, want what next returned", res.Value)
	}
	if len(res.Calls) != 1 || !res.Calls[0].Next {
		t.Fatalf("calls = %+v, want one next(e)", res.Calls)
	}
	var sent map[string]any
	if err := json.Unmarshal(res.Calls[0].Event, &sent); err != nil || sent["command"] != "ls" {
		t.Errorf("next was given %s, want the event with its command", res.Calls[0].Event)
	}
}

func TestHarnessShowsARefusalWithoutCallingNext(t *testing.T) {
	h := guardApp().Harness()
	h.Next = func(json.RawMessage) (any, error) { t.Error("next was called for a refused command"); return nil, nil }

	res, err := h.Fire("tool.call", map[string]any{"tool": "Bash", "command": "rm -rf /"})
	if err != nil {
		t.Fatal(err)
	}

	if string(res.Value) != `{"deny":"no"}` {
		t.Errorf("value = %s, want the denial", res.Value)
	}
	if len(res.Calls) != 0 {
		t.Errorf("calls = %+v, want none", res.Calls)
	}
}

func TestHarnessAnswersMethodCallsFromHost(t *testing.T) {
	app := New("m").Uses(FSRead)
	app.On("session.start", func(c *Ctx, _ json.RawMessage) (any, error) {
		text, err := c.FS.Read("/etc/motd")
		return map[string]string{"read": text}, err
	})
	h := app.Harness()
	h.Host = func(m Method, args []json.RawMessage) (any, error) {
		if m != FSRead || string(args[0]) != `"/etc/motd"` {
			t.Errorf("host was asked %s %s", m, args)
		}
		return "hello", nil
	}

	res, err := h.Fire("session.start", map[string]any{})
	if err != nil {
		t.Fatal(err)
	}

	if string(res.Value) != `{"read":"hello"}` {
		t.Errorf("value = %s", res.Value)
	}
	if len(res.Calls) != 1 || res.Calls[0].Method != FSRead {
		t.Errorf("calls = %+v, want the one fs.read", res.Calls)
	}
}

func TestHarnessFailsAMethodCallItHasNoAnswerFor(t *testing.T) {
	app := New("m").Uses(FSRead)
	app.On("session.start", func(c *Ctx, _ json.RawMessage) (any, error) {
		_, err := c.FS.Read("/x")
		return nil, err
	})

	_, err := app.Harness().Fire("session.start", map[string]any{})

	var herr *HandlerError
	if !errors.As(err, &herr) || !strings.Contains(err.Error(), "fs.read") {
		t.Errorf("err = %v, want the handler's error naming the method it could not call", err)
	}
}

func TestHarnessReportsAFailingGuardAsRefused(t *testing.T) {
	app := New("g").FailClosed()
	app.OnToolCall("Bash", func(*Ctx, ToolCallEvent) (any, error) { return nil, errors.New("guard bug") })

	res, err := app.Harness().Fire("tool.call", map[string]any{"tool": "Bash"})

	var herr *HandlerError
	if !errors.As(err, &herr) {
		t.Fatalf("err = %v, want a HandlerError", err)
	}
	if !res.Refused {
		t.Error("a fail-closed guard that failed must be reported as refused: Claude Code would refuse the call")
	}

	open := New("o")
	open.OnToolCall("Bash", func(*Ctx, ToolCallEvent) (any, error) { return nil, errors.New("bug") })
	res, _ = open.Harness().Fire("tool.call", map[string]any{"tool": "Bash"})
	if res.Refused {
		t.Error("a hook that is not fail-closed does not refuse when it fails: Claude Code skips it")
	}
}

func TestHarnessFindsTheRegistrationByEventAndByItsWhere(t *testing.T) {
	app := New("w").Uses(ToolCall)
	app.OnToolCall("Bash", func(*Ctx, ToolCallEvent) (any, error) { return "bash", nil })
	app.OnToolCall("Write", func(*Ctx, ToolCallEvent) (any, error) { return "write", nil })
	h := app.Harness()

	first, err := h.Fire("tool.call", map[string]any{})
	if err != nil || string(first.Value) != `"bash"` {
		t.Errorf("Fire = %s, %v, want the first registration for the event", first.Value, err)
	}
	second, err := h.FireMatching("tool.call", map[string]string{"tool": "Write"}, map[string]any{})
	if err != nil || string(second.Value) != `"write"` {
		t.Errorf("FireMatching = %s, %v, want the registration with that Where", second.Value, err)
	}
	if _, err := h.Fire("session.end", map[string]any{}); !errors.Is(err, ErrNoHook) {
		t.Errorf("err = %v, want ErrNoHook for an event nothing hooks", err)
	}
}
