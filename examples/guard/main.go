// Guard refuses Bash commands that force a git push.
package main

import (
	"encoding/json"
	"strings"

	"github.com/taumatix/claude-mods-go/mods"
)

func main() {
	app := mods.New("guard").Describe("Refuses forced git pushes (a Go mod)")

	app.OnToolCall("Bash", func(c *mods.Ctx, e mods.ToolCallEvent) (any, error) {
		var in struct {
			Command string `json:"command"`
		}
		// Claude Code skips a hook that returns an error, and the command
		// runs. Refuse here instead.
		if err := json.Unmarshal(e.Input, &in); err != nil {
			return mods.Deny("guard: unreadable command"), nil
		}
		if strings.Contains(in.Command, "git push") && strings.Contains(in.Command, "--force") {
			return mods.Deny("forced pushes are not allowed here"), nil
		}
		return c.Pass()
	})

	app.Run()
}
