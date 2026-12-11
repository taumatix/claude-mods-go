package mods

import (
	"encoding/json"
	"testing"
)

// captureNext records what a handler sends to next.
type captureNext struct{ sent json.RawMessage }

func (d *captureNext) step(s Step) (Resume, error) {
	d.sent = s.Event
	return Resume{OK: true, Value: json.RawMessage(`null`)}, nil
}

func nextSends(t *testing.T, raw string, call func(*Ctx) error) string {
	t.Helper()
	drv := &captureNext{}
	if err := call(New("t").newCtx(drv, "r", json.RawMessage(raw))); err != nil {
		t.Fatal(err)
	}
	var v map[string]any
	if err := json.Unmarshal(drv.sent, &v); err != nil {
		t.Fatalf("next was sent %s: %v", drv.sent, err)
	}
	b, _ := json.Marshal(v) // sorted keys
	return string(b)
}

func TestNextKeepsTheArgumentsOfAToolCallEvent(t *testing.T) {
	raw := `{"tool":"Bash","tool_use_id":"t1","command":"ls","timeout":5}`
	got := nextSends(t, raw, func(c *Ctx) error {
		_, err := typed(func(c *Ctx, e ToolCallEvent) (any, error) { return c.Next(e) })(c, json.RawMessage(raw))
		return err
	})
	if want := `{"command":"ls","timeout":5,"tool":"Bash","tool_use_id":"t1"}`; got != want {
		t.Errorf("sent %s, want %s", got, want)
	}
}

// An argument the handler removed from Input stays removed.
func TestNextSendsTheInputTheHandlerLeft(t *testing.T) {
	raw := `{"tool":"Bash","tool_use_id":"t1","command":"ls","timeout":5}`
	got := nextSends(t, raw, func(c *Ctx) error {
		_, err := typed(func(c *Ctx, e ToolCallEvent) (any, error) {
			e.Input = json.RawMessage(`{"command":"echo"}`)
			return c.Next(&e)
		})(c, json.RawMessage(raw))
		return err
	})
	if want := `{"command":"echo","tool":"Bash","tool_use_id":"t1"}`; got != want {
		t.Errorf("sent %s, want %s", got, want)
	}
}

// Fields a typed struct does not declare are kept; declared ones are the struct's.
func TestNextKeepsUndeclaredFieldsOfATypedEvent(t *testing.T) {
	raw := `{"text":"hi","source":"user","mode":"prompt"}`
	got := nextSends(t, raw, func(c *Ctx) error {
		_, err := c.Next(PromptSubmitEvent{Text: "bye"})
		return err
	})
	if want := `{"mode":"prompt","source":"user","text":"bye"}`; got != want {
		t.Errorf("sent %s, want %s", got, want)
	}
}

// A map or the caller's own struct is sent as it is, so fields can be dropped.
func TestNextSendsOtherValuesUnchanged(t *testing.T) {
	got := nextSends(t, `{"text":"hi","source":"user"}`, func(c *Ctx) error {
		_, err := c.Next(map[string]any{"text": "bye"})
		return err
	})
	if want := `{"text":"bye"}`; got != want {
		t.Errorf("sent %s, want %s", got, want)
	}
}
