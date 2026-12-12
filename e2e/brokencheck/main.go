// Brokencheck is a fail-closed guard whose tool.check hook always fails. A
// command asks Claude Code whether a Bash call is allowed, so no model is needed.
package main

import (
	"errors"

	"github.com/taumatix/claude-mods-go/mods"
)

func main() {
	app := mods.New("brokencheck").FailClosed().Uses(mods.CommandRegister, mods.ToolCheck)

	app.OnSessionStart(func(c *mods.Ctx, e mods.SessionStartEvent) (any, error) {
		if err := c.Command.Register(mods.CommandSpec{Name: "check", Description: "ask whether a Bash command is allowed"}); err != nil {
			return nil, err
		}
		return c.Pass()
	})

	app.OnCommand("check", func(c *mods.Ctx, e mods.CommandRunEvent) (any, error) {
		raw, err := c.Call(mods.ToolCheck, map[string]any{"tool": "Bash", "input": map[string]any{"command": "echo hi"}})
		if err != nil {
			return nil, err
		}
		return mods.Text("check said: " + string(raw)), nil
	})

	app.OnToolCheck("Bash", func(c *mods.Ctx, e mods.ToolCheckEvent) (any, error) {
		return nil, errors.New("guard bug")
	})
	app.Run()
}
