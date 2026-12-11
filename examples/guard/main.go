// Guard refuses Bash commands that force a git push.
package main

import (
	"encoding/json"
	"strings"

	"github.com/taumatix/claude-mods-go/mods"
)

func main() {
	// FailClosed: if this program cannot answer, the command is refused. By
	// default Claude Code would skip the hook and run it.
	app := mods.New("guard").Describe("Refuses forced git pushes (a Go mod)").FailClosed()

	app.OnToolCall("Bash", func(c *mods.Ctx, e mods.ToolCallEvent) (any, error) {
		var in struct {
			Command string `json:"command"`
		}
		if err := json.Unmarshal(e.Input, &in); err != nil {
			return nil, err
		}
		if strings.Contains(in.Command, "git push") && strings.Contains(in.Command, "--force") {
			return mods.Deny("forced pushes are not allowed here"), nil
		}
		return c.Pass()
	})

	app.Run()
}
