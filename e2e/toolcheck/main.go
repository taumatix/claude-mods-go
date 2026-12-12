// Toolcheck asks Claude Code whether a Bash call is allowed with $.tool.check,
// so no model is needed, and answers the question itself from a tool.check hook:
// it denies a command naming "forbidden", asks for one naming "ask", and allows
// the rest.
package main

import (
	"fmt"
	"strings"

	"github.com/taumatix/claude-mods-go/mods"
)

func main() {
	app := mods.New("toolcheck").Uses(mods.CommandRegister, mods.ToolCheck)

	app.OnSessionStart(func(c *mods.Ctx, e mods.SessionStartEvent) (any, error) {
		if err := c.Command.Register(mods.CommandSpec{Name: "check", Description: "ask whether a Bash command is allowed"}); err != nil {
			return nil, err
		}
		return c.Pass()
	})

	app.OnCommand("check", func(c *mods.Ctx, e mods.CommandRunEvent) (any, error) {
		raw, err := c.Call(mods.ToolCheck, map[string]any{"tool": "Bash", "input": map[string]any{"command": "echo " + strings.TrimSpace(e.Args)}})
		if err != nil {
			return nil, err
		}
		return mods.Text(fmt.Sprintf("check said: %s", raw)), nil
	})

	app.OnToolCheck("Bash", func(c *mods.Ctx, e mods.ToolCheckEvent) (any, error) {
		switch {
		case strings.Contains(string(c.Raw()), "forbidden"):
			return mods.DenyCheck("the mod forbids it"), nil
		case strings.Contains(string(c.Raw()), "ask"):
			return mods.Ask("the mod wants a person to look"), nil
		}
		return mods.Allow("the mod allows it"), nil
	})
	app.Run()
}
