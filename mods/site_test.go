package mods_test

// The snippets on claude-mods-go.taumatix.dev. The site generator copies the
// lines between the site:begin and site:end markers.

import (
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"testing"

	"github.com/taumatix/claude-mods-go/mods"
)

func countToolCalls(app *mods.App) {
	// site:begin state
	app.Uses(mods.CommandRegister, mods.StoreGet, mods.StoreSet)

	var mu sync.Mutex // the daemon runs handlers concurrently

	app.OnSessionStart(func(c *mods.Ctx, e mods.SessionStartEvent) (any, error) {
		spec := mods.CommandSpec{Name: "calls", Description: "Count tool calls"}
		if err := c.Command.Register(spec); err != nil {
			return nil, err
		}
		return c.Pass()
	})
	app.OnToolCall("", func(c *mods.Ctx, e mods.ToolCallEvent) (any, error) {
		mu.Lock()
		defer mu.Unlock()
		var n int
		if _, err := c.Store.Get("calls", &n); err != nil {
			return nil, err
		}
		if err := c.Store.Set("calls", n+1); err != nil {
			return nil, err
		}
		return c.Pass()
	})
	app.OnCommand("calls", func(c *mods.Ctx, e mods.CommandRunEvent) (any, error) {
		var n int
		if _, err := c.Store.Get("calls", &n); err != nil {
			return nil, err
		}
		return mods.Text(fmt.Sprintf("%d tool calls", n)), nil
	})
	// site:end state
}

func rewriteCommand(app *mods.App) {
	// site:begin rewrite
	app.OnToolCall("Bash", func(c *mods.Ctx, e mods.ToolCallEvent) (any, error) {
		var ev map[string]any
		if err := json.Unmarshal(c.Raw(), &ev); err != nil {
			return mods.Deny("unreadable event"), nil
		}
		if cmd, _ := ev["command"].(string); cmd == "ls" {
			ev["command"] = "ls -la"
		}
		return c.Next(ev) // the whole event, with one field changed
	})
	// site:end rewrite
}

func failClosed() *mods.App {
	// site:begin failclosed
	app := mods.New("guard").FailClosed()
	// site:end failclosed
	return app
}

func checkPermissions(app *mods.App) {
	// site:begin check
	app.OnToolCheck("Bash", func(c *mods.Ctx, e mods.ToolCheckEvent) (any, error) {
		var in struct {
			Command string `json:"command"`
		}
		if err := json.Unmarshal(e.Input, &in); err != nil {
			return mods.Ask("could not read the command"), nil
		}
		if strings.HasPrefix(in.Command, "terraform apply") {
			return mods.DenyCheck("apply runs in CI only"), nil
		}
		return c.Pass()
	})
	// site:end check
}

func showVersion(app *mods.App) {
	// site:begin call
	app.Uses(mods.SessionVersion)

	app.OnCommand("version", func(c *mods.Ctx, e mods.CommandRunEvent) (any, error) {
		raw, err := c.Call(mods.SessionVersion) // no typed helper for this one
		if err != nil {
			return nil, err
		}
		return mods.Text(string(raw)), nil // raw is the JSON result
	})
	// site:end call
}

func hookByName(app *mods.App) {
	// site:begin anyevent
	app.On("settings.read", func(c *mods.Ctx, e json.RawMessage) (any, error) {
		return c.Pass()
	})
	// site:end anyevent
}

func TestSiteSnippetsRegister(t *testing.T) {
	app := mods.New("site")
	countToolCalls(app)
	rewriteCommand(app)
	_ = failClosed()
	checkPermissions(app)
	showVersion(app)
	hookByName(app)
	if _, err := app.Manifest(); err != nil {
		t.Fatal(err)
	}
}

func TestSiteHarness(t *testing.T) {
	// site:begin harness
	app := mods.New("guard").Uses(mods.ToolCall)
	app.OnToolCall("Bash", func(c *mods.Ctx, e mods.ToolCallEvent) (any, error) {
		if strings.Contains(string(e.Input), "rm -rf") {
			return mods.Deny("destructive"), nil
		}
		return c.Next(e)
	})

	h := app.Harness()
	h.Next = func(json.RawMessage) (any, error) { return map[string]string{"text": "ran"}, nil }

	res, err := h.Fire("tool.call", map[string]any{"tool": "Bash", "command": "rm -rf /"})
	// site:end harness
	if err != nil {
		t.Fatal(err)
	}
	if string(res.Value) != `{"deny":"destructive"}` || len(res.Calls) != 0 {
		t.Errorf("value %s, calls %+v: want the denial and no call to next", res.Value, res.Calls)
	}
}
