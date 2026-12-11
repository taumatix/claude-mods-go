// Trigger raises a real Bash call with $.tool.call, so another mod's guard can
// be tested without a model: /touch <path> asks Bash to create that file.
package main

import (
	"fmt"

	"github.com/taumatix/claude-mods-go/mods"
)

func main() {
	app := mods.New("trigger").Uses(mods.CommandRegister, mods.ToolCall)

	app.OnSessionStart(func(c *mods.Ctx, e mods.SessionStartEvent) (any, error) {
		if err := c.Command.Register(mods.CommandSpec{Name: "touch", Description: "create a file through tool.call"}); err != nil {
			return nil, err
		}
		return c.Pass()
	})

	app.OnCommand("touch", func(c *mods.Ctx, e mods.CommandRunEvent) (any, error) {
		raw, err := c.Call(mods.ToolCall, map[string]any{"tool": "Bash", "command": "touch '" + e.Args + "'"})
		if err != nil {
			return mods.Text("tool.call failed: " + err.Error()), nil
		}
		return mods.Text(fmt.Sprintf("tool.call answered: %s", raw)), nil
	})
	app.Run()
}
