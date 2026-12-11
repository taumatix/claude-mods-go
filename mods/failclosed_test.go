package mods

import (
	"encoding/json"
	"testing"
)

func guarded() *App {
	app := New("g").FailClosed()
	pass := func(c *Ctx, _ json.RawMessage) (any, error) { return nil, nil }
	app.On("tool.call", pass)
	app.On("tool.check", pass)
	app.On("prompt.submit", pass)
	app.On("session.start", pass)
	return app
}

func TestFailClosedMarksOnlyTheHooksThatCanRefuse(t *testing.T) {
	m, err := guarded().Manifest()
	if err != nil {
		t.Fatal(err)
	}
	for _, h := range m.Hooks {
		if want := h.Event != "session.start"; h.Closed != want {
			t.Errorf("%s: Closed = %v, want %v", h.Event, h.Closed, want)
		}
	}

	open, err := New("o").On("tool.call", nil).Manifest()
	if err != nil {
		t.Fatal(err)
	}
	if open.Hooks[0].Closed {
		t.Error("a mod without FailClosed must not be closed")
	}
}

// A modgo older than FailClosed builds a shim that does not say it is closed.
func TestFailClosedRefusesAShimBuiltWithoutIt(t *testing.T) {
	app := guarded()
	for reg, tc := range []struct{ event, field string }{
		{"tool.call", "deny"},
		{"tool.check", "reason"},
		{"prompt.submit", "drop"},
	} {
		step := app.execute(nil, "r", Start{Reg: reg, Event: tc.event, E: json.RawMessage(`{}`)})
		var v map[string]string
		if err := json.Unmarshal(step.Value, &v); err != nil || step.Op != OpDone || v[tc.field] == "" {
			t.Errorf("%s: op %q value %s, want a refusal in %q", tc.event, step.Op, step.Value, tc.field)
		}
		if tc.event == "tool.check" && v["decision"] != "deny" {
			t.Errorf("tool.check decision = %q", v["decision"])
		}

		closed := app.execute(nil, "r", Start{Reg: reg, Event: tc.event, E: json.RawMessage(`{}`), Closed: true})
		if string(closed.Value) != "null" {
			t.Errorf("%s with a current shim: value %s, want the handler's answer", tc.event, closed.Value)
		}
	}
}
